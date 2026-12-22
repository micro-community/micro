package ai

import (
	"context"
	"net/http"
	"testing"

	publicclient "github.com/micro-community/micro/v6/client"
	"github.com/micro-community/micro/v6/cmd"
)

type captureRequestClient struct {
	publicclient.Client
	contentType  string
	serviceToken bool
}

func (c *captureRequestClient) NewRequest(_, _ string, _ interface{}, opts ...publicclient.RequestOption) publicclient.Request {
	var options publicclient.RequestOptions
	for _, opt := range opts {
		opt(&options)
	}
	c.contentType = options.ContentType
	return nil
}

func (c *captureRequestClient) Call(_ context.Context, _ publicclient.Request, _ interface{}, opts ...publicclient.CallOption) error {
	var options publicclient.CallOptions
	for _, opt := range opts {
		opt(&options)
	}
	c.serviceToken = options.ServiceToken
	return nil
}

func (c *captureRequestClient) Stream(_ context.Context, _ publicclient.Request, opts ...publicclient.CallOption) (publicclient.Stream, error) {
	var options publicclient.CallOptions
	for _, opt := range opts {
		opt(&options)
	}
	c.serviceToken = options.ServiceToken
	return nil, nil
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

func TestGatewayClientUsesServiceToken(t *testing.T) {
	capture := &captureRequestClient{}
	client := jsonGatewayClient{Client: capture}
	if err := client.Call(context.Background(), nil, nil); err != nil {
		t.Fatal(err)
	}
	if !capture.serviceToken {
		t.Fatal("Call did not enable ServiceToken")
	}
	capture.serviceToken = false
	if _, err := client.Stream(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if !capture.serviceToken {
		t.Fatal("Stream did not enable ServiceToken")
	}
}
