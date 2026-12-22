package a2a_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/micro-community/micro/v6/gateway/a2a"
	"github.com/micro-community/micro/v6/model"
)

type a2aSliceStream struct {
	chunks []string
	index  int
}

func (s *a2aSliceStream) Recv() (*model.Response, error) {
	if s.index >= len(s.chunks) {
		return nil, io.EOF
	}
	chunk := &model.Response{Reply: s.chunks[s.index]}
	s.index++
	return chunk, nil
}

func (s *a2aSliceStream) Close() error { return nil }

func a2aPost(t *testing.T, url, body string) []map[string]interface{} {
	t.Helper()
	resp, err := http.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); strings.HasPrefix(ct, "text/event-stream") {
		var out []map[string]interface{}
		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			line := scanner.Text()
			if !strings.HasPrefix(line, "data:") {
				continue
			}
			var event map[string]interface{}
			if err := json.Unmarshal([]byte(strings.TrimSpace(strings.TrimPrefix(line, "data:"))), &event); err != nil {
				t.Fatalf("decode event %q: %v", line, err)
			}
			out = append(out, event)
		}
		if err := scanner.Err(); err != nil {
			t.Fatal(err)
		}
		return out
	}
	var event map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&event); err != nil {
		t.Fatal(err)
	}
	return []map[string]interface{}{event}
}

func a2aResult(t *testing.T, event map[string]interface{}) map[string]interface{} {
	t.Helper()
	if event["error"] != nil {
		t.Fatalf("unexpected rpc error: %v", event["error"])
	}
	result, _ := event["result"].(map[string]interface{})
	if result == nil {
		t.Fatalf("missing result: %v", event)
	}
	return result
}

func TestPublicA2AStreamingAndTaskLifecycle(t *testing.T) {
	card := a2a.AgentCard{
		Name:         "streamer",
		URL:          "http://streamer",
		Capabilities: a2a.Capabilities{Streaming: true},
	}
	invoke := func(_ context.Context, text string) (string, error) { return "fallback: " + text, nil }
	stream := func(_ context.Context, _ string) (model.Stream, error) {
		return &a2aSliceStream{chunks: []string{"hel", "lo"}}, nil
	}
	ts := httptest.NewServer(a2a.NewAgentStreamHandler(card, invoke, stream))
	defer ts.Close()

	body := `{"jsonrpc":"2.0","id":1,"method":"message/stream","params":{"message":{"role":"user","kind":"message","messageId":"m1","parts":[{"kind":"text","text":"ping"}]}}}`
	events := a2aPost(t, ts.URL, body)
	if len(events) != 4 {
		t.Fatalf("expected 4 stream events, got %d: %v", len(events), events)
	}
	initial := a2aResult(t, events[0])
	if initial["kind"] != "task" {
		t.Fatalf("first event = %v", initial)
	}
	status, _ := initial["status"].(map[string]interface{})
	if status["state"] != "working" {
		t.Fatalf("initial status = %v", status)
	}
	taskID, _ := initial["id"].(string)
	if taskID == "" {
		t.Fatal("missing task id")
	}
	var chunks strings.Builder
	for _, event := range events[1:3] {
		result := a2aResult(t, event)
		if result["kind"] != "artifact-update" || result["append"] != true {
			t.Fatalf("unexpected artifact event: %v", result)
		}
		artifact, _ := result["artifact"].(map[string]interface{})
		parts, _ := artifact["parts"].([]interface{})
		chunks.WriteString(parts[0].(map[string]interface{})["text"].(string))
	}
	if chunks.String() != "hello" {
		t.Fatalf("chunks = %q", chunks.String())
	}
	final := a2aResult(t, events[3])
	if final["kind"] != "status-update" || final["final"] != true {
		t.Fatalf("terminal event = %v", final)
	}
	finalStatus, _ := final["status"].(map[string]interface{})
	if finalStatus["state"] != "completed" {
		t.Fatalf("final status = %v", finalStatus)
	}

	get := a2aPost(t, ts.URL, fmt.Sprintf(`{"jsonrpc":"2.0","id":2,"method":"tasks/get","params":{"id":%q}}`, taskID))
	task := a2aResult(t, get[0])
	gotStatus, _ := task["status"].(map[string]interface{})
	artifacts, _ := task["artifacts"].([]interface{})
	if gotStatus["state"] != "completed" || len(artifacts) == 0 {
		t.Fatalf("stored task = %v", task)
	}
	parts, _ := artifacts[0].(map[string]interface{})["parts"].([]interface{})
	if got := parts[0].(map[string]interface{})["text"]; got != "hello" {
		t.Fatalf("stored artifact = %v", got)
	}

	resubscribe := a2aPost(t, ts.URL, fmt.Sprintf(`{"jsonrpc":"2.0","id":3,"method":"tasks/resubscribe","params":{"id":%q}}`, taskID))
	if len(resubscribe) != 2 {
		t.Fatalf("resubscribe events = %v", resubscribe)
	}
	last := a2aResult(t, resubscribe[1])
	if last["kind"] != "status-update" || last["final"] != true {
		t.Fatalf("resubscribe terminal = %v", last)
	}
}

func TestPublicA2APushNotificationDeliveryAndPolicy(t *testing.T) {
	pushes := make(chan a2a.Task, 2)
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var task a2a.Task
		if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		pushes <- task
		w.WriteHeader(http.StatusOK)
	}))
	defer receiver.Close()

	invoke := func(_ context.Context, text string) (string, error) { return "echo: " + text, nil }
	card := a2a.AgentCard{Name: "pusher", URL: "http://pusher"}
	allowedURL := receiver.URL
	ts := httptest.NewServer(a2a.NewAgentHandler(card, invoke, a2a.WithPushURLPolicy(func(u *url.URL) error {
		if u.String() != allowedURL {
			return errors.New("unexpected callback")
		}
		return nil
	})))
	defer ts.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cli := a2a.NewClient(ts.URL)
	task, err := cli.SendMessage(ctx, a2a.Message{
		Role:      "user",
		Kind:      "message",
		MessageID: "m1",
		Parts:     []a2a.Part{{Kind: "text", Text: "push"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	cfg := a2a.PushNotificationConfig{URL: receiver.URL, Token: "push-token"}
	if err := cli.SetPushNotificationConfig(ctx, task.ID, cfg); err != nil {
		t.Fatal(err)
	}
	got, err := cli.PushNotificationConfig(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.URL != cfg.URL || got.Token != cfg.Token {
		t.Fatalf("push config = %+v", got)
	}
	select {
	case pushed := <-pushes:
		if pushed.ID != task.ID || pushed.Status.State != "completed" {
			t.Fatalf("pushed task = %+v", pushed)
		}
	case <-ctx.Done():
		t.Fatal("push notification not delivered")
	}

	strict := httptest.NewServer(a2a.NewAgentHandler(card, invoke))
	defer strict.Close()
	strictClient := a2a.NewClient(strict.URL)
	strictTask, err := strictClient.SendMessage(ctx, a2a.Message{
		Role: "user", Kind: "message", MessageID: "m2", Parts: []a2a.Part{{Kind: "text", Text: "ssrf"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	err = strictClient.SetPushNotificationConfig(ctx, strictTask.ID, a2a.PushNotificationConfig{URL: "http://127.0.0.1:8080/callback"})
	if err == nil || !strings.Contains(err.Error(), "push notification url not allowed") {
		t.Fatalf("expected loopback push rejection, got %v", err)
	}
}

func TestPublicA2AMessageStreamFallback(t *testing.T) {
	card := a2a.AgentCard{Name: "fallback", URL: "http://fallback"}
	invoke := func(_ context.Context, text string) (string, error) { return "echo: " + text, nil }
	unsupported := func(_ context.Context, _ string) (model.Stream, error) {
		return nil, model.ErrStreamingUnsupported
	}
	ts := httptest.NewServer(a2a.NewAgentStreamHandler(card, invoke, unsupported))
	defer ts.Close()
	body := `{"jsonrpc":"2.0","id":1,"method":"message/stream","params":{"message":{"role":"user","kind":"message","parts":[{"kind":"text","text":"ping"}]}}}`
	events := a2aPost(t, ts.URL, body)
	if len(events) != 2 {
		t.Fatalf("fallback events = %v", events)
	}
	task := a2aResult(t, events[0])
	artifacts, _ := task["artifacts"].([]interface{})
	if len(artifacts) == 0 {
		t.Fatalf("fallback task = %v", task)
	}
	var buf bytes.Buffer
	data, _ := json.Marshal(artifacts[0])
	buf.Write(data)
	if !strings.Contains(buf.String(), "echo: ping") {
		t.Fatalf("fallback artifact = %s", buf.String())
	}
	final := a2aResult(t, events[1])
	if final["kind"] != "status-update" || final["final"] != true {
		t.Fatalf("fallback terminal = %v", final)
	}
}
