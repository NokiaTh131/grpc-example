package handler

import (
	"context"

	"order-service/internal/client"
	"order-service/internal/model"
	"order-service/internal/repository"
	"order-service/orderpb"
)

type OrderHandler struct {
	orderpb.UnimplementedOrderServiceServer
	repo       *repository.OrderRepository
	userClient *client.UserClient
}

func NewOrderHandler(repo *repository.OrderRepository, userClient *client.UserClient) *OrderHandler {
	return &OrderHandler{
		repo:       repo,
		userClient: userClient,
	}
}

func (h *OrderHandler) CreateOrder(ctx context.Context, req *orderpb.CreateOrderRequest) (*orderpb.CreateOrderResponse, error) {
	resp, err := h.userClient.GetUser(ctx, req.UserId)
	if err != nil {
		return nil, err
	}

	order := &model.Order{
		UserId:     resp.Id,
		ItemName:   req.ItemName,
		TotalPrice: req.TotalPrice,
		Quantity:   req.Quantity,
	}

	err = h.repo.Create(ctx, order)
	if err != nil {
		return nil, err
	}

	return &orderpb.CreateOrderResponse{
		Id: order.ID,
	}, nil
}

func (h *OrderHandler) GetOrder(ctx context.Context, req *orderpb.GetOrderRequest) (*orderpb.GetOrderResponse, error) {
	order, err := h.repo.GetByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	resp, err := h.userClient.GetUser(ctx, order.UserId)
	if err != nil {
		return nil, err
	}
	return &orderpb.GetOrderResponse{
		Id:         order.ID,
		UserId:     order.UserId,
		UserName:   resp.Name,
		ItemName:   order.ItemName,
		TotalPrice: order.TotalPrice,
		Quantity:   order.Quantity,
	}, nil
}

func (h *OrderHandler) DeleteOrder(ctx context.Context, req *orderpb.DeleteOrderRequest) (*orderpb.DeleteOrderResponse, error) {
	err := h.repo.DeleteByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &orderpb.DeleteOrderResponse{
		Id: req.Id,
	}, nil
}
