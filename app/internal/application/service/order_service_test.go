package service

import (
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/guiibueno/orders-api-go/internal/application/domain"
	"github.com/guiibueno/orders-api-go/internal/application/dto"
	"github.com/guiibueno/orders-api-go/internal/application/util"
)

// Mock manual da porta de saída.
type orderRepositoryMock struct {
	saveFunc     func(dto.CreateOrderRequest) (*domain.Order, error)
	findByIDFunc func(string) (*domain.Order, error)
}

func (m *orderRepositoryMock) Save(
	request dto.CreateOrderRequest,
) (*domain.Order, error) {
	return m.saveFunc(request)
}

func (m *orderRepositoryMock) FindByID(
	id string,
) (*domain.Order, error) {
	return m.findByIDFunc(id)
}

func newTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestOrderService_Create(t *testing.T) {
	t.Run("should create order successfully", func(t *testing.T) {
		expectedOrder := &domain.Order{
			ID: "order-123",
		}

		var receivedRequest dto.CreateOrderRequest

		repo := &orderRepositoryMock{
			saveFunc: func(request dto.CreateOrderRequest) (*domain.Order, error) {
				receivedRequest = request
				return expectedOrder, nil
			},
		}

		service := NewOrderService(repo, newTestLogger())

		request := dto.CreateOrderRequest{
			CustomerID: "customer-123",
		}

		id, err := service.Create(request)

		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if id != expectedOrder.ID {
			t.Errorf("expected ID %s, got %s", expectedOrder.ID, id)
		}

		if receivedRequest.CustomerID != request.CustomerID {
			t.Errorf(
				"expected customer ID %s, got %s",
				request.CustomerID,
				receivedRequest.CustomerID,
			)
		}
	})

	t.Run("should return error when repository fails", func(t *testing.T) {
		expectedError := errors.New("database connection error")

		repo := &orderRepositoryMock{
			saveFunc: func(dto.CreateOrderRequest) (*domain.Order, error) {
				return nil, expectedError
			},
		}

		service := NewOrderService(repo, newTestLogger())

		id, err := service.Create(dto.CreateOrderRequest{})

		if err == nil {
			t.Fatal("expected error, got nil")
		}

		if !errors.Is(err, expectedError) {
			t.Errorf("expected error %v, got %v", expectedError, err)
		}

		if id != "" {
			t.Errorf("expected empty ID, got %s", id)
		}
	})
}

func TestOrderService_GetById(t *testing.T) {
	t.Run("should return order successfully", func(t *testing.T) {
		expectedOrder := &domain.Order{
			ID: "order-123",
			Customer: domain.Customer{
				ID: "customer-123",
			},
			Items: []domain.OrderItem{},
			Timestamp: time.Date(
				2026, time.December, 7,
				12, 0, 0, 0,
				time.UTC,
			),
		}

		repo := &orderRepositoryMock{
			findByIDFunc: func(id string) (*domain.Order, error) {
				if id != expectedOrder.ID {
					t.Errorf("expected ID %s, got %s", expectedOrder.ID, id)
				}

				return expectedOrder, nil
			},
		}

		service := NewOrderService(repo, newTestLogger())

		response, err := service.GetById(expectedOrder.ID)

		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if response == nil {
			t.Fatal("expected response, got nil")
		}
	})

	t.Run("should return ErrOrderNotFound when order does not exist", func(t *testing.T) {
		repo := &orderRepositoryMock{
			findByIDFunc: func(string) (*domain.Order, error) {
				return nil, nil
			},
		}

		service := NewOrderService(repo, newTestLogger())

		response, err := service.GetById("non-existent-id")

		if response != nil {
			t.Errorf("expected nil response, got: %+v", response)
		}

		if !errors.Is(err, util.ErrOrderNotFound) {
			t.Errorf(
				"expected ErrOrderNotFound, got: %v",
				err,
			)
		}
	})

	t.Run("should return repository error", func(t *testing.T) {
		expectedError := errors.New("database connection error")

		repo := &orderRepositoryMock{
			findByIDFunc: func(string) (*domain.Order, error) {
				return nil, expectedError
			},
		}

		service := NewOrderService(repo, newTestLogger())

		response, err := service.GetById("order-123")

		if response != nil {
			t.Errorf("expected nil response, got: %+v", response)
		}

		if !errors.Is(err, expectedError) {
			t.Errorf("expected error %v, got %v", expectedError, err)
		}
	})
}
