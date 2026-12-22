package v3

import (
	"context"

	pb "github.com/micro-community/micro/v6/proto/runtime"
	legacyserver "github.com/micro-community/micro/v6/service/server"
)

func RegisterRuntimeHandler(s legacyserver.Server, hdlr pb.RuntimeHandler, opts ...legacyserver.HandlerOption) error {
	type runtime interface {
		Create(ctx context.Context, in *pb.CreateRequest, out *pb.CreateResponse) error
		Read(ctx context.Context, in *pb.ReadRequest, out *pb.ReadResponse) error
		Delete(ctx context.Context, in *pb.DeleteRequest, out *pb.DeleteResponse) error
		Update(ctx context.Context, in *pb.UpdateRequest, out *pb.UpdateResponse) error
		Logs(ctx context.Context, stream legacyserver.Stream) error
	}
	type Runtime struct{ runtime }
	h := &runtimeCompatHandler{hdlr}
	return s.Handle(s.NewHandler(&Runtime{h}, opts...))
}

type runtimeCompatHandler struct{ pb.RuntimeHandler }

func (h *runtimeCompatHandler) Create(ctx context.Context, in *pb.CreateRequest, out *pb.CreateResponse) error {
	return h.RuntimeHandler.Create(ctx, in, out)
}
func (h *runtimeCompatHandler) Read(ctx context.Context, in *pb.ReadRequest, out *pb.ReadResponse) error {
	return h.RuntimeHandler.Read(ctx, in, out)
}
func (h *runtimeCompatHandler) Delete(ctx context.Context, in *pb.DeleteRequest, out *pb.DeleteResponse) error {
	return h.RuntimeHandler.Delete(ctx, in, out)
}
func (h *runtimeCompatHandler) Update(ctx context.Context, in *pb.UpdateRequest, out *pb.UpdateResponse) error {
	return h.RuntimeHandler.Update(ctx, in, out)
}
func (h *runtimeCompatHandler) Logs(ctx context.Context, stream legacyserver.Stream) error {
	req := new(pb.LogsRequest)
	if err := stream.Recv(req); err != nil {
		return err
	}
	return h.RuntimeHandler.Logs(ctx, req, &runtimeLogsStream{stream: stream})
}

type runtimeLogsStream struct{ stream legacyserver.Stream }

func (s *runtimeLogsStream) Context() context.Context    { return s.stream.Context() }
func (s *runtimeLogsStream) SendMsg(m interface{}) error { return s.stream.Send(m) }
func (s *runtimeLogsStream) RecvMsg(m interface{}) error { return s.stream.Recv(m) }
func (s *runtimeLogsStream) Close() error                { return s.stream.Close() }
func (s *runtimeLogsStream) Send(m *pb.LogRecord) error  { return s.stream.Send(m) }

func RegisterSourceHandler(s legacyserver.Server, hdlr pb.SourceHandler, opts ...legacyserver.HandlerOption) error {
	type source interface {
		Upload(ctx context.Context, stream legacyserver.Stream) error
	}
	type Source struct{ source }
	h := &sourceCompatHandler{hdlr}
	return s.Handle(s.NewHandler(&Source{h}, opts...))
}

type sourceCompatHandler struct{ pb.SourceHandler }

func (h *sourceCompatHandler) Upload(ctx context.Context, stream legacyserver.Stream) error {
	return h.SourceHandler.Upload(ctx, &sourceUploadStream{stream: stream})
}

type sourceUploadStream struct{ stream legacyserver.Stream }

func (s *sourceUploadStream) Context() context.Context    { return s.stream.Context() }
func (s *sourceUploadStream) SendMsg(m interface{}) error { return s.stream.Send(m) }
func (s *sourceUploadStream) RecvMsg(m interface{}) error { return s.stream.Recv(m) }
func (s *sourceUploadStream) SendAndClose(m *pb.UploadResponse) error {
	if err := s.stream.Send(m); err != nil {
		return err
	}
	return s.stream.Close()
}
func (s *sourceUploadStream) Recv() (*pb.UploadRequest, error) {
	req := new(pb.UploadRequest)
	if err := s.stream.Recv(req); err != nil {
		return nil, err
	}
	return req, nil
}

func RegisterBuildHandler(s legacyserver.Server, hdlr pb.BuildHandler, opts ...legacyserver.HandlerOption) error {
	type build interface {
		Read(ctx context.Context, stream legacyserver.Stream) error
	}
	type Build struct{ build }
	h := &buildCompatHandler{hdlr}
	return s.Handle(s.NewHandler(&Build{h}, opts...))
}

type buildCompatHandler struct{ pb.BuildHandler }

func (h *buildCompatHandler) Read(ctx context.Context, stream legacyserver.Stream) error {
	req := new(pb.Service)
	if err := stream.Recv(req); err != nil {
		return err
	}
	return h.BuildHandler.Read(ctx, req, &buildReadStream{stream: stream})
}

type buildReadStream struct{ stream legacyserver.Stream }

func (s *buildReadStream) Context() context.Context           { return s.stream.Context() }
func (s *buildReadStream) SendMsg(m interface{}) error        { return s.stream.Send(m) }
func (s *buildReadStream) RecvMsg(m interface{}) error        { return s.stream.Recv(m) }
func (s *buildReadStream) Close() error                       { return s.stream.Close() }
func (s *buildReadStream) Send(m *pb.BuildReadResponse) error { return s.stream.Send(m) }
