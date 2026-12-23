package upstreamv5_test

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/micro-community/micro/v6/client"
	compat "github.com/micro-community/micro/v6/compat/upstreamv5"
	pb "github.com/micro-community/micro/v6/proto/runtime"
	legacyclient "github.com/micro/micro/v5/service/client"
	legacygrpcclient "github.com/micro/micro/v5/service/client/grpc"
	legacyserver "github.com/micro/micro/v5/service/server"
	legacygrpc "github.com/micro/micro/v5/service/server/grpc"
)

type compatRuntimeHandler struct{}

func (compatRuntimeHandler) Create(context.Context, *pb.CreateRequest, *pb.CreateResponse) error {
	return nil
}
func (compatRuntimeHandler) Read(context.Context, *pb.ReadRequest, *pb.ReadResponse) error {
	return nil
}
func (compatRuntimeHandler) Delete(context.Context, *pb.DeleteRequest, *pb.DeleteResponse) error {
	return nil
}
func (compatRuntimeHandler) Update(context.Context, *pb.UpdateRequest, *pb.UpdateResponse) error {
	return nil
}
func (compatRuntimeHandler) Logs(_ context.Context, _ *pb.LogsRequest, stream pb.Runtime_LogsStream) error {
	time.Sleep(20 * time.Millisecond)
	for _, msg := range []string{"one", "two"} {
		if err := stream.Send(&pb.LogRecord{Message: msg}); err != nil {
			return err
		}
		time.Sleep(50 * time.Millisecond)
	}
	return nil
}

type compatRuntimeBuildHandler struct{}

func (compatRuntimeBuildHandler) Read(_ context.Context, _ *pb.Service, stream pb.Build_ReadStream) error {
	time.Sleep(20 * time.Millisecond)
	for _, data := range []string{"one", "two"} {
		if err := stream.Send(&pb.BuildReadResponse{Data: []byte(data)}); err != nil {
			return err
		}
		time.Sleep(50 * time.Millisecond)
	}
	return nil
}

type compatRuntimeSourceHandler struct{ received string }

func (h *compatRuntimeSourceHandler) Upload(_ context.Context, stream pb.Source_UploadStream) error {
	for {
		req, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		h.received += string(req.Data)
	}
	return stream.SendAndClose(&pb.UploadResponse{Id: "ok"})
}

func TestRuntimeStreamingThroughCompat(t *testing.T) {
	legacy := legacygrpc.NewServer(
		legacyserver.Name("compat-runtime"),
		legacyserver.Address("127.0.0.1:0"),
	)
	if err := compat.RegisterRuntimeHandler(legacy, compatRuntimeHandler{}); err != nil {
		t.Fatal(err)
	}
	if err := compat.RegisterBuildHandler(legacy, compatRuntimeBuildHandler{}); err != nil {
		t.Fatal(err)
	}
	sourceHandler := &compatRuntimeSourceHandler{}
	if err := compat.RegisterSourceHandler(legacy, sourceHandler); err != nil {
		t.Fatal(err)
	}
	if err := legacy.Start(); err != nil {
		t.Fatal(err)
	}
	defer legacy.Stop()

	cli := compat.WrapClient(legacygrpcclient.NewClient(legacyclient.ContentType("application/json")))
	addrOpt := client.WithAddress(legacy.Options().Address)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	logsStream, err := pb.NewRuntimeService("compat-runtime", cli).Logs(ctx, &pb.LogsRequest{}, addrOpt)
	if err != nil {
		t.Fatal(err)
	}
	defer logsStream.Close()
	for i, want := range []string{"one", "two"} {
		rec, err := logsStream.Recv()
		if err != nil || rec.Message != want {
			t.Fatalf("log %d: %+v err=%v", i, rec, err)
		}
	}

	buildStream, err := pb.NewBuildService("compat-runtime", cli).Read(ctx, &pb.Service{Name: "svc"}, addrOpt)
	if err != nil {
		t.Fatal(err)
	}
	defer buildStream.Close()
	for i, want := range []string{"one", "two"} {
		rec, err := buildStream.Recv()
		if err != nil || string(rec.Data) != want {
			t.Fatalf("build %d: %+v err=%v", i, rec, err)
		}
	}

	uploadStream, err := pb.NewSourceService("compat-runtime", cli).Upload(ctx, addrOpt)
	if err != nil {
		t.Fatal(err)
	}
	for _, chunk := range []string{"one", "two"} {
		if err := uploadStream.Send(&pb.UploadRequest{Data: []byte(chunk)}); err != nil {
			t.Fatal(err)
		}
		time.Sleep(20 * time.Millisecond)
	}
	resp, err := uploadStream.CloseAndRecv()
	if err != nil || resp.Id != "ok" {
		t.Fatalf("upload: %+v err=%v", resp, err)
	}
	if sourceHandler.received != "onetwo" {
		t.Fatalf("source received %q", sourceHandler.received)
	}
}
