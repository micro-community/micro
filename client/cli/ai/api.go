package ai

import (
	"encoding/json"
	"net/http"
	"time"

	publicclient "github.com/micro-community/micro/v3/client"
	"github.com/micro-community/micro/v3/cmd"
	compatv3 "github.com/micro-community/micro/v3/compat/v3"
	gatewayapi "github.com/micro-community/micro/v3/gateway/api"
	legacyregistry "github.com/micro-community/micro/v3/service/registry"
	"github.com/urfave/cli/v2"
)

func apiHandlerRegistrar(timeout time.Duration, token string) func(*http.ServeMux) error {
	return apiHandlerRegistrarWithClient(gatewayClient(), timeout, token)
}

func apiHandlerRegistrarWithClient(cli publicclient.Client, timeout time.Duration, token string) func(*http.ServeMux) error {
	return func(mux *http.ServeMux) error {
		var handler http.Handler = gatewayapi.NewRPCHandler(cli, timeout)
		if token != "" {
			next := handler
			authenticate := bearerAuth(token)
			handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := authenticate(r); err != nil {
					http.Error(w, "Unauthorized", http.StatusUnauthorized)
					return
				}
				next.ServeHTTP(w, r)
			})
		}
		mux.Handle("/rpc", handler)
		mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
		})
		return nil
	}
}

func runAPI(c *cli.Context) error {
	timeout, err := time.ParseDuration(c.String("request_timeout"))
	if err != nil {
		return err
	}
	token := c.String("auth-token")
	return gatewayapi.Run(gatewayapi.Options{
		Address:          c.String("address"),
		Registry:         compatv3.WrapRegistry(legacyregistry.DefaultRegistry),
		AuthEnabled:      token != "",
		HandlerRegistrar: apiHandlerRegistrar(timeout, token),
	})
}

func init() {
	cmd.Register(&cli.Command{
		Name:   "api",
		Usage:  "Expose a minimal JSON RPC API gateway",
		Action: runAPI,
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "address", Value: ":8080", EnvVars: []string{"MICRO_API_ADDRESS"}, Usage: "API gateway listen address"},
			&cli.StringFlag{Name: "auth-token", EnvVars: []string{"MICRO_API_AUTH_TOKEN"}, Usage: "Require this bearer token for RPC requests"},
			&cli.StringFlag{Name: "request_timeout", Value: "10s", Usage: "RPC request timeout"},
		},
	})
}
