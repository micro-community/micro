package v3

import (
	legacyclient "github.com/micro-community/micro/v6/service/client"
	legacyregistry "github.com/micro-community/micro/v6/service/registry"
	legacyserver "github.com/micro-community/micro/v6/service/server"
	publicclient "go-micro.dev/v6/client"
	publicregistry "go-micro.dev/v6/registry"
	publicserver "go-micro.dev/v6/server"
)

// UseUpstreamDefaults swaps the legacy global defaults with upstream-backed
// implementations. Call once at program startup before any RPC.
//
// After calling, code that uses service/client.DefaultClient and
// service/server.DefaultServer will route through go-micro.dev/v6
// implementations.
func UseUpstreamDefaults() {
	legacyclient.DefaultClient = UpstreamClient(publicclient.NewClient())
	legacyserver.DefaultServer = UpstreamServer(publicserver.NewServer())
}

// UpstreamServer wraps a public v6 server as a legacy service/server.Server.
func UpstreamServer(s publicserver.Server) legacyserver.Server {
	return &legacyServerAdapter{s: s}
}

type legacyServerAdapter struct{ s publicserver.Server }

func (a *legacyServerAdapter) Init(opts ...legacyserver.Option) error {
	var o legacyserver.Options
	for _, opt := range opts {
		opt(&o)
	}
	return a.s.Init(func(out *publicserver.Options) {
		out.Name = o.Name
		out.Version = o.Version
		out.Id = o.Id
		out.Metadata = o.Metadata
		out.Address = o.Address
		out.Advertise = o.Advertise
		out.RegisterInterval = o.RegisterInterval
		if o.Context != nil {
			out.Context = o.Context
		}
	})
}

func (a *legacyServerAdapter) Options() legacyserver.Options {
	o := a.s.Options()
	return legacyserver.Options{
		Name: o.Name, Version: o.Version, Id: o.Id,
		Metadata: o.Metadata, Address: o.Address, Advertise: o.Advertise,
		RegisterInterval: o.RegisterInterval, Context: o.Context,
	}
}

func (a *legacyServerAdapter) Handle(h legacyserver.Handler) error {
	return a.s.Handle(&publicHandlerFromLegacy{h: h})
}

func (a *legacyServerAdapter) NewHandler(v interface{}, opts ...legacyserver.HandlerOption) legacyserver.Handler {
	var o legacyserver.HandlerOptions
	for _, opt := range opts {
		opt(&o)
	}
	ph := a.s.NewHandler(v, func(out *publicserver.HandlerOptions) {
		out.Internal = o.Internal
		out.Metadata = o.Metadata
	})
	return &legacyHandlerFromPublic{ph: ph}
}

func (a *legacyServerAdapter) NewSubscriber(topic string, v interface{}, opts ...legacyserver.SubscriberOption) legacyserver.Subscriber {
	var o legacyserver.SubscriberOptions
	for _, opt := range opts {
		opt(&o)
	}
	ps := a.s.NewSubscriber(topic, v, func(out *publicserver.SubscriberOptions) {
		out.Queue = o.Queue
		out.AutoAck = o.AutoAck
	})
	return &legacySubscriberFromPublic{ps: ps}
}

func (a *legacyServerAdapter) Subscribe(s legacyserver.Subscriber) error {
	if ls, ok := s.(*legacySubscriberFromPublic); ok {
		return a.s.Subscribe(ls.ps)
	}
	return a.s.Subscribe(&publicSubscriberFromLegacy{s: s})
}

func (a *legacyServerAdapter) Start() error  { return a.s.Start() }
func (a *legacyServerAdapter) Stop() error   { return a.s.Stop() }
func (a *legacyServerAdapter) String() string { return "legacy-upstream-" + a.s.String() }

// --- Handler adapters ---

// publicHandlerFromLegacy wraps a legacy handler for upstream consumption.
type publicHandlerFromLegacy struct{ h legacyserver.Handler }

func (a *publicHandlerFromLegacy) Name() string                          { return a.h.Name() }
func (a *publicHandlerFromLegacy) Handler() interface{}                   { return a.h.Handler() }
func (a *publicHandlerFromLegacy) Endpoints() []*publicregistry.Endpoint  { return convertEndpointsToPublic(a.h.Endpoints()) }
func (a *publicHandlerFromLegacy) Options() publicserver.HandlerOptions {
	o := a.h.Options()
	return publicserver.HandlerOptions{Internal: o.Internal, Metadata: o.Metadata}
}

// legacyHandlerFromPublic wraps an upstream handler for legacy consumption.
type legacyHandlerFromPublic struct{ ph publicserver.Handler }

func (a *legacyHandlerFromPublic) Name() string                          { return a.ph.Name() }
func (a *legacyHandlerFromPublic) Handler() interface{}                   { return a.ph.Handler() }
func (a *legacyHandlerFromPublic) Endpoints() []*legacyregistry.Endpoint   { return convertEndpointsToLegacy(a.ph.Endpoints()) }
func (a *legacyHandlerFromPublic) Options() legacyserver.HandlerOptions {
	o := a.ph.Options()
	return legacyserver.HandlerOptions{Internal: o.Internal, Metadata: o.Metadata}
}

// --- Subscriber adapters ---

// publicSubscriberFromLegacy wraps a legacy subscriber for upstream consumption.
type publicSubscriberFromLegacy struct{ s legacyserver.Subscriber }

func (a *publicSubscriberFromLegacy) Topic() string                          { return a.s.Topic() }
func (a *publicSubscriberFromLegacy) Subscriber() interface{}                 { return a.s.Subscriber() }
func (a *publicSubscriberFromLegacy) Endpoints() []*publicregistry.Endpoint   { return convertEndpointsToPublic(a.s.Endpoints()) }
func (a *publicSubscriberFromLegacy) Options() publicserver.SubscriberOptions {
	o := a.s.Options()
	return publicserver.SubscriberOptions{Queue: o.Queue, AutoAck: o.AutoAck}
}

// legacySubscriberFromPublic wraps an upstream subscriber for legacy consumption.
type legacySubscriberFromPublic struct{ ps publicserver.Subscriber }

func (a *legacySubscriberFromPublic) Topic() string                          { return a.ps.Topic() }
func (a *legacySubscriberFromPublic) Subscriber() interface{}                 { return a.ps.Subscriber() }
func (a *legacySubscriberFromPublic) Endpoints() []*legacyregistry.Endpoint   { return convertEndpointsToLegacy(a.ps.Endpoints()) }
func (a *legacySubscriberFromPublic) Options() legacyserver.SubscriberOptions {
	o := a.ps.Options()
	return legacyserver.SubscriberOptions{Queue: o.Queue, AutoAck: o.AutoAck}
}

// --- Endpoint conversion ---

func convertEndpointsToPublic(eps []*legacyregistry.Endpoint) []*publicregistry.Endpoint {
	out := make([]*publicregistry.Endpoint, len(eps))
	for i, e := range eps {
		out[i] = &publicregistry.Endpoint{
			Name:     e.Name,
			Request:  convertValueToPublic(e.Request),
			Response: convertValueToPublic(e.Response),
			Metadata: e.Metadata,
		}
	}
	return out
}

func convertEndpointsToLegacy(eps []*publicregistry.Endpoint) []*legacyregistry.Endpoint {
	out := make([]*legacyregistry.Endpoint, len(eps))
	for i, e := range eps {
		out[i] = &legacyregistry.Endpoint{
			Name:     e.Name,
			Request:  convertValueToLegacy(e.Request),
			Response: convertValueToLegacy(e.Response),
			Metadata: e.Metadata,
		}
	}
	return out
}

func convertValueToPublic(v *legacyregistry.Value) *publicregistry.Value {
	if v == nil {
		return nil
	}
	out := &publicregistry.Value{Name: v.Name, Type: v.Type}
	for _, sv := range v.Values {
		out.Values = append(out.Values, convertValueToPublic(sv))
	}
	return out
}

func convertValueToLegacy(v *publicregistry.Value) *legacyregistry.Value {
	if v == nil {
		return nil
	}
	out := &legacyregistry.Value{Name: v.Name, Type: v.Type}
	for _, sv := range v.Values {
		out.Values = append(out.Values, convertValueToLegacy(sv))
	}
	return out
}