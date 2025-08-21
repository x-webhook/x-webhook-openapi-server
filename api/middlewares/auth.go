package middlewares

import (
	"context"
	"net/http"
	"strings"

	"dim.io/webhook/webhook-openapi-server/api/dtos"
	"dim.io/webhook/webhook-openapi-server/api/utils"
	pb_webhook "dim.io/webhook/webhook-openapi-server/generated/webhook"
	"dim.io/webhook/webhook-openapi-server/internal/contexts"
	"github.com/emicklei/go-restful/v3"
	"go.uber.org/zap"
)

type Auth struct {
	logger        *zap.Logger
	apikeyService pb_webhook.ApikeyServiceClient
}

func NewAuth(logger *zap.Logger, apikeyService pb_webhook.ApikeyServiceClient) *Auth {
	return &Auth{
		logger,
		apikeyService,
	}
}

func (v *Auth) Handle(request *restful.Request, response *restful.Response, chain *restful.FilterChain) {
	authHeader := request.HeaderParameter("Authorization")
	token := strings.TrimPrefix(authHeader, "Bearer ")

	if len(token) == 0 {
		v.logger.Sugar().Errorf("token not found")
		response.WriteHeaderAndEntity(
			http.StatusBadRequest,
			dtos.HttpErrorOut{
				Code:   http.StatusText(http.StatusBadRequest),
				Detail: "Need token",
			},
		)
		return
	}

	apikey, err := v.apikeyService.FindByToken(request.Request.Context(), &pb_webhook.FindApikeyByTokenRequest{
		Token: token,
	})

	if err != nil {
		v.logger.Sugar().Errorf("error fetch apikey: %v", err)
		utils.WriteGrpcError(response, err)
		return
	}

	if apikey == nil {
		v.logger.Sugar().Errorf("apikey not found")
		response.WriteHeaderAndEntity(
			http.StatusUnauthorized,
			dtos.HttpErrorOut{
				Code:   http.StatusText(http.StatusUnauthorized),
				Detail: "Invalid token",
			},
		)

		return
	}

	ctx := context.WithValue(request.Request.Context(), contexts.ApikeyContextKey, apikey)
	request.Request = request.Request.WithContext(ctx)

	chain.ProcessFilter(request, response)
}
