package v6slice_test

import (
	"context"
	"testing"
	"time"

	"github.com/micro-community/micro/v3/spike/v6-slice/upstream/broker"
	"github.com/micro-community/micro/v3/spike/v6-slice/upstream/client"
	"github.com/micro-community/micro/v3/spike/v6-slice/upstream/registry"
	"github.com/micro-community/micro/v3/spike/v6-slice/upstream/selector"
	"github.com/micro-community/micro/v3/spike/v6-slice/upstream/server"
)

type HelloRequest struct {
	Name string `json:"name"`
}

type HelloResponse struct {
	Message string `json:"message"`
}

type Greeter struct{}

func (g *Greeter) Hello(ctx context.Context, req *HelloRequest, rsp *HelloResponse) error {
	rsp.Message = "hello " + req.Name
	return nil
}

// TestVerticalSlice exercises a real in-process HTTP RPC round trip using the
// copied go-micro v6 client/server/transport/registry/selector packages.
func TestVerticalSlice(t *testing.T) {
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

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req := cli.NewRequest("greeter", "Greeter.Hello", &HelloRequest{Name: "v6"})
	var rsp HelloResponse
	if err := cli.Call(ctx, req, &rsp); err != nil {
		t.Fatalf("call: %v", err)
	}
	if rsp.Message != "hello v6" {
		t.Fatalf("unexpected response: %q", rsp.Message)
	}

	svcs, err := reg.GetService("greeter")
	if err != nil || len(svcs) == 0 || len(svcs[0].Endpoints) == 0 {
		t.Fatalf("service not registered with endpoints: %+v err=%v", svcs, err)
	}
	t.Logf("registered service=%s endpoint=%s reply=%q", svcs[0].Name, svcs[0].Endpoints[0].Name, rsp.Message)
}
