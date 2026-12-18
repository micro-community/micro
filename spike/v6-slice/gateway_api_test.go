package v6slice_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/micro-community/micro/v3/spike/v6-slice/upstream/broker"
	"github.com/micro-community/micro/v3/spike/v6-slice/upstream/client"
	gatewayapi "github.com/micro-community/micro/v3/spike/v6-slice/upstream/gateway/api"
	"github.com/micro-community/micro/v3/spike/v6-slice/upstream/registry"
	"github.com/micro-community/micro/v3/spike/v6-slice/upstream/selector"
	"github.com/micro-community/micro/v3/spike/v6-slice/upstream/server"
)

// TestGatewayAPISlice starts the copied v6 HTTP gateway (gateway/api) in front
// of a copied v6 RPC service. The HTTP-to-RPC route is provided by our own
// HandlerRegistrar adapter, keeping upstream's CLI/templates out of the core.
func TestGatewayAPISlice(t *testing.T) {
	reg := registry.NewMemoryRegistry()
	b := broker.NewMemoryBroker()

	srv := server.NewServer(
		server.Name("greeter"),
		server.Address("127.0.0.1:0"),
		server.Registry(reg),
		server.Broker(b),
	)
	if err := srv.Handle(srv.NewHandler(&Greeter{})); err != nil {
		t.Fatalf("handle: %v", err)
	}
	if err := srv.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer srv.Stop()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if svcs, err := reg.GetService("greeter"); err == nil && len(svcs) > 0 && len(svcs[0].Nodes) > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	cli := client.NewClient(
		client.ContentType("application/json"),
		client.Registry(reg),
		client.Selector(selector.NewSelector(selector.Registry(reg))),
		client.Broker(b),
	)

	gw, err := gatewayapi.New(gatewayapi.Options{
		Address:  "127.0.0.1:0",
		Registry: reg,
		HandlerRegistrar: func(mux *http.ServeMux) error {
			mux.HandleFunc("/greet", func(w http.ResponseWriter, r *http.Request) {
				req := cli.NewRequest("greeter", "Greeter.Hello", &HelloRequest{Name: r.URL.Query().Get("name")})
				var rsp HelloResponse
				ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
				defer cancel()
				if err := cli.Call(ctx, req, &rsp); err != nil {
					http.Error(w, err.Error(), http.StatusBadGateway)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(rsp)
			})
			return nil
		},
	})
	if err != nil {
		t.Fatalf("gateway new: %v", err)
	}
	defer gw.Stop()

	resp, err := http.Get(fmt.Sprintf("http://%s/greet?name=gateway", gw.Addr()))
	if err != nil {
		t.Fatalf("http get: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected status: %d", resp.StatusCode)
	}
	var got HelloResponse
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Message != "hello gateway" {
		t.Fatalf("unexpected response: %q", got.Message)
	}
	t.Logf("gateway addr=%s reply=%q", gw.Addr(), got.Message)
}
