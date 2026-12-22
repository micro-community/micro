package v3_test

import (
	"context"
	"testing"
	"time"

	"github.com/micro-community/micro/v3/client"
	compatv3 "github.com/micro-community/micro/v3/compat/v3"
	pb "github.com/micro-community/micro/v3/proto/registry"
	publicregistry "github.com/micro-community/micro/v3/registry"
	legacyclient "github.com/micro-community/micro/v3/service/client"
	legacymucpclient "github.com/micro-community/micro/v3/service/client/mucp"
	legacytransport "github.com/micro-community/micro/v3/service/network/transport/http"
	legacyregistry "github.com/micro-community/micro/v3/service/registry"
	legacyregistrymemory "github.com/micro-community/micro/v3/service/registry/memory"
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

func TestRegistryAdapterRoundTripAndWatch(t *testing.T) {
	legacy := legacyregistrymemory.NewRegistry()
	wrapped := compatv3.WrapRegistry(legacy)
	watcher, err := wrapped.Watch()
	if err != nil {
		t.Fatal(err)
	}
	defer watcher.Stop()

	results := make(chan *publicregistry.Result, 1)
	errors := make(chan error, 1)
	go func() {
		result, err := watcher.Next()
		if err != nil {
			errors <- err
			return
		}
		results <- result
	}()

	service := &publicregistry.Service{
		Name:    "compat-registry",
		Version: "1.0.0",
		Nodes:   []*publicregistry.Node{{Id: "node-1", Address: "127.0.0.1:9000"}},
		Endpoints: []*publicregistry.Endpoint{{
			Name: "Greeter.Hello",
			Request: &publicregistry.Value{
				Name: "Request", Type: "Request",
				Values: []*publicregistry.Value{{Name: "name", Type: "string"}},
			},
		}},
	}
	if err := wrapped.Register(service); err != nil {
		t.Fatal(err)
	}
	select {
	case result := <-results:
		if result.Service == nil || result.Service.Name != service.Name {
			t.Fatalf("watch result = %+v", result)
		}
	case err := <-errors:
		t.Fatal(err)
	case <-time.After(5 * time.Second):
		t.Fatal("watch timeout")
	}

	services, err := wrapped.GetService(service.Name)
	if err != nil || len(services) != 1 {
		t.Fatalf("get service = %+v, %v", services, err)
	}
	got := services[0]
	if got.Version != service.Version || len(got.Nodes) != 1 || got.Nodes[0].Address != "127.0.0.1:9000" {
		t.Fatalf("round trip service = %+v", got)
	}
	if len(got.Endpoints) != 1 || got.Endpoints[0].Request.Values[0].Name != "name" {
		t.Fatalf("round trip endpoints = %+v", got.Endpoints)
	}
	listed, err := wrapped.ListServices()
	if err != nil || len(listed) != 1 || listed[0].Name != service.Name {
		t.Fatalf("list services = %+v, %v", listed, err)
	}
	if err := wrapped.Deregister(service); err != nil {
		t.Fatal(err)
	}
}

func TestRegistryAdapterCanonicalEndpoint(t *testing.T) {
	legacy := legacyregistrymemory.NewRegistry()
	if err := legacy.Register(&legacyregistry.Service{
		Name:      "legacy-endpoint",
		Endpoints: []*legacyregistry.Endpoint{{Name: "Alert_ReportEvent"}},
	}); err != nil {
		t.Fatal(err)
	}
	wrapped := compatv3.WrapRegistry(legacy)
	services, err := wrapped.GetService("legacy-endpoint")
	if err != nil || len(services) != 1 || len(services[0].Endpoints) != 1 {
		t.Fatalf("get service = %+v, %v", services, err)
	}
	if got := services[0].Endpoints[0].Name; got != "Alert.ReportEvent" {
		t.Fatalf("endpoint name = %q", got)
	}
}
