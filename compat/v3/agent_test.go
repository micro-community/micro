package v3_test

import (
	"context"
	"testing"
	"time"

	agentpb "github.com/micro-community/micro/v6/agent/proto"
	"github.com/micro-community/micro/v6/client"
	compatv3 "github.com/micro-community/micro/v6/compat/v3"
	legacyclient "github.com/micro-community/micro/v6/service/client"
	legacymucpclient "github.com/micro-community/micro/v6/service/client/mucp"
	legacytransport "github.com/micro-community/micro/v6/service/network/transport/http"
	legacyserver "github.com/micro-community/micro/v6/service/server"
	legacymucp "github.com/micro-community/micro/v6/service/server/mucp"
)

type compatAgentStreamHandler struct{}

func (compatAgentStreamHandler) Chat(_ context.Context, req *agentpb.ChatRequest, rsp *agentpb.ChatResponse) error {
	rsp.Reply = "chat: " + req.Message
	return nil
}

func (compatAgentStreamHandler) StreamChat(_ context.Context, stream agentpb.Agent_StreamChatStream) error {
	req, err := stream.Recv()
	if err != nil {
		return err
	}
	if err := stream.Send(&agentpb.ChatResponse{Reply: "stream: " + req.Message}); err != nil {
		return err
	}
	time.Sleep(50 * time.Millisecond)
	return stream.Send(&agentpb.ChatResponse{Reply: "done"})
}

func TestAgentStreamingThroughCompat(t *testing.T) {
	legacy := legacymucp.NewServer(
		legacyserver.Name("compat-agent-stream"),
		legacyserver.Address("127.0.0.1:0"),
		legacyserver.Transport(legacytransport.NewTransport()),
	)
	if err := compatv3.RegisterAgentHandler(legacy, compatAgentStreamHandler{}); err != nil {
		t.Fatal(err)
	}
	if err := legacy.Start(); err != nil {
		t.Fatal(err)
	}
	defer legacy.Stop()

	legacyClient := legacymucpclient.NewClient(legacyclient.ContentType("application/json"))
	service := agentpb.NewAgentService("compat-agent-stream", compatv3.WrapClient(legacyClient))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	address := client.WithAddress(legacy.Options().Address)
	response, err := service.Chat(ctx, &agentpb.ChatRequest{Message: "ping"}, address)
	if err != nil || response.Reply != "chat: ping" {
		t.Fatalf("chat = %+v, %v", response, err)
	}
	stream, err := service.StreamChat(ctx, &agentpb.ChatRequest{Message: "ping"}, address)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	for i, want := range []string{"stream: ping", "done"} {
		response, err := stream.Recv()
		if err != nil || response.Reply != want {
			t.Fatalf("stream %d = %+v, %v", i, response, err)
		}
	}
}
