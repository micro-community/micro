package upstreamv5_test

import (
	"context"
	"testing"
	"time"

	"github.com/micro-community/micro/v6/client"
	compat "github.com/micro-community/micro/v6/compat/upstreamv5"
	pb "github.com/micro-community/micro/v6/proto/broker"
	legacyclient "github.com/micro/micro/v5/service/client"
	legacygrpcclient "github.com/micro/micro/v5/service/client/grpc"
	legacyserver "github.com/micro/micro/v5/service/server"
	legacygrpc "github.com/micro/micro/v5/service/server/grpc"
)

type compatBrokerHandler struct{}

func (compatBrokerHandler) Publish(context.Context, *pb.PublishRequest, *pb.Empty) error { return nil }
func (compatBrokerHandler) Subscribe(_ context.Context, _ *pb.SubscribeRequest, stream pb.Broker_SubscribeStream) error {
	time.Sleep(20 * time.Millisecond)
	for _, body := range []string{"one", "two"} {
		if err := stream.Send(&pb.Message{Body: []byte(body)}); err != nil {
			return err
		}
		time.Sleep(50 * time.Millisecond)
	}
	return nil
}

func TestBrokerSubscribeThroughCompat(t *testing.T) {
	legacy := legacygrpc.NewServer(
		legacyserver.Name("compat-broker"),
		legacyserver.Address("127.0.0.1:0"),
	)
	if err := compat.RegisterBrokerHandler(legacy, compatBrokerHandler{}); err != nil {
		t.Fatal(err)
	}
	if err := legacy.Start(); err != nil {
		t.Fatal(err)
	}
	defer legacy.Stop()
	cli := compat.WrapClient(legacygrpcclient.NewClient(legacyclient.ContentType("application/json")))
	svc := pb.NewBrokerService("compat-broker", cli)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	stream, err := svc.Subscribe(ctx, &pb.SubscribeRequest{Topic: "t"}, client.WithAddress(legacy.Options().Address))
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	for i, want := range []string{"one", "two"} {
		msg, err := stream.Recv()
		if err != nil {
			t.Fatalf("recv %d: %v", i, err)
		}
		if string(msg.Body) != want {
			t.Fatalf("message %d = %q", i, msg.Body)
		}
	}
}
