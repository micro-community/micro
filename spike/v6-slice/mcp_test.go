package v6slice_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/micro-community/micro/v3/spike/v6-slice/upstream/broker"
	"github.com/micro-community/micro/v3/spike/v6-slice/upstream/client"
	gatewaymcp "github.com/micro-community/micro/v3/spike/v6-slice/upstream/gateway/mcp"
	"github.com/micro-community/micro/v3/spike/v6-slice/upstream/registry"
	"github.com/micro-community/micro/v3/spike/v6-slice/upstream/selector"
	"github.com/micro-community/micro/v3/spike/v6-slice/upstream/server"
)

func startGreeterForMCP(t *testing.T) (registry.Registry, client.Client, func()) {
	t.Helper()
	reg := registry.NewMemoryRegistry()
	b := broker.NewMemoryBroker()

	srv := server.NewServer(
		server.Name("greeter"),
		server.Address("127.0.0.1:0"),
		server.Registry(reg),
		server.Broker(b),
	)
	if err := srv.Handle(srv.NewHandler(&Greeter{})); err != nil {
		t.Fatalf("handle: %v", err)
	}
	if err := srv.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if svcs, err := reg.GetService("greeter"); err == nil && len(svcs) > 0 && len(svcs[0].Nodes) > 0 {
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
	return reg, cli, func() { _ = srv.Stop() }
}

func rpcPost(t *testing.T, url string, body string) map[string]interface{} {
	t.Helper()
	resp, err := http.Post(url, "application/json", bytes.NewBufferString(body))
	if err != nil {
		t.Fatalf("post rpc: %v", err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("rpc status %d: %s", resp.StatusCode, data)
	}
	var out map[string]interface{}
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("decode rpc response %q: %v", data, err)
	}
	return out
}

// TestMCPSlice verifies the copied gateway/mcp JSON-RPC handler +
// RegistryResolver discover a live RPC service as an MCP tool and invoke it.
func TestMCPSlice(t *testing.T) {
	reg, cli, stop := startGreeterForMCP(t)
	defer stop()

	resolver := gatewaymcp.NewRegistryResolver(reg, cli)
	ts := httptest.NewServer(gatewaymcp.NewHandler(resolver))
	defer ts.Close()

	list := rpcPost(t, ts.URL, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	result, _ := list["result"].(map[string]interface{})
	tools, _ := result["tools"].([]interface{})
	var toolName string
	for _, ti := range tools {
		tm, _ := ti.(map[string]interface{})
		name, _ := tm["name"].(string)
		if strings.Contains(name, "Greeter") && strings.Contains(name, "Hello") {
			toolName = name
			break
		}
	}
	if toolName == "" {
		t.Fatalf("Greeter Hello tool not listed: %v", tools)
	}

	call := rpcPost(t, ts.URL, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"`+toolName+`","arguments":{"name":"mcp"}}}`)
	callResult, _ := call["result"].(map[string]interface{})
	content, _ := callResult["content"].([]interface{})
	if len(content) == 0 {
		t.Fatalf("no content in tools/call response: %v", call)
	}
	text, _ := content[0].(map[string]interface{})["text"].(string)
	if !strings.Contains(text, "hello mcp") {
		t.Fatalf("unexpected tool result: %q (raw: %v)", text, call)
	}
	t.Logf("discovered tool=%s result=%s", toolName, text)

	// Also verify the standalone Server's service discovery catalog path.
	srv, err := gatewaymcp.NewServer(gatewaymcp.Options{Registry: reg, Client: cli})
	if err != nil {
		t.Fatalf("mcp new server: %v", err)
	}
	found := false
	for _, tool := range srv.GetTools() {
		if strings.Contains(tool.Name, "Greeter") && strings.Contains(tool.Name, "Hello") {
			found = true
		}
	}
	if !found {
		t.Fatalf("NewServer catalog missing Greeter Hello: %+v", srv.GetTools())
	}
	_ = srv.Stop()
}
