package v3

import (
	"context"

	pb "github.com/micro-community/micro/v3/proto/build"
	legacyserver "github.com/micro-community/micro/v3/service/server"
)

func RegisterBuildServiceHandler(s legacyserver.Server, hdlr pb.BuildHandler, opts ...legacyserver.HandlerOption) error {
	type build interface {
		Build(ctx context.Context, stream legacyserver.Stream) error
	}
	type Build struct{ build }
	h := &buildServiceCompatHandler{hdlr}
	return s.Handle(s.NewHandler(&Build{h}, opts...))
}

type buildServiceCompatHandler struct{ pb.BuildHandler }

func (h *buildServiceCompatHandler) Build(ctx context.Context, stream legacyserver.Stream) error {
	return h.BuildHandler.Build(ctx, &buildServiceBuildStream{stream: stream})
}

type buildServiceBuildStream struct{ stream legacyserver.Stream }

func (s *buildServiceBuildStream) Context() context.Context    { return s.stream.Context() }
func (s *buildServiceBuildStream) SendMsg(m interface{}) error { return s.stream.Send(m) }
func (s *buildServiceBuildStream) RecvMsg(m interface{}) error { return s.stream.Recv(m) }
func (s *buildServiceBuildStream) Close() error                { return s.stream.Close() }
func (s *buildServiceBuildStream) Send(m *pb.Result) error     { return s.stream.Send(m) }
func (s *buildServiceBuildStream) Recv() (*pb.BuildRequest, error) {
	req := new(pb.BuildRequest)
	if err := s.stream.Recv(req); err != nil {
		return nil, err
	}
	return req, nil
}
