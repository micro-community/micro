package v6slice_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	gatewaya2a "github.com/micro-community/micro/v3/spike/v6-slice/upstream/gateway/a2a"
)

// TestA2ASlice verifies the copied gateway/a2a handler and client:
// agent card discovery, JSON-RPC message/send, and reply artifacts.
func TestA2ASlice(t *testing.T) {
	card := gatewaya2a.Card("greeter", "", "Greeter A2A agent", []string{"greet"})
	handler := gatewaya2a.NewAgentHandler(card, func(ctx context.Context, text string) (string, error) {
		return "echo: " + text, nil
	})
	ts := httptest.NewServer(handler)
	defer ts.Close()

	// Canonical 0.3.0 discovery endpoint.
	resp, err := http.Get(ts.URL + "/.well-known/agent-card.json")
	if err != nil {
		t.Fatalf("get card: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("card status = %d", resp.StatusCode)
	}
	var fetched gatewaya2a.AgentCard
	if err := json.NewDecoder(resp.Body).Decode(&fetched); err != nil {
		t.Fatalf("decode card: %v", err)
	}
	if fetched.Name != "greeter" {
		t.Fatalf("card name = %q, want greeter", fetched.Name)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	client := gatewaya2a.NewClient(ts.URL)
	remoteCard, err := client.Card(ctx)
	if err != nil {
		t.Fatalf("client card: %v", err)
	}
	if remoteCard.Name != "greeter" {
		t.Fatalf("client card name = %q", remoteCard.Name)
	}
	reply, err := client.Send(ctx, "hello a2a")
	if err != nil {
		t.Fatalf("a2a send: %v", err)
	}
	if reply != "echo: hello a2a" {
		t.Fatalf("unexpected reply: %q", reply)
	}
	t.Logf("a2a card=%s reply=%q", remoteCard.Name, reply)
}
