package http

import (
	"github.com/micro-community/micro/v3/spike/v6-slice/upstream/registry"
)

type Options struct {
	Registry registry.Registry
}

type Option func(*Options)

func WithRegistry(r registry.Registry) Option {
	return func(o *Options) {
		o.Registry = r
	}
}
