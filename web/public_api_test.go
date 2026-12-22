package web_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/micro-community/micro/v6/registry"
	"github.com/micro-community/micro/v6/web"
)

func TestPublicWebServiceAPI(t *testing.T) {
	reg := registry.NewMemoryRegistry()
	svc := web.NewService(
		web.Name("public-web"),
		web.Address("127.0.0.1:0"),
		web.Registry(reg),
		web.HandleSignal(false),
		web.Context(context.Background()),
	)
	svc.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "hello public web")
	})
	if err := svc.Start(); err != nil {
		t.Fatal(err)
	}
	defer svc.Stop()

	var addr string
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		svcs, err := reg.GetService("public-web")
		if err == nil && len(svcs) > 0 && len(svcs[0].Nodes) > 0 {
			addr = svcs[0].Nodes[0].Address
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if addr == "" {
		t.Fatal("web service not registered")
	}
	resp, err := http.Get("http://" + addr + "/hello")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if string(body) != "hello public web" {
		t.Fatalf("unexpected body: %q", body)
	}
}

func TestPublicWebSSEAPI(t *testing.T) {
	broadcaster := web.NewSSEBroadcaster()
	if err := broadcaster.Start(); err != nil {
		t.Fatal(err)
	}
	defer broadcaster.Stop()
	ts := httptest.NewServer(broadcaster.Handler())
	defer ts.Close()

	resp, err := http.Get(ts.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("content-type = %q", ct)
	}
	reader := bufio.NewReader(resp.Body)
	line, err := reader.ReadString('\n')
	if err != nil || !strings.HasPrefix(line, "event: connected") {
		t.Fatalf("expected connected event, got %q err=%v", line, err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for broadcaster.ClientCount() == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if err := broadcaster.BroadcastEvent("greeting", map[string]string{"message": "hello public sse"}); err != nil {
		t.Fatal(err)
	}
	var event web.SSEEvent
	for i := 0; i < 10; i++ {
		line, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if err := json.Unmarshal([]byte(data), &event); err != nil {
			t.Fatal(err)
		}
		if event.Event == "greeting" {
			break
		}
	}
	if event.Event != "greeting" {
		t.Fatalf("unexpected event: %+v", event)
	}
}
