package protorpc

import (
	upstream "go-micro.dev/v6/codec/protorpc"
	"google.golang.org/protobuf/reflect/protoregistry"
)

type Request = upstream.Request
type Response = upstream.Response

var File_codec_protorpc_envelope_proto, _ = protoregistry.GlobalFiles.FindFileByPath("codec/protorpc/envelope.proto")
