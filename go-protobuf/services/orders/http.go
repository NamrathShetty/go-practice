package main

import (
	"log"
	"net/http"

	handler "go-protobuf/services/orders/handler/orders"
	"go-protobuf/services/orders/service"
)

type httpSever struct {
	addr string
}

func NewHttpServer(addr string) *httpSever {
	return &httpSever{addr: addr}
}

func (s *httpSever) Run() error {
	router := http.NewServeMux()

	orderService := service.NewOrderService()
	orderHandler := handler.NewHttpOrdersHandler(orderService)
	orderHandler.RegisterRouter(router)

	log.Println("Starting server on", s.addr)

	return http.ListenAndServe(s.addr, router)
}
