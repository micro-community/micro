package v3

import (
	"context"

	pb "github.com/micro-community/micro/v3/proto/broker"
	legacyserver "github.com/micro-community/micro/v3/service/server"
)

// RegisterBrokerHandler registers a public BrokerHandler on a legacy server,
// including the server-streaming Subscribe endpoint.
func RegisterBrokerHandler(s legacyserver.Server, hdlr pb.BrokerHandler, opts ...legacyserver.HandlerOption) error {
	type broker interface {
		Publish(ctx context.Context, in *pb.PublishRequest, out *pb.Empty) error
		Subscribe(ctx context.Context, stream legacyserver.Stream) error
	}
	type Broker struct{ broker }
	h := &brokerCompatHandler{hdlr}
	return s.Handle(s.NewHandler(&Broker{h}, opts...))
}

type brokerCompatHandler struct{ pb.BrokerHandler }

func (h *brokerCompatHandler) Publish(ctx context.Context, in *pb.PublishRequest, out *pb.Empty) error {
	return h.BrokerHandler.Publish(ctx, in, out)
}
func (h *brokerCompatHandler) Subscribe(ctx context.Context, stream legacyserver.Stream) error {
	req := new(pb.SubscribeRequest)
	if err := stream.Recv(req); err != nil {
		return err
	}
	return h.BrokerHandler.Subscribe(ctx, req, &brokerSubscribeStream{stream: stream})
}

type brokerSubscribeStream struct{ stream legacyserver.Stream }

func (s *brokerSubscribeStream) Context() context.Context    { return s.stream.Context() }
func (s *brokerSubscribeStream) SendMsg(m interface{}) error { return s.stream.Send(m) }
func (s *brokerSubscribeStream) RecvMsg(m interface{}) error { return s.stream.Recv(m) }
func (s *brokerSubscribeStream) Close() error                { return s.stream.Close() }
func (s *brokerSubscribeStream) Send(m *pb.Message) error    { return s.stream.Send(m) }
