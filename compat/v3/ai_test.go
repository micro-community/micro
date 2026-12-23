package v3

import (
	"testing"

	publicclient "go-micro.dev/v6/client"
	legacyclient "github.com/micro-community/micro/v6/service/client"
)

// TestGatewayClientDefault wraps legacy default.
func TestGatewayClientDefault(t *testing.T) {
	oldDefault := legacyclient.DefaultClient
	defer func() { legacyclient.DefaultClient = oldDefault }()

	// With nil default (before any server init), GatewayClient wraps safely
	legacyclient.DefaultClient = nil
	gc := GatewayClient()
	if gc == nil {
		t.Fatal("GatewayClient returned nil")
	}

	// With upstream backend, should return public default directly
	UseUpstreamDefaults()
	gc2 := GatewayClient()
	if gc2 == nil {
		t.Fatal("GatewayClient returned nil after UseUpstreamDefaults")
	}
	// Verify it's the upstream default (not a wrapper)
	if gc2 != publicclient.DefaultClient {
		t.Error("GatewayClient did not return publicclient.DefaultClient with upstream defaults")
	}
}

// TestGatewayClientCompat ensures GatewayClient works when legacy is not
// upstream-backed.
func TestGatewayClientCompat(t *testing.T) {
	oldDefault := legacyclient.DefaultClient
	defer func() { legacyclient.DefaultClient = oldDefault }()

	// just verify no panic
	UseUpstreamDefaults()
	gc := GatewayClient()
	if gc == nil {
		t.Fatal("nil")
	}

	// Create a request to verify type plumbing
	req := gc.NewRequest("svc", "ep", map[string]string{"k": "v"})
	if req.Service() != "svc" {
		t.Errorf("Service=%q", req.Service())
	}
}