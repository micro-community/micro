package upstreamv5

import (
	"context"

	publicclient "github.com/micro-community/micro/v6/client"
	publiccodec "github.com/micro-community/micro/v6/codec"
	publicbytes "github.com/micro-community/micro/v6/codec/bytes"
	legacyclient "github.com/micro/micro/v5/service/client"
	legacycodec "github.com/micro/micro/v5/util/codec"
	legacybytes "github.com/micro/micro/v5/util/codec/bytes"
)

// WrapClient exposes an original upstream v5 client through the public v6 client interface.
func WrapClient(c legacyclient.Client) publicclient.Client { return &clientAdapter{c: c} }

type clientAdapter struct{ c legacyclient.Client }

type networkContextKey struct{}

// WithNetwork sets the original v5 default network used for route lookup.
func WithNetwork(network string) publicclient.Option {
	return func(o *publicclient.Options) {
		if o.Context == nil {
			o.Context = context.Background()
		}
		o.Context = context.WithValue(o.Context, networkContextKey{}, network)
	}
}

// WithCallNetwork sets the original v5 network for one RPC call.
func WithCallNetwork(network string) publicclient.CallOption {
	return func(o *publicclient.CallOptions) {
		if o.Context == nil {
			o.Context = context.Background()
		}
		o.Context = context.WithValue(o.Context, networkContextKey{}, network)
	}
}

func networkFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	network, _ := ctx.Value(networkContextKey{}).(string)
	return network
}

func (a *clientAdapter) Init(opts ...publicclient.Option) error {
	var o publicclient.Options
	for _, opt := range opts {
		opt(&o)
	}
	return a.c.Init(func(out *legacyclient.Options) {
		out.ContentType = o.ContentType
		out.Network = networkFromContext(o.Context)
		out.PoolSize = o.PoolSize
		out.PoolTTL = o.PoolTTL
		out.CallOptions.Retries = o.CallOptions.Retries
		out.CallOptions.RequestTimeout = o.CallOptions.RequestTimeout
		out.CallOptions.DialTimeout = o.CallOptions.DialTimeout
	})
}

func (a *clientAdapter) Options() publicclient.Options {
	o := a.c.Options()
	out := publicclient.Options{ContentType: o.ContentType, PoolSize: o.PoolSize, PoolTTL: o.PoolTTL, Context: o.Context}
	if o.Network != "" {
		if out.Context == nil {
			out.Context = context.Background()
		}
		out.Context = context.WithValue(out.Context, networkContextKey{}, o.Network)
	}
	out.CallOptions.Retries = o.CallOptions.Retries
	out.CallOptions.RequestTimeout = o.CallOptions.RequestTimeout
	out.CallOptions.DialTimeout = o.CallOptions.DialTimeout
	return out
}

func (a *clientAdapter) NewMessage(topic string, msg interface{}, opts ...publicclient.MessageOption) publicclient.Message {
	var o publicclient.MessageOptions
	for _, opt := range opts {
		opt(&o)
	}
	return message{m: a.c.NewMessage(topic, msg, func(out *legacyclient.MessageOptions) { out.ContentType = o.ContentType })}
}

func (a *clientAdapter) NewRequest(service, endpoint string, req interface{}, opts ...publicclient.RequestOption) publicclient.Request {
	var o publicclient.RequestOptions
	for _, opt := range opts {
		opt(&o)
	}
	return request{r: a.c.NewRequest(service, endpoint, toLegacyBody(req), func(out *legacyclient.RequestOptions) {
		out.ContentType = o.ContentType
		out.Stream = o.Stream
		out.Context = o.Context
	})}
}

func (a *clientAdapter) toLegacyRequest(req publicclient.Request) legacyclient.Request {
	if r, ok := req.(request); ok {
		return r.r
	}
	return a.c.NewRequest(req.Service(), req.Endpoint(), toLegacyBody(req.Body()), func(out *legacyclient.RequestOptions) {
		out.ContentType = req.ContentType()
		out.Stream = req.Stream()
	})
}

func legacyCallOptions(opts []publicclient.CallOption) []legacyclient.CallOption {
	var o publicclient.CallOptions
	for _, opt := range opts {
		opt(&o)
	}
	return []legacyclient.CallOption{func(out *legacyclient.CallOptions) {
		if len(o.Address) > 0 {
			out.Address = o.Address
		}
		if o.Retries > 0 {
			out.Retries = o.Retries
		}
		if o.RequestTimeout > 0 {
			out.RequestTimeout = o.RequestTimeout
		}
		if o.DialTimeout > 0 {
			out.DialTimeout = o.DialTimeout
		}
		if o.StreamTimeout > 0 {
			out.StreamTimeout = o.StreamTimeout
		}
		if o.Context != nil {
			out.Context = o.Context
		}
		if o.ServiceToken {
			out.AuthToken = true
		}
		if network := networkFromContext(o.Context); network != "" {
			out.Network = network
		}
	}}
}

func (a *clientAdapter) Call(ctx context.Context, req publicclient.Request, rsp interface{}, opts ...publicclient.CallOption) error {
	if frame, ok := rsp.(*publicbytes.Frame); ok {
		var legacy legacybytes.Frame
		if err := a.c.Call(ctx, a.toLegacyRequest(req), &legacy, legacyCallOptions(opts)...); err != nil {
			return err
		}
		frame.Data = legacy.Data
		return nil
	}
	return a.c.Call(ctx, a.toLegacyRequest(req), rsp, legacyCallOptions(opts)...)
}

func (a *clientAdapter) Stream(ctx context.Context, req publicclient.Request, opts ...publicclient.CallOption) (publicclient.Stream, error) {
	s, err := a.c.Stream(ctx, a.toLegacyRequest(req), legacyCallOptions(opts)...)
	if err != nil {
		return nil, err
	}
	return stream{s: s}, nil
}

func (a *clientAdapter) Publish(ctx context.Context, msg publicclient.Message, opts ...publicclient.PublishOption) error {
	if m, ok := msg.(message); ok {
		return a.c.Publish(ctx, m.m)
	}
	return a.c.Publish(ctx, a.c.NewMessage(msg.Topic(), msg.Payload(), func(out *legacyclient.MessageOptions) {
		out.ContentType = msg.ContentType()
	}))
}

func (a *clientAdapter) String() string { return "compat-upstream-v5-" + a.c.String() }

type message struct{ m legacyclient.Message }

func (m message) Topic() string        { return m.m.Topic() }
func (m message) Payload() interface{} { return m.m.Payload() }
func (m message) ContentType() string  { return m.m.ContentType() }

type request struct{ r legacyclient.Request }

func (r request) Service() string     { return r.r.Service() }
func (r request) Method() string      { return r.r.Method() }
func (r request) Endpoint() string    { return r.r.Endpoint() }
func (r request) ContentType() string { return r.r.ContentType() }
func (r request) Body() interface{}   { return fromLegacyBody(r.r.Body()) }
func (r request) Codec() publiccodec.Writer {
	if r.r.Codec() == nil {
		return nil
	}
	return codecWriter{w: r.r.Codec()}
}
func (r request) Stream() bool { return r.r.Stream() }

type response struct{ r legacyclient.Response }

func (r response) Codec() publiccodec.Reader {
	if r.r.Codec() == nil {
		return nil
	}
	return codecReader{r: r.r.Codec()}
}
func (r response) Header() map[string]string { return r.r.Header() }
func (r response) Read() ([]byte, error)     { return r.r.Read() }

type stream struct{ s legacyclient.Stream }

func (s stream) Context() context.Context        { return s.s.Context() }
func (s stream) Request() publicclient.Request   { return request{r: s.s.Request()} }
func (s stream) Response() publicclient.Response { return response{r: s.s.Response()} }
func (s stream) Send(v interface{}) error        { return s.s.Send(toLegacyBody(v)) }
func (s stream) Recv(v interface{}) error {
	if frame, ok := v.(*publicbytes.Frame); ok {
		var legacy legacybytes.Frame
		if err := s.s.Recv(&legacy); err != nil {
			return err
		}
		frame.Data = legacy.Data
		return nil
	}
	return s.s.Recv(v)
}
func (s stream) Error() error { return s.s.Error() }
func (s stream) Close() error { return s.s.Close() }
func (s stream) CloseSend() error {
	if c, ok := s.s.(interface{ CloseSend() error }); ok {
		return c.CloseSend()
	}
	return nil
}

func toLegacyBody(body interface{}) interface{} {
	if frame, ok := body.(*publicbytes.Frame); ok {
		return &legacybytes.Frame{Data: frame.Data}
	}
	return body
}

func fromLegacyBody(body interface{}) interface{} {
	if frame, ok := body.(*legacybytes.Frame); ok {
		return &publicbytes.Frame{Data: frame.Data}
	}
	return body
}

type codecWriter struct{ w legacycodec.Writer }

func (w codecWriter) Write(m *publiccodec.Message, b interface{}) error {
	return w.w.Write(toLegacyMessage(m), b)
}

type codecReader struct{ r legacycodec.Reader }

func (r codecReader) ReadHeader(m *publiccodec.Message, t publiccodec.MessageType) error {
	lm := toLegacyMessage(m)
	if err := r.r.ReadHeader(lm, legacycodec.MessageType(t)); err != nil {
		return err
	}
	*m = *fromLegacyMessage(lm)
	return nil
}
func (r codecReader) ReadBody(b interface{}) error { return r.r.ReadBody(b) }

func toLegacyMessage(m *publiccodec.Message) *legacycodec.Message {
	if m == nil {
		return nil
	}
	return &legacycodec.Message{
		Id: m.Id, Type: legacycodec.MessageType(m.Type), Target: m.Target, Method: m.Method,
		Endpoint: m.Endpoint, Error: m.Error, Header: m.Header, Body: m.Body,
	}
}
func fromLegacyMessage(m *legacycodec.Message) *publiccodec.Message {
	if m == nil {
		return nil
	}
	return &publiccodec.Message{
		Id: m.Id, Type: publiccodec.MessageType(m.Type), Target: m.Target, Method: m.Method,
		Endpoint: m.Endpoint, Error: m.Error, Header: m.Header, Body: m.Body,
	}
}
