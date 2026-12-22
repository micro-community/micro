package gmicro

import (
	"context"
	v6client "github.com/micro-community/micro/v6/internal/upstream/gmicro/client"
	v6metadata "github.com/micro-community/micro/v6/internal/upstream/gmicro/metadata"
	v6selector "github.com/micro-community/micro/v6/internal/upstream/gmicro/selector"
	myclient "github.com/micro-community/micro/v6/service/client"
	mymetadata "github.com/micro-community/micro/v6/service/context/metadata"
	myregistry "github.com/micro-community/micro/v6/service/registry"
	mycodec "github.com/micro-community/micro/v6/util/codec"
)

// Client adapts the upstream v6 RPC client to the existing public client.Client.
type Client struct {
	c    v6client.Client
	opts myclient.Options
}

// NewClient creates an opt-in upstream-backed client.
func NewClient(opts ...myclient.Option) myclient.Client {
	o := myclient.NewOptions(opts...)
	return &Client{c: v6client.NewClient(clientOptions(o)...), opts: o}
}

func clientOptions(o myclient.Options) []v6client.Option {
	var out []v6client.Option
	if o.ContentType != "" {
		out = append(out, v6client.ContentType(o.ContentType))
	}
	if o.Broker != nil {
		out = append(out, v6client.Broker(wrapBroker(o.Broker)))
	}
	var reg myregistry.Registry
	if o.Router != nil {
		reg = o.Router.Options().Registry
	}
	if reg != nil {
		v6reg := WrapRegistry(reg)
		out = append(out,
			v6client.Registry(v6reg),
			v6client.Selector(v6selector.NewSelector(v6selector.Registry(v6reg))),
		)
	}
	if o.Transport != nil {
		out = append(out, v6client.Transport(wrapTransport(o.Transport)))
	}
	if o.PoolSize > 0 {
		out = append(out, v6client.PoolSize(o.PoolSize))
	}
	if o.PoolTTL > 0 {
		out = append(out, v6client.PoolTTL(o.PoolTTL))
	}
	if o.CallOptions.Retries > 0 {
		out = append(out, v6client.Retries(o.CallOptions.Retries))
	}
	if o.CallOptions.RequestTimeout > 0 {
		out = append(out, v6client.RequestTimeout(o.CallOptions.RequestTimeout))
	}
	if o.CallOptions.DialTimeout > 0 {
		out = append(out, v6client.DialTimeout(o.CallOptions.DialTimeout))
	}
	for ct, fn := range o.Codecs {
		out = append(out, v6client.Codec(ct, wrapCodecFactory(fn)))
	}
	return out
}

func (c *Client) Init(opts ...myclient.Option) error {
	for _, opt := range opts {
		opt(&c.opts)
	}
	return c.c.Init(clientOptions(c.opts)...)
}

func (c *Client) Options() myclient.Options { return c.opts }

func (c *Client) NewMessage(topic string, msg interface{}, opts ...myclient.MessageOption) myclient.Message {
	var o myclient.MessageOptions
	for _, opt := range opts {
		opt(&o)
	}
	var v6opts []v6client.MessageOption
	if o.ContentType != "" {
		v6opts = append(v6opts, v6client.WithMessageContentType(o.ContentType))
	}
	return message{m: c.c.NewMessage(topic, msg, v6opts...)}
}

func (c *Client) NewRequest(service, endpoint string, req interface{}, opts ...myclient.RequestOption) myclient.Request {
	return request{r: c.c.NewRequest(service, endpoint, req, requestOptions(opts)...)}
}

func requestOptions(opts []myclient.RequestOption) []v6client.RequestOption {
	var o myclient.RequestOptions
	for _, opt := range opts {
		opt(&o)
	}
	var out []v6client.RequestOption
	if o.ContentType != "" {
		out = append(out, v6client.WithContentType(o.ContentType))
	}
	if o.Stream {
		out = append(out, v6client.StreamingRequest())
	}
	return out
}

func callOptions(opts []myclient.CallOption) []v6client.CallOption {
	var o myclient.CallOptions
	for _, opt := range opts {
		opt(&o)
	}
	var out []v6client.CallOption
	if len(o.Address) > 0 {
		out = append(out, v6client.WithAddress(o.Address...))
	}
	if o.Retries > 0 {
		out = append(out, v6client.WithRetries(o.Retries))
	}
	if o.RequestTimeout > 0 {
		out = append(out, v6client.WithRequestTimeout(o.RequestTimeout))
	}
	if o.DialTimeout > 0 {
		out = append(out, v6client.WithDialTimeout(o.DialTimeout))
	}
	if o.StreamTimeout > 0 {
		out = append(out, v6client.WithStreamTimeout(o.StreamTimeout))
	}
	return out
}

func toV6Context(ctx context.Context) context.Context {
	if md, ok := mymetadata.FromContext(ctx); ok {
		return v6metadata.NewContext(ctx, v6metadata.Metadata(md))
	}
	return ctx
}

func (c *Client) toV6Request(req myclient.Request) v6client.Request {
	if r, ok := req.(request); ok {
		return r.r
	}
	return c.c.NewRequest(req.Service(), req.Endpoint(), req.Body(), v6client.WithContentType(req.ContentType()))
}

func (c *Client) Call(ctx context.Context, req myclient.Request, rsp interface{}, opts ...myclient.CallOption) error {
	return c.c.Call(toV6Context(ctx), c.toV6Request(req), rsp, callOptions(opts)...)
}

func (c *Client) Stream(ctx context.Context, req myclient.Request, opts ...myclient.CallOption) (myclient.Stream, error) {
	s, err := c.c.Stream(toV6Context(ctx), c.toV6Request(req), callOptions(opts)...)
	if err != nil {
		return nil, err
	}
	return stream{s: s}, nil
}

func (c *Client) Publish(ctx context.Context, msg myclient.Message, opts ...myclient.PublishOption) error {
	var o myclient.PublishOptions
	for _, opt := range opts {
		opt(&o)
	}
	var v6opts []v6client.PublishOption
	if o.Exchange != "" {
		v6opts = append(v6opts, v6client.WithExchange(o.Exchange))
	}
	if m, ok := msg.(message); ok {
		return c.c.Publish(toV6Context(ctx), m.m, v6opts...)
	}
	return c.c.Publish(toV6Context(ctx), c.c.NewMessage(msg.Topic(), msg.Payload(), v6client.WithMessageContentType(msg.ContentType())), v6opts...)
}

func (c *Client) String() string { return "gmicro-" + c.c.String() }

type message struct{ m v6client.Message }

func (m message) Topic() string        { return m.m.Topic() }
func (m message) Payload() interface{} { return m.m.Payload() }
func (m message) ContentType() string  { return m.m.ContentType() }

type request struct{ r v6client.Request }

func (r request) Service() string     { return r.r.Service() }
func (r request) Method() string      { return r.r.Method() }
func (r request) Endpoint() string    { return r.r.Endpoint() }
func (r request) ContentType() string { return r.r.ContentType() }
func (r request) Body() interface{}   { return r.r.Body() }
func (r request) Codec() mycodec.Writer {
	if r.r.Codec() == nil {
		return nil
	}
	return codecWriter{w: r.r.Codec()}
}
func (r request) Stream() bool { return r.r.Stream() }

type response struct{ r v6client.Response }

func (r response) Codec() mycodec.Reader {
	if r.r.Codec() == nil {
		return nil
	}
	return codecReader{r: r.r.Codec()}
}
func (r response) Header() map[string]string { return r.r.Header() }
func (r response) Read() ([]byte, error)     { return r.r.Read() }

type stream struct{ s v6client.Stream }

func (s stream) Context() context.Context    { return s.s.Context() }
func (s stream) Request() myclient.Request   { return request{r: s.s.Request()} }
func (s stream) Response() myclient.Response { return response{r: s.s.Response()} }
func (s stream) Send(v interface{}) error    { return s.s.Send(v) }
func (s stream) Recv(v interface{}) error    { return s.s.Recv(v) }
func (s stream) Error() error                { return s.s.Error() }
func (s stream) Close() error                { return s.s.Close() }

var _ myclient.Client = (*Client)(nil)
