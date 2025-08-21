package v1

import (
	"encoding/json"
	"net/http"

	"dim.io/webhook/webhook-openapi-server/api/dtos"
	"dim.io/webhook/webhook-openapi-server/api/middlewares"
	"dim.io/webhook/webhook-openapi-server/api/utils"
	pb_webhook "dim.io/webhook/webhook-openapi-server/generated/webhook"
	"dim.io/webhook/webhook-openapi-server/internal/contexts"
	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"go.uber.org/zap"
)

type AppResource struct {
	logger     *zap.Logger
	appService pb_webhook.AppServiceClient
	validator  *middlewares.Validator
}

func NewAppResource(logger *zap.Logger, appService pb_webhook.AppServiceClient, validator *middlewares.Validator) *AppResource {
	return &AppResource{
		logger,
		appService,
		validator,
	}
}

func (r *AppResource) Create(request *restful.Request, response *restful.Response) {
	req := request.Request.Context().Value(middlewares.IN).(*dtos.CreateApp)
	apikey := contexts.ApikeyFrom(request.Request.Context())

	rateLimit := 0
	if req.Ratelimit != nil {
		rateLimit = *req.Ratelimit
	}
	descr := ""
	if req.Description != nil {
		descr = *req.Description
	}
	var metadata []byte
	var err error
	if req.Metadata != nil {
		metadata, err = json.Marshal(req.Metadata)
		if err != nil {
			r.logger.Error("create app error", zap.Error(err))
			utils.WriteGrpcError(response, err)

			return
		}
	}
	pbApp, err := r.appService.Create(request.Request.Context(), &pb_webhook.CreateAppRequest{
		OrgId:       apikey.OrgId,
		Name:        req.Name,
		Uid:         req.Uid,
		Ratelimit:   int32(rateLimit),
		Description: descr,
		Metadata:    metadata,
		AuthType:    req.AuthType,
	})

	if err != nil {
		r.logger.Error("create app error", zap.Error(err))
		utils.WriteGrpcError(response, err)

		return
	}

	app, err := pbToApp(pbApp)
	if err != nil {
		r.logger.Error("create app error", zap.Error(err))
		utils.WriteGrpcError(response, err)

		return
	}

	response.WriteEntity(app)
}

func (r *AppResource) Retrieve(request *restful.Request, response *restful.Response) {
	apikey := contexts.ApikeyFrom(request.Request.Context())
	appId := request.PathParameter("app_id")
	if len(appId) == 0 {
		response.WriteHeaderAndEntity(
			http.StatusBadRequest,
			dtos.HttpErrorOut{
				Code:   http.StatusText(http.StatusBadRequest),
				Detail: "Missing appId.",
			},
		)
		return
	}

	pbApp, err := r.appService.Retrieve(
		request.Request.Context(),
		&pb_webhook.RetrieveAppRequest{
			IdOrUid: appId,
			OrgId:   apikey.OrgId,
		})
	if err != nil {
		r.logger.Error("rpc error", zap.Error(err))
		utils.WriteGrpcError(response, err)
		return
	}

	app, err := pbToApp(pbApp)
	if err != nil {
		r.logger.Error("retrieve app error", zap.Error(err))
		utils.WriteGrpcError(response, err)

		return
	}

	response.WriteEntity(app)
}

func (r *AppResource) Update(request *restful.Request, response *restful.Response) {
	apikey := contexts.ApikeyFrom(request.Request.Context())
	appId := request.PathParameter("app_id")
	if len(appId) == 0 {
		response.WriteHeaderAndEntity(
			http.StatusBadRequest,
			dtos.HttpErrorOut{
				Code:   http.StatusText(http.StatusBadRequest),
				Detail: "Missing appId.",
			},
		)
		return
	}

	req := request.Request.Context().Value(middlewares.IN).(*dtos.UpdateApp)

	var ratelimit *int32
	if req.Ratelimit != nil {
		val := int32(*req.Ratelimit)
		ratelimit = &val
	}

	var metadata []byte
	var err error
	if req.Metadata != nil {
		metadata, err = json.Marshal(req.Metadata)
		if err != nil {
			r.logger.Error("update app error", zap.Error(err))
			utils.WriteGrpcError(response, err)
			return
		}
	}
	pbApp, err := r.appService.Update(request.Request.Context(), &pb_webhook.UpdateAppRequest{
		IdOrUid:     appId,
		OrgId:       apikey.OrgId,
		Name:        req.Name,
		Uid:         req.Uid,
		Ratelimit:   ratelimit,
		Description: req.Description,
		Metadata:    metadata,
		AuthType:    req.AuthType,
	})

	if err != nil {
		r.logger.Error("update app error", zap.Error(err))
		utils.WriteGrpcError(response, err)

		return
	}

	app, err := pbToApp(pbApp)
	if err != nil {
		r.logger.Error("update app error", zap.Error(err))
		utils.WriteGrpcError(response, err)

		return
	}

	response.WriteEntity(app)
}

func (r *AppResource) Delete(request *restful.Request, response *restful.Response) {
	apikey := contexts.ApikeyFrom(request.Request.Context())
	appId := request.PathParameter("app_id")
	if len(appId) == 0 {
		response.WriteHeaderAndEntity(
			http.StatusBadRequest,
			dtos.HttpErrorOut{
				Code:   http.StatusText(http.StatusBadRequest),
				Detail: "Missing appId.",
			},
		)
		return
	}

	_, err := r.appService.Delete(
		request.Request.Context(),
		&pb_webhook.DeleteAppRequest{
			IdOrUid: appId,
			OrgId:   apikey.OrgId,
		})

	if err != nil {
		r.logger.Error("delete app error", zap.Error(err))
		utils.WriteGrpcError(response, err)

		return
	}

	response.WriteHeader(http.StatusNoContent)
}

func (r *AppResource) List(request *restful.Request, response *restful.Response) {
	req := request.Request.Context().Value(middlewares.IN).(*dtos.BaseList)
	apikey := contexts.ApikeyFrom(request.Request.Context())
	limit := 0
	if req.Limit != nil {
		limit = *req.Limit
	}
	res, err := r.appService.List(request.Request.Context(), &pb_webhook.ListAppRequest{
		OrgId:  &apikey.OrgId,
		Cursor: req.Iterator,
		Limit:  int32(limit),
	})

	if err != nil {
		r.logger.Error("rpc error", zap.Error(err))
		utils.WriteGrpcError(response, err)
		return
	}

	apps := make([]*dtos.App, len(res.Data))

	for i, pbApp := range res.Data {
		app, err := pbToApp(pbApp)
		if err != nil {
			r.logger.Error("rpc error", zap.Error(err))
			utils.WriteGrpcError(response, err)
			return
		}

		apps[i] = app
	}

	response.WriteEntity(&dtos.Page[dtos.App]{
		Data:        apps,
		Total:       res.Total,
		HasNext:     res.HasNext,
		HasPrevious: res.HasPrev,
		EndCursor:   res.EndCursor,
		StartCursor: res.StartCursor,
		Done:        !res.HasNext,
		Iterator:    res.EndCursor,
	})
}

func pbToApp(pbApp *pb_webhook.App) (*dtos.App, error) {
	var metadata map[string]any
	if pbApp.Metadata != nil {
		err := json.Unmarshal(pbApp.Metadata, &metadata)
		if err != nil {
			return nil, err
		}
	}
	return &dtos.App{
		Id:          pbApp.Id,
		Uid:         pbApp.Uid,
		Name:        pbApp.Name,
		Ratelimit:   int(pbApp.Ratelimit),
		Description: pbApp.Description,
		Metadata:    metadata,
		AuthType:    pbApp.AuthType,
		Base: dtos.Base{
			CreatedAt: pbApp.CreatedAt.AsTime(),
			UpdatedAt: pbApp.UpdatedAt.AsTime(),
		},
	}, nil
}

func (r *AppResource) WebService(ws *restful.WebService) *restful.WebService {
	tags := []string{"apps"}

	ws.Route(ws.POST("").To(r.Create).
		Doc("Create an app").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Filter(r.validator.Validate(dtos.CreateApp{})).
		Writes(dtos.App{}). // on the response
		Returns(http.StatusCreated, "OK", dtos.App{}),
	)

	ws.Route(ws.GET("/{app_id}").To(r.Retrieve).
		Doc("get an app").
		Param(ws.PathParameter("app_id", "identifier of the app").DataType("string")).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Writes(dtos.App{}). // on the response
		Returns(http.StatusOK, "OK", dtos.App{}).
		Returns(http.StatusNotFound, "Not Found", nil))

	ws.Route(ws.PATCH("/{app_id}").To(r.Update).
		Doc("Update an app").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Filter(r.validator.Validate(dtos.UpdateApp{})).
		Writes(dtos.App{}). // on the response
		Returns(http.StatusOK, "OK", dtos.App{}).
		Returns(http.StatusNotFound, "Not Found", nil),
	)

	ws.Route(ws.DELETE("/{app_id}").To(r.Delete).
		Doc("delete an app").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Writes(dtos.App{}). // on the response
		Returns(http.StatusNoContent, "OK", nil).
		Returns(http.StatusNotFound, "Not Found", nil),
	)

	ws.Route(ws.GET("").To(r.List).
		Doc("list apps").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Filter(r.validator.ValidateForm(dtos.BaseList{})).
		Writes(dtos.Page[dtos.App]{}). // on the response
		Returns(http.StatusOK, "OK", dtos.App{}).
		Returns(http.StatusNotFound, "Not Found", nil))

	return ws
}
