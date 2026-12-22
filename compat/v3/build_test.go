package v3_test

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/micro-community/micro/v6/client"
	compatv3 "github.com/micro-community/micro/v6/compat/v3"
	pb "github.com/micro-community/micro/v6/proto/build"
	legacyclient "github.com/micro-community/micro/v6/service/client"
	legacymucpclient "github.com/micro-community/micro/v6/service/client/mucp"
	legacytransport "github.com/micro-community/micro/v6/service/network/transport/http"
	legacyserver "github.com/micro-community/micro/v6/service/server"
	legacymucp "github.com/micro-community/micro/v6/service/server/mucp"
)

type compatBuildServiceHandler struct{}

func (compatBuildServiceHandler) Build(_ context.Context, stream pb.Build_BuildStream) error {
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if err := stream.Send(&pb.Result{Data: req.Data}); err != nil {
			return err
		}
	}
}

func TestBuildServiceStreamingThroughCompat(t *testing.T) {
	legacy := legacymucp.NewServer(
		legacyserver.Name("compat-build"),
		legacyserver.Address("127.0.0.1:0"),
		legacyserver.Transport(legacytransport.NewTransport()),
	)
	if err := compatv3.RegisterBuildServiceHandler(legacy, compatBuildServiceHandler{}); err != nil {
		t.Fatal(err)
	}
	if err := legacy.Start(); err != nil {
		t.Fatal(err)
	}
	defer legacy.Stop()

	cli := compatv3.WrapClient(legacymucpclient.NewClient(legacyclient.ContentType("application/json")))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	stream, err := pb.NewBuildService("compat-build", cli).Build(ctx, client.WithAddress(legacy.Options().Address))
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	if err := stream.Send(&pb.BuildRequest{Data: []byte("one")}); err != nil {
		t.Fatal(err)
	}
	res, err := stream.Recv()
	if err != nil || string(res.Data) != "one" {
		t.Fatalf("recv: %+v err=%v", res, err)
	}
}
