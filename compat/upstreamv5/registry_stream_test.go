package upstreamv5_test

import (
	"context"
	"testing"
	"time"

	publicclient "github.com/micro-community/micro/v6/client"
	compat "github.com/micro-community/micro/v6/compat/upstreamv5"
	pb "github.com/micro-community/micro/v6/proto/registry"
	upstreamclient "github.com/micro/micro/v5/service/client"
	upstreamgrpcclient "github.com/micro/micro/v5/service/client/grpc"
	upstreamserver "github.com/micro/micro/v5/service/server"
	upstreamgrpc "github.com/micro/micro/v5/service/server/grpc"
)

type upstreamV5RegistryHandler struct{}

func (upstreamV5RegistryHandler) GetService(context.Context, *pb.GetRequest, *pb.GetResponse) error {
	return nil
}
func (upstreamV5RegistryHandler) Register(context.Context, *pb.Service, *pb.EmptyResponse) error {
	return nil
}
func (upstreamV5RegistryHandler) Deregister(context.Context, *pb.Service, *pb.EmptyResponse) error {
	return nil
}
func (upstreamV5RegistryHandler) ListServices(context.Context, *pb.ListRequest, *pb.ListResponse) error {
	return nil
}
func (upstreamV5RegistryHandler) Watch(_ context.Context, _ *pb.WatchRequest, stream pb.Registry_WatchStream) error {
	time.Sleep(20 * time.Millisecond)
	if err := stream.Send(&pb.Result{Action: "create", Service: &pb.Service{Name: "one"}}); err != nil {
		return err
	}
	time.Sleep(50 * time.Millisecond)
	if err := stream.Send(&pb.Result{Action: "update", Service: &pb.Service{Name: "two"}}); err != nil {
		return err
	}
	time.Sleep(50 * time.Millisecond)
	return nil
}

func TestRegistryWatchThroughOriginalUpstreamV5(t *testing.T) {
	original := upstreamgrpc.NewServer(
		upstreamserver.Name("upstream-v5-registry-watch"),
		upstreamserver.Address("127.0.0.1:0"),
	)
	if err := compat.RegisterRegistryHandler(original, upstreamV5RegistryHandler{}); err != nil {
		t.Fatal(err)
	}
	if err := original.Start(); err != nil {
		t.Fatal(err)
	}
	defer original.Stop()

	originalClient := upstreamgrpcclient.NewClient(upstreamclient.ContentType("application/json"))
	service := pb.NewRegistryService("upstream-v5-registry-watch", compat.WrapClient(originalClient))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	stream, err := service.Watch(ctx, &pb.WatchRequest{}, publicclient.WithAddress(original.Options().Address))
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	for i, want := range []string{"one", "two"} {
		result, err := stream.Recv()
		if err != nil {
			t.Fatalf("recv %d: %v", i, err)
		}
		if result.Service == nil || result.Service.Name != want {
			t.Fatalf("result %d = %+v", i, result)
		}
	}
}
