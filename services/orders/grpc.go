package main

import (
	"log"
	"net"

	handler "github.com/RR190701/go-n-grpc.git/services/orders/handler/orders"
	"github.com/RR190701/go-n-grpc.git/services/orders/service"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/reflection"
)

type gRPCServer struct {
	addr string
}

func NewGRPCServer(addr string) *gRPCServer {
	return &gRPCServer{addr: addr}
}

func (s *gRPCServer) Run() error {
	lis, err := net.Listen("tcp", s.addr)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	creds, err := credentials.NewServerTLSFromFile("certs/server.crt", "certs/server.key")
	if err != nil {
		log.Fatalf("failed to load TLS keys: %v", err)
	}

	grpcServer := grpc.NewServer(grpc.Creds(creds))

	// register our grpc services
	orderService := service.NewOrderService()
	handler.NewGrpcOrdersService(grpcServer, orderService)

	// lets tools like grpcurl discover our services
	reflection.Register(grpcServer)

	log.Println("Starting gRPC server on", s.addr)

	return grpcServer.Serve(lis)
}
