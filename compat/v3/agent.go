package v3

import (
	"context"
	"fmt"

	agentpb "github.com/micro-community/micro/v6/agent/proto"
	legacyserver "github.com/micro-community/micro/v6/service/server"
)

// RegisterAgentHandler registers a public AgentHandler on a legacy server,
// including the server-streaming StreamChat endpoint.
func RegisterAgentHandler(s legacyserver.Server, hdlr agentpb.AgentHandler, opts ...legacyserver.HandlerOption) error {
	type agent interface {
		Chat(ctx context.Context, in *agentpb.ChatRequest, out *agentpb.ChatResponse) error
		StreamChat(ctx context.Context, stream legacyserver.Stream) error
	}
	type Agent struct{ agent }
	h := &agentCompatHandler{hdlr}
	return s.Handle(s.NewHandler(&Agent{h}, opts...))
}

type agentCompatHandler struct{ agentpb.AgentHandler }

func (h *agentCompatHandler) Chat(ctx context.Context, in *agentpb.ChatRequest, out *agentpb.ChatResponse) error {
	return h.AgentHandler.Chat(ctx, in, out)
}

func (h *agentCompatHandler) StreamChat(ctx context.Context, stream legacyserver.Stream) error {
	streamer, ok := h.AgentHandler.(interface {
		StreamChat(context.Context, agentpb.Agent_StreamChatStream) error
	})
	if !ok {
		return fmt.Errorf("agent: StreamChat unsupported")
	}
	return streamer.StreamChat(ctx, &agentStreamChatStream{stream: stream})
}

type agentStreamChatStream struct{ stream legacyserver.Stream }

func (s *agentStreamChatStream) Close() error                       { return s.stream.Close() }
func (s *agentStreamChatStream) Send(m *agentpb.ChatResponse) error { return s.stream.Send(m) }
func (s *agentStreamChatStream) Recv() (*agentpb.ChatRequest, error) {
	req := new(agentpb.ChatRequest)
	if err := s.stream.Recv(req); err != nil {
		return nil, err
	}
	return req, nil
}
