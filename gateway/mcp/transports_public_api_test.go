package mcp_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/micro-community/micro/v6/auth"
	"github.com/micro-community/micro/v6/broker"
	"github.com/micro-community/micro/v6/client"
	"github.com/micro-community/micro/v6/gateway/mcp"
	"github.com/micro-community/micro/v6/registry"
	"github.com/micro-community/micro/v6/selector"
	"github.com/micro-community/micro/v6/server"
)

type MCPControlGreeter struct{}

func (MCPControlGreeter) Hello(_ context.Context, req *MCPHelloRequest, rsp *MCPHelloResponse) error {
	rsp.Message = "hello " + req.Name
	return nil
}

func (MCPControlGreeter) Fail(_ context.Context, _ *MCPHelloRequest, _ *MCPHelloResponse) error {
	return errors.New("boom")
}

type mcpGateway struct {
	addr string
	srv  *mcp.Server
}

func startMCPGateway(t *testing.T, configure func(*mcp.Options)) *mcpGateway {
	t.Helper()
	reg := registry.NewMemoryRegistry()
	b := broker.NewMemoryBroker()
	srv := server.NewServer(
		server.Name("mcp-control"),
		server.Address("127.0.0.1:0"),
		server.Registry(reg),
		server.Broker(b),
	)
	if err := srv.Handle(srv.NewHandler(&MCPControlGreeter{})); err != nil {
		t.Fatal(err)
	}
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = srv.Stop() })

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if svcs, err := reg.GetService("mcp-control"); err == nil && len(svcs) > 0 && len(svcs[0].Nodes) > 0 {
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

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()

	ctx, cancel := context.WithCancel(context.Background())
	opts := mcp.Options{
		Registry: reg,
		Client:   cli,
		Address:  addr,
		Context:  ctx,
		Logger:   log.New(io.Discard, "", 0),
	}
	if configure != nil {
		configure(&opts)
	}
	gw, err := mcp.NewServer(opts)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	go func() { _ = gw.Serve() }()
	t.Cleanup(func() {
		_ = gw.Stop()
		cancel()
	})

	base := "http://" + addr
	deadline = time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := http.Get(base + "/health")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return &mcpGateway{addr: addr, srv: gw}
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("mcp gateway did not become ready")
	return nil
}

func (g *mcpGateway) post(t *testing.T, session, body string) (*http.Response, map[string]interface{}) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, "http://"+g.addr+"/mcp", bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if session != "" {
		req.Header.Set("Mcp-Session-Id", session)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	var out map[string]interface{}
	if len(data) > 0 && resp.StatusCode != http.StatusAccepted {
		if err := json.Unmarshal(data, &out); err != nil {
			t.Fatalf("decode %q: %v", data, err)
		}
	}
	return resp, out
}

func findTool(t *testing.T, out map[string]interface{}) string {
	t.Helper()
	result, _ := out["result"].(map[string]interface{})
	tools, _ := result["tools"].([]interface{})
	for _, item := range tools {
		tool, _ := item.(map[string]interface{})
		name, _ := tool["name"].(string)
		if strings.HasSuffix(name, ".Hello") {
			return name
		}
	}
	return ""
}

func TestMCPStreamableHTTPAndWebSocket(t *testing.T) {
	gw := startMCPGateway(t, nil)

	resp, out := gw.post(t, "", `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`)
	session := resp.Header.Get("Mcp-Session-Id")
	if session == "" {
		t.Fatal("missing Mcp-Session-Id header")
	}
	result, _ := out["result"].(map[string]interface{})
	if got, _ := result["protocolVersion"].(string); got != "2025-03-26" {
		t.Fatalf("protocol version not echoed: %v", result)
	}

	_, out = gw.post(t, session, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
	toolName := findTool(t, out)
	if toolName == "" {
		t.Fatalf("hello tool not listed: %v", out)
	}

	_, out = gw.post(t, session, fmt.Sprintf(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":%q,"arguments":{"name":"http"}}}`, toolName))
	result, _ = out["result"].(map[string]interface{})
	content, _ := result["content"].([]interface{})
	if len(content) == 0 || !strings.Contains(content[0].(map[string]interface{})["text"].(string), "hello http") {
		t.Fatalf("unexpected tool call result: %v", out)
	}

	resp, _ = gw.post(t, session, `{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("notification status = %d, want 202", resp.StatusCode)
	}

	req, _ := http.NewRequest(http.MethodDelete, "http://"+gw.addr+"/mcp", nil)
	req.Header.Set("Mcp-Session-Id", session)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete session status = %d, want 204", resp.StatusCode)
	}

	conn, _, err := websocket.DefaultDialer.Dial("ws://"+gw.addr+"/mcp/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"jsonrpc":"2.0","id":10,"method":"tools/call","params":{"name":"`+toolName+`","arguments":{"name":"ws"}}}`)); err != nil {
		t.Fatal(err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	_, data, err := conn.ReadMessage()
	if err != nil {
		t.Fatal(err)
	}
	var wsResp map[string]interface{}
	if err := json.Unmarshal(data, &wsResp); err != nil {
		t.Fatal(err)
	}
	wsResult, _ := wsResp["result"].(map[string]interface{})
	wsContent, _ := wsResult["content"].([]interface{})
	if len(wsContent) == 0 || !strings.Contains(wsContent[0].(map[string]interface{})["text"].(string), "hello ws") {
		t.Fatalf("unexpected websocket result: %s", data)
	}
}

type mcpStubAuth struct {
	auth.Auth
	accounts map[string]*auth.Account
}

func (a mcpStubAuth) Inspect(token string) (*auth.Account, error) {
	if acc, ok := a.accounts[token]; ok {
		return acc, nil
	}
	return nil, errors.New("invalid token")
}

func TestMCPAuthScopesAuditAndRateLimit(t *testing.T) {
	var (
		mu     sync.Mutex
		audits []mcp.AuditRecord
	)
	gw := startMCPGateway(t, func(o *mcp.Options) {
		o.Auth = mcpStubAuth{accounts: map[string]*auth.Account{
			"scoped":   {ID: "alice", Scopes: []string{"control:read"}},
			"unscoped": {ID: "bob"},
		}}
		o.Scopes = map[string][]string{"mcp-control.MCPControlGreeter.Hello": {"control:read"}}
		o.AuditFunc = func(r mcp.AuditRecord) {
			mu.Lock()
			audits = append(audits, r)
			mu.Unlock()
		}
		o.RateLimit = &mcp.RateLimitConfig{RequestsPerSecond: 0.001, Burst: 1}
	})

	_, list := gw.post(t, "", `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	toolName := findTool(t, list)
	if toolName == "" {
		t.Fatalf("hello tool not listed: %v", list)
	}
	if toolName != "mcp-control.MCPControlGreeter.Hello" {
		t.Fatalf("unexpected tool name %q", toolName)
	}

	call := func(id int, token, name string) (int, map[string]interface{}) {
		req, _ := http.NewRequest(http.MethodPost, "http://"+gw.addr+"/mcp",
			bytes.NewBufferString(fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"tools/call","params":{"name":%q,"arguments":{"name":%q}}}`, id, toolName, name)))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		data, _ := io.ReadAll(resp.Body)
		var out map[string]interface{}
		_ = json.Unmarshal(data, &out)
		code := 0
		if e, ok := out["error"].(map[string]interface{}); ok {
			if f, ok := e["code"].(float64); ok {
				code = int(f)
			}
		}
		return code, out
	}

	if code, out := call(2, "", "no-token"); code != -32001 {
		t.Fatalf("missing token code=%d out=%v", code, out)
	}
	if code, out := call(3, "unscoped", "bob"); code != -32002 {
		t.Fatalf("insufficient scope code=%d out=%v", code, out)
	}
	if code, out := call(4, "scoped", "alice"); code != 0 {
		t.Fatalf("authorized call failed code=%d out=%v", code, out)
	}
	if code, out := call(5, "scoped", "alice"); code == 0 || !strings.Contains(fmt.Sprint(out["error"]), "Rate limit exceeded") {
		t.Fatalf("expected rate limit error, code=%d out=%v", code, out)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(audits) < 4 {
		t.Fatalf("expected audit records, got %d", len(audits))
	}
	var sawDenied, sawAllowed bool
	for _, a := range audits {
		if a.DeniedReason == "insufficient scopes" {
			sawDenied = true
		}
		if a.Allowed && a.Tool == toolName {
			sawAllowed = true
		}
	}
	if !sawDenied || !sawAllowed {
		t.Fatalf("expected denied and allowed audit records: %+v", audits)
	}
}

func TestMCPCircuitBreaker(t *testing.T) {
	gw := startMCPGateway(t, func(o *mcp.Options) {
		o.CircuitBreaker = &mcp.CircuitBreakerConfig{MaxFailures: 2, Timeout: time.Minute}
	})
	_, list := gw.post(t, "", `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	var failTool string
	result, _ := list["result"].(map[string]interface{})
	tools, _ := result["tools"].([]interface{})
	for _, item := range tools {
		tool, _ := item.(map[string]interface{})
		name, _ := tool["name"].(string)
		if strings.HasSuffix(name, ".Fail") {
			failTool = name
			break
		}
	}
	if failTool == "" {
		t.Fatalf("fail tool not listed: %v", list)
	}

	for i := 0; i < 2; i++ {
		_, out := gw.post(t, "", fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"tools/call","params":{"name":%q,"arguments":{"name":"x"}}}`, i+2, failTool))
		if out["error"] != nil {
			t.Fatalf("call %d should return isError result, got %v", i, out)
		}
	}
	_, out := gw.post(t, "", fmt.Sprintf(`{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":%q,"arguments":{"name":"x"}}}`, failTool))
	if out["error"] == nil || !strings.Contains(fmt.Sprint(out["error"]), "circuit breaker open") {
		t.Fatalf("expected circuit breaker error, got %v", out)
	}
}
