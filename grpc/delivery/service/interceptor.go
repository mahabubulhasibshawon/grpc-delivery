package service

import (
	"context"
	"fmt"
	"log"
	"strings"

	authpb "github.com/mahabubulhasibshawon/grpc-delivery/grpc/auth/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func AuthInterceptor(authClient authpb.AuthServiceClient) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		// Skip auth for public endpoints
		if strings.Contains(info.FullMethod, "Login") || strings.Contains(info.FullMethod, "Signup") {
			return handler(ctx, req)
		}

		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "missing metadata")
		}

		authHeader := md.Get("authorization")
		if len(authHeader) == 0 {
			return nil, status.Error(codes.Unauthenticated, "missing authorization")
		}

		token := strings.TrimPrefix(authHeader[0], "Bearer ")
		res, err := authClient.ValidateToken(ctx, &authpb.ValidateTokenRequest{Token: token})
		if err != nil {
			log.Printf("ValidateToken failed: %v", err)
			return nil, status.Error(codes.Unauthenticated, "token validation failed")
		}

		if !res.Valid {
			return nil, status.Error(codes.Unauthenticated, "invalid token")
		}

		fmt.Println("✅ User verified:", res.Username)
		return handler(ctx, req)
	}
}
