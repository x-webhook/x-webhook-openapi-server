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

type EventTypeResource struct {
	logger           *zap.Logger
	eventTypeService pb_webhook.EventTypeServiceClient
	validator        *middlewares.Validator
}

func NewEventTypeResource(logger *zap.Logger, eventTypeService pb_webhook.EventTypeServiceClient, validator *middlewares.Validator) *EventTypeResource {
	return &EventTypeResource{
		logger:           logger,
		eventTypeService: eventTypeService,
		validator:        validator,
	}
}

func pbToEventType(pbEvt *pb_webhook.EventType) (*dtos.EventType, error) {
	var schema map[string]any
	if pbEvt.Schema != nil {
		err := json.Unmarshal(pbEvt.Schema, &schema)
		if err != nil {
			return nil, err
		}
	}
	return &dtos.EventType{
		Id:          pbEvt.Id,
		Name:        pbEvt.Name,
		Description: pbEvt.Description,
		Schema:      schema,
		Base: dtos.Base{
			CreatedAt: pbEvt.CreatedAt.AsTime(),
			UpdatedAt: pbEvt.UpdatedAt.AsTime(),
		},
	}, nil
}

func (r *EventTypeResource) Retrieve(request *restful.Request, response *restful.Response) {
	apikey := contexts.ApikeyFrom(request.Request.Context())
	name := request.PathParameter("event_type_name")
	if len(name) == 0 {
		response.WriteHeaderAndEntity(
			http.StatusBadRequest,
			dtos.HttpErrorOut{
				Code:   http.StatusText(http.StatusBadRequest),
				Detail: "Missing event_type_name.",
			},
		)
		return
	}

	pbEvt, err := r.eventTypeService.RetrieveByName(
		request.Request.Context(),
		&pb_webhook.RetrieveEventTypeByNameRequest{
			Name:  name,
			OrgId: apikey.OrgId,
		})
	if err != nil {
		r.logger.Error("rpc error", zap.Error(err))
		utils.WriteGrpcError(response, err)
		return
	}

	evt, err := pbToEventType(pbEvt)
	if err != nil {
		r.logger.Error("translate pb to ep failed", zap.Error(err))
		utils.WriteGrpcError(response, err)
		return
	}

	response.WriteEntity(evt)
}

func (r *EventTypeResource) Create(request *restful.Request, response *restful.Response) {
	req := request.Request.Context().Value(middlewares.IN).(*dtos.CreateEventType)
	apikey := contexts.ApikeyFrom(request.Request.Context())

	pbReq := &pb_webhook.CreateEventTypeRequest{
		OrgId:       apikey.OrgId,
		AppId:       req.AppId,
		Name:        req.Name,
		Description: &req.Description,
	}
	if req.Schema != nil {
		schema, err := json.Marshal(req.Schema)
		if err != nil {
			r.logger.Error("create event type error", zap.Error(err))
			response.WriteHeaderAndEntity(
				http.StatusBadRequest,
				dtos.HttpErrorOut{
					Code:   http.StatusText(http.StatusBadRequest),
					Detail: "invalid schema",
				},
			)
			return
		}
		pbReq.Schema = schema
	}
	pbEvt, err := r.eventTypeService.Create(request.Request.Context(), pbReq)

	if err != nil {
		r.logger.Error("create event type error", zap.Error(err))
		utils.WriteGrpcError(response, err)

		return
	}

	evt, err := pbToEventType(pbEvt)
	if err != nil {
		r.logger.Error("translate pb to ep failed", zap.Error(err))
		utils.WriteGrpcError(response, err)
		return
	}

	response.WriteEntity(evt)
}

func (r *EventTypeResource) Delete(request *restful.Request, response *restful.Response) {
	apikey := contexts.ApikeyFrom(request.Request.Context())
	name := request.PathParameter("event_type_name")
	if len(name) == 0 {
		response.WriteHeaderAndEntity(
			http.StatusBadRequest,
			dtos.HttpErrorOut{
				Code:   http.StatusText(http.StatusBadRequest),
				Detail: "Missing event_type_name.",
			},
		)
		return
	}

	_, err := r.eventTypeService.DeleteByName(request.Request.Context(), &pb_webhook.DeleteEventTypeByNameRequest{
		Name:  name,
		OrgId: apikey.OrgId,
	})

	if err != nil {
		r.logger.Error("delete event type error", zap.Error(err))
		utils.WriteGrpcError(response, err)

		return
	}

	response.WriteHeader(http.StatusNoContent)
}

func (r *EventTypeResource) Update(request *restful.Request, response *restful.Response) {
	apikey := contexts.ApikeyFrom(request.Request.Context())
	eventTypeName := request.PathParameter("event_type_name")
	if len(eventTypeName) == 0 {
		response.WriteHeaderAndEntity(
			http.StatusBadRequest,
			dtos.HttpErrorOut{
				Code:   http.StatusText(http.StatusBadRequest),
				Detail: "Missing event type name.",
			},
		)
		return
	}

	req := request.Request.Context().Value(middlewares.IN).(*dtos.UpdateEventType)
	pbReq := &pb_webhook.UpdateEventTypeByNameRequest{
		OrgId:       apikey.OrgId,
		Name:        eventTypeName,
		Description: req.Description,
	}
	if req.Schema != nil {
		pbSchema, err := json.Marshal(req.Schema)
		if err != nil {
			r.logger.Error("update event type error", zap.Error(err))
			response.WriteHeaderAndEntity(
				http.StatusBadRequest,
				dtos.HttpErrorOut{
					Code:   http.StatusText(http.StatusBadRequest),
					Detail: "invalid schema",
				},
			)
			return
		}
		pbReq.Schema = pbSchema
	}

	pbEvt, err := r.eventTypeService.UpdateByName(request.Request.Context(), pbReq)

	if err != nil {
		r.logger.Error("update event type error", zap.Error(err))
		utils.WriteGrpcError(response, err)

		return
	}

	evt, err := pbToEventType(pbEvt)
	if err != nil {
		r.logger.Error("translate pb to ep failed", zap.Error(err))
		utils.WriteGrpcError(response, err)
		return
	}

	response.WriteEntity(evt)
}

func (r *EventTypeResource) List(request *restful.Request, response *restful.Response) {
	req := request.Request.Context().Value(middlewares.IN).(*dtos.BaseList)
	apikey := contexts.ApikeyFrom(request.Request.Context())
	limit := 0
	if req.Limit != nil {
		limit = *req.Limit
	}
	res, err := r.eventTypeService.List(request.Request.Context(), &pb_webhook.ListEventTypeRequest{
		OrgId:  apikey.OrgId,
		Cursor: req.Iterator,
		Limit:  int32(limit),
	})

	if err != nil {
		r.logger.Error("rpc error", zap.Error(err))
		utils.WriteGrpcError(response, err)
		return
	}

	evts := make([]*dtos.EventType, len(res.Data))

	for i, pbEvt := range res.Data {
		evt, err := pbToEventType(pbEvt)
		if err != nil {
			r.logger.Error("translate pb to ep failed", zap.Error(err))
			utils.WriteGrpcError(response, err)
			return
		}
		evts[i] = evt
	}

	response.WriteEntity(&dtos.Page[dtos.EventType]{
		Data:        evts,
		Total:       res.Total,
		HasNext:     res.HasNext,
		HasPrevious: res.HasPrev,
		EndCursor:   res.EndCursor,
		StartCursor: res.StartCursor,
		Done:        !res.HasNext,
		Iterator:    res.EndCursor,
	})
}

func (r *EventTypeResource) WebService(ws *restful.WebService) *restful.WebService {
	tags := []string{"event_type"}

	ws.Route(ws.POST("").To(r.Create).
		Doc("Create an event type").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Filter(r.validator.Validate(dtos.CreateEventType{})).
		Writes(dtos.EventType{}). // on the response
		Returns(http.StatusCreated, "OK", dtos.EventType{}),
	)

	ws.Route(ws.GET("/{event_type_name}").To(r.Retrieve).
		Doc("get an event type").
		Param(ws.PathParameter("event_type_name", "name of the event type").DataType("string")).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Writes(dtos.EventType{}). // on the response
		Returns(http.StatusOK, "OK", dtos.EventType{}).
		Returns(http.StatusNotFound, "Not Found", nil))

	ws.Route(ws.DELETE("/{event_type_name}").To(r.Delete).
		Doc("delete an event type").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Writes(dtos.EventType{}). // on the response
		Returns(http.StatusNoContent, "OK", nil).
		Returns(http.StatusNotFound, "Not Found", nil),
	)
	ws.Route(ws.PATCH("/{event_type_name}").To(r.Update).
		Doc("Update an event type").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Filter(r.validator.Validate(dtos.UpdateEventType{})).
		Writes(dtos.EventType{}). // on the response
		Returns(http.StatusOK, "OK", dtos.EventType{}).
		Returns(http.StatusNotFound, "Not Found", nil),
	)

	ws.Route(ws.GET("").To(r.List).
		Doc("list event types").
		Param(ws.QueryParameter("limit", "Limit the number of returned items").DataType("integer").DefaultValue("20")).
		Param(ws.QueryParameter("cursor", "cursor").DataType("string")).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Filter(r.validator.ValidateForm(dtos.BaseList{})).
		Writes(dtos.Page[dtos.EventType]{}). // on the response
		Returns(http.StatusOK, "OK", dtos.EventType{}).
		Returns(http.StatusNotFound, "Not Found", nil))

	return ws
}
