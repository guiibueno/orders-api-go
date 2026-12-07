package mapper

import (
	"github.com/guiibueno/orders-api-go/internal/application/domain"
	"github.com/guiibueno/orders-api-go/internal/application/dto"
)

func ToOrderResponse(order *domain.Order) *dto.OrderResponse {
	if order == nil {
		return nil
	}

	items := make([]dto.OrderItem, 0, len(order.Items))

	for _, item := range order.Items {
		items = append(items, dto.OrderItem{
			ID:        item.ID,
			Quantity:  item.Quantity,
			UnitPrice: item.UnitPrice,
		})
	}

	return &dto.OrderResponse{
		ID:         order.ID,
		CustomerID: order.Customer.ID,
		Items:      items,
		CreatedAt:  order.Timestamp,
	}
}
