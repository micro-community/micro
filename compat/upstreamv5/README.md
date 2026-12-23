# Original upstream v5 compatibility

`compat/upstreamv5` is an opt-in compatibility module for the original `github.com/micro/micro/v5` platform. It is separate from the community fork's `compat/v3` and uses the real released `v5.0.0` module. The root `go.mod` has no original-upstream dependency.

## Supported matrix

The following capabilities have explicit adapters and local end-to-end tests using the original v5 gRPC client/server.

| Area | Supported behavior | Verification |
|---|---|---|
| Registry | GetService, Register, Deregister, ListServices, Watch | Round trip, nested values, canonical endpoints, two Watch results |
| Router | Lookup, Watch | Original v5 gRPC Watch |
| Broker | Publish, Subscribe | Original v5 gRPC Publish and two Subscribe messages |
| Events | Stream.Publish, Stream.Consume, Store unary | Original v5 gRPC Publish/Consume and unary Store |
| Store | Read, Write, Delete, List, Databases, Tables | Original v5 gRPC, including server-streaming List |
| BlobStore | Read, Write, Delete, List | Server-streaming Read and client-streaming Write with CloseSend |
| Runtime | Create, Read, Delete, Update, Logs | Original v5 gRPC Logs stream |
| Runtime Build | Read | Original v5 gRPC Build.Read stream |
| Runtime Source | Upload | Client-streaming Upload and CloseAndRecv |
| proto/build | Build | Bidirectional Send/Recv and CloseAndRecv |
| Agent | Chat, StreamChat | Original v5 gRPC unary and two streaming responses |
| Raw JSON | `codec/bytes.Frame` request/response/stream | Original v5 gRPC raw frame call |
| Network options | `WithNetwork`, `WithCallNetwork` | Init and per-call mapping tests |
| Other call options | Address, retries, request/dial/stream timeout, ServiceToken | Nonzero mapping and zero-value inheritance tests |

## Explicit boundaries

- Original v4 is not covered.
- The released original v5 module does not contain `service/client/mucp`, `service/server/mucp` or `service/network/transport/http`. Tests therefore use the real included gRPC implementation; mucp support is not claimed.
- Only the streaming methods listed above are adapted. There is no generic promise for other streaming methods.
- `WithNetwork` and `WithCallNetwork` are compatibility-specific options because the public v6 client has no direct Network field. They do not change the public API.
- Public options that have no original v5 counterpart, including response cache controls and connection-close controls, are not silently claimed as supported.
- Client-streaming tests wait briefly between chunks to avoid treating asynchronous stream startup as a dropped first frame. This does not claim elimination of all timing races.
- Network tests verify option mapping, not connectivity to an external cluster. No production service, live model provider or external account is used.
- `Options()` preserves a nil or existing context correctly; default Network is only added when configured.
