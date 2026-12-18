# go-micro v6 vertical-slice spike

Feasibility spike for borrowing a minimal go-micro v6 RPC closure into this
repository without taking a module dependency on `go-micro.dev/v6`.

- `upstream/` — 76 packages (271 non-test Go files) copied from
  `go-micro.dev/v6@v6.18.0`; only import paths were rewritten. See
  `upstream/PROVENANCE.md` and `upstream/LICENSE` for source and Apache-2.0
  attribution details.
- `slice_test.go` — starts a copied v6 server (memory registry, memory broker,
  HTTP transport) and performs a real unary RPC using the copied v6 client.
- `gateway_api_test.go` — puts the copied `gateway/api` HTTP gateway in front of
  that service using our own `HandlerRegistrar` adapter (upstream's CLI/template
  handlers are intentionally not copied).
- `mcp_test.go` — verifies the copied `gateway/mcp` JSON-RPC handler and
  `RegistryResolver`: `tools/list` discovers the live service as
  `greeter_Greeter_Hello` and `tools/call` invokes it over RPC; also checks the
  standalone `NewServer` catalog path.
- `a2a_test.go` — verifies the copied `gateway/a2a` embedded agent handler +
  A2A client: agent card discovery, JSON-RPC `message/send` and reply artifact.
- `web_test.go` — verifies the copied `web.Service` HTTP handler + registry
  registration and the SSE broadcaster (`connected` + broadcast event).
- `agent_test.go` — verifies the copied agent runtime with a mock provider
  registered via `model.Register` + a custom tool, and verifies `gateway/a2a`
  Gateway discovery from registry + `message/send` → `Agent.Chat` RPC bridge.
- This directory is a separate Go module on purpose, so the root module's
  build/vet/test commands do not include the spike.

Run:

```sh
cd spike/v6-slice
GOPROXY=off go test -v ./...
```
