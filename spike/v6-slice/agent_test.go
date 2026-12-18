package v6slice_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/micro-community/micro/v3/spike/v6-slice/upstream/agent"
	agentpb "github.com/micro-community/micro/v3/spike/v6-slice/upstream/agent/proto"
	"github.com/micro-community/micro/v3/spike/v6-slice/upstream/client"
	gatewaya2a "github.com/micro-community/micro/v3/spike/v6-slice/upstream/gateway/a2a"
	"github.com/micro-community/micro/v3/spike/v6-slice/upstream/model"
	"github.com/micro-community/micro/v3/spike/v6-slice/upstream/registry"
	"github.com/micro-community/micro/v3/spike/v6-slice/upstream/selector"
	"github.com/micro-community/micro/v3/spike/v6-slice/upstream/server"
	"github.com/micro-community/micro/v3/spike/v6-slice/upstream/store"
)

type sliceMockModel struct {
	opts         model.Options
	calls        int
	offeredTool  bool
	toolResult   string
	toolExecuted bool
}

func (m *sliceMockModel) Init(opts ...model.Option) error {
	for _, o := range opts {
		o(&m.opts)
	}
	return nil
}
func (m *sliceMockModel) Options() model.Options { return m.opts }
func (m *sliceMockModel) Generate(ctx context.Context, req *model.Request, _ ...model.GenerateOption) (*model.Response, error) {
	m.calls++
	for _, tl := range req.Tools {
		if tl.Name == "greet_tool" {
			m.offeredTool = true
		}
	}
	if m.calls == 1 {
		if m.opts.ToolHandler == nil {
			return nil, errors.New("mock model has no tool handler")
		}
		res := m.opts.ToolHandler(ctx, model.ToolCall{
			ID:    "call-1",
			Name:  "greet_tool",
			Input: map[string]any{"name": "world"},
		})
		m.toolResult = res.Content
		m.toolExecuted = true
		return &model.Response{Answer: "final answer: " + res.Content}, nil
	}
	return &model.Response{Reply: "unexpected second model call"}, nil
}
func (m *sliceMockModel) Stream(ctx context.Context, req *model.Request, _ ...model.GenerateOption) (model.Stream, error) {
	return nil, model.ErrStreamingUnsupported
}
func (m *sliceMockModel) String() string { return "slice-mock" }

// TestAgentSlice verifies the copied agent runtime end-to-end with a mock
// model provider registered via model.Register and a custom tool.
func TestAgentSlice(t *testing.T) {
	var mock *sliceMockModel
	model.Register("slice-mock", func(opts ...model.Option) model.Model {
		m := &sliceMockModel{}
		_ = m.Init(opts...)
		mock = m
		return m
	})

	var toolInput map[string]any
	toolCalled := false
	ag := agent.New(
		agent.Name("slice-agent"),
		agent.Provider("slice-mock"),
		agent.Prompt("You are a slice test agent."),
		agent.WithRegistry(registry.NewMemoryRegistry()),
		agent.WithStore(store.NewMemoryStore()),
		agent.WithTool("greet_tool", "Greets a name",
			map[string]any{
				"type": "object",
				"properties": map[string]any{
					"name": map[string]any{"type": "string"},
				},
			},
			func(ctx context.Context, input map[string]any) (string, error) {
				toolCalled = true
				toolInput = input
				return fmt.Sprintf("hello %v", input["name"]), nil
			}),
	)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	resp, err := ag.Ask(ctx, "please greet the world")
	if err != nil {
		t.Fatalf("agent ask: %v", err)
	}
	if !toolCalled || toolInput["name"] != "world" {
		t.Fatalf("custom tool not executed correctly: called=%v input=%+v", toolCalled, toolInput)
	}
	if mock == nil || !mock.offeredTool {
		t.Fatalf("greet_tool was not offered to the model: %+v", mock)
	}
	if !mock.toolExecuted || !strings.Contains(mock.toolResult, "hello world") {
		t.Fatalf("mock tool result = %q", mock.toolResult)
	}
	if resp.Agent != "slice-agent" {
		t.Fatalf("response agent = %q", resp.Agent)
	}
	if !strings.Contains(resp.Reply, "hello world") {
		t.Fatalf("response reply = %q", resp.Reply)
	}
	t.Logf("agent=%s reply=%q toolResult=%q", resp.Agent, resp.Reply, mock.toolResult)
}

type sliceEchoAgent struct{}

func (sliceEchoAgent) Chat(ctx context.Context, req *agentpb.ChatRequest, rsp *agentpb.ChatResponse) error {
	rsp.Reply = "pong: " + req.Message
	rsp.Agent = "echo"
	return nil
}

// TestA2AGatewayRegistrySlice verifies gateway/a2a Gateway discovers an agent
// from the registry (metadata type=agent) and bridges A2A tasks to Agent.Chat.
func TestA2AGatewayRegistrySlice(t *testing.T) {
	reg := registry.NewMemoryRegistry()
	cli := client.NewClient(
		client.Registry(reg),
		client.Selector(selector.NewSelector(selector.Registry(reg))),
	)

	srv := server.NewServer(
		server.Name("echo"),
		server.Address("127.0.0.1:0"),
		server.Registry(reg),
		server.Metadata(map[string]string{"type": "agent", "services": "task,project"}),
	)
	if err := agentpb.RegisterAgentHandler(srv, sliceEchoAgent{}); err != nil {
		t.Fatalf("register agent handler: %v", err)
	}
	if err := srv.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}
	defer srv.Stop()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if svcs, err := reg.GetService("echo"); err == nil && len(svcs) > 0 && len(svcs[0].Nodes) > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	gw := gatewaya2a.New(gatewaya2a.Options{Registry: reg, Client: cli, BaseURL: "http://gw"})
	ts := httptest.NewServer(gw.Handler())
	defer ts.Close()

	// Agent card discovery from registry.
	resp, err := http.Get(ts.URL + "/agents/echo/.well-known/agent-card.json")
	if err != nil {
		t.Fatalf("get card: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("card status = %d", resp.StatusCode)
	}
	var card gatewaya2a.AgentCard
	if err := json.NewDecoder(resp.Body).Decode(&card); err != nil {
		t.Fatalf("decode card: %v", err)
	}
	if card.Name != "echo" || card.URL != "http://gw/agents/echo" {
		t.Fatalf("unexpected card: %+v", card)
	}

	// A2A message/send bridged to Agent.Chat via RPC.
	body := `{"jsonrpc":"2.0","id":1,"method":"message/send","params":{"message":{"role":"user","kind":"message","messageId":"m1","parts":[{"kind":"text","text":"ping"}]}}}`
	postResp, err := http.Post(ts.URL+"/agents/echo", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("a2a rpc: %v", err)
	}
	defer postResp.Body.Close()
	var rpcOut struct {
		Result gatewaya2a.Task `json:"result"`
		Error  any             `json:"error"`
	}
	if err := json.NewDecoder(postResp.Body).Decode(&rpcOut); err != nil {
		t.Fatalf("decode rpc: %v", err)
	}
	if rpcOut.Error != nil {
		t.Fatalf("a2a rpc error: %v", rpcOut.Error)
	}
	if rpcOut.Result.Status.State != "completed" {
		t.Fatalf("task state = %q", rpcOut.Result.Status.State)
	}
	if len(rpcOut.Result.Artifacts) == 0 || len(rpcOut.Result.Artifacts[0].Parts) == 0 {
		t.Fatalf("missing artifact: %+v", rpcOut.Result)
	}
	reply := rpcOut.Result.Artifacts[0].Parts[0].Text
	if reply != "pong: ping" {
		t.Fatalf("unexpected reply: %q", reply)
	}
	t.Logf("a2a card=%s taskState=%s reply=%q", card.Name, rpcOut.Result.Status.State, reply)
}
