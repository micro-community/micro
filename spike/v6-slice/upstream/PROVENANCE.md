# Upstream provenance

This directory contains a functionally unmodified subset of **Go Micro v6**
copied for the v6 vertical-slice feasibility spike.

- Upstream repository: https://github.com/micro/go-micro
- Upstream module: `go-micro.dev/v6`
- Pinned version: `v6.18.0` (release date: 2026-11-23)
- Source artifact: Go module zip `go-micro.dev/v6@v6.18.0`
  - SHA-256: `c0db02c271db2dc45db6c5358a0321f2c93fbbfafb234f3b8b1185b5a3895a45`
- Retrieved: 2026-12-17
- Upstream license: Apache License 2.0 (copy included at `LICENSE`); upstream
  repository has no `NOTICE` file.
- Copyright: Go Micro authors and contributors.

## Copied packages (76 packages, 271 non-test Go files)

broker, client, codec, codec/bytes, codec/grpc, codec/json, codec/jsonrpc,
codec/proto, codec/protorpc, debug/log, debug/trace, errors, gateway/api, internal/network,
internal/util/addr, internal/util/backoff, internal/util/buf,
internal/util/mdns, internal/util/net, internal/util/pool,
internal/util/registry, internal/util/ring, internal/util/signal,
internal/util/socket, internal/util/tls, logger, metadata, registry,
registry/cache, selector, server, transport, transport/headers.

Added for the gateway/mcp slice: auth, cache, cmd, config, config/encoder,
config/encoder/json, config/loader, config/loader/memory, config/reader,
config/reader/json, config/source, config/source/file, debug/profile,
debug/profile/http, debug/profile/pprof, events, gateway/mcp, gateway/schema,
internal/util/http, model, service, service/profile, store, wrapper/x402.

Added for the gateway/a2a slice: gateway/a2a.

Added for the web slice (full transitive closure, because upstream web imports
the root micro package and therefore agent + model providers): root package
(`.`), agent, agent/proto, agent/run, model/anthropic, model/atlascloud,
model/gemini, model/groq, model/internal/catalog, model/internal/openaiapi,
model/litellm, model/minimax, model/mistral, model/ollama, model/openai,
model/openrouter, model/together, web.

## Modifications

1. Import paths were rewritten mechanically from `go-micro.dev/v6/...` to
   `github.com/micro-community/micro/v3/spike/v6-slice/upstream/...`.
2. Upstream `*_test.go` files were not copied.
3. No functional code changes were made (root package files were copied to
   the `upstream/` root directory; their imports were rewritten too).

Project license terms, including the `Required Notice` line in the repository
root `LICENSE`, continue to apply to this repository.
