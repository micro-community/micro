package v3_test

import (
	"context"
	"testing"
	"time"

	"github.com/micro-community/micro/v3/client"
	compatv3 "github.com/micro-community/micro/v3/compat/v3"
	pb "github.com/micro-community/micro/v3/proto/broker"
	legacyclient "github.com/micro-community/micro/v3/service/client"
	legacymucpclient "github.com/micro-community/micro/v3/service/client/mucp"
	legacytransport "github.com/micro-community/micro/v3/service/network/transport/http"
	legacyserver "github.com/micro-community/micro/v3/service/server"
	legacymucp "github.com/micro-community/micro/v3/service/server/mucp"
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
	legacy := legacymucp.NewServer(
		legacyserver.Name("compat-broker"),
		legacyserver.Address("127.0.0.1:0"),
		legacyserver.Transport(legacytransport.NewTransport()),
	)
	if err := compatv3.RegisterBrokerHandler(legacy, compatBrokerHandler{}); err != nil {
		t.Fatal(err)
	}
	if err := legacy.Start(); err != nil {
		t.Fatal(err)
	}
	defer legacy.Stop()
	cli := compatv3.WrapClient(legacymucpclient.NewClient(legacyclient.ContentType("application/json")))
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
