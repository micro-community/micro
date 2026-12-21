package registry

func Register(s *Service, opts ...RegisterOption) error { return DefaultRegistry.Register(s, opts...) }
func Deregister(s *Service) error                       { return DefaultRegistry.Deregister(s) }
func GetService(name string) ([]*Service, error)        { return DefaultRegistry.GetService(name) }
func ListServices() ([]*Service, error)                 { return DefaultRegistry.ListServices() }
func Watch(opts ...WatchOption) (Watcher, error)        { return DefaultRegistry.Watch(opts...) }
func String() string                                    { return DefaultRegistry.String() }
