package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	compatv3 "github.com/micro-community/micro/v6/compat/v3"
	"github.com/micro-community/micro/v6/gateway/mcp"
	alertpb "github.com/micro-community/micro/v6/proto/alert"
	legacyclient "github.com/micro-community/micro/v6/service/client"
	legacymucpclient "github.com/micro-community/micro/v6/service/client/mucp"
	legacytransport "github.com/micro-community/micro/v6/service/network/transport/http"
	legacyregistry "github.com/micro-community/micro/v6/service/registry/memory"
	legacyserver "github.com/micro-community/micro/v6/service/server"
	legacymucp "github.com/micro-community/micro/v6/service/server/mucp"
)

type cliAlertHandler struct{}

func (cliAlertHandler) ReportEvent(context.Context, *alertpb.ReportEventRequest, *alertpb.ReportEventResponse) error {
	return nil
}

func TestMCPGatewayThroughLegacyRegistryAndClient(t *testing.T) {
	reg := legacyregistry.NewRegistry()
	legacy := legacymucp.NewServer(
		legacyserver.Name("legacy-alert"),
		legacyserver.Address("127.0.0.1:0"),
		legacyserver.Registry(reg),
		legacyserver.Transport(legacytransport.NewTransport()),
	)
	if err := alertpb.RegisterAlertHandler(compatv3.WrapServer(legacy), cliAlertHandler{}); err != nil {
		t.Fatal(err)
	}
	if err := legacy.Start(); err != nil {
		t.Fatal(err)
	}
	defer legacy.Stop()

	deadline := time.Now().Add(5 * time.Second)
	registered := false
	for time.Now().Before(deadline) {
		services, err := reg.GetService("legacy-alert")
		if err == nil && len(services) > 0 && len(services[0].Nodes) > 0 && len(services[0].Endpoints) > 0 {
			registered = true
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !registered {
		t.Fatal("legacy service not registered with endpoints")
	}
	legacyRPC := legacymucpclient.NewClient(
		legacyclient.ContentType("application/json"),
		legacyclient.Registry(reg),
	)
	cli := jsonGatewayClient{Client: compatv3.WrapClient(legacyRPC)}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()
	_ = listener.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	gateway, err := mcp.NewServer(mcp.Options{
		Registry: compatv3.WrapRegistry(reg),
		Client:   cli,
		Address:  addr,
		Context:  ctx,
		Logger:   log.New(io.Discard, "", 0),
	})
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = gateway.Serve() }()
	defer gateway.Stop()
	baseURL := "http://" + addr
	deadline = time.Now().Add(5 * time.Second)
	ready := false
	for time.Now().Before(deadline) {
		resp, err := http.Get(baseURL + "/health")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				ready = true
				break
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !ready {
		t.Fatal("MCP gateway not ready")
	}

	post := func(body string) map[string]interface{} {
		resp, err := http.Post(baseURL+"/mcp", "application/json", bytes.NewBufferString(body))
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
	list := post(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	result, _ := list["result"].(map[string]interface{})
	tools, _ := result["tools"].([]interface{})
	var toolName string
	for _, item := range tools {
		tool, _ := item.(map[string]interface{})
		name, _ := tool["name"].(string)
		if strings.HasSuffix(name, "ReportEvent") {
			toolName = name
			break
		}
	}
	if toolName == "" {
		t.Fatalf("legacy alert tool not discovered: %v", tools)
	}
	call := post(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"` + toolName + `","arguments":{"event":{"category":"cli"}}}}`)
	if call["error"] != nil {
		t.Fatalf("tool call failed: %v", call)
	}
	callResult, _ := call["result"].(map[string]interface{})
	if callResult["isError"] == true {
		t.Fatalf("backend RPC failed: %v", call)
	}
	content, _ := callResult["content"].([]interface{})
	if len(content) == 0 {
		t.Fatalf("empty tool result: %v", call)
	}
}
