package client_test

import (
	"context"
	"testing"
	"time"

	"github.com/micro-community/micro/v6/broker"
	"github.com/micro-community/micro/v6/client"
	"github.com/micro-community/micro/v6/metadata"
	"github.com/micro-community/micro/v6/registry"
	"github.com/micro-community/micro/v6/selector"
	"github.com/micro-community/micro/v6/server"
)

type PublicHelloRequest struct {
	Name string `json:"name"`
}
type PublicHelloResponse struct {
	Message string `json:"message"`
	Meta    string `json:"meta,omitempty"`
}
type PublicGreeter struct{}

func (PublicGreeter) Hello(ctx context.Context, req *PublicHelloRequest, rsp *PublicHelloResponse) error {
	rsp.Message = "hello " + req.Name
	if md, ok := metadata.FromContext(ctx); ok {
		rsp.Meta = md["X-Test"]
	}
	return nil
}

func TestPublicV6APIRoundTrip(t *testing.T) {
	reg := registry.NewMemoryRegistry()
	b := broker.NewMemoryBroker()
	srv := server.NewServer(
		server.Name("public-greeter"),
		server.Address("127.0.0.1:0"),
		server.Registry(reg),
		server.Broker(b),
	)
	if err := srv.Handle(srv.NewHandler(&PublicGreeter{})); err != nil {
		t.Fatal(err)
	}
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	defer srv.Stop()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if svcs, err := reg.GetService("public-greeter"); err == nil && len(svcs) > 0 && len(svcs[0].Nodes) > 0 {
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
	ctx = metadata.NewContext(ctx, metadata.Metadata{"X-Test": "public"})

	var rsp PublicHelloResponse
	if err := cli.Call(ctx, cli.NewRequest("public-greeter", "PublicGreeter.Hello", &PublicHelloRequest{Name: "v6"}), &rsp); err != nil {
		t.Fatalf("client call: %v", err)
	}
	if rsp.Message != "hello v6" || rsp.Meta != "public" {
		t.Fatalf("unexpected response: %+v", rsp)
	}

	// Package-level helpers must follow the public defaults, not hidden upstream defaults.
	client.DefaultClient = cli
	registry.DefaultRegistry = reg
	rsp = PublicHelloResponse{}
	if err := client.Call(ctx, client.NewRequest("public-greeter", "PublicGreeter.Hello", &PublicHelloRequest{Name: "default"}), &rsp); err != nil {
		t.Fatalf("default client call: %v", err)
	}
	if rsp.Message != "hello default" {
		t.Fatalf("default response: %+v", rsp)
	}
	if _, err := registry.GetService("public-greeter"); err != nil {
		t.Fatalf("default registry: %v", err)
	}
}
