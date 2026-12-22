package ai

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"

	compatv3 "github.com/micro-community/micro/v3/compat/v3"
	gatewayapi "github.com/micro-community/micro/v3/gateway/api"
	alertpb "github.com/micro-community/micro/v3/proto/alert"
	legacyclient "github.com/micro-community/micro/v3/service/client"
	legacymucpclient "github.com/micro-community/micro/v3/service/client/mucp"
	legacytransport "github.com/micro-community/micro/v3/service/network/transport/http"
	legacyregistry "github.com/micro-community/micro/v3/service/registry/memory"
	legacyserver "github.com/micro-community/micro/v3/service/server"
	legacymucp "github.com/micro-community/micro/v3/service/server/mucp"
)

func TestAPIGatewayThroughLegacyRegistryAndClient(t *testing.T) {
	reg := legacyregistry.NewRegistry()
	legacy := legacymucp.NewServer(
		legacyserver.Name("legacy-api-alert"),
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

	legacyRPC := legacymucpclient.NewClient(
		legacyclient.ContentType("application/json"),
		legacyclient.Registry(reg),
	)
	gateway, err := gatewayapi.New(gatewayapi.Options{
		Address:          "127.0.0.1:0",
		Registry:         compatv3.WrapRegistry(reg),
		AuthEnabled:      true,
		HandlerRegistrar: apiHandlerRegistrarWithClient(jsonGatewayClient{Client: compatv3.WrapClient(legacyRPC)}, 5*time.Second, "secret"),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer gateway.Stop()
	body := []byte(`{"service":"legacy-api-alert","endpoint":"Alert.ReportEvent","request":{"event":{"category":"api"}}}`)
	req, err := http.NewRequest(http.MethodPost, "http://"+gateway.Addr()+"/rpc", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status = %d", resp.StatusCode)
	}

	req, err = http.NewRequest(http.MethodPost, "http://"+gateway.Addr()+"/rpc", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer secret")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("RPC status = %d body=%s", resp.StatusCode, data)
	}
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("decode RPC response %q: %v", data, err)
	}
}
