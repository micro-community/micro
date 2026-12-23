// Package bytes provides the upstream raw-bytes codec aliases.
package bytes

import upstream "go-micro.dev/v6/codec/bytes"

type Codec = upstream.Codec
type Frame = upstream.Frame

var NewCodec = upstream.NewCodec
