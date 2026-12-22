package server

import (
	compatv3 "github.com/micro-community/micro/v6/compat/v3"
	"log"

	"github.com/micro-community/micro/v6/service"
	"github.com/micro-community/micro/v6/service/store/handler"
	"github.com/urfave/cli/v2"
)

var (
	// name of the store service
	name = "store"
	// address is the store address
	address = ":8002"
)

// Run micro store
func Run(ctx *cli.Context) error {
	if len(ctx.String("server_name")) > 0 {
		name = ctx.String("server_name")
	}
	if len(ctx.String("address")) > 0 {
		address = ctx.String("address")
	}

	// Initialize service
	service := service.New(
		service.Name(name),
		service.Address(address),
	)

	// the store handler
	compatv3.RegisterStoreHandler(service.Server(), &handler.Store{
		Stores: make(map[string]bool),
	})

	// the blob store handler
	compatv3.RegisterBlobStoreHandler(service.Server(), new(handler.BlobStore))

	// start the service
	if err := service.Run(); err != nil {
		log.Fatal(err)
	}
	return nil
}
