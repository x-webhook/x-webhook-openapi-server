package di

import (
	"context"
	"fmt"

	"dim.io/webhook/webhook-openapi-server/api"
	"github.com/gorilla/mux"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

type Server interface {
	Start() error
	Stop() error
	Scheme() string
	Addr() string
}

func RunServer(lc fx.Lifecycle, server Server, logger *zap.Logger) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go server.Start()
			logger.Info(fmt.Sprintf("Serving %s traffic", server.Scheme()), zap.String("addr", server.Addr()))

			return nil
		},
		OnStop: func(ctx context.Context) error {
			return server.Stop()
		},
	})
}

func App() *fx.App {
	return fx.New(
		fx.Provide(
			NewViper,
			zap.NewDevelopment,
			mux.NewRouter,
			ProvideRestfulServer,
			ProvideRedis,
			ProvideRateLimiter,
		),
		TelemetryModule,
		api.Module,
		ClientModule,
		fx.Invoke(RunServer),
	)
}
