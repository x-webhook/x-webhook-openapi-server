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

type EndpointResource struct {
	logger          *zap.Logger
	endpointService pb_webhook.EndpointServiceClient
	validator       *middlewares.Validator
}

func NewEndpointResource(logger *zap.Logger, endpointService pb_webhook.EndpointServiceClient, validator *middlewares.Validator) *EndpointResource {
	return &EndpointResource{
		logger:          logger,
		endpointService: endpointService,
		validator:       validator,
	}
}

func (r *EndpointResource) Create(request *restful.Request, response *restful.Response) {
	req := request.Request.Context().Value(middlewares.IN).(*dtos.CreateEndpoint)
	app := contexts.AppFrom(request.Request.Context())
	apikey := contexts.ApikeyFrom(request.Request.Context())

	var err error
	var pbRules []byte
	if req.Rules != nil {
		pbRules, err = json.Marshal(req.Rules)
		if err != nil {
			r.logger.Error("create endpoint error", zap.Error(err))
			utils.WriteGrpcError(response, err)
			return
		}
	}
	var metadata []byte
	if req.Metadata != nil {
		metadata, err = json.Marshal(req.Metadata)
		if err != nil {
			r.logger.Error("update app error", zap.Error(err))
			utils.WriteGrpcError(response, err)
			return
		}
	}
	pbEp, err := r.endpointService.Create(request.Request.Context(), &pb_webhook.CreateEndpointRequest{
		Url:           req.Url,
		Uid:           req.Uid,
		Description:   req.Description,
		FilterTypes:   req.FilterTypes,
		Secret:        req.Secret,
		Metadata:      metadata,
		Version:       int32(req.Version),
		Disabled:      req.Disabled,
		CustomHeaders: req.Headers,
		OrgId:         apikey.OrgId,
		AppId:         app.Id,
		Channels:      req.Channels,
		Rules:         pbRules,
	})
	if err != nil {
		r.logger.Error("create endpoint error", zap.Error(err))
		utils.WriteGrpcError(response, err)
		return
	}

	ep, err := pbToEndpoint(pbEp)
	if err != nil {
		r.logger.Error("translate pb to ep failed", zap.Error(err))
		utils.WriteGrpcError(response, err)
		return
	}

	response.WriteEntity(ep)
}

func (r *EndpointResource) Retrieve(request *restful.Request, response *restful.Response) {
	app := contexts.AppFrom(request.Request.Context())
	endpointId := request.PathParameter("endpoint_id")
	if len(endpointId) == 0 {
		response.WriteHeaderAndEntity(
			http.StatusBadRequest,
			dtos.HttpErrorOut{
				Code:   http.StatusText(http.StatusBadRequest),
				Detail: "Missing endpointId.",
			},
		)
		return
	}

	pbEp, err := r.endpointService.Retrieve(
		request.Request.Context(),
		&pb_webhook.RetrieveEndpointRequest{
			IdOrUid: endpointId,
			AppId:   app.Id,
		})
	if err != nil {
		r.logger.Error("rpc error", zap.Error(err))

		utils.WriteGrpcError(response, err)
		return
	}

	ep, err := pbToEndpoint(pbEp)
	if err != nil {
		r.logger.Error("translate pb to ep failed", zap.Error(err))
		utils.WriteGrpcError(response, err)
		return
	}

	response.WriteEntity(ep)
}

func (r *EndpointResource) Update(request *restful.Request, response *restful.Response) {
	app := contexts.AppFrom(request.Request.Context())
	endpointId := request.PathParameter("endpoint_id")
	if len(endpointId) == 0 {
		response.WriteHeaderAndEntity(
			http.StatusBadRequest,
			dtos.HttpErrorOut{
				Code:   http.StatusText(http.StatusBadRequest),
				Detail: "Missing endpointId.",
			},
		)
		return
	}

	req := request.Request.Context().Value(middlewares.IN).(*dtos.UpdateEndpoint)
	var metadata []byte
	var err error
	if req.Metadata != nil {
		metadata, err = json.Marshal(req.Metadata)
		if err != nil {
			r.logger.Error("update endpoint error", zap.Error(err))
			utils.WriteGrpcError(response, err)
			return
		}
	}
	var pbRules []byte
	if req.Rules != nil {
		pbRules, err = json.Marshal(req.Rules)
		if err != nil {
			r.logger.Error("update endpoint error", zap.Error(err))
			utils.WriteGrpcError(response, err)
			return
		}
	}
	pbEp, err := r.endpointService.Update(request.Request.Context(), &pb_webhook.UpdateEndpointRequest{
		AppId:         app.Id,
		IdOrUid:       endpointId,
		Url:           req.Url,
		Uid:           req.Uid,
		Description:   req.Description,
		FilterTypes:   req.FilterTypes,
		Secret:        req.Secret,
		Metadata:      metadata,
		Version:       req.Version,
		CustomHeaders: req.Headers,
		Disabled:      req.Disabled,
		Channels:      req.Channels,
		Rules:         pbRules,
	})
	if err != nil {
		r.logger.Error("rpc error", zap.Error(err))
		utils.WriteGrpcError(response, err)

		return
	}

	ep, err := pbToEndpoint(pbEp)
	if err != nil {
		r.logger.Error("translate pb to ep failed", zap.Error(err))
		utils.WriteGrpcError(response, err)
		return
	}

	response.WriteEntity(ep)
}

func (r *EndpointResource) Delete(request *restful.Request, response *restful.Response) {
	app := contexts.AppFrom(request.Request.Context())
	endpointId := request.PathParameter("endpoint_id")
	if len(endpointId) == 0 {
		response.WriteHeaderAndEntity(
			http.StatusBadRequest,
			dtos.HttpErrorOut{
				Code:   http.StatusText(http.StatusBadRequest),
				Detail: "Missing endpointId.",
			},
		)
		return
	}

	_, err := r.endpointService.Delete(
		request.Request.Context(),
		&pb_webhook.DeleteEndpointRequest{
			IdOrUid: endpointId,
			AppId:   app.Id,
		})
	if err != nil {
		r.logger.Error("rpc error", zap.Error(err))

		utils.WriteGrpcError(response, err)
		return
	}

	response.WriteHeader(http.StatusNoContent)
}

func (r *EndpointResource) List(request *restful.Request, response *restful.Response) {
	req := request.Request.Context().Value(middlewares.IN).(*dtos.BaseList)
	apikey := contexts.ApikeyFrom(request.Request.Context())
	app := contexts.AppFrom(request.Request.Context())

	limit := 0
	if req.Limit != nil {
		limit = *req.Limit
	}
	res, err := r.endpointService.List(request.Request.Context(), &pb_webhook.ListEndpointRequest{
		OrgId:  &apikey.OrgId,
		AppId:  &app.Id,
		Cursor: req.Iterator,
		Limit:  int32(limit),
	})

	if err != nil {
		r.logger.Error("rpc error", zap.Error(err))
		utils.WriteGrpcError(response, err)
		return
	}

	eps := make([]*dtos.Endpoint, len(res.Data))
	for i, pbEp := range res.Data {
		ep, err := pbToEndpoint(pbEp)
		if err != nil {
			r.logger.Error("translate pb to ep failed", zap.Error(err))
			utils.WriteGrpcError(response, err)
			return
		}

		eps[i] = ep
	}

	response.WriteEntity(&dtos.Page[dtos.Endpoint]{
		Data:        eps,
		Total:       res.Total,
		HasNext:     res.HasNext,
		HasPrevious: res.HasPrev,
		EndCursor:   res.EndCursor,
		StartCursor: res.StartCursor,
		Done:        !res.HasNext,
		Iterator:    res.EndCursor,
	})
}

func pbToEndpoint(pbEp *pb_webhook.Endpoint) (*dtos.Endpoint, error) {
	var rules map[string]any
	if pbEp.Rules != nil {
		err := json.Unmarshal(pbEp.Rules, &rules)
		if err != nil {
			return nil, err
		}
	}
	var metadata map[string]any
	if pbEp.Metadata != nil {
		err := json.Unmarshal(pbEp.Metadata, &metadata)
		if err != nil {
			return nil, err
		}
	}
	return &dtos.Endpoint{
		Id:          pbEp.Id,
		Url:         pbEp.Url,
		Description: pbEp.Description,
		FilterTypes: pbEp.FilterTypes,
		Secret:      pbEp.Secret,
		Metadata:    metadata,
		Headers:     pbEp.CustomHeaders,
		Version:     int(pbEp.Version),
		Disabled:    pbEp.Disabled,
		Channels:    pbEp.Channels,
		Rules:       rules,
		Base: dtos.Base{
			CreatedAt: pbEp.CreatedAt.AsTime(),
			UpdatedAt: pbEp.UpdatedAt.AsTime(),
		},
	}, nil
}

func (r *EndpointResource) WebService(ws *restful.WebService) *restful.WebService {
	tags := []string{"Endpoint"}

	ws.Route(ws.POST("/{app_id}/endpoint").To(r.Create).
		Doc("Create an endpoint").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Filter(r.validator.Validate(dtos.CreateEndpoint{})).
		Writes(dtos.Endpoint{}). // on the response
		Returns(http.StatusCreated, "OK", dtos.Endpoint{}),
	)

	ws.Route(ws.GET("/{app_id}/endpoint/{endpoint_id}").To(r.Retrieve).
		Doc("Get an endpoint").
		Param(ws.PathParameter("endpoint_id", "identifier of the endpoint").DataType("string")).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Writes(dtos.Endpoint{}). // on the response
		Returns(http.StatusOK, "OK", dtos.Endpoint{}).
		Returns(http.StatusNotFound, "Not Found", nil),
	)

	ws.Route(ws.PATCH("/{app_id}/endpoint/{endpoint_id}").To(r.Update).
		Doc("Update an endpoint").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Filter(r.validator.Validate(dtos.UpdateEndpoint{})).
		Writes(dtos.Endpoint{}). // on the response
		Returns(http.StatusOK, "OK", dtos.Endpoint{}).
		Returns(http.StatusNotFound, "Not Found", nil),
	)

	ws.Route(ws.DELETE("/{app_id}/endpoint/{endpoint_id}").To(r.Delete).
		Doc("Delete an endpoint").
		Param(ws.PathParameter("endpoint_id", "identifier of the endpoint").DataType("string")).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Writes(dtos.Endpoint{}). // on the response
		Returns(http.StatusNoContent, "OK", nil).
		Returns(http.StatusNotFound, "Not Found", nil))

	ws.Route(ws.GET("/{app_id}/endpoint").To(r.List).
		Doc("list endpoints").
		Param(ws.QueryParameter("limit", "Limit the number of returned items").DataType("integer").DefaultValue("20")).
		Param(ws.QueryParameter("cursor", "cursor").DataType("string")).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Filter(r.validator.ValidateForm(dtos.BaseList{})).
		Writes(dtos.Page[dtos.Endpoint]{}). // on the response
		Returns(http.StatusOK, "OK", dtos.Endpoint{}).
		Returns(http.StatusNotFound, "Not Found", nil))

	return ws
}
