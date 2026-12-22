package v3_test

import (
	"context"
	"testing"
	"time"

	"github.com/micro-community/micro/v6/client"
	compatv3 "github.com/micro-community/micro/v6/compat/v3"
	pb "github.com/micro-community/micro/v6/proto/events"
	legacyclient "github.com/micro-community/micro/v6/service/client"
	legacymucpclient "github.com/micro-community/micro/v6/service/client/mucp"
	legacytransport "github.com/micro-community/micro/v6/service/network/transport/http"
	legacyserver "github.com/micro-community/micro/v6/service/server"
	legacymucp "github.com/micro-community/micro/v6/service/server/mucp"
)

type compatEventsHandler struct{}

func (compatEventsHandler) Publish(context.Context, *pb.PublishRequest, *pb.PublishResponse) error {
	return nil
}
func (compatEventsHandler) Consume(_ context.Context, _ *pb.ConsumeRequest, stream pb.Stream_ConsumeStream) error {
	time.Sleep(20 * time.Millisecond)
	for _, id := range []string{"one", "two"} {
		if err := stream.Send(&pb.Event{Id: id, Topic: "t"}); err != nil {
			return err
		}
		time.Sleep(50 * time.Millisecond)
	}
	return nil
}

func TestEventsConsumeThroughCompat(t *testing.T) {
	legacy := legacymucp.NewServer(
		legacyserver.Name("compat-events"),
		legacyserver.Address("127.0.0.1:0"),
		legacyserver.Transport(legacytransport.NewTransport()),
	)
	if err := compatv3.RegisterStreamHandler(legacy, compatEventsHandler{}); err != nil {
		t.Fatal(err)
	}
	if err := legacy.Start(); err != nil {
		t.Fatal(err)
	}
	defer legacy.Stop()
	cli := compatv3.WrapClient(legacymucpclient.NewClient(legacyclient.ContentType("application/json")))
	svc := pb.NewStreamService("compat-events", cli)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	stream, err := svc.Consume(ctx, &pb.ConsumeRequest{Topic: "t"}, client.WithAddress(legacy.Options().Address))
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	for i, want := range []string{"one", "two"} {
		ev, err := stream.Recv()
		if err != nil {
			t.Fatalf("recv %d: %v", i, err)
		}
		if ev.Id != want {
			t.Fatalf("event %d = %q", i, ev.Id)
		}
	}
}
