// Package v3 provides isolated compatibility adapters for the legacy v3 API.
package v3

import (
	"github.com/micro-community/micro/v6/registry"
	"github.com/micro-community/micro/v6/server"
	legacyregistry "github.com/micro-community/micro/v6/service/registry"
	legacyserver "github.com/micro-community/micro/v6/service/server"
)

// WrapServer exposes a legacy v3 server through the public v6 server interface.
// Unary handlers are supported; streaming handlers still require the legacy
// server.Stream type and are not adapted by this wrapper.
func WrapServer(s legacyserver.Server) server.Server { return &serverAdapter{s: s} }

type serverAdapter struct{ s legacyserver.Server }

func (a *serverAdapter) Init(opts ...server.Option) error {
	var o server.Options
	for _, opt := range opts {
		opt(&o)
	}
	return a.s.Init(func(out *legacyserver.Options) {
		out.Name = o.Name
		out.Id = o.Id
		out.Version = o.Version
		out.Address = o.Address
		out.Advertise = o.Advertise
		out.Metadata = o.Metadata
		out.RegisterInterval = o.RegisterInterval
		out.RegisterTTL = o.RegisterTTL
		out.RegisterCheck = o.RegisterCheck
		out.TLSConfig = o.TLSConfig
		out.Context = o.Context
	})
}

func (a *serverAdapter) Options() server.Options {
	o := a.s.Options()
	return server.Options{
		Name: o.Name, Id: o.Id, Version: o.Version, Address: o.Address, Advertise: o.Advertise,
		Metadata: o.Metadata, RegisterInterval: o.RegisterInterval, RegisterTTL: o.RegisterTTL,
		TLSConfig: o.TLSConfig, Context: o.Context,
	}
}

func (a *serverAdapter) Handle(h server.Handler) error {
	if hh, ok := h.(handler); ok {
		return a.s.Handle(hh.h)
	}
	return a.s.Handle(a.s.NewHandler(h.Handler(), handlerOptions(h.Options())))
}

func (a *serverAdapter) NewHandler(h interface{}, opts ...server.HandlerOption) server.Handler {
	var o server.HandlerOptions
	for _, opt := range opts {
		opt(&o)
	}
	return handler{h: a.s.NewHandler(h, handlerOptions(o))}
}

func (a *serverAdapter) NewSubscriber(topic string, h interface{}, opts ...server.SubscriberOption) server.Subscriber {
	var o server.SubscriberOptions
	for _, opt := range opts {
		opt(&o)
	}
	return subscriber{s: a.s.NewSubscriber(topic, h, subscriberOptions(o))}
}

func (a *serverAdapter) Subscribe(s server.Subscriber) error {
	if ss, ok := s.(subscriber); ok {
		return a.s.Subscribe(ss.s)
	}
	return a.s.Subscribe(a.s.NewSubscriber(s.Topic(), s.Subscriber(), subscriberOptions(s.Options())))
}

func (a *serverAdapter) Start() error   { return a.s.Start() }
func (a *serverAdapter) Stop() error    { return a.s.Stop() }
func (a *serverAdapter) String() string { return "compat-v3-" + a.s.String() }

func handlerOptions(o server.HandlerOptions) legacyserver.HandlerOption {
	return func(out *legacyserver.HandlerOptions) {
		out.Metadata = o.Metadata
		out.Internal = o.Internal
	}
}
func subscriberOptions(o server.SubscriberOptions) legacyserver.SubscriberOption {
	return func(out *legacyserver.SubscriberOptions) {
		out.AutoAck = o.AutoAck
		out.Queue = o.Queue
		out.Internal = o.Internal
		out.Context = o.Context
	}
}

type handler struct{ h legacyserver.Handler }

func (h handler) Name() string         { return h.h.Name() }
func (h handler) Handler() interface{} { return h.h.Handler() }
func (h handler) Endpoints() []*registry.Endpoint {
	return toPublicEndpoints(h.h.Endpoints())
}
func (h handler) Options() server.HandlerOptions {
	o := h.h.Options()
	return server.HandlerOptions{Metadata: o.Metadata, Internal: o.Internal}
}

type subscriber struct{ s legacyserver.Subscriber }

func (s subscriber) Topic() string           { return s.s.Topic() }
func (s subscriber) Subscriber() interface{} { return s.s.Subscriber() }
func (s subscriber) Endpoints() []*registry.Endpoint {
	return toPublicEndpoints(s.s.Endpoints())
}
func (s subscriber) Options() server.SubscriberOptions {
	o := s.s.Options()
	return server.SubscriberOptions{AutoAck: o.AutoAck, Queue: o.Queue, Internal: o.Internal, Context: o.Context}
}

func toPublicEndpoints(in []*legacyregistry.Endpoint) []*registry.Endpoint {
	var out []*registry.Endpoint
	for _, e := range in {
		out = append(out, &registry.Endpoint{
			Name: e.Name, Request: toPublicValue(e.Request), Response: toPublicValue(e.Response), Metadata: e.Metadata,
		})
	}
	return out
}

func toPublicValue(v *legacyregistry.Value) *registry.Value {
	if v == nil {
		return nil
	}
	out := &registry.Value{Name: v.Name, Type: v.Type}
	for _, vv := range v.Values {
		out.Values = append(out.Values, toPublicValue(vv))
	}
	return out
}
