package upstreamv5

import (
	"context"
	"testing"

	legacyclient "github.com/micro/micro/v5/service/client"
)

type networkCaptureClient struct {
	legacyclient.Client
	options legacyclient.Options
	network string
}

func (c *networkCaptureClient) Init(opts ...legacyclient.Option) error {
	for _, opt := range opts {
		opt(&c.options)
	}
	return nil
}
func (c *networkCaptureClient) Options() legacyclient.Options { return c.options }
func (c *networkCaptureClient) NewRequest(_, _ string, _ interface{}, _ ...legacyclient.RequestOption) legacyclient.Request {
	return nil
}
func (c *networkCaptureClient) Call(_ context.Context, _ legacyclient.Request, _ interface{}, opts ...legacyclient.CallOption) error {
	var options legacyclient.CallOptions
	for _, opt := range opts {
		opt(&options)
	}
	c.network = options.Network
	return nil
}

func TestNetworkOptionMapping(t *testing.T) {
	original := &networkCaptureClient{}
	cli := WrapClient(original)
	if err := cli.Init(WithNetwork("default-network")); err != nil {
		t.Fatal(err)
	}
	if original.options.Network != "default-network" {
		t.Fatalf("init network = %q", original.options.Network)
	}
	if got := networkFromContext(cli.Options().Context); got != "default-network" {
		t.Fatalf("options network = %q", got)
	}
	req := cli.NewRequest("example", "Example.Call", nil)
	if err := cli.Call(context.Background(), req, nil, WithCallNetwork("call-network")); err != nil {
		t.Fatal(err)
	}
	if original.network != "call-network" {
		t.Fatalf("call network = %q", original.network)
	}
}
