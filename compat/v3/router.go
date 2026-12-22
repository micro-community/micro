package v3

import (
	"context"

	pb "github.com/micro-community/micro/v6/proto/router"
	legacyserver "github.com/micro-community/micro/v6/service/server"
)

// RegisterRouterHandler registers a public RouterHandler on a legacy server,
// including the server-streaming Watch endpoint.
func RegisterRouterHandler(s legacyserver.Server, hdlr pb.RouterHandler, opts ...legacyserver.HandlerOption) error {
	type router interface {
		Lookup(ctx context.Context, in *pb.LookupRequest, out *pb.LookupResponse) error
		Watch(ctx context.Context, stream legacyserver.Stream) error
	}
	type Router struct{ router }
	h := &routerCompatHandler{hdlr}
	return s.Handle(s.NewHandler(&Router{h}, opts...))
}

type routerCompatHandler struct{ pb.RouterHandler }

func (h *routerCompatHandler) Lookup(ctx context.Context, in *pb.LookupRequest, out *pb.LookupResponse) error {
	return h.RouterHandler.Lookup(ctx, in, out)
}
func (h *routerCompatHandler) Watch(ctx context.Context, stream legacyserver.Stream) error {
	req := new(pb.WatchRequest)
	if err := stream.Recv(req); err != nil {
		return err
	}
	return h.RouterHandler.Watch(ctx, req, &routerWatchStream{stream: stream})
}

type routerWatchStream struct{ stream legacyserver.Stream }

func (s *routerWatchStream) Context() context.Context    { return s.stream.Context() }
func (s *routerWatchStream) SendMsg(m interface{}) error { return s.stream.Send(m) }
func (s *routerWatchStream) RecvMsg(m interface{}) error { return s.stream.Recv(m) }
func (s *routerWatchStream) Close() error                { return s.stream.Close() }
func (s *routerWatchStream) Send(m *pb.Event) error      { return s.stream.Send(m) }
