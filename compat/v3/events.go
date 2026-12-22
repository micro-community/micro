package v3

import (
	"context"

	pb "github.com/micro-community/micro/v6/proto/events"
	legacyserver "github.com/micro-community/micro/v6/service/server"
)

// RegisterStreamHandler registers a public events StreamHandler on a legacy
// server, including the Consume server-streaming endpoint.
func RegisterStreamHandler(s legacyserver.Server, hdlr pb.StreamHandler, opts ...legacyserver.HandlerOption) error {
	type stream interface {
		Publish(ctx context.Context, in *pb.PublishRequest, out *pb.PublishResponse) error
		Consume(ctx context.Context, stream legacyserver.Stream) error
	}
	type Stream struct{ stream }
	h := &streamCompatHandler{hdlr}
	return s.Handle(s.NewHandler(&Stream{h}, opts...))
}

type streamCompatHandler struct{ pb.StreamHandler }

func (h *streamCompatHandler) Publish(ctx context.Context, in *pb.PublishRequest, out *pb.PublishResponse) error {
	return h.StreamHandler.Publish(ctx, in, out)
}
func (h *streamCompatHandler) Consume(ctx context.Context, stream legacyserver.Stream) error {
	req := new(pb.ConsumeRequest)
	if err := stream.Recv(req); err != nil {
		return err
	}
	return h.StreamHandler.Consume(ctx, req, &eventsConsumeStream{stream: stream})
}

type eventsConsumeStream struct{ stream legacyserver.Stream }

func (s *eventsConsumeStream) Context() context.Context    { return s.stream.Context() }
func (s *eventsConsumeStream) SendMsg(m interface{}) error { return s.stream.Send(m) }
func (s *eventsConsumeStream) RecvMsg(m interface{}) error { return s.stream.Recv(m) }
func (s *eventsConsumeStream) Close() error                { return s.stream.Close() }
func (s *eventsConsumeStream) Send(m *pb.Event) error      { return s.stream.Send(m) }
