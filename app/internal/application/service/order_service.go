package service

import (
	"log/slog"

	"github.com/guiibueno/orders-api-go/internal/application/dto"
	"github.com/guiibueno/orders-api-go/internal/application/mapper"
	"github.com/guiibueno/orders-api-go/internal/application/port/inbound"
	"github.com/guiibueno/orders-api-go/internal/application/port/outbound"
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
		s.logger.Error("Failed to create order", slog.Any("order", request), slog.String("error", err.Error()))
		return "", err
	}

	return order.ID, nil
}

func (s *OrderService) GetById(id string) (*dto.OrderResponse, error) {
	s.logger.Info("Getting order by ID", slog.String("id", id))

	order, err := s.repo.FindByID(id)

	if err != nil {
		s.logger.Error("Failed to find order", slog.String("id", id), slog.String("error", err.Error()))
		return nil, err
	}

	return mapper.ToOrderResponse(order), nil
}
