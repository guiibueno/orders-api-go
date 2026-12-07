package mongodb

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/guiibueno/orders-api-go/internal/application/dto"

	"github.com/testcontainers/testcontainers-go"
	mongodbcontainer "github.com/testcontainers/testcontainers-go/modules/mongodb"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func setupMongoDB(t *testing.T) (*OrderRepository, *mongo.Client) {
	t.Helper()

	ctx := context.Background()

	container, err := mongodbcontainer.Run(ctx, "mongo:7")
	if err != nil {
		t.Fatalf("failed to start MongoDB container: %v", err)
	}

	t.Cleanup(func() {
		if err := testcontainers.TerminateContainer(container); err != nil {
			t.Errorf("failed to terminate MongoDB container: %v", err)
		}
	})

	uri, err := container.ConnectionString(ctx)
	if err != nil {
		t.Fatalf("failed to get MongoDB connection string: %v", err)
	}

	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		t.Fatalf("failed to connect to MongoDB: %v", err)
	}

	t.Cleanup(func() {
		if err := client.Disconnect(context.Background()); err != nil {
			t.Errorf("failed to disconnect MongoDB: %v", err)
		}
	})

	if err := client.Ping(ctx, nil); err != nil {
		t.Fatalf("failed to ping MongoDB: %v", err)
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	collection := client.Database("orders_test").Collection("orders")

	repository := &OrderRepository{
		collection: collection,
		logger:     logger,
	}

	return repository, client
}

func TestOrderRepository_Save(t *testing.T) {
	repository, _ := setupMongoDB(t)

	request := dto.CreateOrderRequest{
		CustomerID: "customer-123",
		Items: []dto.OrderItem{
			{
				ID:        "product-1",
				Quantity:  2,
				UnitPrice: 10.50,
			},
			{
				ID:        "product-2",
				Quantity:  1,
				UnitPrice: 25.00,
			},
		},
	}

	order, err := repository.Save(request)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if order == nil {
		t.Fatal("expected order, got nil")
	}

	if order.ID == "" {
		t.Error("expected generated order ID")
	}

	if order.Customer.ID != request.CustomerID {
		t.Errorf(
			"expected customer ID %s, got %s",
			request.CustomerID,
			order.Customer.ID,
		)
	}

	if len(order.Items) != len(request.Items) {
		t.Fatalf(
			"expected %d items, got %d",
			len(request.Items),
			len(order.Items),
		)
	}

	if order.Items[0].ID != request.Items[0].ID {
		t.Errorf(
			"expected item ID %s, got %s",
			request.Items[0].ID,
			order.Items[0].ID,
		)
	}

	if order.Items[0].Quantity != request.Items[0].Quantity {
		t.Errorf(
			"expected quantity %d, got %d",
			request.Items[0].Quantity,
			order.Items[0].Quantity,
		)
	}

	if order.Items[0].UnitPrice != request.Items[0].UnitPrice {
		t.Errorf(
			"expected unit price %f, got %f",
			request.Items[0].UnitPrice,
			order.Items[0].UnitPrice,
		)
	}

	if order.Timestamp.IsZero() {
		t.Error("expected timestamp to be set")
	}

	if order.Timestamp.Location() != time.UTC {
		t.Errorf("expected UTC timestamp, got %s", order.Timestamp.Location())
	}
}

func TestOrderRepository_FindByID(t *testing.T) {
	repository, _ := setupMongoDB(t)

	request := dto.CreateOrderRequest{
		CustomerID: "customer-123",
		Items: []dto.OrderItem{
			{
				ID:        "product-1",
				Quantity:  3,
				UnitPrice: 15.75,
			},
		},
	}

	createdOrder, err := repository.Save(request)
	if err != nil {
		t.Fatalf("failed to create order: %v", err)
	}

	foundOrder, err := repository.FindByID(createdOrder.ID)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if foundOrder == nil {
		t.Fatal("expected order, got nil")
	}

	if foundOrder.ID != createdOrder.ID {
		t.Errorf(
			"expected ID %s, got %s",
			createdOrder.ID,
			foundOrder.ID,
		)
	}

	if foundOrder.Customer.ID != request.CustomerID {
		t.Errorf(
			"expected customer ID %s, got %s",
			request.CustomerID,
			foundOrder.Customer.ID,
		)
	}

	if len(foundOrder.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(foundOrder.Items))
	}

	if foundOrder.Items[0].ID != "product-1" {
		t.Errorf("expected product-1, got %s", foundOrder.Items[0].ID)
	}

	if foundOrder.Items[0].Quantity != 3 {
		t.Errorf("expected quantity 3, got %d", foundOrder.Items[0].Quantity)
	}
}

func TestOrderRepository_FindByID_NotFound(t *testing.T) {
	repository, _ := setupMongoDB(t)

	id := bson.NewObjectID().Hex()

	order, err := repository.FindByID(id)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if order != nil {
		t.Errorf("expected nil order, got: %+v", order)
	}
}

func TestOrderRepository_FindByID_InvalidID(t *testing.T) {
	repository, _ := setupMongoDB(t)

	order, err := repository.FindByID("invalid-id")

	if err == nil {
		t.Fatal("expected error for invalid ID")
	}

	if order != nil {
		t.Errorf("expected nil order, got: %+v", order)
	}
}
