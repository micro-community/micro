package gmicro_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/micro-community/micro/v3/internal/adapters/gmicro"
	mybroker "github.com/micro-community/micro/v3/service/broker/memory"
	myclient "github.com/micro-community/micro/v3/service/client"
	legacyclient "github.com/micro-community/micro/v3/service/client/grpc"
	mytransport "github.com/micro-community/micro/v3/service/network/transport/http"
	myregistry "github.com/micro-community/micro/v3/service/registry"
	myregmem "github.com/micro-community/micro/v3/service/registry/memory"
	myrouter "github.com/micro-community/micro/v3/service/router"
	regRouter "github.com/micro-community/micro/v3/service/router/registry"
	myserver "github.com/micro-community/micro/v3/service/server"
	legacyserver "github.com/micro-community/micro/v3/service/server/grpc"
)

type HelloReq struct {
	Name string `json:"name"`
}
type HelloRsp struct {
	Message string `json:"message"`
}
type Greeter struct{}

func (Greeter) Hello(_ context.Context, req *HelloReq, rsp *HelloRsp) error {
	rsp.Message = "hello " + req.Name
	return nil
}
func (Greeter) Fail(_ context.Context, _ *HelloReq, _ *HelloRsp) error {
	return fmt.Errorf("boom")
}

func runBackend(t *testing.T, upstream bool) {
	t.Helper()
	reg := myregmem.NewRegistry()
	router := regRouter.NewRouter(myrouter.Registry(reg))

	var srv myserver.Server
	var cli myclient.Client
	if upstream {
		srv = gmicro.NewServer(
			myserver.Name("greeter"),
			myserver.Address("127.0.0.1:0"),
			myserver.Registry(reg),
			myserver.Transport(mytransport.NewTransport()),
		)
		cli = gmicro.NewClient(myclient.ContentType("application/json"), myclient.Router(router))
	} else {
		srv = legacyserver.NewServer(
			myserver.Name("greeter"),
			myserver.Address("127.0.0.1:0"),
			myserver.Registry(reg),
			myserver.Transport(mytransport.NewTransport()),
		)
		cli = legacyclient.NewClient(myclient.ContentType("application/json"), myclient.Router(router))
	}

	if err := srv.Handle(srv.NewHandler(&Greeter{})); err != nil {
		t.Fatalf("handle: %v", err)
	}
	if err := srv.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer srv.Stop()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if svcs, err := reg.GetService("greeter"); err == nil && len(svcs) > 0 && len(svcs[0].Nodes) > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var rsp HelloRsp
	if err := cli.Call(ctx, cli.NewRequest("greeter", "Greeter.Hello", &HelloReq{Name: "batch1"}), &rsp); err != nil {
		t.Fatalf("call: %v", err)
	}
	if rsp.Message != "hello batch1" {
		t.Fatalf("reply = %q", rsp.Message)
	}

	err := cli.Call(ctx, cli.NewRequest("greeter", "Greeter.Fail", &HelloReq{}), &HelloRsp{})
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("expected boom error, got %v", err)
	}
	t.Logf("upstream=%v reply=%q error=%v", upstream, rsp.Message, err)
}

func TestLegacyGreeter(t *testing.T)          { runBackend(t, false) }
func TestUpstreamAdapterGreeter(t *testing.T) { runBackend(t, true) }

var _ = mybroker.NewBroker
var _ = myregistry.DefaultDomain
