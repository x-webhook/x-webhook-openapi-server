package v1

import (
	"context"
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

type MessageAttemptResource struct {
	logger                *zap.Logger
	messageAttemptService pb_webhook.MessageAttemptServiceClient
	validator             *middlewares.Validator
}

func NewMessageAttemptResource(logger *zap.Logger, messageAttemptService pb_webhook.MessageAttemptServiceClient, validator *middlewares.Validator) *MessageAttemptResource {
	return &MessageAttemptResource{
		logger:                logger,
		messageAttemptService: messageAttemptService,
		validator:             validator,
	}
}

func pbToMessageAttempt(pbAttempt *pb_webhook.MessageAttempt) (*dtos.MessageAttempt, error) {
	var payload map[string]any
	if pbAttempt.Payload != nil {
		err := json.Unmarshal(pbAttempt.Payload, &payload)
		if err != nil {
			return nil, err
		}
	}
	return &dtos.MessageAttempt{
		Id:                     pbAttempt.Id,
		MsgId:                  pbAttempt.MsgId,
		OrgId:                  pbAttempt.OrgId,
		AppId:                  pbAttempt.AppId,
		EventType:              pbAttempt.EventType,
		Payload:                payload,
		PayloadRetentionPeriod: int(pbAttempt.PayloadRetentionPeriod),
		EndpointId:             pbAttempt.EndpointId,
		EndpointUrl:            pbAttempt.EndpointUrl,
		Status:                 pbAttempt.Status,
		ResponseStatusCode:     int(pbAttempt.ResponseStatusCode),
		Response:               pbAttempt.Response,
		Timestamp:              pbAttempt.Timestamp.AsTime(),
	}, nil
}

func (r *MessageAttemptResource) Retrieve(request *restful.Request, response *restful.Response) {
	id := request.PathParameter("attempt_id")
	if len(id) == 0 {
		response.WriteHeaderAndEntity(
			http.StatusBadRequest,
			dtos.HttpErrorOut{
				Code:   http.StatusText(http.StatusBadRequest),
				Detail: "Missing attempt_id.",
			},
		)
		return
	}

	pbAttempt, err := r.messageAttemptService.Retrieve(request.Request.Context(), &pb_webhook.RetrieveMessageAttemptRequest{Id: id})
	if err != nil {
		r.logger.Error("rpc error", zap.Error(err))
		utils.WriteGrpcError(response, err)
		return
	}

	attmp, err := pbToMessageAttempt(pbAttempt)
	if err != nil {
		r.logger.Error("translate pb failed", zap.Error(err))
		utils.WriteGrpcError(response, err)
		return
	}

	response.WriteEntity(attmp)
}

func (r *MessageAttemptResource) ListByMessage(request *restful.Request, response *restful.Response) {
	msgId := request.PathParameter("endpoint_id")
	if len(msgId) == 0 {
		response.WriteHeaderAndEntity(
			http.StatusBadRequest,
			dtos.HttpErrorOut{
				Code:   http.StatusText(http.StatusBadRequest),
				Detail: "Missing endpoint_id.",
			},
		)
		return
	}

	req := request.Request.Context().Value(middlewares.IN).(*dtos.ListMessageAttemptByMsg)
	// apikey := contexts.ApikeyFrom(request.Request.Context())
	app := contexts.AppFrom(request.Request.Context())
	limit := 0
	if req.Limit != nil {
		limit = *req.Limit
	}
	pbAttmpt := &pb_webhook.ListMessageAttemptRequest{
		AppId:      app.Id,
		EventTypes: req.EventTypes,
		EndpointId: req.EndpointId,
		MsgId:      &msgId,
		Status:     req.Status,
		Cursor:     req.Iterator,
		Limit:      int32(limit),
	}
	r.list(request.Request.Context(), pbAttmpt, response)
}

func (r *MessageAttemptResource) ListByEndpoint(request *restful.Request, response *restful.Response) {
	epId := request.PathParameter("endpoint_id")
	if len(epId) == 0 {
		response.WriteHeaderAndEntity(
			http.StatusBadRequest,
			dtos.HttpErrorOut{
				Code:   http.StatusText(http.StatusBadRequest),
				Detail: "Missing endpoint_id.",
			},
		)
		return
	}

	req := request.Request.Context().Value(middlewares.IN).(*dtos.ListMessageAttemptByEndpoint)
	// apikey := contexts.ApikeyFrom(request.Request.Context())
	app := contexts.AppFrom(request.Request.Context())
	limit := 0
	if req.Limit != nil {
		limit = *req.Limit
	}
	pbAttmpt := &pb_webhook.ListMessageAttemptRequest{
		AppId:      app.Id,
		EventTypes: req.EventTypes,
		EndpointId: &epId,
		MsgId:      req.MsgId,
		Status:     req.Status,
		Cursor:     req.Iterator,
		Limit:      int32(limit),
	}
	r.list(request.Request.Context(), pbAttmpt, response)
}

func (r *MessageAttemptResource) list(ctx context.Context, pbAttmpt *pb_webhook.ListMessageAttemptRequest, response *restful.Response) {
	res, err := r.messageAttemptService.List(ctx, pbAttmpt)

	if err != nil {
		r.logger.Error("rpc error", zap.Error(err))
		utils.WriteGrpcError(response, err)
		return
	}

	attmpts := make([]*dtos.MessageAttempt, len(res.Data))

	for i, pbAttmpt := range res.Data {
		attmp, err := pbToMessageAttempt(pbAttmpt)
		if err != nil {
			r.logger.Error("translate pb failed", zap.Error(err))
			utils.WriteGrpcError(response, err)
			return
		}
		attmpts[i] = attmp
	}

	response.WriteEntity(&dtos.Page[dtos.MessageAttempt]{
		Data:        attmpts,
		Total:       res.Total,
		HasNext:     res.HasNext,
		HasPrevious: res.HasPrev,
		EndCursor:   res.EndCursor,
		StartCursor: res.StartCursor,
		Done:        !res.HasNext,
		Iterator:    res.EndCursor,
	})
}

func (r *MessageAttemptResource) Resend(request *restful.Request, response *restful.Response) {
	msgId := request.PathParameter("msg_id")
	if len(msgId) == 0 {
		response.WriteHeaderAndEntity(
			http.StatusBadRequest,
			dtos.HttpErrorOut{
				Code:   http.StatusText(http.StatusBadRequest),
				Detail: "Missing msg_id.",
			},
		)
		return
	}

	appId := request.PathParameter("app_id")
	if len(msgId) == 0 {
		response.WriteHeaderAndEntity(
			http.StatusBadRequest,
			dtos.HttpErrorOut{
				Code:   http.StatusText(http.StatusBadRequest),
				Detail: "Missing app_id.",
			},
		)
		return
	}

	endpointId := request.PathParameter("endpoint_id")
	if len(msgId) == 0 {
		response.WriteHeaderAndEntity(
			http.StatusBadRequest,
			dtos.HttpErrorOut{
				Code:   http.StatusText(http.StatusBadRequest),
				Detail: "Missing endpoint_id.",
			},
		)
		return
	}

	res, err := r.messageAttemptService.ResendWebhook(request.Request.Context(), &pb_webhook.ResendWebhookRequest{
		AppId:      appId,
		MsgId:      msgId,
		EndpointId: endpointId,
	})
	if err != nil {
		r.logger.Error("rpc error", zap.Error(err))
		utils.WriteGrpcError(response, err)
		return
	}

	response.WriteEntity(&dtos.ResendWebhookReply{
		Success: res.Success,
	})
}
func (r *MessageAttemptResource) WebService(ws *restful.WebService) *restful.WebService {
	tags := []string{""}

	ws.Route(ws.GET("/{app_id}/msg/{msg_id}/attempt/{attempt_id}").To(r.Retrieve).
		Doc("get a message attempt").
		Param(ws.PathParameter("attempt_id", "identifier of the message attempt").DataType("string")).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Writes(dtos.MessageAttempt{}). // on the response
		Returns(http.StatusOK, "OK", dtos.MessageAttempt{}).
		Returns(http.StatusNotFound, "Not Found", nil))

	ws.Route(ws.GET("/{app_id}/attempt/msg/{msg_id}").To(r.ListByMessage).
		Doc("list attempt by message").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Filter(r.validator.ValidateForm(dtos.ListMessageAttemptByMsg{})).
		Writes(dtos.Page[dtos.MessageAttempt]{}). // on the response
		Returns(http.StatusOK, "OK", dtos.MessageAttempt{}).
		Returns(http.StatusNotFound, "Not Found", nil))

	ws.Route(ws.GET("/{app_id}/attempt/endpoint/{endpoint_id}").To(r.ListByEndpoint).
		Doc("list attempt by endpoint").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Filter(r.validator.ValidateForm(dtos.ListMessageAttemptByEndpoint{})).
		Writes(dtos.Page[dtos.MessageAttempt]{}). // on the response
		Returns(http.StatusOK, "OK", dtos.MessageAttempt{}).
		Returns(http.StatusNotFound, "Not Found", nil))

	ws.Route(ws.POST("/{app_id}/msg/{msg_id}/endpoint/{endpoint_id}/resend").To(r.Resend).
		Doc("resend a message to a specified endpoint").
		Param(ws.PathParameter("msg_id", "The message's Id.").DataType("string")).
		Param(ws.PathParameter("endpoint_id", "The endpoint's Id.").DataType("string")).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Writes(dtos.ResendWebhookReply{}). // on the response
		Returns(http.StatusOK, "OK", dtos.ResendWebhookReply{}))
	return ws
}
