package protorpc

import (
	"io"

	public "github.com/micro-community/micro/v3/codec/protorpc"
	"github.com/micro-community/micro/v3/util/codec"
)

type Request = public.Request
type Response = public.Response

var File_envelope_proto = public.File_codec_protorpc_envelope_proto

// NewCodec returns the legacy codec interface backed by the public implementation.
func NewCodec(rwc io.ReadWriteCloser) codec.Codec {
	return &codecAdapter{c: public.NewCodec(rwc)}
}

func ReadNetString(r io.Reader) ([]byte, error)            { return public.ReadNetString(r) }
func WriteNetString(w io.Writer, data []byte) (int, error) { return public.WriteNetString(w, data) }
