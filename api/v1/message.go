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

type MessageResource struct {
	logger         *zap.Logger
	messageService pb_webhook.MessageServiceClient
	validator      *middlewares.Validator
}

func NewMessageResource(logger *zap.Logger, messageService pb_webhook.MessageServiceClient, validator *middlewares.Validator) *MessageResource {
	return &MessageResource{
		logger:         logger,
		messageService: messageService,
		validator:      validator,
	}
}

func (r *MessageResource) Create(request *restful.Request, response *restful.Response) {
	req := request.Request.Context().Value(middlewares.IN).(*dtos.CreateMessageRequest)
	app := contexts.AppFrom(request.Request.Context())
	apikey := contexts.ApikeyFrom(request.Request.Context())

	var err error
	var pbPayload []byte
	if req.Payload != nil {
		pbPayload, err = json.Marshal(req.Payload)
		if err != nil {
			r.logger.Error("invalid payload", zap.Error(err))
			response.WriteHeaderAndEntity(
				http.StatusBadRequest,
				dtos.HttpErrorOut{
					Code:   http.StatusText(http.StatusBadRequest),
					Detail: "invalid payload.",
				},
			)
			return
		}
	} else {
		r.logger.Error("payload not found")
		response.WriteHeaderAndEntity(
			http.StatusBadRequest,
			dtos.HttpErrorOut{
				Code:   http.StatusText(http.StatusBadRequest),
				Detail: "missing payload.",
			},
		)
		return
	}

	pbMsg, err := r.messageService.Create(request.Request.Context(), &pb_webhook.CreateMessageRequest{
		AppId:                  app.Id,
		OrgId:                  apikey.OrgId,
		EventType:              req.EventType,
		Payload:                pbPayload,
		PayloadRetentionPeriod: int64(req.PayloadRetentionPeriod),
		CustomHeaders:          req.Headers,
		Channels:               req.Channels,
	})

	if err != nil {
		r.logger.Error("create message error", zap.Error(err))
		utils.WriteGrpcError(response, err)
		return
	}

	msg, err := pbToMessage(pbMsg)
	if err != nil {
		r.logger.Error("translate pb failed", zap.Error(err))
		utils.WriteGrpcError(response, err)
		return
	}

	response.WriteEntity(msg)
}

func (r *MessageResource) Retrieve(request *restful.Request, response *restful.Response) {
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

	app := contexts.AppFrom(request.Request.Context())
	apikey := contexts.ApikeyFrom(request.Request.Context())
	pbMsg, err := r.messageService.Retrieve(request.Request.Context(), &pb_webhook.RetrieveMessageRequest{
		IdOrUid: msgId,
		AppId:   app.Id,
		OrgId:   apikey.OrgId,
	})
	if err != nil {
		r.logger.Error("rpc error", zap.Error(err))
		utils.WriteGrpcError(response, err)
		return
	}

	msg, err := pbToMessage(pbMsg)
	if err != nil {
		r.logger.Error("translate pb failed", zap.Error(err))
		utils.WriteGrpcError(response, err)
		return
	}

	response.WriteEntity(msg)
}

func (r *MessageResource) List(request *restful.Request, response *restful.Response) {
	req := request.Request.Context().Value(middlewares.IN).(*dtos.ListMessage)
	apikey := contexts.ApikeyFrom(request.Request.Context())
	app := contexts.AppFrom(request.Request.Context())
	limit := 0
	if req.Limit != nil {
		limit = *req.Limit
	}
	res, err := r.messageService.List(request.Request.Context(), &pb_webhook.ListMessageRequest{
		OrgId:      apikey.OrgId,
		AppId:      app.Id,
		EventTypes: req.EventTypes,
		Cursor:     req.Iterator,
		Limit:      int32(limit),
	})

	if err != nil {
		r.logger.Error("rpc error", zap.Error(err))
		utils.WriteGrpcError(response, err)
		return
	}

	msgs := make([]*dtos.Message, len(res.Data))

	for i, pbMsg := range res.Data {

		msg, err := pbToMessage(pbMsg)
		if err != nil {
			r.logger.Error("translate pb failed", zap.Error(err))
			utils.WriteGrpcError(response, err)
			return
		}

		msgs[i] = msg
	}

	response.WriteEntity(&dtos.Page[dtos.Message]{
		Data:        msgs,
		Total:       res.Total,
		HasNext:     res.HasNext,
		HasPrevious: res.HasPrev,
		EndCursor:   res.EndCursor,
		StartCursor: res.StartCursor,
		Done:        !res.HasNext,
		Iterator:    res.EndCursor,
	})
}

func pbToMessage(pbMsg *pb_webhook.Message) (*dtos.Message, error) {
	var payload map[string]any
	if pbMsg.Payload != nil {
		err := json.Unmarshal(pbMsg.Payload, &payload)
		if err != nil {
			return nil, err
		}
	}
	return &dtos.Message{
		Id:                     pbMsg.Id,
		EventType:              pbMsg.EventType,
		Payload:                payload,
		PayloadRetentionPeriod: int(pbMsg.PayloadRetentionPeriod),
		Headers:                pbMsg.CustomHeaders,
		Timestamp:              pbMsg.Timestamp.AsTime(),
		Channels:               pbMsg.Channels,
	}, nil
}

func (r *MessageResource) WebService(ws *restful.WebService) *restful.WebService {
	tags := []string{"Message"}
	ws.Route(ws.POST("/{app_id}/msg").To(r.Create).
		Doc("Create a Message").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Filter(r.validator.Validate(dtos.CreateMessageRequest{})).
		Writes(dtos.Message{}). // on the response
		Returns(http.StatusCreated, "OK", dtos.Message{}),
	)

	ws.Route(ws.GET("/{app_id}/msg").To(r.List).
		Doc("list apps").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Filter(r.validator.ValidateForm(dtos.ListMessage{})).
		Writes(dtos.Page[dtos.Message]{}). // on the response
		Returns(http.StatusOK, "OK", dtos.Message{}).
		Returns(http.StatusNotFound, "Not Found", nil))

	ws.Route(ws.GET("/{app_id}/msg/{msg_id}").To(r.Retrieve).
		Doc("get an app").
		Param(ws.PathParameter("app_id", "identifier of the app").DataType("string")).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Writes(dtos.App{}). // on the response
		Returns(http.StatusOK, "OK", dtos.App{}).
		Returns(http.StatusNotFound, "Not Found", nil))

	return ws
}
