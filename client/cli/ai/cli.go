// Package ai registers thin CLI wrappers for the public AI gateways.
package ai

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/http"

	publicclient "github.com/micro-community/micro/v6/client"
	"github.com/micro-community/micro/v6/cmd"
	compatv3 "github.com/micro-community/micro/v6/compat/v3"
	"github.com/micro-community/micro/v6/gateway/a2a"
	"github.com/micro-community/micro/v6/gateway/mcp"
	legacyclient "github.com/micro-community/micro/v6/service/client"
	legacyregistry "github.com/micro-community/micro/v6/service/registry"
	"github.com/urfave/cli/v2"
)

type jsonGatewayClient struct{ publicclient.Client }

func (c jsonGatewayClient) NewRequest(service, endpoint string, body interface{}, opts ...publicclient.RequestOption) publicclient.Request {
	opts = append(opts, publicclient.WithContentType("application/json"))
	return c.Client.NewRequest(service, endpoint, body, opts...)
}

func (c jsonGatewayClient) Call(ctx context.Context, req publicclient.Request, rsp interface{}, opts ...publicclient.CallOption) error {
	opts = append(opts, publicclient.WithServiceToken())
	return c.Client.Call(ctx, req, rsp, opts...)
}

func (c jsonGatewayClient) Stream(ctx context.Context, req publicclient.Request, opts ...publicclient.CallOption) (publicclient.Stream, error) {
	opts = append(opts, publicclient.WithServiceToken())
	return c.Client.Stream(ctx, req, opts...)
}

func gatewayClient() publicclient.Client {
	return jsonGatewayClient{Client: compatv3.WrapClient(legacyclient.DefaultClient)}
}

func bearerAuth(token string) func(*http.Request) error {
	return func(r *http.Request) error {
		const prefix = "Bearer "
		header := r.Header.Get("Authorization")
		if len(header) < len(prefix) || header[:len(prefix)] != prefix {
			return errors.New("missing bearer token")
		}
		if subtle.ConstantTimeCompare([]byte(header[len(prefix):]), []byte(token)) != 1 {
			return errors.New("invalid bearer token")
		}
		return nil
	}
}

func runMCP(c *cli.Context) error {
	opts := mcp.Options{
		Registry:       compatv3.WrapRegistry(legacyregistry.DefaultRegistry),
		Client:         gatewayClient(),
		Address:        c.String("address"),
		AllowedOrigins: c.StringSlice("allowed-origin"),
		Tools:          c.StringSlice("tool"),
	}
	if token := c.String("auth-token"); token != "" {
		opts.AuthFunc = bearerAuth(token)
	}
	return mcp.Serve(opts)
}

func runA2A(c *cli.Context) error {
	return a2a.Serve(a2a.Options{
		Registry: compatv3.WrapRegistry(legacyregistry.DefaultRegistry),
		Client:   gatewayClient(),
		Address:  c.String("address"),
		BaseURL:  c.String("base-url"),
	})
}

func init() {
	cmd.Register(
		&cli.Command{
			Name:   "mcp",
			Usage:  "Expose registered services through the MCP gateway",
			Action: runMCP,
			Flags: []cli.Flag{
				&cli.StringFlag{Name: "address", Value: ":3000", EnvVars: []string{"MICRO_MCP_ADDRESS"}, Usage: "MCP gateway listen address"},
				&cli.StringFlag{Name: "auth-token", EnvVars: []string{"MICRO_MCP_AUTH_TOKEN"}, Usage: "Require this bearer token for MCP requests"},
				&cli.StringSliceFlag{Name: "allowed-origin", EnvVars: []string{"MICRO_MCP_ALLOWED_ORIGINS"}, Usage: "Additional browser origins allowed by the MCP gateway"},
				&cli.StringSliceFlag{Name: "tool", EnvVars: []string{"MICRO_MCP_TOOLS"}, Usage: "Limit the gateway to these exact tool names"},
			},
		},
		&cli.Command{
			Name:   "a2a",
			Usage:  "Expose registered agents through the A2A gateway",
			Action: runA2A,
			Flags: []cli.Flag{
				&cli.StringFlag{Name: "address", Value: ":4000", EnvVars: []string{"MICRO_A2A_ADDRESS"}, Usage: "A2A gateway listen address"},
				&cli.StringFlag{Name: "base-url", EnvVars: []string{"MICRO_A2A_BASE_URL"}, Usage: "Public base URL advertised in agent cards"},
			},
		},
	)
}
