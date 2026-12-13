package main

import (
	"context"
	"log"
	"net"
	"time"

	handler "github.com/RR190701/go-n-grpc.git/services/orders/handler/orders"
	"github.com/RR190701/go-n-grpc.git/services/orders/service"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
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

	grpcServer := grpc.NewServer(
		grpc.Creds(creds),
		grpc.UnaryInterceptor(loggingInterceptor),
	)

	// register our grpc services
	orderService := service.NewOrderService()
	handler.NewGrpcOrdersService(grpcServer, orderService)

	// lets tools like grpcurl discover our services
	reflection.Register(grpcServer)

	log.Println("Starting gRPC server on", s.addr)

	return grpcServer.Serve(lis)
}

// loggingInterceptor logs every unary gRPC call: who called, which method, how long it took and the result.
func loggingInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	start := time.Now()

	caller := "unknown"
	if p, ok := peer.FromContext(ctx); ok {
		caller = p.Addr.String()
	}

	resp, err := handler(ctx, req)

	log.Printf("gRPC %s from=%s code=%s duration=%s req={%v}",
		info.FullMethod, caller, status.Code(err), time.Since(start), req)

	return resp, err
}
