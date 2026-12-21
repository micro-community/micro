package v3_test

import (
	"context"
	"testing"
	"time"

	"github.com/micro-community/micro/v3/client"
	compatv3 "github.com/micro-community/micro/v3/compat/v3"
	pb "github.com/micro-community/micro/v3/proto/registry"
	legacyclient "github.com/micro-community/micro/v3/service/client"
	legacymucpclient "github.com/micro-community/micro/v3/service/client/mucp"
	legacytransport "github.com/micro-community/micro/v3/service/network/transport/http"
	legacyserver "github.com/micro-community/micro/v3/service/server"
	legacymucp "github.com/micro-community/micro/v3/service/server/mucp"
)

type compatRegistryHandler struct{}

func (compatRegistryHandler) GetService(context.Context, *pb.GetRequest, *pb.GetResponse) error {
	return nil
}
func (compatRegistryHandler) Register(context.Context, *pb.Service, *pb.EmptyResponse) error {
	return nil
}
func (compatRegistryHandler) Deregister(context.Context, *pb.Service, *pb.EmptyResponse) error {
	return nil
}
func (compatRegistryHandler) ListServices(context.Context, *pb.ListRequest, *pb.ListResponse) error {
	return nil
}
func (compatRegistryHandler) Watch(_ context.Context, _ *pb.WatchRequest, stream pb.Registry_WatchStream) error {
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

func TestRegistryWatchThroughCompat(t *testing.T) {
	legacy := legacymucp.NewServer(
		legacyserver.Name("compat-registry"),
		legacyserver.Address("127.0.0.1:0"),
		legacyserver.Transport(legacytransport.NewTransport()),
	)
	if err := compatv3.RegisterRegistryHandler(legacy, compatRegistryHandler{}); err != nil {
		t.Fatalf("register: %v", err)
	}
	if err := legacy.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer legacy.Stop()

	cli := compatv3.WrapClient(legacymucpclient.NewClient(legacyclient.ContentType("application/json")))
	svc := pb.NewRegistryService("compat-registry", cli)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	stream, err := svc.Watch(ctx, &pb.WatchRequest{}, client.WithAddress(legacy.Options().Address))
	if err != nil {
		t.Fatalf("watch: %v", err)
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
