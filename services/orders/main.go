package main

func main() {
	grpcServer := NewGRPCServer(":9000")

	httpServer := NewHttpServer(":8080")
	go httpServer.Run()
	grpcServer.Run()
}
