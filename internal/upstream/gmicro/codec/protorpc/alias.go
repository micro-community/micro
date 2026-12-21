package protorpc

import legacy "github.com/micro-community/micro/v3/util/codec/protorpc"

// Request and Response reuse the repository-owned protorpc model to avoid
// registering the same proto messages twice during the v6 migration.
type Request = legacy.Request
type Response = legacy.Response
