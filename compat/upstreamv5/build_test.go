package upstreamv5_test

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/micro-community/micro/v6/client"
	compat "github.com/micro-community/micro/v6/compat/upstreamv5"
	pb "github.com/micro-community/micro/v6/proto/build"
	legacyclient "github.com/micro/micro/v5/service/client"
	legacygrpcclient "github.com/micro/micro/v5/service/client/grpc"
	legacyserver "github.com/micro/micro/v5/service/server"
	legacygrpc "github.com/micro/micro/v5/service/server/grpc"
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
	legacy := legacygrpc.NewServer(
		legacyserver.Name("compat-build"),
		legacyserver.Address("127.0.0.1:0"),
	)
	if err := compat.RegisterBuildServiceHandler(legacy, compatBuildServiceHandler{}); err != nil {
		t.Fatal(err)
	}
	if err := legacy.Start(); err != nil {
		t.Fatal(err)
	}
	defer legacy.Stop()

	cli := compat.WrapClient(legacygrpcclient.NewClient(legacyclient.ContentType("application/json")))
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
