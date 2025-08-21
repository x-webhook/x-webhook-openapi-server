package api

import (
	"dim.io/webhook/webhook-openapi-server/api/middlewares"
	v1 "dim.io/webhook/webhook-openapi-server/api/v1"
	"github.com/emicklei/go-restful/v3"
	"github.com/go-playground/validator/v10"
	"go.opentelemetry.io/contrib/instrumentation/github.com/emicklei/go-restful/otelrestful"
	"go.uber.org/fx"
)

func NewOTelFilter() restful.FilterFunction {
	return otelrestful.OTelFilter("webhooks-openapi-server")
}

func ProvideValidator() *validator.Validate {
	return validator.New()
}

var Module = fx.Options(
	fx.Provide(
		ProvideValidator,
		fx.Annotated{
			Name:   "otel_filter",
			Target: NewOTelFilter,
		},
		middlewares.NewAuth,
		middlewares.NewAppAuth,
		middlewares.NewRateLimit,
		middlewares.NewValidator,
	),
	fx.Provide(
		v1.NewAppResource,
		v1.NewEndpointResource,
		v1.NewEventTypeResource,
		v1.NewMessageResource,
		v1.NewMessageAttemptResource,
	),
	fx.Invoke(Routes),
)
