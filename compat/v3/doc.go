// Package v3 is the single entry point for supported legacy v3 compatibility.
//
// The package adapts in-tree legacy client, server and registry infrastructure
// to the public v6 API. It has no init-time side effects: importing it does not
// replace defaults, start servers or override explicit configuration. Call the
// wrappers explicitly at the composition boundary:
//
//	cli := compatv3.WrapClient(legacyclient.DefaultClient)
//	reg := compatv3.WrapRegistry(legacyregistry.DefaultRegistry)
//
// Register generated public handlers on a legacy server with WrapServer for
// unary-only services or the service-specific Register functions for streams.
//
// Supported behavior is covered by the package tests:
//   - Unary generated clients and handlers, metadata and service-token mapping.
//   - Server streaming for Registry.Watch, Router.Watch, Broker.Subscribe,
//     Events.Consume, Store.List, BlobStore.Read, Runtime.Logs, Runtime Build.Read
//     and Agent.StreamChat.
//   - Client streaming for BlobStore.Write and Runtime Source.Upload.
//   - Bidirectional streaming for proto/build Build.
//   - Raw JSON codec/bytes frames and legacy endpoint canonicalization.
//
// Call options inherit legacy defaults when their public value is zero. Nonzero
// addresses, retries and timeouts override them; WithServiceToken maps to the
// legacy auth-token option.
//
// This package does not promise arbitrary internal or experimental API
// compatibility, generic streaming adaptation, or transparent type interchange
// with the separately released github.com/micro-community/micro/v3 module.
package v3
