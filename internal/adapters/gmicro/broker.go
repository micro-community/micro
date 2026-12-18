package gmicro

import (
	"github.com/micro-community/micro/v3/internal/upstream/gmicro/broker"
	mybroker "github.com/micro-community/micro/v3/service/broker"
)

// brokerAdapter adapts the public broker to the upstream v6 broker interface.
type brokerAdapter struct{ b mybroker.Broker }

func wrapBroker(b mybroker.Broker) broker.Broker {
	if b == nil {
		return nil
	}
	return &brokerAdapter{b: b}
}

func (a *brokerAdapter) Init(opts ...broker.Option) error {
	var o broker.Options
	for _, opt := range opts {
		opt(&o)
	}
	return a.b.Init(func(out *mybroker.Options) {
		out.Addrs = o.Addrs
		out.Secure = o.Secure
		out.TLSConfig = o.TLSConfig
		out.Context = o.Context
	})
}

func (a *brokerAdapter) Options() broker.Options {
	o := a.b.Options()
	return broker.Options{Addrs: o.Addrs, Secure: o.Secure, TLSConfig: o.TLSConfig, Context: o.Context}
}
func (a *brokerAdapter) Address() string   { return a.b.Address() }
func (a *brokerAdapter) Connect() error    { return a.b.Connect() }
func (a *brokerAdapter) Disconnect() error { return a.b.Disconnect() }

func (a *brokerAdapter) Publish(topic string, m *broker.Message, opts ...broker.PublishOption) error {
	return a.b.Publish(topic, &mybroker.Message{Header: m.Header, Body: m.Body})
}

func (a *brokerAdapter) Subscribe(topic string, h broker.Handler, opts ...broker.SubscribeOption) (broker.Subscriber, error) {
	var o broker.SubscribeOptions
	for _, opt := range opts {
		opt(&o)
	}
	s, err := a.b.Subscribe(topic, func(m *mybroker.Message) error {
		return h(&eventAdapter{topic: topic, m: &broker.Message{Header: m.Header, Body: m.Body}})
	}, func(out *mybroker.SubscribeOptions) {
		out.Queue = o.Queue
		out.Context = o.Context
	})
	if err != nil {
		return nil, err
	}
	return &subscriberAdapter{s: s}, nil
}

func (a *brokerAdapter) String() string { return a.b.String() }

type eventAdapter struct {
	topic string
	m     *broker.Message
}

func (e *eventAdapter) Topic() string            { return e.topic }
func (e *eventAdapter) Message() *broker.Message { return e.m }
func (e *eventAdapter) Ack() error               { return nil }
func (e *eventAdapter) Error() error             { return nil }

type subscriberAdapter struct{ s mybroker.Subscriber }

func (s *subscriberAdapter) Options() broker.SubscribeOptions { return broker.SubscribeOptions{} }
func (s *subscriberAdapter) Topic() string                    { return s.s.Topic() }
func (s *subscriberAdapter) Unsubscribe() error               { return s.s.Unsubscribe() }
