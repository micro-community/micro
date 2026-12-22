package v3

import (
	"context"
	"strings"

	pb "github.com/micro-community/micro/v3/proto/registry"
	publicregistry "github.com/micro-community/micro/v3/registry"
	legacyregistry "github.com/micro-community/micro/v3/service/registry"
	legacyserver "github.com/micro-community/micro/v3/service/server"
)

// RegisterRegistryHandler registers a public v6 RegistryHandler on a legacy
// v3 server, including the server-streaming Watch endpoint.
func RegisterRegistryHandler(s legacyserver.Server, hdlr pb.RegistryHandler, opts ...legacyserver.HandlerOption) error {
	type registry interface {
		GetService(ctx context.Context, in *pb.GetRequest, out *pb.GetResponse) error
		Register(ctx context.Context, in *pb.Service, out *pb.EmptyResponse) error
		Deregister(ctx context.Context, in *pb.Service, out *pb.EmptyResponse) error
		ListServices(ctx context.Context, in *pb.ListRequest, out *pb.ListResponse) error
		Watch(ctx context.Context, stream legacyserver.Stream) error
	}
	type Registry struct{ registry }
	h := &registryCompatHandler{hdlr}
	return s.Handle(s.NewHandler(&Registry{h}, opts...))
}

type registryCompatHandler struct{ pb.RegistryHandler }

func (h *registryCompatHandler) GetService(ctx context.Context, in *pb.GetRequest, out *pb.GetResponse) error {
	return h.RegistryHandler.GetService(ctx, in, out)
}
func (h *registryCompatHandler) Register(ctx context.Context, in *pb.Service, out *pb.EmptyResponse) error {
	return h.RegistryHandler.Register(ctx, in, out)
}
func (h *registryCompatHandler) Deregister(ctx context.Context, in *pb.Service, out *pb.EmptyResponse) error {
	return h.RegistryHandler.Deregister(ctx, in, out)
}
func (h *registryCompatHandler) ListServices(ctx context.Context, in *pb.ListRequest, out *pb.ListResponse) error {
	return h.RegistryHandler.ListServices(ctx, in, out)
}
func (h *registryCompatHandler) Watch(ctx context.Context, stream legacyserver.Stream) error {
	req := new(pb.WatchRequest)
	if err := stream.Recv(req); err != nil {
		return err
	}
	return h.RegistryHandler.Watch(ctx, req, &registryWatchStream{stream: stream})
}

type registryWatchStream struct{ stream legacyserver.Stream }

func (s *registryWatchStream) Context() context.Context    { return s.stream.Context() }
func (s *registryWatchStream) SendMsg(m interface{}) error { return s.stream.Send(m) }
func (s *registryWatchStream) RecvMsg(m interface{}) error { return s.stream.Recv(m) }
func (s *registryWatchStream) Close() error                { return s.stream.Close() }
func (s *registryWatchStream) Send(m *pb.Result) error     { return s.stream.Send(m) }

// WrapRegistry exposes a legacy v3 registry through the public v6 registry interface.
func WrapRegistry(r legacyregistry.Registry) publicregistry.Registry {
	return &registryAdapter{r: r}
}

type registryAdapter struct{ r legacyregistry.Registry }

func publicValue(v *legacyregistry.Value) *publicregistry.Value {
	if v == nil {
		return nil
	}
	out := &publicregistry.Value{Name: v.Name, Type: v.Type}
	for _, value := range v.Values {
		out.Values = append(out.Values, publicValue(value))
	}
	return out
}

func legacyValue(v *publicregistry.Value) *legacyregistry.Value {
	if v == nil {
		return nil
	}
	out := &legacyregistry.Value{Name: v.Name, Type: v.Type}
	for _, value := range v.Values {
		out.Values = append(out.Values, legacyValue(value))
	}
	return out
}

func publicService(s *legacyregistry.Service) *publicregistry.Service {
	if s == nil {
		return nil
	}
	out := &publicregistry.Service{Name: s.Name, Version: s.Version, Metadata: s.Metadata}
	for _, node := range s.Nodes {
		out.Nodes = append(out.Nodes, &publicregistry.Node{Id: node.Id, Address: node.Address, Metadata: node.Metadata})
	}
	for _, endpoint := range s.Endpoints {
		out.Endpoints = append(out.Endpoints, &publicregistry.Endpoint{
			Name: publicEndpointName(endpoint.Name), Request: publicValue(endpoint.Request), Response: publicValue(endpoint.Response), Metadata: endpoint.Metadata,
		})
	}
	return out
}

func publicEndpointName(name string) string {
	if strings.Contains(name, ".") {
		return name
	}
	if index := strings.Index(name, "_"); index > 0 {
		return name[:index] + "." + name[index+1:]
	}
	return name
}

func legacyService(s *publicregistry.Service) *legacyregistry.Service {
	if s == nil {
		return nil
	}
	out := &legacyregistry.Service{Name: s.Name, Version: s.Version, Metadata: s.Metadata}
	for _, node := range s.Nodes {
		out.Nodes = append(out.Nodes, &legacyregistry.Node{Id: node.Id, Address: node.Address, Metadata: node.Metadata})
	}
	for _, endpoint := range s.Endpoints {
		out.Endpoints = append(out.Endpoints, &legacyregistry.Endpoint{
			Name: endpoint.Name, Request: legacyValue(endpoint.Request), Response: legacyValue(endpoint.Response), Metadata: endpoint.Metadata,
		})
	}
	return out
}

func (a *registryAdapter) Init(opts ...publicregistry.Option) error {
	var o publicregistry.Options
	for _, opt := range opts {
		opt(&o)
	}
	return a.r.Init(func(out *legacyregistry.Options) {
		out.Addrs = o.Addrs
		out.Timeout = o.Timeout
		out.Secure = o.Secure
		out.TLSConfig = o.TLSConfig
		out.Context = o.Context
	})
}

func (a *registryAdapter) Options() publicregistry.Options {
	o := a.r.Options()
	return publicregistry.Options{Addrs: o.Addrs, Timeout: o.Timeout, Secure: o.Secure, TLSConfig: o.TLSConfig, Context: o.Context}
}

func (a *registryAdapter) Register(s *publicregistry.Service, opts ...publicregistry.RegisterOption) error {
	var o publicregistry.RegisterOptions
	for _, opt := range opts {
		opt(&o)
	}
	return a.r.Register(legacyService(s), func(out *legacyregistry.RegisterOptions) {
		out.TTL = o.TTL
		out.Context = o.Context
	})
}

func (a *registryAdapter) Deregister(s *publicregistry.Service, opts ...publicregistry.DeregisterOption) error {
	return a.r.Deregister(legacyService(s))
}

func (a *registryAdapter) GetService(name string, opts ...publicregistry.GetOption) ([]*publicregistry.Service, error) {
	services, err := a.r.GetService(name)
	if err != nil {
		return nil, err
	}
	out := make([]*publicregistry.Service, 0, len(services))
	for _, service := range services {
		out = append(out, publicService(service))
	}
	return out, nil
}

func (a *registryAdapter) ListServices(opts ...publicregistry.ListOption) ([]*publicregistry.Service, error) {
	services, err := a.r.ListServices()
	if err != nil {
		return nil, err
	}
	out := make([]*publicregistry.Service, 0, len(services))
	for _, service := range services {
		out = append(out, publicService(service))
	}
	return out, nil
}

func (a *registryAdapter) Watch(opts ...publicregistry.WatchOption) (publicregistry.Watcher, error) {
	var o publicregistry.WatchOptions
	for _, opt := range opts {
		opt(&o)
	}
	watcher, err := a.r.Watch(func(out *legacyregistry.WatchOptions) {
		out.Service = o.Service
		out.Context = o.Context
	})
	if err != nil {
		return nil, err
	}
	return &registryWatcher{w: watcher}, nil
}

func (a *registryAdapter) String() string { return a.r.String() }

type registryWatcher struct{ w legacyregistry.Watcher }

func (w *registryWatcher) Next() (*publicregistry.Result, error) {
	result, err := w.w.Next()
	if err != nil {
		return nil, err
	}
	return &publicregistry.Result{Action: result.Action, Service: publicService(result.Service)}, nil
}

func (w *registryWatcher) Stop() { w.w.Stop() }
