package client_test

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/micro-community/micro/v6/broker"
	"github.com/micro-community/micro/v6/client"
	pb "github.com/micro-community/micro/v6/proto/client"
	"github.com/micro-community/micro/v6/registry"
	"github.com/micro-community/micro/v6/selector"
	"github.com/micro-community/micro/v6/server"
)

type publicClientHandler struct{}

func (publicClientHandler) Call(_ context.Context, req *pb.Request, rsp *pb.Response) error {
	rsp.Body = req.Body
	return nil
}
func (publicClientHandler) Publish(_ context.Context, in *pb.Message, out *pb.Message) error {
	out.Topic, out.ContentType, out.Body = in.Topic, in.ContentType, in.Body
	return nil
}
func (publicClientHandler) Stream(_ context.Context, stream pb.Client_StreamStream) error {
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if err := stream.Send(&pb.Response{Body: req.Body}); err != nil {
			return err
		}
	}
}

func TestGeneratedPublicClientService(t *testing.T) {
	reg := registry.NewMemoryRegistry()
	b := broker.NewMemoryBroker()
	srv := server.NewServer(
		server.Name("public-client"),
		server.Address("127.0.0.1:0"),
		server.Registry(reg),
		server.Broker(b),
	)
	if err := pb.RegisterClientHandler(srv, publicClientHandler{}); err != nil {
		t.Fatal(err)
	}
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	defer srv.Stop()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if svcs, err := reg.GetService("public-client"); err == nil && len(svcs) > 0 && len(svcs[0].Nodes) > 0 {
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
	svc := pb.NewClientService("public-client", cli)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rsp, err := svc.Call(ctx, &pb.Request{Service: "echo", Endpoint: "Echo.Call", Body: []byte("hello")})
	if err != nil || string(rsp.Body) != "hello" {
		t.Fatalf("call response=%q err=%v", rsp.Body, err)
	}
	msg, err := svc.Publish(ctx, &pb.Message{Topic: "topic", ContentType: "text/plain", Body: []byte("event")})
	if err != nil || msg.Topic != "topic" || string(msg.Body) != "event" {
		t.Fatalf("publish response=%+v err=%v", msg, err)
	}

	stream, err := svc.Stream(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	if err := stream.Send(&pb.Request{Body: []byte("stream")}); err != nil {
		t.Fatal(err)
	}
	chunk, err := stream.Recv()
	if err != nil || string(chunk.Body) != "stream" {
		t.Fatalf("stream response=%q err=%v", chunk.Body, err)
	}
}
