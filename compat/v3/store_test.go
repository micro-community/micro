package v3_test

import (
	"context"
	"testing"
	"time"

	"github.com/micro-community/micro/v6/client"
	compatv3 "github.com/micro-community/micro/v6/compat/v3"
	pb "github.com/micro-community/micro/v6/proto/store"
	legacyclient "github.com/micro-community/micro/v6/service/client"
	legacymucpclient "github.com/micro-community/micro/v6/service/client/mucp"
	legacytransport "github.com/micro-community/micro/v6/service/network/transport/http"
	legacyserver "github.com/micro-community/micro/v6/service/server"
	legacymucp "github.com/micro-community/micro/v6/service/server/mucp"
)

type compatStoreHandler struct{}

func (compatStoreHandler) Read(context.Context, *pb.ReadRequest, *pb.ReadResponse) error { return nil }
func (compatStoreHandler) Write(context.Context, *pb.WriteRequest, *pb.WriteResponse) error {
	return nil
}
func (compatStoreHandler) Delete(context.Context, *pb.DeleteRequest, *pb.DeleteResponse) error {
	return nil
}
func (compatStoreHandler) Databases(context.Context, *pb.DatabasesRequest, *pb.DatabasesResponse) error {
	return nil
}
func (compatStoreHandler) Tables(context.Context, *pb.TablesRequest, *pb.TablesResponse) error {
	return nil
}
func (compatStoreHandler) List(_ context.Context, _ *pb.ListRequest, stream pb.Store_ListStream) error {
	time.Sleep(20 * time.Millisecond)
	for _, keys := range [][]string{{"a"}, {"b"}} {
		if err := stream.Send(&pb.ListResponse{Keys: keys}); err != nil {
			return err
		}
		time.Sleep(50 * time.Millisecond)
	}
	return nil
}

type compatBlobHandler struct{ wrote string }

func (h *compatBlobHandler) Read(_ context.Context, _ *pb.BlobReadRequest, stream pb.BlobStore_ReadStream) error {
	time.Sleep(20 * time.Millisecond)
	for _, chunk := range []string{"one", "two"} {
		if err := stream.Send(&pb.BlobReadResponse{Blob: []byte(chunk)}); err != nil {
			return err
		}
		time.Sleep(50 * time.Millisecond)
	}
	return nil
}
func (h *compatBlobHandler) Write(_ context.Context, stream pb.BlobStore_WriteStream) error {
	req, err := stream.Recv()
	if err != nil {
		return err
	}
	h.wrote = string(req.Blob)
	return stream.SendAndClose(&pb.BlobWriteResponse{})
}
func (compatBlobHandler) Delete(context.Context, *pb.BlobDeleteRequest, *pb.BlobDeleteResponse) error {
	return nil
}
func (compatBlobHandler) List(context.Context, *pb.BlobListRequest, *pb.BlobListResponse) error {
	return nil
}

func TestStoreStreamingThroughCompat(t *testing.T) {
	legacy := legacymucp.NewServer(
		legacyserver.Name("compat-store"),
		legacyserver.Address("127.0.0.1:0"),
		legacyserver.Transport(legacytransport.NewTransport()),
	)
	if err := compatv3.RegisterStoreHandler(legacy, compatStoreHandler{}); err != nil {
		t.Fatal(err)
	}
	blobHandler := &compatBlobHandler{}
	if err := compatv3.RegisterBlobStoreHandler(legacy, blobHandler); err != nil {
		t.Fatal(err)
	}
	if err := legacy.Start(); err != nil {
		t.Fatal(err)
	}
	defer legacy.Stop()

	cli := compatv3.WrapClient(legacymucpclient.NewClient(legacyclient.ContentType("application/json")))
	addrOpt := client.WithAddress(legacy.Options().Address)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	storeSvc := pb.NewStoreService("compat-store", cli)
	listStream, err := storeSvc.List(ctx, &pb.ListRequest{}, addrOpt)
	if err != nil {
		t.Fatal(err)
	}
	defer listStream.Close()
	for i, want := range []string{"a", "b"} {
		rsp, err := listStream.Recv()
		if err != nil || len(rsp.Keys) != 1 || rsp.Keys[0] != want {
			t.Fatalf("list %d: %+v err=%v", i, rsp, err)
		}
	}

	blobSvc := pb.NewBlobStoreService("compat-store", cli)
	readStream, err := blobSvc.Read(ctx, &pb.BlobReadRequest{Key: "k"}, addrOpt)
	if err != nil {
		t.Fatal(err)
	}
	defer readStream.Close()
	for i, want := range []string{"one", "two"} {
		rsp, err := readStream.Recv()
		if err != nil || string(rsp.Blob) != want {
			t.Fatalf("blob read %d: %q err=%v", i, rsp.Blob, err)
		}
	}

	writeStream, err := blobSvc.Write(ctx, addrOpt)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeStream.Send(&pb.BlobWriteRequest{Key: "k", Blob: []byte("data")}); err != nil {
		t.Fatal(err)
	}
	if _, err := writeStream.CloseAndRecv(); err != nil {
		t.Fatal(err)
	}
	if blobHandler.wrote != "data" {
		t.Fatalf("server received %q", blobHandler.wrote)
	}
}
