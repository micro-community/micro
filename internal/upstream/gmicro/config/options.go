package config

import (
	"github.com/micro-community/micro/v3/internal/upstream/gmicro/config/loader"
	"github.com/micro-community/micro/v3/internal/upstream/gmicro/config/reader"
	"github.com/micro-community/micro/v3/internal/upstream/gmicro/config/source"
)

// WithLoader sets the loader for manager config.
func WithLoader(l loader.Loader) Option {
	return func(o *Options) {
		o.Loader = l
	}
}

// WithSource appends a source to list of sources.
func WithSource(s source.Source) Option {
	return func(o *Options) {
		o.Source = append(o.Source, s)
	}
}

// WithReader sets the config reader.
func WithReader(r reader.Reader) Option {
	return func(o *Options) {
		o.Reader = r
	}
}

func WithWatcherDisabled() Option {
	return func(o *Options) {
		o.WithWatcherDisabled = true
	}
}
