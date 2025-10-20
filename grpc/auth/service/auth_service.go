package service

import (
	"context"
	"log"
	"os"

	pb "github.com/mahabubulhasibshawon/grpc-delivery/grpc/auth/proto"
	"google.golang.org/grpc/grpclog"
)

func init() {
	grpclog.SetLoggerV2(grpclog.NewLoggerV2(os.Stdout, os.Stdout, os.Stdout))
}

type AuthService struct {
	pb.UnimplementedAuthServiceServer
}

func NewAuthService() *AuthService {
	return &AuthService{}
}

func (s *AuthService) Signup(ctx context.Context, req *pb.SignupRequest) (*pb.SignupResponse, error) {
	log.Println("signup method")
	return &pb.SignupResponse{
		Message: "Signup successful (dummy)",
		Type:    "success",
		Code:    "200",
	}, nil
}

func (s *AuthService) ValidateToken(ctx context.Context, req *pb.ValidateTokenRequest) (*pb.ValidateTokenResponse, error) {
	log.Println(ctx)
	if req.Token == "valid_token" {
		return &pb.ValidateTokenResponse{
			Valid:    true,
			Username: "dummy",
			Message:  "valid token",
		}, nil
	}
	return &pb.ValidateTokenResponse{
		Valid:   false,
		Message: "invalid token",
	}, nil
}

func (s *AuthService) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	return &pb.LoginResponse{
		Message:     "Login dummy",
		Type:        "success",
		Code:        "200",
		AccessToken: "DUMMY_TOKEN",
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, req *pb.LogoutRequest) (*pb.LogoutResponse, error) {
	return &pb.LogoutResponse{
		Message: "Logout dummy",
		Type:    "success",
		Code:    "200",
	}, nil
}