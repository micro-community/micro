package mcp

import (
	"github.com/micro-community/micro/v3/internal/upstream/gmicro/service"
)

// WithMCP returns a service option that starts an MCP gateway alongside the
// service, making all registered handlers discoverable as AI agent tools.
// The address parameter specifies where the MCP gateway listens (e.g., ":3000").
//
// Usage:
//
//	import "github.com/micro-community/micro/v3/internal/upstream/gmicro/gateway/mcp"
//
//	service := micro.NewService("users",
//	    mcp.WithMCP(":3000"),
//	)
func WithMCP(address string) service.Option {
	return func(o *service.Options) {
		o.AfterStart = append(o.AfterStart, func() error {
			go func() {
				_ = ListenAndServe(address, Options{
					Registry: o.Registry,
				})
			}()
			return nil
		})
	}
}
