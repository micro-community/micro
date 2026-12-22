package server

import (
	compatv3 "github.com/micro-community/micro/v6/compat/v3"
	pb "github.com/micro-community/micro/v6/proto/auth"
	"github.com/micro-community/micro/v6/service"
	"github.com/micro-community/micro/v6/service/auth"
	"github.com/micro-community/micro/v6/service/auth/handler"
	"github.com/micro-community/micro/v6/service/logger"
	"github.com/micro-community/micro/v6/service/store"
	"github.com/micro-community/micro/v6/util/auth/token"
	"github.com/micro-community/micro/v6/util/auth/token/jwt"
	"github.com/urfave/cli/v2"
)

// Flags specific to the router
var Flags = []cli.Flag{
	&cli.BoolFlag{
		Name:    "disable_admin",
		EnvVars: []string{"MICRO_AUTH_DISABLE_ADMIN"},
		Usage:   "Prevent generation of default accounts in namespaces. Recommended in production to avoid the default admin/micro credentials",
	},
}

const (
	name    = "auth"
	address = ":8010"
)

// Run the auth service
func Run(ctx *cli.Context) error {
	srv := service.New(
		service.Name(name),
		service.Address(address),
	)

	// setup the handlers
	ruleH := &handler.Rules{}
	authH := &handler.Auth{
		DisableAdmin: ctx.Bool("disable_admin"),
	}

	// setup the auth handler to use JWTs
	authH.TokenProvider = jwt.NewTokenProvider(
		token.WithPublicKey(auth.DefaultAuth.Options().PublicKey),
		token.WithPrivateKey(auth.DefaultAuth.Options().PrivateKey),
	)

	// set the handlers store
	store.DefaultStore.Init(store.Table("auth"))
	authH.Init(auth.Store(store.DefaultStore))
	ruleH.Init(auth.Store(store.DefaultStore))

	// register handlers
	pb.RegisterAuthHandler(compatv3.WrapServer(srv.Server()), authH)
	pb.RegisterRulesHandler(compatv3.WrapServer(srv.Server()), ruleH)
	pb.RegisterAccountsHandler(compatv3.WrapServer(srv.Server()), authH)

	// run service
	if err := srv.Run(); err != nil {
		logger.Fatal(err)
	}
	return nil
}
