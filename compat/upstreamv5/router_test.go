package upstreamv5_test

import (
	"context"
	"testing"
	"time"

	"github.com/micro-community/micro/v6/client"
	compat "github.com/micro-community/micro/v6/compat/upstreamv5"
	pb "github.com/micro-community/micro/v6/proto/router"
	legacyclient "github.com/micro/micro/v5/service/client"
	legacygrpcclient "github.com/micro/micro/v5/service/client/grpc"
	legacyserver "github.com/micro/micro/v5/service/server"
	legacygrpc "github.com/micro/micro/v5/service/server/grpc"
)

type compatRouterHandler struct{}

func (compatRouterHandler) Lookup(context.Context, *pb.LookupRequest, *pb.LookupResponse) error {
	return nil
}
func (compatRouterHandler) Watch(_ context.Context, _ *pb.WatchRequest, stream pb.Router_WatchStream) error {
	time.Sleep(20 * time.Millisecond)
	for _, id := range []string{"one", "two"} {
		if err := stream.Send(&pb.Event{Id: id}); err != nil {
			return err
		}
		time.Sleep(50 * time.Millisecond)
	}
	return nil
}

func TestRouterWatchThroughCompat(t *testing.T) {
	legacy := legacygrpc.NewServer(
		legacyserver.Name("compat-router"),
		legacyserver.Address("127.0.0.1:0"),
	)
	if err := compat.RegisterRouterHandler(legacy, compatRouterHandler{}); err != nil {
		t.Fatal(err)
	}
	if err := legacy.Start(); err != nil {
		t.Fatal(err)
	}
	defer legacy.Stop()
	cli := compat.WrapClient(legacygrpcclient.NewClient(legacyclient.ContentType("application/json")))
	svc := pb.NewRouterService("compat-router", cli)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	stream, err := svc.Watch(ctx, &pb.WatchRequest{}, client.WithAddress(legacy.Options().Address))
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	for i, want := range []string{"one", "two"} {
		event, err := stream.Recv()
		if err != nil {
			t.Fatalf("recv %d: %v", i, err)
		}
		if event.Id != want {
			t.Fatalf("event %d = %q", i, event.Id)
		}
	}
}
