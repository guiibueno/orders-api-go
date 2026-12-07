package mongodb

import (
	"context"
	"time"

	"github.com/guiibueno/orders-api-go/internal/application/domain"
	"github.com/guiibueno/orders-api-go/internal/application/dto"
	"github.com/guiibueno/orders-api-go/internal/application/port/outbound"
	"github.com/guiibueno/orders-api-go/internal/infrastructure/config"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type OrderRepository struct {
	collection *mongo.Collection
}

func NewOrderRepository(client *mongo.Client) outbound.OrderOutputPort {
	collection := client.Database(config.GetMongoDBName()).Collection("orders")

	return &OrderRepository{
		collection: collection,
	}
}

func (r *OrderRepository) Save(entity dto.CreateOrderRequest) (*domain.Order, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	doc := &OrderDocument{
		Customer: CustomerDocument{
			ID: entity.CustomerID,
		},
		Items:     make([]OrderItemDocument, 0, len(entity.Items)),
		Timestamp: time.Now().UTC(),
	}

	for _, item := range entity.Items {
		doc.Items = append(doc.Items, OrderItemDocument{
			ID:        item.ID,
			Quantity:  item.Quantity,
			UnitPrice: item.UnitPrice,
		})
	}

	result, err := r.collection.InsertOne(ctx, doc)
	if err != nil {
		return nil, err
	}

	objectID, ok := result.InsertedID.(bson.ObjectID)
	if !ok {
		return nil, mongo.ErrNilDocument
	}

	doc.ID = objectID

	return doc.ToDomain(), nil
}

func (r *OrderRepository) FindByID(id string) (*domain.Order, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	filter := bson.M{
		"_id": objectID,
	}

	var document OrderDocument

	err = r.collection.FindOne(ctx, filter).Decode(&document)
	if err != nil {
		return nil, err
	}

	return document.ToDomain(), nil
}
