package main

import (
	"log"
	"net"

	fleetv1 "github.com/ColdZERIO/deepcore-contracts/gen/go/fleet/v1"
	transport "github.com/ColdZERIO/deepcore-fleet/internal/transport/grpc"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	listener, err := net.Listen("tcp", "127.0.0.1:50051")
	if err != nil {
		log.Fatal(err)
	}

	server := grpc.NewServer()
	handler := transport.NewHandler()

	fleetv1.RegisterFleetServiceServer(server, handler)

	reflection.Register(server)

	log.Printf("Fleet service started on port: %s", listener.Addr())

	if err := server.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
