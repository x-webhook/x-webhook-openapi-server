package di

import (
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/spf13/viper"
)

func ProvideRestfulServer(router *mux.Router, v *viper.Viper) Server {
	v.SetDefault("port", 8181)
	port := v.GetInt("port")

	addr := fmt.Sprintf(":%d", port)
	return NewRestfulServer(addr, router)
}

type restfulServer struct {
	addr   string
	router *mux.Router
}

func NewRestfulServer(addr string, router *mux.Router) Server {
	return &restfulServer{
		addr,
		router,
	}
}

func (s *restfulServer) Addr() string {
	return s.addr
}
func (s *restfulServer) Scheme() string {
	return "http"
}

func (s *restfulServer) Start() error {
	fmt.Println("Restful Server start")

	return http.ListenAndServe(s.addr, s.router)
}

func (s *restfulServer) Stop() error {
	fmt.Println("Restful Server stop")
	return nil
}
