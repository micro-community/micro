package protorpc

import (
	publiccodec "github.com/micro-community/micro/v6/codec"
	legacycodec "github.com/micro-community/micro/v6/util/codec"
)

type codecAdapter struct{ c publiccodec.Codec }

func toPublicMessage(m *legacycodec.Message) *publiccodec.Message {
	if m == nil {
		return nil
	}
	return &publiccodec.Message{
		Id: m.Id, Type: publiccodec.MessageType(m.Type), Target: m.Target, Method: m.Method,
		Endpoint: m.Endpoint, Error: m.Error, Header: m.Header, Body: m.Body,
	}
}

func fromPublicMessage(m *publiccodec.Message) *legacycodec.Message {
	if m == nil {
		return nil
	}
	return &legacycodec.Message{
		Id: m.Id, Type: legacycodec.MessageType(m.Type), Target: m.Target, Method: m.Method,
		Endpoint: m.Endpoint, Error: m.Error, Header: m.Header, Body: m.Body,
	}
}

func (a *codecAdapter) ReadHeader(m *legacycodec.Message, t legacycodec.MessageType) error {
	pm := toPublicMessage(m)
	if err := a.c.ReadHeader(pm, publiccodec.MessageType(t)); err != nil {
		return err
	}
	*m = *fromPublicMessage(pm)
	return nil
}
func (a *codecAdapter) ReadBody(b interface{}) error { return a.c.ReadBody(b) }
func (a *codecAdapter) Write(m *legacycodec.Message, b interface{}) error {
	return a.c.Write(toPublicMessage(m), b)
}
func (a *codecAdapter) Close() error   { return a.c.Close() }
func (a *codecAdapter) String() string { return a.c.String() }
