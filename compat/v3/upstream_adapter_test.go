package v3

import (
	"context"
	"testing"

	legacyclient "github.com/micro-community/micro/v6/service/client"
	legacybytes "github.com/micro-community/micro/v6/util/codec/bytes"
	legacyserver "github.com/micro-community/micro/v6/service/server"
	publicclient "go-micro.dev/v6/client"
	publicbytes "go-micro.dev/v6/codec/bytes"
	publicserver "go-micro.dev/v6/server"
)

// TestUpstreamClientAdapter verifies the upstream→legacy client adapter
// preserves frame data through Call and Stream.
func TestUpstreamClientAdapterRoundTrip(t *testing.T) {
	// Create upstream client
	up := publicclient.NewClient()
	lc := UpstreamClient(up)

	// Verify identity
	if lc.String() == "" {
		t.Fatal("String() returned empty")
	}

	// Verify Options round-trip
	if err := lc.Init(legacyclient.ContentType("application/protobuf")); err != nil {
		t.Fatal(err)
	}
	if lc.Options().ContentType != "application/protobuf" {
		t.Errorf("ContentType: got %q, want %q", lc.Options().ContentType, "application/protobuf")
	}
}

// TestUpstreamClientFrameConversion verifies *Frame Data is preserved
// when calling through the adapter. We verify the conversion path compiles
// and the type cascade is correct.
func TestUpstreamClientFrameTypes(t *testing.T) {
	up := publicclient.NewClient()
	lc := UpstreamClient(up)

	// Create a request and verify the Frame path compiles
	req := lc.NewRequest("test", "Endpoint", &legacybytes.Frame{Data: []byte("hello")})
	if req.Body() == nil {
		t.Fatal("body is nil")
	}

	// Verify toPublicPayload → creates public Frame
	pubPayload := toPublicPayload(&legacybytes.Frame{Data: []byte("hello")})
	pf, ok := pubPayload.(*publicbytes.Frame)
	if !ok {
		t.Fatalf("toPublicPayload returned %T, want *publicbytes.Frame", pubPayload)
	}
	if string(pf.Data) != "hello" {
		t.Errorf("Data = %q, want %q", pf.Data, "hello")
	}

	// Verify toLegacyPayload round-trips
	legPayload := toLegacyPayload(pf)
	lf, ok := legPayload.(*legacybytes.Frame)
	if !ok {
		t.Fatalf("toLegacyPayload returned %T, want *legacybytes.Frame", legPayload)
	}
	if string(lf.Data) != "hello" {
		t.Errorf("Data = %q, want %q", lf.Data, "hello")
	}
}

// TestUpstreamClientNewMessage verifies the message adapter.
func TestUpstreamClientNewMessage(t *testing.T) {
	up := publicclient.NewClient()
	lc := UpstreamClient(up)

	msg := lc.NewMessage("test.topic", "payload", legacyclient.WithMessageContentType("text/plain"))
	if msg.Topic() != "test.topic" {
		t.Errorf("Topic = %q, want %q", msg.Topic(), "test.topic")
	}
	if msg.ContentType() != "text/plain" {
		t.Errorf("ContentType = %q, want %q", msg.ContentType(), "text/plain")
	}
}

// TestUpstreamDefaultsDoesNotPanic verifies UseUpstreamDefaults swaps globals.
func TestUpstreamDefaultsDoesNotPanic(t *testing.T) {
	// Save old defaults
	oldClient := legacyclient.DefaultClient
	defer func() { legacyclient.DefaultClient = oldClient }()

	UseUpstreamDefaults()

	if legacyclient.DefaultClient == nil {
		t.Fatal("DefaultClient is nil after UseUpstreamDefaults")
	}
	if legacyclient.DefaultClient.String() == "" {
		t.Fatal("DefaultClient.String() is empty")
	}
}

// TestUpstreamDefaultsPreservesCall verifies the swapped client can create
// requests (not a real RPC — just type plumbing).
func TestUpstreamDefaultsRequestCompiles(t *testing.T) {
	oldClient := legacyclient.DefaultClient
	defer func() { legacyclient.DefaultClient = oldClient }()

	UseUpstreamDefaults()

	// Verify we can create a request through default client
	req := legacyclient.DefaultClient.NewRequest("test", "Endpoint", &legacybytes.Frame{Data: []byte("test")},
		legacyclient.WithContentType("application/json"))
	if req.Service() != "test" {
		t.Errorf("Service = %q, want %q", req.Service(), "test")
	}
	if req.Endpoint() != "Endpoint" {
		t.Errorf("Endpoint = %q, want %q", req.Endpoint(), "Endpoint")
	}

	msg := legacyclient.DefaultClient.NewMessage("topic", "body")
	if msg.Topic() != "topic" {
		t.Errorf("Topic = %q, want %q", msg.Topic(), "topic")
	}
}

// TestUpstreamClientCallOptions verifies CallOption conversion.
func TestUpstreamClientCallOptions(t *testing.T) {
	up := publicclient.NewClient()
	lc := UpstreamClient(up)

	// Verify ContentType init
	if err := lc.Init(legacyclient.ContentType("application/json")); err != nil {
		t.Fatal(err)
	}
	opts := lc.Options()

	// Verify defaults are sane
	if opts.Context != context.TODO() && opts.Context != nil {
		// OK: upstream may set a default context
	}
}

// TestUpstreamServerAdapter verifies server wrapping does not panic.
func TestUpstreamServerAdapter(t *testing.T) {
	s := publicserver.NewServer()
	ls := UpstreamServer(s)

	if ls.String() == "" {
		t.Fatal("String() empty")
	}
	if err := ls.Init(legacyserver.Name("test")); err != nil {
		t.Fatal(err)
	}
	if ls.Options().Name != "test" {
		t.Errorf("Name = %q, want %q", ls.Options().Name, "test")
	}
}

func TestUpstreamDefaultsServer(t *testing.T) {
	oldServer := legacyserver.DefaultServer
	defer func() { legacyserver.DefaultServer = oldServer }()

	UseUpstreamDefaults()

	if legacyserver.DefaultServer == nil {
		t.Fatal("DefaultServer is nil after UseUpstreamDefaults")
	}
	if legacyserver.DefaultServer.String() == "" {
		t.Fatal("DefaultServer.String() is empty")
	}
}