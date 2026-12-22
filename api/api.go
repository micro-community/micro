// Package api provides endpoint metadata for generated public v6 services.
package api

import (
	"github.com/micro-community/micro/v6/server"
	legacy "github.com/micro-community/micro/v6/service/api"
)

// Endpoint describes an HTTP mapping for an RPC endpoint.
type Endpoint = legacy.Endpoint

// WithEndpoint attaches endpoint metadata to a public v6 handler.
func WithEndpoint(e *Endpoint) server.HandlerOption {
	return server.EndpointMetadata(e.Name, legacy.Encode(e))
}
