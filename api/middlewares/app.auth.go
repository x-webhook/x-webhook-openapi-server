package middlewares

import (
	"context"
	"net/http"

	"dim.io/webhook/webhook-openapi-server/api/dtos"
	"dim.io/webhook/webhook-openapi-server/api/utils"
	pb_webhook "dim.io/webhook/webhook-openapi-server/generated/webhook"
	"dim.io/webhook/webhook-openapi-server/internal/contexts"
	"github.com/emicklei/go-restful/v3"
	"go.uber.org/zap"
)

type AppAuth struct {
	logger           *zap.Logger
	appServiceClient pb_webhook.AppServiceClient
}

func NewAppAuth(logger *zap.Logger, appServiceClient pb_webhook.AppServiceClient) *AppAuth {
	return &AppAuth{
		logger,
		appServiceClient,
	}
}

func (m *AppAuth) Handle(req *restful.Request, resp *restful.Response, chain *restful.FilterChain) {
	appId := req.PathParameter("app_id")
	if len(appId) == 0 {
		chain.ProcessFilter(req, resp)
		return
	}

	// Only handle app-level ratelimit
	apikey := contexts.ApikeyFrom(req.Request.Context())
	if apikey == nil {
		m.logger.Sugar().Errorf("apikey not found from context")
		resp.WriteHeaderAndEntity(
			http.StatusUnauthorized,
			dtos.HttpErrorOut{
				Code:   http.StatusText(http.StatusUnauthorized),
				Detail: "Resource unauthorized.",
			},
		)
		return
	}

	app, err := m.appServiceClient.Retrieve(
		req.Request.Context(),
		&pb_webhook.RetrieveAppRequest{
			IdOrUid: appId,
			OrgId:   apikey.OrgId,
		})
	if err != nil {
		m.logger.Sugar().Errorf("app not found, err %v, appid %s", err, appId)
		// If it's a GET request, return APP not found
		if req.Request.Method == http.MethodGet {
			utils.WriteGrpcError(resp, err)
			return
		}

		resp.WriteHeaderAndEntity(
			http.StatusUnauthorized,
			dtos.HttpErrorOut{
				Code:   http.StatusText(http.StatusUnauthorized),
				Detail: "Resource unauthorized.",
			},
		)
		return
	}

	// The specified app does not exist in the current org
	if app == nil {
		m.logger.Sugar().Errorf("app not exists, appId %s", appId)

		resp.WriteHeaderAndEntity(
			http.StatusUnauthorized,
			dtos.HttpErrorOut{
				Code:   http.StatusText(http.StatusNotFound),
				Detail: "Application not found.",
			},
		)
		return
	}

	ctx := context.WithValue(req.Request.Context(), contexts.AppContextKey, app)
	req.Request = req.Request.WithContext(ctx)

	chain.ProcessFilter(req, resp)
}
