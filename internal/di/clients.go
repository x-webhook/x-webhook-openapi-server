package di

import (
	"context"

	pb_webhook "dim.io/webhook/webhook-openapi-server/generated/webhook"
	"github.com/duolacloud/micro/grpc/client"
	"github.com/spf13/viper"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.uber.org/fx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func NewWebhookGrpcClient(viper *viper.Viper) (*grpc.ClientConn, error) {
	address := viper.GetString("WEBHOOK_SERVICE_ADDRESS")
	if len(address) == 0 {
		address = "127.0.0.1:50052"
	}

	return client.Dial(context.Background(), address,
		client.WithLoadBalance(),
		client.WithSecure(insecure.NewCredentials()),
		client.WithStatsHandler(otelgrpc.NewClientHandler()),
	)
}

type GrpcContext struct {
	fx.In
	WebhookConn *grpc.ClientConn `name:"webhook-grpc-conn"`
}

func NewGrpcOrgClient(in GrpcContext) pb_webhook.OrgServiceClient {
	return pb_webhook.NewOrgServiceClient(in.WebhookConn)
}

func NewGrpcAppClient(in GrpcContext) pb_webhook.AppServiceClient {
	return pb_webhook.NewAppServiceClient(in.WebhookConn)
}

func NewGrpcApikeyClient(in GrpcContext) pb_webhook.ApikeyServiceClient {
	return pb_webhook.NewApikeyServiceClient(in.WebhookConn)
}

func NewGrpcEventTypeClient(in GrpcContext) pb_webhook.EventTypeServiceClient {
	return pb_webhook.NewEventTypeServiceClient(in.WebhookConn)
}

func NewGrpcEndpointClient(in GrpcContext) pb_webhook.EndpointServiceClient {
	return pb_webhook.NewEndpointServiceClient(in.WebhookConn)
}

func NewGrpcMessageClient(in GrpcContext) pb_webhook.MessageServiceClient {
	return pb_webhook.NewMessageServiceClient(in.WebhookConn)
}

func NewGrpcMessageAttemptClient(in GrpcContext) pb_webhook.MessageAttemptServiceClient {
	return pb_webhook.NewMessageAttemptServiceClient(in.WebhookConn)
}

var ClientModule = fx.Options(
	fx.Provide(
		fx.Annotated{
			Name:   "webhook-grpc-conn",
			Target: NewWebhookGrpcClient,
		},
		NewGrpcOrgClient,
		NewGrpcAppClient,
		NewGrpcApikeyClient,
		NewGrpcEventTypeClient,
		NewGrpcEndpointClient,
		NewGrpcMessageClient,
		NewGrpcMessageAttemptClient,
	),
)
