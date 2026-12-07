package mongodb

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/guiibueno/orders-api-go/internal/application/domain"
	"github.com/guiibueno/orders-api-go/internal/application/dto"
	"github.com/guiibueno/orders-api-go/internal/application/port/outbound"
	"github.com/guiibueno/orders-api-go/internal/application/util"
	"github.com/guiibueno/orders-api-go/internal/infrastructure/config"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type OrderRepository struct {
	collection *mongo.Collection
	logger     *slog.Logger
}

func NewOrderRepository(client *mongo.Client, logger *slog.Logger) outbound.OrderOutputPort {
	collection := client.Database(config.GetMongoDBName()).Collection("orders")

	return &OrderRepository{
		collection: collection,
		logger:     logger,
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
		adapterError := fmt.Errorf("%w: failed to insert order: %w", util.ErrPersistence, err)

		r.logger.Error(
			"Failed to insert order",
			slog.Any("order", entity),
			slog.Any("error", adapterError),
		)

		return nil, adapterError
	}

	objectID, ok := result.InsertedID.(bson.ObjectID)
	if !ok {
		adapterError := fmt.Errorf("%w: unexpected inserted ID type", util.ErrPersistence)

		r.logger.Error(
			"Failed to insert order",
			slog.Any("order", entity),
			slog.Any("error", adapterError),
		)

		return nil, adapterError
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
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}

		adapterError := fmt.Errorf("%w: failed to find order: %w", util.ErrPersistence, err)

		r.logger.Error(
			"Failed to find order by id",
			slog.Any("id", id),
			slog.Any("error", adapterError),
		)

		return nil, adapterError
	}

	return document.ToDomain(), nil
}
