package a2a_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	agentpb "github.com/micro-community/micro/v6/agent/proto"
	"github.com/micro-community/micro/v6/client"
	"github.com/micro-community/micro/v6/gateway/a2a"
	"github.com/micro-community/micro/v6/registry"
	"github.com/micro-community/micro/v6/selector"
	"github.com/micro-community/micro/v6/server"
)

type publicEchoAgent struct{}

func (publicEchoAgent) Chat(_ context.Context, req *agentpb.ChatRequest, rsp *agentpb.ChatResponse) error {
	rsp.Reply = "pong: " + req.Message
	rsp.Agent = "echo"
	return nil
}

func TestPublicA2AGatewayAPI(t *testing.T) {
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
	if err := agentpb.RegisterAgentHandler(srv, publicEchoAgent{}); err != nil {
		t.Fatal(err)
	}
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	defer srv.Stop()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if svcs, err := reg.GetService("echo"); err == nil && len(svcs) > 0 && len(svcs[0].Nodes) > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	gw := a2a.New(a2a.Options{Registry: reg, Client: cli, BaseURL: "http://gw"})
	ts := httptest.NewServer(gw.Handler())
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/agents/echo/.well-known/agent-card.json")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var card a2a.AgentCard
	if err := json.NewDecoder(resp.Body).Decode(&card); err != nil {
		t.Fatal(err)
	}
	if card.Name != "echo" || card.URL != "http://gw/agents/echo" {
		t.Fatalf("unexpected card: %+v", card)
	}

	body := `{"jsonrpc":"2.0","id":1,"method":"message/send","params":{"message":{"role":"user","kind":"message","messageId":"m1","parts":[{"kind":"text","text":"ping"}]}}}`
	postResp, err := http.Post(ts.URL+"/agents/echo", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer postResp.Body.Close()
	var rpcOut struct {
		Result a2a.Task `json:"result"`
		Error  any      `json:"error"`
	}
	if err := json.NewDecoder(postResp.Body).Decode(&rpcOut); err != nil {
		t.Fatal(err)
	}
	if rpcOut.Error != nil {
		t.Fatalf("a2a error: %v", rpcOut.Error)
	}
	if rpcOut.Result.Status.State != "completed" || len(rpcOut.Result.Artifacts) == 0 || rpcOut.Result.Artifacts[0].Parts[0].Text != "pong: ping" {
		t.Fatalf("unexpected task: %+v", rpcOut.Result)
	}
}
