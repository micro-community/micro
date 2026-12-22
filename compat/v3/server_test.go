package v3_test

import (
	"context"
	"testing"
	"time"

	"github.com/micro-community/micro/v3/client"
	publicbytes "github.com/micro-community/micro/v3/codec/bytes"
	compatv3 "github.com/micro-community/micro/v3/compat/v3"
	pb "github.com/micro-community/micro/v3/proto/alert"
	legacyclient "github.com/micro-community/micro/v3/service/client"
	legacymucpclient "github.com/micro-community/micro/v3/service/client/mucp"
	legacytransport "github.com/micro-community/micro/v3/service/network/transport/http"
	legacyserver "github.com/micro-community/micro/v3/service/server"
	legacymucp "github.com/micro-community/micro/v3/service/server/mucp"
)

type compatAlertHandler struct{}

func (compatAlertHandler) ReportEvent(context.Context, *pb.ReportEventRequest, *pb.ReportEventResponse) error {
	return nil
}

func TestPublicGeneratedHandlerOnLegacyServer(t *testing.T) {
	legacy := legacymucp.NewServer(
		legacyserver.Name("compat-alert"),
		legacyserver.Address("127.0.0.1:0"),
		legacyserver.Transport(legacytransport.NewTransport()),
	)
	if err := pb.RegisterAlertHandler(compatv3.WrapServer(legacy), compatAlertHandler{}); err != nil {
		t.Fatalf("register: %v", err)
	}
	if err := legacy.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer legacy.Stop()

	cli := client.NewClient(client.ContentType("application/json"))
	svc := pb.NewAlertService("compat-alert", cli)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := svc.ReportEvent(ctx, &pb.ReportEventRequest{Event: &pb.Event{Category: "compat"}}, client.WithAddress(legacy.Options().Address))
	if err != nil {
		t.Fatalf("call: %v", err)
	}
}

func TestLegacyClientDrivesPublicGeneratedClient(t *testing.T) {
	legacy := legacymucp.NewServer(
		legacyserver.Name("compat-alert-client"),
		legacyserver.Address("127.0.0.1:0"),
		legacyserver.Transport(legacytransport.NewTransport()),
	)
	if err := pb.RegisterAlertHandler(compatv3.WrapServer(legacy), compatAlertHandler{}); err != nil {
		t.Fatalf("register: %v", err)
	}
	if err := legacy.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer legacy.Stop()

	legacyClient := legacymucpclient.NewClient(legacyclient.ContentType("application/json"))
	svc := pb.NewAlertService("compat-alert-client", compatv3.WrapClient(legacyClient))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := svc.ReportEvent(ctx, &pb.ReportEventRequest{Event: &pb.Event{Category: "compat"}}, client.WithAddress(legacy.Options().Address))
	if err != nil {
		t.Fatalf("call: %v", err)
	}
}

func TestPublicRawFrameThroughLegacyClient(t *testing.T) {
	legacy := legacymucp.NewServer(
		legacyserver.Name("compat-raw-frame"),
		legacyserver.Address("127.0.0.1:0"),
		legacyserver.Transport(legacytransport.NewTransport()),
	)
	if err := pb.RegisterAlertHandler(compatv3.WrapServer(legacy), compatAlertHandler{}); err != nil {
		t.Fatal(err)
	}
	if err := legacy.Start(); err != nil {
		t.Fatal(err)
	}
	defer legacy.Stop()

	legacyClient := legacymucpclient.NewClient(legacyclient.ContentType("application/json"))
	cli := compatv3.WrapClient(legacyClient)
	ctx := context.Background()
	req := cli.NewRequest("compat-raw-frame", "Alert.ReportEvent", &publicbytes.Frame{Data: []byte(`{"event":{"category":"raw"}}`)})
	var response publicbytes.Frame
	if err := cli.Call(ctx, req, &response, client.WithAddress(legacy.Options().Address)); err != nil {
		t.Fatal(err)
	}
	if len(response.Data) == 0 {
		t.Fatal("empty raw response")
	}
}
