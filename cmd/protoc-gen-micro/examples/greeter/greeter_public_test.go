package greeter_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/micro-community/micro/v3/broker"
	"github.com/micro-community/micro/v3/client"
	pb "github.com/micro-community/micro/v3/cmd/protoc-gen-micro/examples/greeter"
	"github.com/micro-community/micro/v3/registry"
	"github.com/micro-community/micro/v3/selector"
	"github.com/micro-community/micro/v3/server"
)

type publicGreeter struct{}

func (publicGreeter) Hello(_ context.Context, req *pb.Request, rsp *pb.Response) error {
	rsp.Msg = "hello " + req.Name
	return nil
}

func (publicGreeter) Stream(_ context.Context, stream pb.Greeter_StreamStream) error {
	for i := 0; i < 2; i++ {
		if err := stream.Send(&pb.Response{Msg: fmt.Sprintf("chunk-%d", i)}); err != nil {
			return err
		}
	}
	return nil
}

func TestGeneratedPublicV6API(t *testing.T) {
	reg := registry.NewMemoryRegistry()
	b := broker.NewMemoryBroker()
	srv := server.NewServer(
		server.Name("generated-greeter"),
		server.Address("127.0.0.1:0"),
		server.Registry(reg),
		server.Broker(b),
	)
	if err := pb.RegisterGreeterHandler(srv, publicGreeter{}); err != nil {
		t.Fatal(err)
	}
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	defer srv.Stop()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if svcs, err := reg.GetService("generated-greeter"); err == nil && len(svcs) > 0 && len(svcs[0].Nodes) > 0 {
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
	greeter := pb.NewGreeterService("generated-greeter", cli)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rsp, err := greeter.Hello(ctx, &pb.Request{Name: "v6"})
	if err != nil {
		t.Fatalf("hello: %v", err)
	}
	if rsp.Msg != "hello v6" {
		t.Fatalf("hello response: %q", rsp.Msg)
	}

	stream, err := greeter.Stream(ctx)
	if err != nil {
		t.Fatalf("stream: %v", err)
	}
	defer stream.Close()
	for i := 0; i < 2; i++ {
		chunk, err := stream.Recv()
		if err != nil {
			t.Fatalf("stream recv %d: %v", i, err)
		}
		if chunk.Msg != fmt.Sprintf("chunk-%d", i) {
			t.Fatalf("stream chunk %d: %q", i, chunk.Msg)
		}
	}
}
