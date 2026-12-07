package outbound

import (
	"github.com/guiibueno/orders-api-go/internal/application/domain"
	"github.com/guiibueno/orders-api-go/internal/application/dto"
)

type OrderOutputPort interface {
	Save(entity dto.CreateOrderRequest) (*domain.Order, error)
	FindByID(orderID string) (*domain.Order, error)
}
