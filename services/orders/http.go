package main

import (
	"log"
	"net/http"

	handler "github.com/RR190701/go-n-grpc.git/services/orders/handler/orders"
	"github.com/RR190701/go-n-grpc.git/services/orders/service"
)

type httpServer struct {
	addr string
}

func NewHttpServer(addr string) *httpServer {
	return &httpServer{addr: addr}
}

func (s *httpServer) Run() error {
	router := http.NewServeMux()

	orderService := service.NewOrderService()
	orderHandler := handler.NewHttpOrdersHandler(orderService)
	orderHandler.RegisterRouter(router)

	log.Println("Starting server on", s.addr)

	return http.ListenAndServeTLS(s.addr, "certs/server.crt", "certs/server.key", router)
}
