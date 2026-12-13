package main

import (
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

func NewGRPCClient(addr string) *grpc.ClientConn {
	// trust the system CAs (includes the local mkcert CA)
	creds := credentials.NewClientTLSFromCert(nil, "")

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(creds))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}

	return conn
}

func main() {
	httpServer := NewHttpServer(":1000")
	httpServer.Run()
}
