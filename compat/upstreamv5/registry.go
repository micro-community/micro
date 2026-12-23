package upstreamv5

import (
	"strings"

	publicregistry "github.com/micro-community/micro/v6/registry"
	upstream "github.com/micro/micro/v5/service/registry"
)

// WrapRegistry exposes an original upstream v5 registry through the public v6 interface.
func WrapRegistry(r upstream.Registry) publicregistry.Registry {
	return &registryAdapter{r: r}
}

type registryAdapter struct{ r upstream.Registry }

func publicValue(v *upstream.Value) *publicregistry.Value {
	if v == nil {
		return nil
	}
	out := &publicregistry.Value{Name: v.Name, Type: v.Type}
	for _, value := range v.Values {
		out.Values = append(out.Values, publicValue(value))
	}
	return out
}

func upstreamValue(v *publicregistry.Value) *upstream.Value {
	if v == nil {
		return nil
	}
	out := &upstream.Value{Name: v.Name, Type: v.Type}
	for _, value := range v.Values {
		out.Values = append(out.Values, upstreamValue(value))
	}
	return out
}

func publicService(s *upstream.Service) *publicregistry.Service {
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

func upstreamService(s *publicregistry.Service) *upstream.Service {
	if s == nil {
		return nil
	}
	out := &upstream.Service{Name: s.Name, Version: s.Version, Metadata: s.Metadata}
	for _, node := range s.Nodes {
		out.Nodes = append(out.Nodes, &upstream.Node{Id: node.Id, Address: node.Address, Metadata: node.Metadata})
	}
	for _, endpoint := range s.Endpoints {
		out.Endpoints = append(out.Endpoints, &upstream.Endpoint{
			Name: endpoint.Name, Request: upstreamValue(endpoint.Request), Response: upstreamValue(endpoint.Response), Metadata: endpoint.Metadata,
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

func (a *registryAdapter) Init(opts ...publicregistry.Option) error {
	var o publicregistry.Options
	for _, opt := range opts {
		opt(&o)
	}
	return a.r.Init(func(out *upstream.Options) {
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
	return a.r.Register(upstreamService(s), func(out *upstream.RegisterOptions) {
		out.TTL = o.TTL
		out.Context = o.Context
	})
}

func (a *registryAdapter) Deregister(s *publicregistry.Service, opts ...publicregistry.DeregisterOption) error {
	return a.r.Deregister(upstreamService(s))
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
	watcher, err := a.r.Watch(func(out *upstream.WatchOptions) {
		out.Service = o.Service
		out.Context = o.Context
	})
	if err != nil {
		return nil, err
	}
	return &registryWatcher{w: watcher}, nil
}

func (a *registryAdapter) String() string { return a.r.String() }

type registryWatcher struct{ w upstream.Watcher }

func (w *registryWatcher) Next() (*publicregistry.Result, error) {
	result, err := w.w.Next()
	if err != nil {
		return nil, err
	}
	return &publicregistry.Result{Action: result.Action, Service: publicService(result.Service)}, nil
}

func (w *registryWatcher) Stop() { w.w.Stop() }
