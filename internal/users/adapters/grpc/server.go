package grpc

import (
	"context"
	"errors"

	"desafio-api/gen/proto/users/v1"
	"desafio-api/internal/users/application"
	"desafio-api/internal/users/domain"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UsersServer struct {
	usersv1.UnimplementedUsersServiceServer
	svc *application.UserService
}

func NewUsersServer(svc *application.UserService) *UsersServer {
	return &UsersServer{svc: svc}
}

func (s *UsersServer) Register(ctx context.Context, req *usersv1.RegisterRequest) (*usersv1.RegisterResponse, error) {
	u, err := s.svc.Register(ctx, req.GetEmail(), req.GetPassword())
	if err != nil {
		return nil, mapErr(err)
	}
	return &usersv1.RegisterResponse{UserId: u.ID, Email: u.Email}, nil
}

func (s *UsersServer) Login(ctx context.Context, req *usersv1.LoginRequest) (*usersv1.LoginResponse, error) {
	u, err := s.svc.Login(ctx, req.GetEmail(), req.GetPassword())
	if err != nil {
		return nil, mapErr(err)
	}
	return &usersv1.LoginResponse{UserId: u.ID, Email: u.Email}, nil
}

func mapErr(err error) error {
	switch {
	case errors.Is(err, domain.ErrEmailInUse):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, domain.ErrInvalidCreds):
		return status.Error(codes.Unauthenticated, err.Error())
	case errors.Is(err, domain.ErrInvalidEmail), errors.Is(err, domain.ErrWeakPassword):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}
