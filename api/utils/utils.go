package utils

import (
	"encoding/json"
	"net/http"

	"dim.io/webhook/webhook-openapi-server/api/dtos"
	"github.com/emicklei/go-restful/v3"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

var grpcCodeToHttpStatusCode = map[codes.Code]int{

	codes.OK:               http.StatusOK,
	codes.InvalidArgument:  http.StatusBadRequest,
	codes.NotFound:         http.StatusNotFound,
	codes.AlreadyExists:    http.StatusConflict,
	codes.PermissionDenied: http.StatusForbidden,
	codes.Unauthenticated:  http.StatusUnauthorized,
}

func WriteGrpcError(response *restful.Response, err error) {
	if err != nil {
		grpcStatus, _ := status.FromError(err)

		statusCode, ok := grpcCodeToHttpStatusCode[grpcStatus.Code()]
		if !ok {
			statusCode = http.StatusBadRequest
		}
		errorOut := dtos.HttpErrorOut{
			Code:   http.StatusText(statusCode),
			Detail: grpcStatus.Message(),
		}

		response.WriteHeaderAndEntity(statusCode, errorOut)

		return
	}
}

func MapAnyToStructpb(m map[string]any) (*structpb.Struct, error) {
	// payload may contain some data types not supported by structpb, such as json.Number,
	// convert these unsupported data types to common types through json marshal/unmarshal

	buf, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}

	temp := make(map[string]interface{})
	err = json.Unmarshal(buf, &temp)
	if err != nil {
		return nil, err
	}

	return structpb.NewStruct(m)
}
