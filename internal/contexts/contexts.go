package contexts

import (
	"context"

	pb_webhook "dim.io/webhook/webhook-openapi-server/generated/webhook"
)

type ContextKey int

const (
	ApikeyContextKey ContextKey = iota
	AppContextKey    ContextKey = iota
)

func ApikeyFrom(ctx context.Context) *pb_webhook.Apikey {
	var apikey *pb_webhook.Apikey
	apikey, ok := ctx.Value(ApikeyContextKey).(*pb_webhook.Apikey)
	if !ok {
		return nil
	}

	return apikey
}

func AppFrom(ctx context.Context) *pb_webhook.App {
	var app *pb_webhook.App
	app, ok := ctx.Value(AppContextKey).(*pb_webhook.App)
	if !ok {
		return nil
	}

	return app
}
