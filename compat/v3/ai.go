package v3

import (
	publicclient "go-micro.dev/v6/client"
	publicregistry "go-micro.dev/v6/registry"
	legacyclient "github.com/micro-community/micro/v6/service/client"
	legacyregistry "github.com/micro-community/micro/v6/service/registry"
)

// GatewayClient returns a public v6 client backed by the current global
// defaults. It auto-selects the most efficient path:
//   - If UseUpstreamDefaults() was called and legacy defaults are
//     upstream-backed, uses the upstream default directly.
//   - Otherwise, wraps legacy defaults via WrapClient.
//
// This is the recommended replacement for compat/v3.WrapClient(legacy.DefaultClient)
// in AI gateway wiring.
func GatewayClient() publicclient.Client {
	if ub, ok := legacyclient.DefaultClient.(UpstreamBacked); ok && ub.IsUpstreamBacked() {
		return publicclient.DefaultClient
	}
	return WrapClient(legacyclient.DefaultClient)
}

// GatewayRegistry returns a public v6 registry backed by the current global
// defaults, auto-selecting the most efficient path.
func GatewayRegistry() publicregistry.Registry {
	return WrapRegistry(legacyregistry.DefaultRegistry)
}