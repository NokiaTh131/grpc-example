package handler

import (
	"context"
	"user-service/internal/model"
	"user-service/internal/repository"

	pb "user-service/userpb"
)

type UserHandler struct {
	pb.UnimplementedUserServiceServer
	repo *repository.UserRepository
}

func NewUserHandler(repo *repository.UserRepository) *UserHandler {
	return &UserHandler{repo: repo}
}

func (h *UserHandler) GetUserByID(ctx context.Context, req *pb.GetUserByIDRequest) (*pb.GetUserByIDResponse, error) {
	user, err := h.repo.GetByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &pb.GetUserByIDResponse{
		Id:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	}, nil
}

func (h *UserHandler) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.CreateUserResponse, error) {
	user := &model.User{
		Name:  req.Name,
		Email: req.Email,
	}
	err := h.repo.Create(ctx, user)
	if err != nil {
		return nil, err
	}
	return &pb.CreateUserResponse{
		Id: user.ID,
	}, nil
}

func (h *UserHandler) DeleteUserByID(ctx context.Context, req *pb.DeleteUserByIDRequest) (*pb.DeleteUserByIDResponse, error) {
	err := h.repo.DeleteByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &pb.DeleteUserByIDResponse{
		Id: req.Id,
	}, nil
}
