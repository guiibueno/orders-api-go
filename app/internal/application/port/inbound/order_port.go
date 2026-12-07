package inbound

import "github.com/guiibueno/orders-api-go/internal/application/dto"

type OrderInputPort interface {
	Create(request dto.CreateOrderRequest) (string, error)
	GetById(orderID string) (*dto.OrderResponse, error)
}
