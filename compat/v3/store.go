package v3

import (
	"context"

	pb "github.com/micro-community/micro/v3/proto/store"
	legacyserver "github.com/micro-community/micro/v3/service/server"
)

// RegisterStoreHandler registers a public StoreHandler on a legacy server,
// including the server-streaming List endpoint.
func RegisterStoreHandler(s legacyserver.Server, hdlr pb.StoreHandler, opts ...legacyserver.HandlerOption) error {
	type store interface {
		Read(ctx context.Context, in *pb.ReadRequest, out *pb.ReadResponse) error
		Write(ctx context.Context, in *pb.WriteRequest, out *pb.WriteResponse) error
		Delete(ctx context.Context, in *pb.DeleteRequest, out *pb.DeleteResponse) error
		List(ctx context.Context, stream legacyserver.Stream) error
		Databases(ctx context.Context, in *pb.DatabasesRequest, out *pb.DatabasesResponse) error
		Tables(ctx context.Context, in *pb.TablesRequest, out *pb.TablesResponse) error
	}
	type Store struct{ store }
	h := &storeCompatHandler{hdlr}
	return s.Handle(s.NewHandler(&Store{h}, opts...))
}

type storeCompatHandler struct{ pb.StoreHandler }

func (h *storeCompatHandler) Read(ctx context.Context, in *pb.ReadRequest, out *pb.ReadResponse) error {
	return h.StoreHandler.Read(ctx, in, out)
}
func (h *storeCompatHandler) Write(ctx context.Context, in *pb.WriteRequest, out *pb.WriteResponse) error {
	return h.StoreHandler.Write(ctx, in, out)
}
func (h *storeCompatHandler) Delete(ctx context.Context, in *pb.DeleteRequest, out *pb.DeleteResponse) error {
	return h.StoreHandler.Delete(ctx, in, out)
}
func (h *storeCompatHandler) Databases(ctx context.Context, in *pb.DatabasesRequest, out *pb.DatabasesResponse) error {
	return h.StoreHandler.Databases(ctx, in, out)
}
func (h *storeCompatHandler) Tables(ctx context.Context, in *pb.TablesRequest, out *pb.TablesResponse) error {
	return h.StoreHandler.Tables(ctx, in, out)
}
func (h *storeCompatHandler) List(ctx context.Context, stream legacyserver.Stream) error {
	req := new(pb.ListRequest)
	if err := stream.Recv(req); err != nil {
		return err
	}
	return h.StoreHandler.List(ctx, req, &storeListStream{stream: stream})
}

type storeListStream struct{ stream legacyserver.Stream }

func (s *storeListStream) Context() context.Context      { return s.stream.Context() }
func (s *storeListStream) SendMsg(m interface{}) error   { return s.stream.Send(m) }
func (s *storeListStream) RecvMsg(m interface{}) error   { return s.stream.Recv(m) }
func (s *storeListStream) Close() error                  { return s.stream.Close() }
func (s *storeListStream) Send(m *pb.ListResponse) error { return s.stream.Send(m) }

// RegisterBlobStoreHandler registers a public BlobStoreHandler on a legacy
// server, including the server-streaming Read and client-streaming Write.
func RegisterBlobStoreHandler(s legacyserver.Server, hdlr pb.BlobStoreHandler, opts ...legacyserver.HandlerOption) error {
	type blobStore interface {
		Read(ctx context.Context, stream legacyserver.Stream) error
		Write(ctx context.Context, stream legacyserver.Stream) error
		Delete(ctx context.Context, in *pb.BlobDeleteRequest, out *pb.BlobDeleteResponse) error
		List(ctx context.Context, in *pb.BlobListRequest, out *pb.BlobListResponse) error
	}
	type BlobStore struct{ blobStore }
	h := &blobStoreCompatHandler{hdlr}
	return s.Handle(s.NewHandler(&BlobStore{h}, opts...))
}

type blobStoreCompatHandler struct{ pb.BlobStoreHandler }

func (h *blobStoreCompatHandler) Delete(ctx context.Context, in *pb.BlobDeleteRequest, out *pb.BlobDeleteResponse) error {
	return h.BlobStoreHandler.Delete(ctx, in, out)
}
func (h *blobStoreCompatHandler) List(ctx context.Context, in *pb.BlobListRequest, out *pb.BlobListResponse) error {
	return h.BlobStoreHandler.List(ctx, in, out)
}
func (h *blobStoreCompatHandler) Read(ctx context.Context, stream legacyserver.Stream) error {
	req := new(pb.BlobReadRequest)
	if err := stream.Recv(req); err != nil {
		return err
	}
	return h.BlobStoreHandler.Read(ctx, req, &blobReadStream{stream: stream})
}
func (h *blobStoreCompatHandler) Write(ctx context.Context, stream legacyserver.Stream) error {
	return h.BlobStoreHandler.Write(ctx, &blobWriteStream{stream: stream})
}

type blobReadStream struct{ stream legacyserver.Stream }

func (s *blobReadStream) Context() context.Context          { return s.stream.Context() }
func (s *blobReadStream) SendMsg(m interface{}) error       { return s.stream.Send(m) }
func (s *blobReadStream) RecvMsg(m interface{}) error       { return s.stream.Recv(m) }
func (s *blobReadStream) Close() error                      { return s.stream.Close() }
func (s *blobReadStream) Send(m *pb.BlobReadResponse) error { return s.stream.Send(m) }

type blobWriteStream struct{ stream legacyserver.Stream }

func (s *blobWriteStream) Context() context.Context    { return s.stream.Context() }
func (s *blobWriteStream) SendMsg(m interface{}) error { return s.stream.Send(m) }
func (s *blobWriteStream) RecvMsg(m interface{}) error { return s.stream.Recv(m) }
func (s *blobWriteStream) SendAndClose(m *pb.BlobWriteResponse) error {
	if err := s.stream.Send(m); err != nil {
		return err
	}
	return s.stream.Close()
}
func (s *blobWriteStream) Recv() (*pb.BlobWriteRequest, error) {
	req := new(pb.BlobWriteRequest)
	if err := s.stream.Recv(req); err != nil {
		return nil, err
	}
	return req, nil
}
