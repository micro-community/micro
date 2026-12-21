package mcp_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/micro-community/micro/v3/broker"
	"github.com/micro-community/micro/v3/client"
	"github.com/micro-community/micro/v3/gateway/mcp"
	"github.com/micro-community/micro/v3/registry"
	"github.com/micro-community/micro/v3/selector"
	"github.com/micro-community/micro/v3/server"
)

type MCPHelloRequest struct {
	Name string `json:"name"`
}
type MCPHelloResponse struct {
	Message string `json:"message"`
}
type MCPGreeter struct{}

func (MCPGreeter) Hello(_ context.Context, req *MCPHelloRequest, rsp *MCPHelloResponse) error {
	rsp.Message = "hello " + req.Name
	return nil
}

func postRPC(t *testing.T, url, body string) map[string]interface{} {
	t.Helper()
	resp, err := http.Post(url, "application/json", bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	var out map[string]interface{}
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("decode %q: %v", data, err)
	}
	return out
}

func TestPublicMCPAPI(t *testing.T) {
	reg := registry.NewMemoryRegistry()
	b := broker.NewMemoryBroker()
	srv := server.NewServer(
		server.Name("public-greeter"),
		server.Address("127.0.0.1:0"),
		server.Registry(reg),
		server.Broker(b),
	)
	if err := srv.Handle(srv.NewHandler(&MCPGreeter{})); err != nil {
		t.Fatal(err)
	}
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	defer srv.Stop()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if svcs, err := reg.GetService("public-greeter"); err == nil && len(svcs) > 0 && len(svcs[0].Nodes) > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	cli := client.NewClient(
		client.ContentType("application/json"),
		client.Registry(reg),
		client.Selector(selector.NewSelector(selector.Registry(reg))),
		client.Broker(b),
	)
	ts := httptest.NewServer(mcp.NewHandler(mcp.NewRegistryResolver(reg, cli)))
	defer ts.Close()

	list := postRPC(t, ts.URL, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	result, _ := list["result"].(map[string]interface{})
	tools, _ := result["tools"].([]interface{})
	var toolName string
	for _, item := range tools {
		tool, _ := item.(map[string]interface{})
		name, _ := tool["name"].(string)
		if strings.Contains(name, "Greeter") && strings.Contains(name, "Hello") {
			toolName = name
			break
		}
	}
	if toolName == "" {
		t.Fatalf("greeter tool not found: %v", tools)
	}

	call := postRPC(t, ts.URL, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"`+toolName+`","arguments":{"name":"public"}}}`)
	callResult, _ := call["result"].(map[string]interface{})
	content, _ := callResult["content"].([]interface{})
	if len(content) == 0 {
		t.Fatalf("empty call result: %v", call)
	}
	text, _ := content[0].(map[string]interface{})["text"].(string)
	if !strings.Contains(text, "hello public") {
		t.Fatalf("unexpected tool result: %q", text)
	}
}
