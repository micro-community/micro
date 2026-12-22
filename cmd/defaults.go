package cmd

import (
	"github.com/micro-community/micro/v6/service/auth"
	authSrv "github.com/micro-community/micro/v6/service/auth/client"
	"github.com/micro-community/micro/v6/service/broker"
	brokerSrv "github.com/micro-community/micro/v6/service/broker/client"
	"github.com/micro-community/micro/v6/service/client"
	grpcCli "github.com/micro-community/micro/v6/service/client/grpc"
	"github.com/micro-community/micro/v6/service/events"
	eventsSrv "github.com/micro-community/micro/v6/service/events/client"
	"github.com/micro-community/micro/v6/service/metrics"
	noopMet "github.com/micro-community/micro/v6/service/metrics/noop"
	"github.com/micro-community/micro/v6/service/network"
	mucpNet "github.com/micro-community/micro/v6/service/network/mucp"
	"github.com/micro-community/micro/v6/service/registry"
	registrySrv "github.com/micro-community/micro/v6/service/registry/client"
	"github.com/micro-community/micro/v6/service/router"
	routerSrv "github.com/micro-community/micro/v6/service/router/client"
	"github.com/micro-community/micro/v6/service/runtime"
	runtimeSrv "github.com/micro-community/micro/v6/service/runtime/client"
	"github.com/micro-community/micro/v6/service/server"
	grpcSvr "github.com/micro-community/micro/v6/service/server/grpc"
	"github.com/micro-community/micro/v6/service/store"
	storeSrv "github.com/micro-community/micro/v6/service/store/client"
)

// setupDefaults sets the default auth, broker etc implementations incase they arent configured by
// a profile. The default implementations are always the RPC implementations.
func setupDefaults() {
	client.DefaultClient = grpcCli.NewClient()
	server.DefaultServer = grpcSvr.NewServer()
	network.DefaultNetwork = mucpNet.NewNetwork()
	metrics.DefaultMetricsReporter = noopMet.New()

	// setup rpc implementations after the client is configured
	auth.DefaultAuth = authSrv.NewAuth()
	broker.DefaultBroker = brokerSrv.NewBroker()
	events.DefaultStream = eventsSrv.NewStream()
	events.DefaultStore = eventsSrv.NewStore()
	registry.DefaultRegistry = registrySrv.NewRegistry()
	router.DefaultRouter = routerSrv.NewRouter()
	store.DefaultStore = storeSrv.NewStore()
	store.DefaultBlobStore = storeSrv.NewBlobStore()
	runtime.DefaultRuntime = runtimeSrv.NewRuntime()
}
