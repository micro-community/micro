package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/micro-community/micro/v3/broker"
	"github.com/micro-community/micro/v3/client"
	"github.com/micro-community/micro/v3/gateway/api"
	"github.com/micro-community/micro/v3/registry"
	"github.com/micro-community/micro/v3/selector"
	"github.com/micro-community/micro/v3/server"
)

type GatewayHelloRequest struct {
	Name string `json:"name"`
}
type GatewayHelloResponse struct {
	Message string `json:"message"`
}
type GatewayGreeter struct{}

func (GatewayGreeter) Hello(_ context.Context, req *GatewayHelloRequest, rsp *GatewayHelloResponse) error {
	rsp.Message = "hello " + req.Name
	return nil
}

func TestPublicGatewayAPI(t *testing.T) {
	reg := registry.NewMemoryRegistry()
	b := broker.NewMemoryBroker()
	srv := server.NewServer(
		server.Name("gateway-greeter"),
		server.Address("127.0.0.1:0"),
		server.Registry(reg),
		server.Broker(b),
	)
	if err := srv.Handle(srv.NewHandler(&GatewayGreeter{})); err != nil {
		t.Fatal(err)
	}
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	defer srv.Stop()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if svcs, err := reg.GetService("gateway-greeter"); err == nil && len(svcs) > 0 && len(svcs[0].Nodes) > 0 {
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
	gw, err := api.New(api.Options{
		Address:  "127.0.0.1:0",
		Registry: reg,
		HandlerRegistrar: func(mux *http.ServeMux) error {
			mux.Handle("/rpc", api.NewRPCHandler(cli, 5*time.Second))
			mux.HandleFunc("/greet", func(w http.ResponseWriter, r *http.Request) {
				var rsp GatewayHelloResponse
				req := cli.NewRequest("gateway-greeter", "GatewayGreeter.Hello", &GatewayHelloRequest{Name: r.URL.Query().Get("name")})
				if err := cli.Call(r.Context(), req, &rsp); err != nil {
					http.Error(w, err.Error(), http.StatusBadGateway)
					return
				}
				_ = json.NewEncoder(w).Encode(rsp)
			})
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer gw.Stop()

	resp, err := http.Get(fmt.Sprintf("http://%s/greet?name=public", gw.Addr()))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var got GatewayHelloResponse
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Message != "hello public" {
		t.Fatalf("unexpected response: %+v", got)
	}

	rpcBody := `{"service":"gateway-greeter","endpoint":"GatewayGreeter.Hello","request":{"name":"rpc"}}`
	rpcResp, err := http.Post(fmt.Sprintf("http://%s/rpc", gw.Addr()), "application/json", bytes.NewBufferString(rpcBody))
	if err != nil {
		t.Fatal(err)
	}
	defer rpcResp.Body.Close()
	var rpcGot GatewayHelloResponse
	if err := json.NewDecoder(rpcResp.Body).Decode(&rpcGot); err != nil {
		t.Fatal(err)
	}
	if rpcResp.StatusCode != http.StatusOK || rpcGot.Message != "hello rpc" {
		t.Fatalf("unexpected rpc response: status=%d body=%+v", rpcResp.StatusCode, rpcGot)
	}
}
