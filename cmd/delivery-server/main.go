package main

import (
	"fmt"
	"log"
	"net"

	"github.com/mahabubulhasibshawon/grpc-delivery/grpc/delivery/proto"
	// "github.com/mahabubulhasibshawon/grpc-delivery/grpc/delivery/service"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"

	// authpb "github.com/mahabubulhasibshawon/grpc-delivery/grpc/auth/proto"
	// deliverypb "github.com/mahabubulhasibshawon/grpc-delivery/grpc/delivery/proto"
)

type server struct {
	proto.UnimplementedDeliveryServiceServer
}

func main() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		fmt.Errorf("failed to connct: %v", err)
	}
	defer conn.Close()

	// authClient := authpb.NewAuthServiceClient(conn)

	// unaryInterceptor := service.AuthInterceptor(authClient)

	srv := grpc.NewServer(
		// grpc.UnaryInterceptor(unaryInterceptor)
	)

	// deliverypb.RegisterDeliveryServiceServer(srv, service.NewDeliveryService())

	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	// srv := grpc.NewServer()
	// deliverySrv := service.NewDeliveryService()
	// srv := grpc.NewServer(grpc.UnaryInterceptor(deliverySrv.AuthInterceptor))

	// proto.RegisterDeliveryServiceServer(srv, &service.DeliveryService{})

	log.Println("Server is running on port 50052...")
	proto.RegisterDeliveryServiceServer(srv, &server{})
	reflection.Register(srv)
	if err := srv.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
