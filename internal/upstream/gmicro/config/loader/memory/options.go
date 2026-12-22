package memory

import (
	"github.com/micro-community/micro/v6/internal/upstream/gmicro/config/loader"
	"github.com/micro-community/micro/v6/internal/upstream/gmicro/config/reader"
	"github.com/micro-community/micro/v6/internal/upstream/gmicro/config/source"
)

// WithSource appends a source to list of sources.
func WithSource(s source.Source) loader.Option {
	return func(o *loader.Options) {
		o.Source = append(o.Source, s)
	}
}

// WithReader sets the config reader.
func WithReader(r reader.Reader) loader.Option {
	return func(o *loader.Options) {
		o.Reader = r
	}
}

func WithWatcherDisabled() loader.Option {
	return func(o *loader.Options) {
		o.WithWatcherDisabled = true
	}
}
