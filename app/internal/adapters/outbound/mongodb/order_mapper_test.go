package mongodb

import (
	"testing"
	"time"

	"github.com/guiibueno/orders-api-go/internal/application/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestOrderDocument_ToDomain(t *testing.T) {
	t.Run("should convert document to domain", func(t *testing.T) {
		objectID := bson.NewObjectID()
		timestamp := time.Now().UTC()

		document := &OrderDocument{
			ID: objectID,
			Customer: CustomerDocument{
				ID: "customer-123",
			},
			Items: []OrderItemDocument{
				{
					ID:        "product-1",
					Quantity:  2,
					UnitPrice: 10.50,
				},
				{
					ID:        "product-2",
					Quantity:  3,
					UnitPrice: 20.00,
				},
			},
			Timestamp: timestamp,
		}

		result := document.ToDomain()

		require.NotNil(t, result)
		assert.Equal(t, objectID.Hex(), result.ID)
		assert.Equal(t, "customer-123", result.Customer.ID)
		assert.Equal(t, timestamp, result.Timestamp)

		require.Len(t, result.Items, 2)

		assert.Equal(t, domain.OrderItem{
			ID:        "product-1",
			Quantity:  2,
			UnitPrice: 10.50,
		}, result.Items[0])

		assert.Equal(t, domain.OrderItem{
			ID:        "product-2",
			Quantity:  3,
			UnitPrice: 20.00,
		}, result.Items[1])
	})

	t.Run("should return nil when document is nil", func(t *testing.T) {
		var document *OrderDocument

		result := document.ToDomain()

		assert.Nil(t, result)
	})
}

func TestToDocument(t *testing.T) {
	t.Run("should convert domain to document", func(t *testing.T) {
		objectID := bson.NewObjectID()
		timestamp := time.Now().UTC()

		order := &domain.Order{
			ID: objectID.Hex(),
			Customer: domain.Customer{
				ID: "customer-123",
			},
			Items: []domain.OrderItem{
				{
					ID:        "product-1",
					Quantity:  2,
					UnitPrice: 10.50,
				},
				{
					ID:        "product-2",
					Quantity:  3,
					UnitPrice: 20.00,
				},
			},
			Timestamp: timestamp,
		}

		result := ToDocument(order)

		require.NotNil(t, result)
		assert.Equal(t, objectID, result.ID)
		assert.Equal(t, "customer-123", result.Customer.ID)
		assert.Equal(t, timestamp, result.Timestamp)

		require.Len(t, result.Items, 2)

		assert.Equal(t, OrderItemDocument{
			ID:        "product-1",
			Quantity:  2,
			UnitPrice: 10.50,
		}, result.Items[0])

		assert.Equal(t, OrderItemDocument{
			ID:        "product-2",
			Quantity:  3,
			UnitPrice: 20.00,
		}, result.Items[1])
	})

	t.Run("should return nil when order is nil", func(t *testing.T) {
		result := ToDocument(nil)

		assert.Nil(t, result)
	})

	t.Run("should create document with empty object ID when order ID is empty", func(t *testing.T) {
		order := &domain.Order{
			Customer: domain.Customer{
				ID: "customer-123",
			},
		}

		result := ToDocument(order)

		require.NotNil(t, result)
		assert.True(t, result.ID.IsZero())
	})

	t.Run("should create document with empty object ID when order ID is invalid", func(t *testing.T) {
		order := &domain.Order{
			ID: "invalid-id",
		}

		result := ToDocument(order)

		require.NotNil(t, result)
		assert.True(t, result.ID.IsZero())
	})
}
