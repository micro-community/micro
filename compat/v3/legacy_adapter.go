package v3

import (
	"context"

	legacyclient "github.com/micro-community/micro/v6/service/client"
	legacycodec "github.com/micro-community/micro/v6/util/codec"
	legacybytes "github.com/micro-community/micro/v6/util/codec/bytes"
	publicclient "go-micro.dev/v6/client"
	publiccodec "go-micro.dev/v6/codec"
	publicbytes "go-micro.dev/v6/codec/bytes"
)

// UpstreamClient wraps a public v6 client as a legacy service/client.Client.
// Codec conversion: *publicbytes.Frame ↔ *legacybytes.Frame,
// publiccodec.Reader/Writer ↔ legacycodec.Reader/Writer.
//
// The returned wrapper implements UpstreamBacked to allow gateway helpers
// to detect and bypass double-wrapping.
func UpstreamClient(c publicclient.Client) legacyclient.Client {
	return &LegacyClientAdapter{c: c}
}

// UpstreamBacked is implemented by wrappers that delegate to an upstream
// go-micro.dev/v6 implementation.
type UpstreamBacked interface {
	IsUpstreamBacked() bool
}

// LegacyClientAdapter wraps a public v6 client as a legacy client.
type LegacyClientAdapter struct{ c publicclient.Client }

func (a *LegacyClientAdapter) IsUpstreamBacked() bool { return true }

func (a *LegacyClientAdapter) Init(opts ...legacyclient.Option) error {
	var o legacyclient.Options
	for _, opt := range opts {
		opt(&o)
	}
	return a.c.Init(func(out *publicclient.Options) {
		out.ContentType = o.ContentType
		out.PoolSize = o.PoolSize
		out.PoolTTL = o.PoolTTL
		out.CallOptions.Retries = o.CallOptions.Retries
		out.CallOptions.RequestTimeout = o.CallOptions.RequestTimeout
		out.CallOptions.DialTimeout = o.CallOptions.DialTimeout
	})
}

func (a *LegacyClientAdapter) Options() legacyclient.Options {
	o := a.c.Options()
	return legacyclient.Options{
		ContentType: o.ContentType, PoolSize: o.PoolSize, PoolTTL: o.PoolTTL,
		Context: o.Context,
		CallOptions: legacyclient.CallOptions{
			Retries: o.CallOptions.Retries, RequestTimeout: o.CallOptions.RequestTimeout,
			DialTimeout: o.CallOptions.DialTimeout,
		},
	}
}

func (a *LegacyClientAdapter) NewMessage(topic string, msg interface{}, opts ...legacyclient.MessageOption) legacyclient.Message {
	var o legacyclient.MessageOptions
	for _, opt := range opts {
		opt(&o)
	}
	return legacyMessageAdapter{m: a.c.NewMessage(topic, msg, func(out *publicclient.MessageOptions) {
		out.ContentType = o.ContentType
	})}
}

func (a *LegacyClientAdapter) NewRequest(service, endpoint string, req interface{}, reqOpts ...legacyclient.RequestOption) legacyclient.Request {
	var o legacyclient.RequestOptions
	for _, opt := range reqOpts {
		opt(&o)
	}
	return legacyRequestAdapter{r: a.c.NewRequest(service, endpoint, toPublicPayload(req), func(out *publicclient.RequestOptions) {
		out.ContentType = o.ContentType
		out.Stream = o.Stream
	})}
}

func (a *LegacyClientAdapter) Call(ctx context.Context, req legacyclient.Request, rsp interface{}, opts ...legacyclient.CallOption) error {
	upReq := a.toUpstreamRequest(req)
	switch frame := rsp.(type) {
	case *legacybytes.Frame:
		var pf publicbytes.Frame
		if err := a.c.Call(ctx, upReq, &pf, toUpstreamCallOptions(opts)...); err != nil {
			return err
		}
		frame.Data = pf.Data
		return nil
	}
	return a.c.Call(ctx, upReq, rsp, toUpstreamCallOptions(opts)...)
}

func (a *LegacyClientAdapter) Stream(ctx context.Context, req legacyclient.Request, opts ...legacyclient.CallOption) (legacyclient.Stream, error) {
	s, err := a.c.Stream(ctx, a.toUpstreamRequest(req), toUpstreamCallOptions(opts)...)
	if err != nil {
		return nil, err
	}
	return legacyStreamAdapter{s: s}, nil
}

func (a *LegacyClientAdapter) Publish(ctx context.Context, msg legacyclient.Message, opts ...legacyclient.PublishOption) error {
	if m, ok := msg.(legacyMessageAdapter); ok {
		return a.c.Publish(ctx, m.m)
	}
	return a.c.Publish(ctx, a.c.NewMessage(msg.Topic(), msg.Payload(), func(out *publicclient.MessageOptions) {
		out.ContentType = msg.ContentType()
	}))
}

func (a *LegacyClientAdapter) String() string { return "legacy-upstream-" + a.c.String() }

func (a *LegacyClientAdapter) toUpstreamRequest(req legacyclient.Request) publicclient.Request {
	if r, ok := req.(legacyRequestAdapter); ok {
		return r.r
	}
	return a.c.NewRequest(req.Service(), req.Endpoint(), toPublicPayload(req.Body()), func(out *publicclient.RequestOptions) {
		out.ContentType = req.ContentType()
		out.Stream = req.Stream()
	})
}

type legacyMessageAdapter struct{ m publicclient.Message }

func (m legacyMessageAdapter) Topic() string        { return m.m.Topic() }
func (m legacyMessageAdapter) Payload() interface{}  { return m.m.Payload() }
func (m legacyMessageAdapter) ContentType() string   { return m.m.ContentType() }

type legacyRequestAdapter struct{ r publicclient.Request }

func (r legacyRequestAdapter) Service() string     { return r.r.Service() }
func (r legacyRequestAdapter) Method() string      { return r.r.Method() }
func (r legacyRequestAdapter) Endpoint() string    { return r.r.Endpoint() }
func (r legacyRequestAdapter) ContentType() string { return r.r.ContentType() }
func (r legacyRequestAdapter) Body() interface{}   { return toLegacyPayload(r.r.Body()) }
func (r legacyRequestAdapter) Codec() legacycodec.Writer {
	if r.r.Codec() == nil {
		return nil
	}
	return &legacyWriterAdapter{w: r.r.Codec()}
}
func (r legacyRequestAdapter) Stream() bool { return r.r.Stream() }

type legacyResponseAdapter struct{ r publicclient.Response }

func (r legacyResponseAdapter) Codec() legacycodec.Reader {
	if r.r.Codec() == nil {
		return nil
	}
	return &legacyReaderAdapter{r: r.r.Codec()}
}
func (r legacyResponseAdapter) Header() map[string]string { return r.r.Header() }
func (r legacyResponseAdapter) Read() ([]byte, error)     { return r.r.Read() }

type legacyStreamAdapter struct{ s publicclient.Stream }

func (s legacyStreamAdapter) Context() context.Context       { return s.s.Context() }
func (s legacyStreamAdapter) Request() legacyclient.Request  { return legacyRequestAdapter{r: s.s.Request()} }
func (s legacyStreamAdapter) Response() legacyclient.Response { return legacyResponseAdapter{r: s.s.Response()} }
func (s legacyStreamAdapter) Send(v interface{}) error       { return s.s.Send(toPublicPayload(v)) }
func (s legacyStreamAdapter) Recv(v interface{}) error {
	switch frame := v.(type) {
	case *legacybytes.Frame:
		var pf publicbytes.Frame
		if err := s.s.Recv(&pf); err != nil {
			return err
		}
		frame.Data = pf.Data
		return nil
	}
	return s.s.Recv(v)
}
func (s legacyStreamAdapter) Error() error { return s.s.Error() }
func (s legacyStreamAdapter) Close() error { return s.s.Close() }

type legacyWriterAdapter struct{ w publiccodec.Writer }

func (w *legacyWriterAdapter) Write(m *legacycodec.Message, b interface{}) error {
	pm := fromLegacyMessage(m)
	err := w.w.Write(pm, b)
	m.Id = pm.Id
	m.Type = legacycodec.MessageType(pm.Type)
	m.Target = pm.Target
	m.Method = pm.Method
	m.Endpoint = pm.Endpoint
	m.Error = pm.Error
	if pm.Header != nil {
		if m.Header == nil {
			m.Header = make(map[string]string)
		}
		for k, v := range pm.Header {
			m.Header[k] = v
		}
	}
	return err
}

type legacyReaderAdapter struct{ r publiccodec.Reader }

func (r *legacyReaderAdapter) ReadHeader(m *legacycodec.Message, t legacycodec.MessageType) error {
	pm := fromLegacyMessage(m)
	if err := r.r.ReadHeader(pm, publiccodec.MessageType(t)); err != nil {
		return err
	}
	*m = *toLegacyMessage(pm)
	return nil
}
func (r *legacyReaderAdapter) ReadBody(b interface{}) error { return r.r.ReadBody(b) }

func toPublicPayload(body interface{}) interface{} {
	switch frame := body.(type) {
	case *legacybytes.Frame:
		return &publicbytes.Frame{Data: frame.Data}
	}
	return body
}

func toLegacyPayload(body interface{}) interface{} {
	switch frame := body.(type) {
	case *publicbytes.Frame:
		return &legacybytes.Frame{Data: frame.Data}
	}
	return body
}

func toUpstreamCallOptions(opts []legacyclient.CallOption) []publicclient.CallOption {
	var o legacyclient.CallOptions
	for _, opt := range opts {
		opt(&o)
	}
	return []publicclient.CallOption{func(out *publicclient.CallOptions) {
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
		if o.AuthToken {
			out.ServiceToken = true
		}
	}}
}