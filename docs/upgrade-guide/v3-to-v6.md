---
title: V3 to V6 Upgrade Guide
keywords: micro
tags: [micro]
sidebar: home_sidebar
permalink: /v3-to-v6-upgrade-guide
summary: Upgrading your project from Micro v3 to Micro v6
---

# Upgrading your project from Micro v3 to Micro v6

> Preview release preparation for `v6.0.0-alpha.1`. Code has been pushed to
> `master`; tagging and publishing remain pending.

## Module path and upstream dependency

The root Go module is now:

```text
github.com/micro-community/micro/v6
```

Micro v6 **directly depends on `go-micro.dev/v6 v6.18.0`** (no fork, no replace).
Public facade packages such as `client`, `server`, `registry`, `codec`, `transport`,
`agent`, `model`, `gateway/*`, `web` etc. are thin aliases to the corresponding
`go-micro.dev/v6` types. You can use either path:

```go
import (
    "github.com/micro-community/micro/v6/client"
    // equivalent to:
    // "go-micro.dev/v6/client"
)
```

After the preview is published, update your module requirement and imports:

```sh
go get github.com/micro-community/micro/v6@v6.0.0-alpha.1
```

Projects that must remain on the old API can continue using an already published
Micro v3 release. Do not mix `/v3` and `/v6` imports casually: similarly named
types from different module paths are distinct Go types.

## Generated protobuf code

Update proto `go_package` options to the `/v6` path and regenerate Go, gRPC and Micro bindings with matching generator versions. The repository preview used protoc 3.21.12, protoc-gen-go 1.36.12, protoc-gen-go-grpc 1.2.0 and the in-tree protoc-gen-micro.

Check both client and server registration points, especially streaming methods and client-streaming `CloseSend` behavior.

## Legacy compatibility

Use the single compatibility entry point for supported in-tree legacy infrastructure:

```go
import (
    compatv3 "github.com/micro-community/micro/v6/compat/v3"
)

cli := compatv3.WrapClient(legacyclient.DefaultClient)
reg := compatv3.WrapRegistry(legacyregistry.DefaultRegistry)
```

### Opt-in to upstream defaults (Batch 2)

To switch legacy `service/client.DefaultClient` and `service/server.DefaultServer`
to upstream `go-micro.dev/v6` implementations at startup:

```go
import compatv3 "github.com/micro-community/micro/v6/compat/v3"

func main() {
    compatv3.UseUpstreamDefaults()
    // ... service/client.DefaultClient now routed through upstream
}
```

### AI gateway adaptive wiring (Batch 3)

For MCP/A2A/API gateway wiring, use `GatewayClient()` and `GatewayRegistry()`
which auto-detect whether upstream defaults are active and avoid double-wrapping:

```go
import compatv3 "github.com/micro-community/micro/v6/compat/v3"

func main() {
    compatv3.UseUpstreamDefaults()
    // GatewayClient() returns upstream DefaultClient directly
    cli := compatv3.GatewayClient()
    reg := compatv3.GatewayRegistry()
    // ... use cli/reg with MCP/A2A/API gateway options
}
```

The package has no init-time side effects and does not replace configured defaults.
Unary services can use explicit wrappers; streaming services must use the
service-specific registration functions. See the package documentation and support
matrix for exact coverage.

Compatibility does not mean transparent Go type interchange with the separately
released Micro v3 module, arbitrary internal APIs or unlisted streaming combinations.

## AI and gateway commands

The preview includes:

```sh
micro mcp
micro a2a
micro api
micro agent list
micro agent ask <name> <message>
micro agent stream <name> <message>
```

MCP, A2A, API and Agent commands reuse configured legacy registry/client infrastructure through the compatibility package.

## Frozen platform services and nested plugins

The legacy `service/*`, runtime, network and proxy packages are deprecated and
frozen for new features. They remain available for existing CLI compatibility.

Legacy nested plugin modules remain on published Micro v3 versions (see
`plugin/LEGACY.md`). They are not migrated to v6 by the root module change.
Plugins will be upgraded individually after independent verification.

`compat/v5` provides limited adapter coverage for original `micro/micro/v5`
Registry, unary client/server, raw Frame and Registry.Watch streaming.
v4 is not covered.

## Verification boundaries

The root module has passed build, vet and 86 test packages, module verification,
facade symbol checks and type-identity assertions. Key verification details:

- **Upstream**: `go-micro.dev/v6 v6.18.0` direct dependency, no replace.
- **Errors/protorpc/codec**: Single authoritative proto types, no duplicate registration.
- **compat/v3**: Explicit Frame/codec conversion; server/client adaptive wrapping.
- **AI CLI**: MCP/A2A/API/Agent gateway tests pass with both legacy and upstream defaults.

The following boundaries apply to this preview:

- dep-test compiles after its independent modernization fix.
- Only redis/blocklist passed the legacy plugin trial. Other plugins retain their own compile, API and dependency issues; they are not claimed as v6-ready.
- A baseline multi-process `micro server` deployment passed MCP/API/A2A/Agent RPC verification through network proxy 8443. The legacy global-flag forwarding issue and default 8081 proxy issue remain known limitations.
- Live external model provider calls were not executed; only opt-in gated tests are provided.

The local scan reports six Go standard library vulnerabilities in Go 1.27.4, fixed in Go 1.27.5. Use Go 1.27.5 or later for release builds when available.

## Rollback

Reverting the module requirement and imports to the previously published Micro v3 release is the rollback path for applications that do not need v6. Compatibility adapters are additive; there is no automatic init-time migration to undo.
