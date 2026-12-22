package gmicro

import (
	"github.com/micro-community/micro/v6/internal/upstream/gmicro/registry"
	myregistry "github.com/micro-community/micro/v6/service/registry"
)

// registryAdapter adapts the public micro registry to the upstream v6 registry.
type registryAdapter struct{ r myregistry.Registry }

// WrapRegistry exposes a public registry through the upstream v6 interface.
func WrapRegistry(r myregistry.Registry) registry.Registry { return &registryAdapter{r: r} }

func toV6Value(v *myregistry.Value) *registry.Value {
	if v == nil {
		return nil
	}
	out := &registry.Value{Name: v.Name, Type: v.Type}
	for _, vv := range v.Values {
		out.Values = append(out.Values, toV6Value(vv))
	}
	return out
}

func fromV6Value(v *registry.Value) *myregistry.Value {
	if v == nil {
		return nil
	}
	out := &myregistry.Value{Name: v.Name, Type: v.Type}
	for _, vv := range v.Values {
		out.Values = append(out.Values, fromV6Value(vv))
	}
	return out
}

func toV6Service(s *myregistry.Service) *registry.Service {
	if s == nil {
		return nil
	}
	out := &registry.Service{Name: s.Name, Version: s.Version, Metadata: s.Metadata}
	for _, n := range s.Nodes {
		out.Nodes = append(out.Nodes, &registry.Node{Id: n.Id, Address: n.Address, Metadata: n.Metadata})
	}
	for _, e := range s.Endpoints {
		out.Endpoints = append(out.Endpoints, &registry.Endpoint{
			Name: e.Name, Request: toV6Value(e.Request), Response: toV6Value(e.Response), Metadata: e.Metadata,
		})
	}
	return out
}

func fromV6Service(s *registry.Service) *myregistry.Service {
	if s == nil {
		return nil
	}
	out := &myregistry.Service{Name: s.Name, Version: s.Version, Metadata: s.Metadata}
	for _, n := range s.Nodes {
		out.Nodes = append(out.Nodes, &myregistry.Node{Id: n.Id, Address: n.Address, Metadata: n.Metadata})
	}
	for _, e := range s.Endpoints {
		out.Endpoints = append(out.Endpoints, &myregistry.Endpoint{
			Name: e.Name, Request: fromV6Value(e.Request), Response: fromV6Value(e.Response), Metadata: e.Metadata,
		})
	}
	return out
}

func (a *registryAdapter) Init(opts ...registry.Option) error {
	var o registry.Options
	for _, opt := range opts {
		opt(&o)
	}
	return a.r.Init(func(out *myregistry.Options) {
		out.Addrs = o.Addrs
		out.Timeout = o.Timeout
		out.Secure = o.Secure
		out.TLSConfig = o.TLSConfig
		out.Context = o.Context
	})
}

func (a *registryAdapter) Options() registry.Options {
	o := a.r.Options()
	return registry.Options{Addrs: o.Addrs, Timeout: o.Timeout, Secure: o.Secure, TLSConfig: o.TLSConfig, Context: o.Context}
}

func (a *registryAdapter) Register(s *registry.Service, opts ...registry.RegisterOption) error {
	var o registry.RegisterOptions
	for _, opt := range opts {
		opt(&o)
	}
	return a.r.Register(fromV6Service(s), func(out *myregistry.RegisterOptions) {
		out.TTL = o.TTL
		out.Context = o.Context
	})
}

func (a *registryAdapter) Deregister(s *registry.Service, opts ...registry.DeregisterOption) error {
	return a.r.Deregister(fromV6Service(s))
}

func (a *registryAdapter) GetService(name string, opts ...registry.GetOption) ([]*registry.Service, error) {
	svcs, err := a.r.GetService(name)
	if err != nil {
		return nil, err
	}
	out := make([]*registry.Service, 0, len(svcs))
	for _, s := range svcs {
		out = append(out, toV6Service(s))
	}
	return out, nil
}

func (a *registryAdapter) ListServices(opts ...registry.ListOption) ([]*registry.Service, error) {
	svcs, err := a.r.ListServices()
	if err != nil {
		return nil, err
	}
	out := make([]*registry.Service, 0, len(svcs))
	for _, s := range svcs {
		out = append(out, toV6Service(s))
	}
	return out, nil
}

func (a *registryAdapter) Watch(opts ...registry.WatchOption) (registry.Watcher, error) {
	var o registry.WatchOptions
	for _, opt := range opts {
		opt(&o)
	}
	w, err := a.r.Watch(func(out *myregistry.WatchOptions) {
		out.Service = o.Service
		out.Context = o.Context
	})
	if err != nil {
		return nil, err
	}
	return &registryWatcher{w: w}, nil
}

func (a *registryAdapter) String() string { return a.r.String() }

type registryWatcher struct{ w myregistry.Watcher }

func (w *registryWatcher) Next() (*registry.Result, error) {
	r, err := w.w.Next()
	if err != nil {
		return nil, err
	}
	return &registry.Result{Action: r.Action, Service: toV6Service(r.Service)}, nil
}

func (w *registryWatcher) Stop() { w.w.Stop() }
