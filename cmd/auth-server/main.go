package main

import (
	"log"
	"net"

	"github.com/mahabubulhasibshawon/grpc-delivery/grpc/auth/proto"
	// "github.com/mahabubulhasibshawon/grpc-delivery/grpc/auth/service"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type server struct {
	proto.UnimplementedAuthServiceServer
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	srv := grpc.NewServer()

	// proto.RegisterAuthServiceServer(srv, &service.AuthService{})

	proto.RegisterAuthServiceServer(srv, &server{})
	log.Println("Server is running on port 50051...")
	reflection.Register(srv)
	if err := srv.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
