package gmicro

import (
	"context"

	v6metadata "github.com/micro-community/micro/v3/internal/upstream/gmicro/metadata"
	v6server "github.com/micro-community/micro/v3/internal/upstream/gmicro/server"
	mybrokermem "github.com/micro-community/micro/v3/service/broker/memory"
	mymetadata "github.com/micro-community/micro/v3/service/context/metadata"
	myregistry "github.com/micro-community/micro/v3/service/registry"
	myserver "github.com/micro-community/micro/v3/service/server"
	mycodec "github.com/micro-community/micro/v3/util/codec"
)

// Server adapts the upstream v6 RPC server to the existing public server.Server.
type Server struct {
	s    v6server.Server
	opts myserver.Options
}

func defaultServerOptions() myserver.Options {
	return myserver.Options{
		Codecs:           make(map[string]mycodec.NewCodec),
		Metadata:         map[string]string{},
		Broker:           mybrokermem.NewBroker(),
		Name:             myserver.DefaultName,
		Id:               myserver.DefaultId,
		Version:          myserver.DefaultVersion,
		Address:          myserver.DefaultAddress,
		RegisterInterval: myserver.DefaultRegisterInterval,
		RegisterTTL:      myserver.DefaultRegisterTTL,
	}
}

func serverOptions(o myserver.Options) []v6server.Option {
	return []v6server.Option{func(out *v6server.Options) {
		out.Name = o.Name
		out.Id = o.Id
		out.Version = o.Version
		out.Address = o.Address
		out.Advertise = o.Advertise
		out.Context = o.Context
		out.Metadata = o.Metadata
		out.RegisterInterval = o.RegisterInterval
		out.RegisterTTL = o.RegisterTTL
		out.RegisterCheck = o.RegisterCheck
		out.TLSConfig = o.TLSConfig
		out.HdlrWrappers = append(out.HdlrWrappers, func(next v6server.HandlerFunc) v6server.HandlerFunc {
			return func(ctx context.Context, req v6server.Request, rsp interface{}) error {
				if md, ok := v6metadata.FromContext(ctx); ok {
					ctx = mymetadata.NewContext(ctx, mymetadata.Metadata(md))
				}
				return next(ctx, req, rsp)
			}
		})
		if o.Registry != nil {
			out.Registry = WrapRegistry(o.Registry)
		}
		if o.Broker != nil {
			out.Broker = wrapBroker(o.Broker)
		}
		if o.Transport != nil {
			out.Transport = wrapTransport(o.Transport)
		}
	}}
}

// NewServer creates an opt-in upstream-backed server.
func NewServer(opts ...myserver.Option) myserver.Server {
	o := defaultServerOptions()
	for _, opt := range opts {
		opt(&o)
	}
	return &Server{s: v6server.NewServer(serverOptions(o)...), opts: o}
}

func (s *Server) Init(opts ...myserver.Option) error {
	for _, opt := range opts {
		opt(&s.opts)
	}
	return s.s.Init(serverOptions(s.opts)...)
}

func (s *Server) Options() myserver.Options { return s.opts }

func (s *Server) Handle(h myserver.Handler) error {
	if hh, ok := h.(handler); ok {
		return s.s.Handle(hh.h)
	}
	o := h.Options()
	return s.s.Handle(s.s.NewHandler(h.Handler(), handlerOptions(o)))
}

func (s *Server) NewHandler(h interface{}, opts ...myserver.HandlerOption) myserver.Handler {
	var o myserver.HandlerOptions
	for _, opt := range opts {
		opt(&o)
	}
	return handler{h: s.s.NewHandler(h, handlerOptions(o))}
}

func (s *Server) NewSubscriber(topic string, h interface{}, opts ...myserver.SubscriberOption) myserver.Subscriber {
	var o myserver.SubscriberOptions
	for _, opt := range opts {
		opt(&o)
	}
	return subscriber{s: s.s.NewSubscriber(topic, h, subscriberOptions(o))}
}

func (s *Server) Subscribe(sb myserver.Subscriber) error {
	if ss, ok := sb.(subscriber); ok {
		return s.s.Subscribe(ss.s)
	}
	return s.s.Subscribe(s.s.NewSubscriber(sb.Topic(), sb.Subscriber(), subscriberOptions(sb.Options())))
}

func (s *Server) Start() error   { return s.s.Start() }
func (s *Server) Stop() error    { return s.s.Stop() }
func (s *Server) String() string { return "gmicro-" + s.s.String() }

func handlerOptions(o myserver.HandlerOptions) v6server.HandlerOption {
	return func(out *v6server.HandlerOptions) {
		out.Metadata = o.Metadata
		out.Internal = o.Internal
	}
}

func subscriberOptions(o myserver.SubscriberOptions) v6server.SubscriberOption {
	return func(out *v6server.SubscriberOptions) {
		out.AutoAck = o.AutoAck
		out.Queue = o.Queue
		out.Internal = o.Internal
		out.Context = o.Context
	}
}

type handler struct{ h v6server.Handler }

func (h handler) Name() string         { return h.h.Name() }
func (h handler) Handler() interface{} { return h.h.Handler() }
func (h handler) Endpoints() []*myregistry.Endpoint {
	var out []*myregistry.Endpoint
	for _, e := range h.h.Endpoints() {
		out = append(out, &myregistry.Endpoint{
			Name: e.Name, Request: fromV6Value(e.Request), Response: fromV6Value(e.Response), Metadata: e.Metadata,
		})
	}
	return out
}
func (h handler) Options() myserver.HandlerOptions {
	o := h.h.Options()
	return myserver.HandlerOptions{Metadata: o.Metadata, Internal: o.Internal}
}

type subscriber struct{ s v6server.Subscriber }

func (s subscriber) Topic() string           { return s.s.Topic() }
func (s subscriber) Subscriber() interface{} { return s.s.Subscriber() }
func (s subscriber) Endpoints() []*myregistry.Endpoint {
	var out []*myregistry.Endpoint
	for _, e := range s.s.Endpoints() {
		out = append(out, &myregistry.Endpoint{
			Name: e.Name, Request: fromV6Value(e.Request), Response: fromV6Value(e.Response), Metadata: e.Metadata,
		})
	}
	return out
}
func (s subscriber) Options() myserver.SubscriberOptions {
	o := s.s.Options()
	return myserver.SubscriberOptions{AutoAck: o.AutoAck, Queue: o.Queue, Internal: o.Internal, Context: o.Context}
}

var _ myserver.Server = (*Server)(nil)
