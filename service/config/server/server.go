package server

import (
	compatv3 "github.com/micro-community/micro/v3/compat/v3"
	pb "github.com/micro-community/micro/v3/proto/config"
	"github.com/micro-community/micro/v3/service"
	"github.com/micro-community/micro/v3/service/config/handler"
	"github.com/micro-community/micro/v3/service/logger"
	"github.com/micro-community/micro/v3/service/store"
	"github.com/urfave/cli/v2"
)

const (
	name    = "config"
	address = ":8001"
)

var (
	// Flags specific to the config service
	Flags = []cli.Flag{
		&cli.StringFlag{
			Name:    "watch_topic",
			EnvVars: []string{"MICRO_CONFIG_SECRET_KEY"},
			Usage:   "watch the change event.",
		},
	}
)

// Run micro config
func Run(c *cli.Context) error {
	srv := service.New(
		service.Name(name),
		service.Address(address),
	)

	store.DefaultStore.Init(store.Table("config"))

	// register the handler
	pb.RegisterConfigHandler(compatv3.WrapServer(srv.Server()), handler.NewConfig(c.String("config_secret_key")))
	// register the subscriber
	//srv.Subscribe(watchTopic, new(watcher))

	if err := srv.Run(); err != nil {
		logger.Fatal(err)
	}
	return nil
}
