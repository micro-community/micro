package v6slice_test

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

	"github.com/micro-community/micro/v3/spike/v6-slice/upstream/registry"
	"github.com/micro-community/micro/v3/spike/v6-slice/upstream/web"
)

// TestWebSlice verifies the copied web.Service serves HTTP handlers and
// registers/deregisters itself with a registry.
func TestWebSlice(t *testing.T) {
	reg := registry.NewMemoryRegistry()
	svc := web.NewService(
		web.Name("go.micro.web.slice"),
		web.Address("127.0.0.1:0"),
		web.Registry(reg),
		web.HandleSignal(false),
		web.Context(context.Background()),
	)
	svc.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "hello web")
	})
	if err := svc.Start(); err != nil {
		t.Fatalf("web start: %v", err)
	}
	defer svc.Stop()

	var addr string
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		svcs, err := reg.GetService("go.micro.web.slice")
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
		t.Fatalf("http get: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if string(body) != "hello web" {
		t.Fatalf("unexpected body: %q", body)
	}
	t.Logf("web addr=%s body=%q", addr, string(body))
}

// TestWebSSESlice verifies the copied SSE broadcaster delivers an event.
func TestWebSSESlice(t *testing.T) {
	b := web.NewSSEBroadcaster()
	if err := b.Start(); err != nil {
		t.Fatalf("sse start: %v", err)
	}
	defer b.Stop()
	ts := httptest.NewServer(b.Handler())
	defer ts.Close()

	resp, err := http.Get(ts.URL)
	if err != nil {
		t.Fatalf("sse connect: %v", err)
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
	for b.ClientCount() == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if err := b.BroadcastEvent("greeting", map[string]string{"message": "hello sse"}); err != nil {
		t.Fatalf("broadcast: %v", err)
	}
	var evt web.SSEEvent
	var dataLine string
	for i := 0; i < 10; i++ {
		line, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		dataLine = strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if err := json.Unmarshal([]byte(dataLine), &evt); err != nil {
			t.Fatalf("decode sse %q: %v", dataLine, err)
		}
		if evt.Event == "greeting" {
			break
		}
	}
	if evt.Event != "greeting" {
		t.Fatalf("unexpected event: %+v (last data %q)", evt, dataLine)
	}
	t.Logf("sse event=%s data=%s", evt.Event, dataLine)
}
