package v3

import (
	"context"

	pb "github.com/micro-community/micro/v3/proto/registry"
	legacyserver "github.com/micro-community/micro/v3/service/server"
)

// RegisterRegistryHandler registers a public v6 RegistryHandler on a legacy
// v3 server, including the server-streaming Watch endpoint.
func RegisterRegistryHandler(s legacyserver.Server, hdlr pb.RegistryHandler, opts ...legacyserver.HandlerOption) error {
	type registry interface {
		GetService(ctx context.Context, in *pb.GetRequest, out *pb.GetResponse) error
		Register(ctx context.Context, in *pb.Service, out *pb.EmptyResponse) error
		Deregister(ctx context.Context, in *pb.Service, out *pb.EmptyResponse) error
		ListServices(ctx context.Context, in *pb.ListRequest, out *pb.ListResponse) error
		Watch(ctx context.Context, stream legacyserver.Stream) error
	}
	type Registry struct{ registry }
	h := &registryCompatHandler{hdlr}
	return s.Handle(s.NewHandler(&Registry{h}, opts...))
}

type registryCompatHandler struct{ pb.RegistryHandler }

func (h *registryCompatHandler) GetService(ctx context.Context, in *pb.GetRequest, out *pb.GetResponse) error {
	return h.RegistryHandler.GetService(ctx, in, out)
}
func (h *registryCompatHandler) Register(ctx context.Context, in *pb.Service, out *pb.EmptyResponse) error {
	return h.RegistryHandler.Register(ctx, in, out)
}
func (h *registryCompatHandler) Deregister(ctx context.Context, in *pb.Service, out *pb.EmptyResponse) error {
	return h.RegistryHandler.Deregister(ctx, in, out)
}
func (h *registryCompatHandler) ListServices(ctx context.Context, in *pb.ListRequest, out *pb.ListResponse) error {
	return h.RegistryHandler.ListServices(ctx, in, out)
}
func (h *registryCompatHandler) Watch(ctx context.Context, stream legacyserver.Stream) error {
	req := new(pb.WatchRequest)
	if err := stream.Recv(req); err != nil {
		return err
	}
	return h.RegistryHandler.Watch(ctx, req, &registryWatchStream{stream: stream})
}

type registryWatchStream struct{ stream legacyserver.Stream }

func (s *registryWatchStream) Context() context.Context    { return s.stream.Context() }
func (s *registryWatchStream) SendMsg(m interface{}) error { return s.stream.Send(m) }
func (s *registryWatchStream) RecvMsg(m interface{}) error { return s.stream.Recv(m) }
func (s *registryWatchStream) Close() error                { return s.stream.Close() }
func (s *registryWatchStream) Send(m *pb.Result) error     { return s.stream.Send(m) }
