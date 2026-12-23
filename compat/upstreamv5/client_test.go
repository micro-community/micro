package upstreamv5_test

import (
	"context"
	"testing"
	"time"

	publicclient "github.com/micro-community/micro/v6/client"
	publicbytes "github.com/micro-community/micro/v6/codec/bytes"
	compat "github.com/micro-community/micro/v6/compat/upstreamv5"
	pb "github.com/micro-community/micro/v6/proto/alert"
	upstreamclient "github.com/micro/micro/v5/service/client"
	upstreamgrpcclient "github.com/micro/micro/v5/service/client/grpc"
	upstreamserver "github.com/micro/micro/v5/service/server"
	upstreamgrpc "github.com/micro/micro/v5/service/server/grpc"
)

type upstreamV5AlertHandler struct{}

func (upstreamV5AlertHandler) ReportEvent(context.Context, *pb.ReportEventRequest, *pb.ReportEventResponse) error {
	return nil
}

func TestPublicClientThroughOriginalUpstreamV5(t *testing.T) {
	original := upstreamgrpc.NewServer(
		upstreamserver.Name("upstream-v5-alert"),
		upstreamserver.Address("127.0.0.1:0"),
	)
	if err := pb.RegisterAlertHandler(compat.WrapServer(original), upstreamV5AlertHandler{}); err != nil {
		t.Fatal(err)
	}
	if err := original.Start(); err != nil {
		t.Fatal(err)
	}
	defer original.Stop()

	originalClient := upstreamgrpcclient.NewClient(upstreamclient.ContentType("application/json"))
	cli := compat.WrapClient(originalClient)
	service := pb.NewAlertService("upstream-v5-alert", cli)
	address := publicclient.WithAddress(original.Options().Address)

	// A background context verifies that zero public CallOptions inherit the
	// original client defaults instead of producing a zero request timeout.
	ctx := context.Background()
	if _, err := service.ReportEvent(ctx, &pb.ReportEventRequest{Event: &pb.Event{Category: "generated"}}, address); err != nil {
		t.Fatal(err)
	}

	req := cli.NewRequest("upstream-v5-alert", "Alert.ReportEvent", &publicbytes.Frame{Data: []byte(`{"event":{"category":"raw"}}`)})
	var response publicbytes.Frame
	if err := cli.Call(ctx, req, &response, address); err != nil {
		t.Fatal(err)
	}
	if len(response.Data) == 0 {
		t.Fatal("empty raw response")
	}
}

func TestPublicCallOptionsThroughOriginalUpstreamV5(t *testing.T) {
	original := upstreamgrpc.NewServer(
		upstreamserver.Name("upstream-v5-options"),
		upstreamserver.Address("127.0.0.1:0"),
	)
	if err := pb.RegisterAlertHandler(compat.WrapServer(original), upstreamV5AlertHandler{}); err != nil {
		t.Fatal(err)
	}
	if err := original.Start(); err != nil {
		t.Fatal(err)
	}
	defer original.Stop()
	cli := compat.WrapClient(upstreamgrpcclient.NewClient(upstreamclient.ContentType("application/json")))
	service := pb.NewAlertService("upstream-v5-options", cli)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := service.ReportEvent(ctx, &pb.ReportEventRequest{Event: &pb.Event{Category: "options"}}, publicclient.WithAddress(original.Options().Address)); err != nil {
		t.Fatal(err)
	}
}
