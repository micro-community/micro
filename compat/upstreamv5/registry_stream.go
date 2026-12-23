package upstreamv5

import (
	"context"

	pb "github.com/micro-community/micro/v6/proto/registry"
	upstreamserver "github.com/micro/micro/v5/service/server"
)

// RegisterRegistryHandler registers a public RegistryHandler on an original
// upstream v5 server, including the server-streaming Watch endpoint.
func RegisterRegistryHandler(s upstreamserver.Server, hdlr pb.RegistryHandler, opts ...upstreamserver.HandlerOption) error {
	type registry interface {
		GetService(ctx context.Context, in *pb.GetRequest, out *pb.GetResponse) error
		Register(ctx context.Context, in *pb.Service, out *pb.EmptyResponse) error
		Deregister(ctx context.Context, in *pb.Service, out *pb.EmptyResponse) error
		ListServices(ctx context.Context, in *pb.ListRequest, out *pb.ListResponse) error
		Watch(ctx context.Context, stream upstreamserver.Stream) error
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
func (h *registryCompatHandler) Watch(ctx context.Context, stream upstreamserver.Stream) error {
	req := new(pb.WatchRequest)
	if err := stream.Recv(req); err != nil {
		return err
	}
	return h.RegistryHandler.Watch(ctx, req, &registryWatchStream{stream: stream})
}

type registryWatchStream struct{ stream upstreamserver.Stream }

func (s *registryWatchStream) Context() context.Context    { return s.stream.Context() }
func (s *registryWatchStream) SendMsg(m interface{}) error { return s.stream.Send(m) }
func (s *registryWatchStream) RecvMsg(m interface{}) error { return s.stream.Recv(m) }
func (s *registryWatchStream) Close() error                { return s.stream.Close() }
func (s *registryWatchStream) Send(m *pb.Result) error     { return s.stream.Send(m) }
