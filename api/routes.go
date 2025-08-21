package api

import (
	"net/http"

	"dim.io/webhook/webhook-openapi-server/api/middlewares"
	v1 "dim.io/webhook/webhook-openapi-server/api/v1"
	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/gorilla/mux"
	"github.com/spf13/viper"
	"go.uber.org/fx"
)

type RouteContext struct {
	fx.In
	Router         *mux.Router
	OtelFilter     restful.FilterFunction `name:"otel_filter"`
	Auth           *middlewares.Auth
	AppAuth        *middlewares.AppAuth
	RateLimit      *middlewares.RateLimit
	App            *v1.AppResource
	Endpoint       *v1.EndpointResource
	Message        *v1.MessageResource
	EventType      *v1.EventTypeResource
	MessageAttempt *v1.MessageAttemptResource
}

func Routes(in RouteContext, v *viper.Viper) {
	v.SetDefault("cors.enabled", false)
	v.SetDefault("apidocs.enabled", false)

	corsEnabled := v.GetBool("cors.enabled")
	apidocsEnabled := v.GetBool("apidocs.enabled")

	container := restful.NewContainer()

	if corsEnabled {
		cors := restful.CrossOriginResourceSharing{
			AllowedHeaders: []string{"Content-Type", "Accept"},
			AllowedMethods: []string{"GET", "POST", "PUT", "DELETE"},
			CookiesAllowed: false,
			Container:      container,
		}
		container.Filter(cors.Filter)
	}

	container.Filter(in.OtelFilter)
	container.Filter(in.Auth.Handle)
	container.Filter(in.AppAuth.Handle)
	container.Filter(in.RateLimit.Handle)

	evtWS := new(restful.WebService).
		Path("/event-type").
		Consumes(restful.MIME_JSON).
		Produces(restful.MIME_JSON)
	container.Add(in.EventType.WebService(evtWS))

	appWS := new(restful.WebService).
		Path("/app").
		Consumes(restful.MIME_JSON, restful.MIME_OCTET).
		Produces(restful.MIME_JSON)
	appWS = in.App.WebService(appWS)
	appWS = in.Endpoint.WebService(appWS)
	appWS = in.Message.WebService(appWS)
	appWS = in.MessageAttempt.WebService(appWS)
	container.Add(appWS)

	if apidocsEnabled {
		// http.Handle("/apidocs/", http.StripPrefix("/apidocs/", http.FileServer(http.Dir("swagger-ui/dist"))))
		config := restfulspec.Config{
			WebServicesURL:                "http://localhost:8181/api/v1",
			WebServices:                   container.RegisteredWebServices(), // you control what services are visible
			APIPath:                       "/apidocs.json",
			PostBuildSwaggerObjectHandler: postBuildSwaggerObjectHandler(container),
			ModelTypeNameHandler:          enrichModelTypeName,
		}

		restful.DefaultContainer.Add(restfulspec.NewOpenAPIService(config))
	}

	in.Router.PathPrefix("/apidocs.json").Handler(restful.DefaultContainer)

	in.Router.PathPrefix("/api/v1").Handler(http.StripPrefix("/api/v1", container))

	// container.Router(apiRouter)
	in.Router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})
}
