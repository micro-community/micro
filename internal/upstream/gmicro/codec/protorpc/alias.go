package protorpc

import public "github.com/micro-community/micro/v3/codec/protorpc"

// Request and Response reuse the public protorpc model to avoid
// registering the same proto messages twice during the v6 migration.
type Request = public.Request
type Response = public.Response
