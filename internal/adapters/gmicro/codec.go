package gmicro

import (
	"io"

	"github.com/micro-community/micro/v6/internal/upstream/gmicro/codec"
	mycodec "github.com/micro-community/micro/v6/util/codec"
)

func toV6Message(m *mycodec.Message) *codec.Message {
	if m == nil {
		return nil
	}
	return &codec.Message{
		Id: m.Id, Type: codec.MessageType(m.Type), Target: m.Target, Method: m.Method,
		Endpoint: m.Endpoint, Error: m.Error, Header: m.Header, Body: m.Body,
	}
}

func fromV6Message(m *codec.Message) *mycodec.Message {
	if m == nil {
		return nil
	}
	return &mycodec.Message{
		Id: m.Id, Type: mycodec.MessageType(m.Type), Target: m.Target, Method: m.Method,
		Endpoint: m.Endpoint, Error: m.Error, Header: m.Header, Body: m.Body,
	}
}

// codecAdapter adapts a public codec to the upstream v6 codec interface.
type codecAdapter struct{ c mycodec.Codec }

func wrapCodec(c mycodec.Codec) codec.Codec { return &codecAdapter{c: c} }

func (a *codecAdapter) ReadHeader(m *codec.Message, t codec.MessageType) error {
	return a.c.ReadHeader(fromV6Message(m), mycodec.MessageType(t))
}
func (a *codecAdapter) ReadBody(b interface{}) error { return a.c.ReadBody(b) }
func (a *codecAdapter) Write(m *codec.Message, b interface{}) error {
	return a.c.Write(fromV6Message(m), b)
}
func (a *codecAdapter) Close() error   { return a.c.Close() }
func (a *codecAdapter) String() string { return a.c.String() }

// codecReader adapts an upstream v6 reader for the public interface.
type codecReader struct{ r codec.Reader }

func (r codecReader) ReadHeader(m *mycodec.Message, t mycodec.MessageType) error {
	return r.r.ReadHeader(toV6Message(m), codec.MessageType(t))
}
func (r codecReader) ReadBody(b interface{}) error { return r.r.ReadBody(b) }

// codecWriter adapts an upstream v6 writer for the public interface.
type codecWriter struct{ w codec.Writer }

func (w codecWriter) Write(m *mycodec.Message, b interface{}) error {
	return w.w.Write(toV6Message(m), b)
}

func wrapCodecFactory(fn mycodec.NewCodec) codec.NewCodec {
	return func(rw io.ReadWriteCloser) codec.Codec { return wrapCodec(fn(rw)) }
}
