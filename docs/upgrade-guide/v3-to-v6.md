---
title: V3 to V6 Upgrade Guide
keywords: micro
tags: [micro]
sidebar: home_sidebar
permalink: /v3-to-v6-upgrade-guide
summary: Upgrading your project from Micro v3 to Micro v6
---

# Upgrading your project from Micro v3 to Micro v6

> Preview release preparation for `v6.0.0-alpha.1`. This version has not been pushed, tagged or published yet.

## Module path

The root Go module is now:

```text
github.com/micro-community/micro/v6
```

After the preview is published, update your module requirement and imports:

```sh
go get github.com/micro-community/micro/v6@v6.0.0-alpha.1
```

Projects that must remain on the old API can continue using an already published Micro v3 release. Do not mix `/v3` and `/v6` imports casually: similarly named types from different module paths are distinct Go types.

## Generated protobuf code

Update proto `go_package` options to the `/v6` path and regenerate Go, gRPC and Micro bindings with matching generator versions. The repository preview used protoc 3.21.12, protoc-gen-go 1.36.12, protoc-gen-go-grpc 1.2.0 and the in-tree protoc-gen-micro.

Check both client and server registration points, especially streaming methods and client-streaming `CloseSend` behavior.

## Legacy compatibility

Use the single compatibility entry point for supported in-tree legacy infrastructure:

```go
import (
    compatv3 "github.com/micro-community/micro/v6/compat/v3"
    legacyclient "github.com/micro-community/micro/v6/service/client"
    legacyregistry "github.com/micro-community/micro/v6/service/registry"
)

cli := compatv3.WrapClient(legacyclient.DefaultClient)
reg := compatv3.WrapRegistry(legacyregistry.DefaultRegistry)
```

The package has no init-time side effects and does not replace configured defaults. Unary services can use explicit wrappers; streaming services must use the service-specific registration functions. See the package documentation and support matrix for exact coverage.

Compatibility does not mean transparent Go type interchange with the separately released Micro v3 module, arbitrary internal APIs or unlisted streaming combinations.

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

The legacy `service`, runtime, network and proxy packages are deprecated and frozen for new features. They remain available for existing CLI compatibility.

Legacy nested plugin modules remain on published Micro v3 versions. They are not migrated to v6 by the root module change, and their independent builds are still pending verification. The dep-test fixture is also retained as an independent legacy module.

## Verification boundaries

The root module has passed build, vet and 86 test packages, module verification, upstream snapshot checks and full proto regeneration.

The following boundaries apply to this preview:

- dep-test compiles after its independent modernization fix.
- Only redis/blocklist passed the legacy plugin trial. Other plugins retain their own compile, API and dependency issues; they are not claimed as v6-ready.
- A baseline multi-process `micro server` deployment passed MCP/API/A2A/Agent RPC verification through network proxy 8443. The legacy global-flag forwarding issue and default 8081 proxy issue remain known limitations.
- Live external model provider calls were not executed; only opt-in gated tests are provided.

The local scan reports six Go standard library vulnerabilities in Go 1.27.4, fixed in Go 1.27.5. Use Go 1.27.5 or later for release builds when available.

## Rollback

Reverting the module requirement and imports to the previously published Micro v3 release is the rollback path for applications that do not need v6. Compatibility adapters are additive; there is no automatic init-time migration to undo.
