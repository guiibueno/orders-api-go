package mongodb

import (
	"github.com/guiibueno/orders-api-go/internal/application/domain"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func (d *OrderDocument) ToDomain() *domain.Order {
	if d == nil {
		return nil
	}

	items := make([]domain.OrderItem, 0, len(d.Items))

	for _, item := range d.Items {
		items = append(items, domain.OrderItem{
			ID:        item.ID,
			Quantity:  item.Quantity,
			UnitPrice: item.UnitPrice,
		})
	}

	return &domain.Order{
		ID: d.ID.Hex(),
		Customer: domain.Customer{
			ID: d.Customer.ID,
		},
		Items:     items,
		Timestamp: d.Timestamp,
	}
}

func ToDocument(o *domain.Order) *OrderDocument {
	if o == nil {
		return nil
	}

	items := make([]OrderItemDocument, 0, len(o.Items))

	for _, item := range o.Items {
		items = append(items, OrderItemDocument{
			ID:        item.ID,
			Quantity:  item.Quantity,
			UnitPrice: item.UnitPrice,
		})
	}

	var objectID bson.ObjectID

	if o.ID != "" {
		objectID, _ = bson.ObjectIDFromHex(o.ID)
	}

	return &OrderDocument{
		ID: objectID,
		Customer: CustomerDocument{
			ID: o.Customer.ID,
		},
		Items:     items,
		Timestamp: o.Timestamp,
	}
}
