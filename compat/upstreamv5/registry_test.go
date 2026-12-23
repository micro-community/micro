package upstreamv5_test

import (
	"testing"
	"time"

	compat "github.com/micro-community/micro/v6/compat/upstreamv5"
	publicregistry "github.com/micro-community/micro/v6/registry"
	upstreamregistry "github.com/micro/micro/v5/service/registry"
	upstream "github.com/micro/micro/v5/service/registry/memory"
)

func TestUpstreamV5RegistryRoundTripAndWatch(t *testing.T) {
	original := upstream.NewRegistry()
	wrapped := compat.WrapRegistry(original)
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
		Name:    "upstream-v5-registry",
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

func TestUpstreamV5RegistryCanonicalEndpoint(t *testing.T) {
	original := upstream.NewRegistry()
	if err := original.Register(&upstreamregistry.Service{
		Name:      "upstream-v5-endpoint",
		Endpoints: []*upstreamregistry.Endpoint{{Name: "Alert_ReportEvent"}},
	}); err != nil {
		t.Fatal(err)
	}
	wrapped := compat.WrapRegistry(original)
	services, err := wrapped.GetService("upstream-v5-endpoint")
	if err != nil || len(services) != 1 || len(services[0].Endpoints) != 1 {
		t.Fatalf("get service = %+v, %v", services, err)
	}
	if got := services[0].Endpoints[0].Name; got != "Alert.ReportEvent" {
		t.Fatalf("endpoint name = %q", got)
	}
}
