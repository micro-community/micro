package ai

import (
	"net/http"
	"testing"

	publicclient "github.com/micro-community/micro/v6/client"
	"github.com/micro-community/micro/v6/cmd"
)

type captureRequestClient struct {
	publicclient.Client
	contentType string
}

func (c *captureRequestClient) NewRequest(_, _ string, _ interface{}, opts ...publicclient.RequestOption) publicclient.Request {
	var options publicclient.RequestOptions
	for _, opt := range opts {
		opt(&options)
	}
	c.contentType = options.ContentType
	return nil
}

func TestGatewayClientUsesJSON(t *testing.T) {
	capture := &captureRequestClient{}
	client := jsonGatewayClient{Client: capture}
	client.NewRequest("greeter", "Greeter.Hello", nil)
	if capture.contentType != "application/json" {
		t.Fatalf("content type = %q", capture.contentType)
	}
}

func TestBearerAuth(t *testing.T) {
	auth := bearerAuth("secret")
	req, _ := http.NewRequest(http.MethodPost, "/mcp", nil)
	if err := auth(req); err == nil {
		t.Fatal("missing token accepted")
	}
	req.Header.Set("Authorization", "Bearer wrong")
	if err := auth(req); err == nil {
		t.Fatal("wrong token accepted")
	}
	req.Header.Set("Authorization", "Bearer secret")
	if err := auth(req); err != nil {
		t.Fatalf("valid token rejected: %v", err)
	}
}

func TestAIGatewayCommandsRegistered(t *testing.T) {
	seen := map[string]bool{}
	for _, command := range cmd.DefaultCmd.App().Commands {
		seen[command.Name] = true
	}
	if !seen["mcp"] || !seen["a2a"] || !seen["agent"] || !seen["api"] {
		t.Fatalf("AI gateway commands not registered: %v", seen)
	}
}
