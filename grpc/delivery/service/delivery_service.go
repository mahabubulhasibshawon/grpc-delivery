package service

import (
	"context"
	"fmt"
	"log"
	"os"

	"google.golang.org/grpc/grpclog"

	authpb "github.com/mahabubulhasibshawon/grpc-delivery/grpc/auth/proto"
	pb "github.com/mahabubulhasibshawon/grpc-delivery/grpc/delivery/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func init() {
	grpclog.SetLoggerV2(grpclog.NewLoggerV2(os.Stdout, os.Stdout, os.Stdout))
}

type DeliveryService struct {
	pb.UnimplementedDeliveryServiceServer
	authClient authpb.AuthServiceClient
}

func NewDeliveryService() *DeliveryService {
	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		fmt.Errorf("failed to connct: %v", err)
	}
	return &DeliveryService{
		authClient: authpb.NewAuthServiceClient(conn),
	}
}

func (s *DeliveryService) CreateDelivery(ctx context.Context, req *pb.CreateDeliveryRequest) (*pb.CreateDeliveryResponse, error) {
	log.Println("CreateDelivery called for receiver:", req.ReceiverName)

	resp, err := s.authClient.ValidateToken(ctx, &authpb.ValidateTokenRequest{Token: req.Token})
	if err != nil {
		log.Fatalf("Failed to connect %v", err)
	}

	if !resp.Valid {
		return nil, fmt.Errorf("unauthorized: invalid token")
	}

	fmt.Println("User verified: ", resp.Username)

	return &pb.CreateDeliveryResponse{
		TrackingId:     "DUMMY123456",
		DeliveryStatus: pb.DeliveryStatus_PENDING,
		DeliveryFee:    60.0,
		CodFee:         10.0,
		Message:        "Delivery created (dummy)",
	}, nil
}

func (s *DeliveryService) ListDeliveries(ctx context.Context, req *pb.ListDeliveriesRequest) (*pb.ListDeliveriesResponse, error) {
	return &pb.ListDeliveriesResponse{}, nil
}

func (s *DeliveryService) UpdateDeliveryStatus(ctx context.Context, req *pb.UpdateDeliveryStatusRequest) (*pb.CommonResponse, error) {
	return &pb.CommonResponse{Message: "Update dummy", Type: "success", Code: 200}, nil
}

func (s *DeliveryService) CancelDelivery(ctx context.Context, req *pb.CancelDeliveryRequest) (*pb.CommonResponse, error) {
	return &pb.CommonResponse{Message: "Cancel dummy", Type: "success", Code: 200}, nil
}