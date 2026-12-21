package gmicro_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/micro-community/micro/v3/internal/adapters/gmicro"
	v6registry "github.com/micro-community/micro/v3/internal/upstream/gmicro/registry"
	myclient "github.com/micro-community/micro/v3/service/client"
	legacyclient "github.com/micro-community/micro/v3/service/client/grpc"
	mymetadata "github.com/micro-community/micro/v3/service/context/metadata"
	mytransport "github.com/micro-community/micro/v3/service/network/transport/http"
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
	Meta    string `json:"meta,omitempty"`
}
type Greeter struct{}

func (Greeter) Hello(ctx context.Context, req *HelloReq, rsp *HelloRsp) error {
	rsp.Message = "hello " + req.Name
	if v, ok := mymetadata.Get(ctx, "X-Test"); ok {
		rsp.Meta = v
	}
	return nil
}
func (Greeter) Fail(_ context.Context, _ *HelloReq, _ *HelloRsp) error {
	return fmt.Errorf("boom")
}

func (Greeter) Slow(_ context.Context, _ *HelloReq, _ *HelloRsp) error {
	time.Sleep(100 * time.Millisecond)
	return nil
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

	mdCtx := mymetadata.Set(ctx, "X-Test", "abc")
	rsp = HelloRsp{}
	if err := cli.Call(mdCtx, cli.NewRequest("greeter", "Greeter.Hello", &HelloReq{Name: "meta"}), &rsp); err != nil {
		t.Fatalf("metadata call: %v", err)
	}
	if rsp.Meta != "abc" {
		t.Fatalf("metadata was not propagated: %+v", rsp)
	}

	if err := cli.Call(context.Background(), cli.NewRequest("greeter", "Greeter.Slow", &HelloReq{}), &HelloRsp{}, myclient.WithRequestTimeout(10*time.Millisecond)); err == nil {
		t.Fatal("expected timeout error")
	}
}

func TestLegacyGreeter(t *testing.T)          { runBackend(t, false) }
func TestUpstreamAdapterGreeter(t *testing.T) { runBackend(t, true) }

func TestRegistryWatchAdapter(t *testing.T) {
	reg := myregmem.NewRegistry()
	wrapped := gmicro.WrapRegistry(reg)
	w, err := wrapped.Watch()
	if err != nil {
		t.Fatalf("watch: %v", err)
	}
	defer w.Stop()

	resultCh := make(chan *v6registry.Result, 1)
	errCh := make(chan error, 1)
	go func() {
		r, err := w.Next()
		if err != nil {
			errCh <- err
			return
		}
		resultCh <- r
	}()
	if err := wrapped.Register(&v6registry.Service{Name: "watch-svc"}); err != nil {
		t.Fatalf("register: %v", err)
	}
	select {
	case r := <-resultCh:
		if r.Service == nil || r.Service.Name != "watch-svc" {
			t.Fatalf("unexpected watch result: %+v", r)
		}
	case err := <-errCh:
		t.Fatalf("watch next: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("watch timeout")
	}
}
