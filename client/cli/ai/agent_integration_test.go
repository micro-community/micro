package ai

import (
	"bytes"
	"context"
	"net/http/httptest"
	"testing"
	"time"

	agentpb "github.com/micro-community/micro/v6/agent/proto"
	publicclient "github.com/micro-community/micro/v6/client"
	compatv3 "github.com/micro-community/micro/v6/compat/v3"
	"github.com/micro-community/micro/v6/gateway/a2a"
	legacyclient "github.com/micro-community/micro/v6/service/client"
	legacymucpclient "github.com/micro-community/micro/v6/service/client/mucp"
	legacytransport "github.com/micro-community/micro/v6/service/network/transport/http"
	legacyregistry "github.com/micro-community/micro/v6/service/registry/memory"
	legacyserver "github.com/micro-community/micro/v6/service/server"
	legacymucp "github.com/micro-community/micro/v6/service/server/mucp"
)

type cliAgentHandler struct{}

func (cliAgentHandler) Chat(_ context.Context, req *agentpb.ChatRequest, rsp *agentpb.ChatResponse) error {
	rsp.Reply = "pong: " + req.Message
	rsp.Agent = "legacy-agent"
	rsp.RunId = "run-1"
	return nil
}

func (cliAgentHandler) StreamChat(_ context.Context, stream agentpb.Agent_StreamChatStream) error {
	req, err := stream.Recv()
	if err != nil {
		return err
	}
	if err := stream.Send(&agentpb.ChatResponse{Reply: "pong: "}); err != nil {
		return err
	}
	time.Sleep(20 * time.Millisecond)
	return stream.Send(&agentpb.ChatResponse{Reply: req.Message})
}

func TestAgentListAndChatThroughLegacyServices(t *testing.T) {
	reg := legacyregistry.NewRegistry()
	legacy := legacymucp.NewServer(
		legacyserver.Name("legacy-agent"),
		legacyserver.Address("127.0.0.1:0"),
		legacyserver.Registry(reg),
		legacyserver.Metadata(map[string]string{"type": "agent", "services": "task, project"}),
		legacyserver.Transport(legacytransport.NewTransport()),
	)
	if err := compatv3.RegisterAgentHandler(legacy, cliAgentHandler{}); err != nil {
		t.Fatal(err)
	}
	if err := legacy.Start(); err != nil {
		t.Fatal(err)
	}
	defer legacy.Stop()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for {
		agents, err := listRegisteredAgents(compatv3.WrapRegistry(reg))
		if err != nil {
			t.Fatal(err)
		}
		if len(agents) == 1 && len(agents[0].Nodes) > 0 {
			if agents[0].Name != "legacy-agent" || len(agents[0].Skills) != 2 {
				t.Fatalf("agent summary = %+v", agents[0])
			}
			break
		}
		if ctx.Err() != nil {
			t.Fatal("agent not discovered")
		}
		time.Sleep(10 * time.Millisecond)
	}

	legacyRPC := legacymucpclient.NewClient(
		legacyclient.ContentType("application/json"),
		legacyclient.Registry(reg),
	)
	service := agentpb.NewAgentService("legacy-agent", compatv3.WrapClient(legacyRPC))
	response, err := service.Chat(ctx, &agentpb.ChatRequest{Message: "ping"}, publicclient.WithServiceToken())
	if err != nil {
		t.Fatal(err)
	}
	if response.Reply != "pong: ping" || response.Agent != "legacy-agent" || response.RunId != "run-1" {
		t.Fatalf("chat response = %+v", response)
	}

	gateway := httptest.NewServer(a2a.New(a2a.Options{
		Registry: compatv3.WrapRegistry(reg),
		Client:   jsonGatewayClient{Client: compatv3.WrapClient(legacyRPC)},
		BaseURL:  "http://legacy-a2a",
	}).Handler())
	defer gateway.Close()
	task, err := a2a.NewClient(gateway.URL+"/agents/legacy-agent").SendMessage(ctx, a2a.Message{
		Role: "user", Kind: "message", MessageID: "a2a-1", Parts: []a2a.Part{{Kind: "text", Text: "a2a"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if task.Status.State != "completed" || len(task.Artifacts) == 0 || task.Artifacts[0].Parts[0].Text != "pong: a2a" {
		t.Fatalf("A2A task = %+v", task)
	}

	var streamed bytes.Buffer
	if err := streamAgentChat(ctx, service, &agentpb.ChatRequest{Message: "stream"}, &streamed, publicclient.WithServiceToken()); err != nil {
		t.Fatal(err)
	}
	if streamed.String() != "pong: stream" {
		t.Fatalf("streamed reply = %q", streamed.String())
	}
}
