package mcp_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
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

const mcpStdioHelperEnv = "GO_WANT_MCP_STDIO_HELPER"

func TestMCPStdioHelperProcess(t *testing.T) {
	if os.Getenv(mcpStdioHelperEnv) != "1" {
		return
	}
	if err := runMCPStdioHelper(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(0)
}

func runMCPStdioHelper() error {
	reg := registry.NewMemoryRegistry()
	b := broker.NewMemoryBroker()
	backend := server.NewServer(
		server.Name("stdio-greeter"),
		server.Address("127.0.0.1:0"),
		server.Registry(reg),
		server.Broker(b),
	)
	if err := backend.Handle(backend.NewHandler(&MCPControlGreeter{})); err != nil {
		return err
	}
	if err := backend.Start(); err != nil {
		return err
	}
	defer backend.Stop()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		services, err := reg.GetService("stdio-greeter")
		if err == nil && len(services) > 0 && len(services[0].Nodes) > 0 {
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
	gateway, err := mcp.NewServer(mcp.Options{
		Registry: reg,
		Client:   cli,
		Context:  context.Background(),
		Logger:   log.New(io.Discard, "", 0),
	})
	if err != nil {
		return err
	}
	return gateway.Serve()
}

func readMCPStdioLine(t *testing.T, reader *bufio.Reader) map[string]interface{} {
	t.Helper()
	lines := make(chan string, 1)
	errs := make(chan error, 1)
	go func() {
		line, err := reader.ReadString('\n')
		if err != nil {
			errs <- err
			return
		}
		lines <- line
	}()
	select {
	case line := <-lines:
		var response map[string]interface{}
		if err := json.Unmarshal([]byte(line), &response); err != nil {
			t.Fatalf("decode stdio response %q: %v", line, err)
		}
		return response
	case err := <-errs:
		t.Fatal(err)
	case <-time.After(5 * time.Second):
		t.Fatal("stdio response timeout")
	}
	return nil
}

func writeMCPStdioRequest(t *testing.T, stdin io.WriteCloser, request string) {
	t.Helper()
	if _, err := io.WriteString(stdin, request+"\n"); err != nil {
		t.Fatal(err)
	}
}

func TestPublicMCPStdioEndToEnd(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-test.run=TestMCPStdioHelperProcess")
	cmd.Env = append(os.Environ(), mcpStdioHelperEnv+"=1")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	waitCh := make(chan error, 1)
	go func() { waitCh <- cmd.Wait() }()
	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			<-waitCh
		}
	}()
	reader := bufio.NewReader(stdout)

	writeMCPStdioRequest(t, stdin, `{"jsonrpc":"2.0","id":1,"method":"initialize"}`)
	initialized := readMCPStdioLine(t, reader)
	result, _ := initialized["result"].(map[string]interface{})
	if result == nil || result["protocolVersion"] != "2024-11-05" {
		t.Fatalf("initialize response = %v stderr=%s", initialized, stderr.String())
	}

	writeMCPStdioRequest(t, stdin, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
	listed := readMCPStdioLine(t, reader)
	toolName := findTool(t, listed)
	if toolName == "" {
		t.Fatalf("stdio tool not found: %v", listed)
	}

	writeMCPStdioRequest(t, stdin, fmt.Sprintf(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":%q,"arguments":{"name":"stdio"}}}`, toolName))
	called := readMCPStdioLine(t, reader)
	callResult, _ := called["result"].(map[string]interface{})
	if callResult["isError"] == true {
		t.Fatalf("stdio tool call failed: %v", called)
	}
	content, _ := callResult["content"].([]interface{})
	if len(content) == 0 || !strings.Contains(fmt.Sprint(content[0]), "hello stdio") {
		t.Fatalf("stdio tool result = %v", called)
	}

	_ = stdin.Close()
	select {
	case err := <-waitCh:
		if err != nil {
			t.Fatalf("helper exited with %v stderr=%s", err, stderr.String())
		}
	case <-time.After(5 * time.Second):
		t.Fatal("stdio helper did not exit")
	}
}
