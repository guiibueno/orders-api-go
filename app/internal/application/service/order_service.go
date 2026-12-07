package service

import (
	"log/slog"

	"github.com/guiibueno/orders-api-go/internal/application/dto"
	"github.com/guiibueno/orders-api-go/internal/application/mapper"
	"github.com/guiibueno/orders-api-go/internal/application/port/inbound"
	"github.com/guiibueno/orders-api-go/internal/application/port/outbound"
	"github.com/guiibueno/orders-api-go/internal/application/util"
)

type OrderService struct {
	repo   outbound.OrderOutputPort
	logger *slog.Logger
}

func NewOrderService(repo outbound.OrderOutputPort, logger *slog.Logger) inbound.OrderInputPort {
	return &OrderService{repo: repo, logger: logger}
}

func (s *OrderService) Create(request dto.CreateOrderRequest) (string, error) {
	s.logger.Info("Creating order", slog.Any("order", request))

	order, err := s.repo.Save(request)

	if err != nil {
		s.logger.Error("Failed to create order", slog.Any("order", request), slog.Any("error", err))
		return "", err
	}

	s.logger.Info("Order created", slog.String("id", order.ID), slog.Any("data", order))
	return order.ID, nil
}

func (s *OrderService) GetById(id string) (*dto.OrderResponse, error) {
	s.logger.Info("Getting order by ID", slog.String("id", id))

	order, err := s.repo.FindByID(id)

	if err != nil {
		s.logger.Error(
			"Failed to find order",
			slog.String("id", id),
			slog.Any("error", err),
		)
		return nil, err
	}

	if order == nil {
		s.logger.Info("Order not found", slog.String("id", id))
		return nil, util.ErrOrderNotFound
	}

	response := mapper.ToOrderResponse(order)

	s.logger.Info(
		"Order found",
		slog.String("id", id),
		slog.Any("data", response),
	)

	return response, nil
}
