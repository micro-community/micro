package server

func Handle(h Handler) error { return DefaultServer.Handle(h) }

func Init(opt ...Option) {
	if DefaultServer == nil {
		DefaultServer = NewServer(opt...)
		return
	}
	_ = DefaultServer.Init(opt...)
}

func DefaultOptions() Options      { return DefaultServer.Options() }
func Start() error                 { return DefaultServer.Start() }
func Stop() error                  { return DefaultServer.Stop() }
func String() string               { return DefaultServer.String() }
func Subscribe(s Subscriber) error { return DefaultServer.Subscribe(s) }
func NewHandler(h interface{}, opts ...HandlerOption) Handler {
	return DefaultServer.NewHandler(h, opts...)
}
func NewSubscriber(topic string, h interface{}, opts ...SubscriberOption) Subscriber {
	return DefaultServer.NewSubscriber(topic, h, opts...)
}
