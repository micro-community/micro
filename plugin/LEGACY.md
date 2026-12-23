# Legacy Plugin Modules

The nested modules under `plugin/` remain on published Micro v3 releases
(`github.com/micro-community/micro/plugin/*/v3`). They are **frozen** and
not migrated to Micro v6.

## Status

| Plugin | Module | Build | Notes |
|---|---|---|---|
| cockroach | `/v3` | ❌ unknown | May lack Go package; CockroachDB store driver |
| etcd | `/v3` | ❌ stale | API/import changes since v3 |
| minio | `/v3` | ❌ stale | S3-compatible blob store |
| mongo | — | ❌ | No go.mod; MongoDB store driver |
| nats | — | ❌ | No go.mod; NATS broker/transport |
| postgres | `/v3` | ❌ stale | PostgreSQL store driver |
| prometheus | `/v3` | ❌ stale | Metrics exporter |
| redis | — | ❌ stale | Redis broker/cache/store; blocklist previously verified |
| s3 | `/v3` | ❌ stale | AWS S3 blob store |

## Migration path

Legacy plugins can continue to be used with a separately installed
`micro/v3` binary. Plugins that have been verified to work with v6
will be upgraded individually, not as a batch.

Upgrading a plugin to v6 requires:
1. Updating `go.mod` module path to `/v6`.
2. Resolving API, import, and dependency changes.
3. Running plugin-specific tests against a v6 server.
4. Publishing a tagged release.

This directory is retained for reference and historical audit only.
Do not add new plugins here; new community extensions should live in
their own repositories with independent release cycles.