package gmicro

import (
	"github.com/micro-community/micro/v6/internal/upstream/gmicro/transport"
	mytransport "github.com/micro-community/micro/v6/service/network/transport"
)

// transportAdapter adapts a public transport implementation to v6 transport.
type transportAdapter struct{ t mytransport.Transport }

func wrapTransport(t mytransport.Transport) transport.Transport {
	if t == nil {
		return nil
	}
	return &transportAdapter{t: t}
}

func (a *transportAdapter) Init(opts ...transport.Option) error {
	var o transport.Options
	for _, opt := range opts {
		opt(&o)
	}
	return a.t.Init(func(out *mytransport.Options) {
		out.Addrs = o.Addrs
		out.Secure = o.Secure
		out.TLSConfig = o.TLSConfig
		out.Timeout = o.Timeout
		out.Context = o.Context
	})
}

func (a *transportAdapter) Options() transport.Options {
	o := a.t.Options()
	return transport.Options{
		Addrs: o.Addrs, Secure: o.Secure, TLSConfig: o.TLSConfig, Timeout: o.Timeout, Context: o.Context,
	}
}

func (a *transportAdapter) Dial(addr string, opts ...transport.DialOption) (transport.Client, error) {
	var o transport.DialOptions
	for _, opt := range opts {
		opt(&o)
	}
	c, err := a.t.Dial(addr, func(out *mytransport.DialOptions) {
		out.Stream = o.Stream
		out.Timeout = o.Timeout
		out.Context = o.Context
	})
	if err != nil {
		return nil, err
	}
	return &socketAdapter{s: c}, nil
}

func (a *transportAdapter) Listen(addr string, opts ...transport.ListenOption) (transport.Listener, error) {
	var o transport.ListenOptions
	for _, opt := range opts {
		opt(&o)
	}
	l, err := a.t.Listen(addr, func(out *mytransport.ListenOptions) { out.Context = o.Context })
	if err != nil {
		return nil, err
	}
	return &listenerAdapter{l: l}, nil
}

func (a *transportAdapter) String() string { return a.t.String() }

type socketAdapter struct{ s mytransport.Socket }

func (a *socketAdapter) Recv(m *transport.Message) error {
	var msg mytransport.Message
	if err := a.s.Recv(&msg); err != nil {
		return err
	}
	m.Header, m.Body = msg.Header, msg.Body
	return nil
}

func (a *socketAdapter) Send(m *transport.Message) error {
	return a.s.Send(&mytransport.Message{Header: m.Header, Body: m.Body})
}

func (a *socketAdapter) Close() error   { return a.s.Close() }
func (a *socketAdapter) Local() string  { return a.s.Local() }
func (a *socketAdapter) Remote() string { return a.s.Remote() }

type listenerAdapter struct{ l mytransport.Listener }

func (a *listenerAdapter) Addr() string { return a.l.Addr() }
func (a *listenerAdapter) Close() error { return a.l.Close() }
func (a *listenerAdapter) Accept(fn func(transport.Socket)) error {
	return a.l.Accept(func(s mytransport.Socket) { fn(&socketAdapter{s: s}) })
}
