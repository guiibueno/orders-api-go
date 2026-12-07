package service

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/guiibueno/orders-api-go/internal/application/domain"
	"github.com/guiibueno/orders-api-go/internal/application/dto"
	"github.com/guiibueno/orders-api-go/internal/application/util"
	"github.com/guiibueno/orders-api-go/internal/infrastructure/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Repository mock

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

// Event publisher mock

type eventPublisherMock struct {
	publishFunc func(context.Context, string, []byte, []byte) error

	called bool
	topic  string
	key    []byte
	value  []byte
}

func (m *eventPublisherMock) Publish(
	ctx context.Context,
	topic string,
	key []byte,
	value []byte,
) error {
	m.called = true
	m.topic = topic
	m.key = key
	m.value = value

	if m.publishFunc != nil {
		return m.publishFunc(ctx, topic, key, value)
	}

	return nil
}

// Helpers

func newTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func newTestService(
	repo *orderRepositoryMock,
	publisher *eventPublisherMock,
) *OrderService {
	return NewOrderService(repo, publisher, newTestLogger()).(*OrderService)
}

// Create tests

func TestOrderService_Create(t *testing.T) {
	t.Run("should create order and publish event successfully", func(t *testing.T) {
		expectedOrder := &domain.Order{
			ID: "order-123",
		}

		request := dto.CreateOrderRequest{
			CustomerID: "customer-123",
		}

		var receivedRequest dto.CreateOrderRequest

		repo := &orderRepositoryMock{
			saveFunc: func(request dto.CreateOrderRequest) (*domain.Order, error) {
				receivedRequest = request
				return expectedOrder, nil
			},
		}

		publisher := &eventPublisherMock{}

		service := newTestService(repo, publisher)

		id, err := service.Create(request)

		require.NoError(t, err)
		assert.Equal(t, expectedOrder.ID, id)
		assert.Equal(t, request.CustomerID, receivedRequest.CustomerID)

		assert.True(t, publisher.called)
		assert.Equal(t, config.GetOrderCreatedTopic(), publisher.topic)
		assert.Equal(t, []byte(expectedOrder.ID), publisher.key)
		assert.NotEmpty(t, publisher.value)
	})

	t.Run("should return error when repository fails", func(t *testing.T) {
		expectedError := errors.New("database connection error")

		repo := &orderRepositoryMock{
			saveFunc: func(dto.CreateOrderRequest) (*domain.Order, error) {
				return nil, expectedError
			},
		}

		publisher := &eventPublisherMock{}

		service := newTestService(repo, publisher)

		id, err := service.Create(dto.CreateOrderRequest{})

		require.ErrorIs(t, err, expectedError)
		assert.Empty(t, id)
		assert.False(t, publisher.called)
	})

	t.Run("should return success when event publishing fails", func(t *testing.T) {
		expectedOrder := &domain.Order{
			ID: "order-123",
		}

		publishError := errors.New("kafka connection error")

		repo := &orderRepositoryMock{
			saveFunc: func(dto.CreateOrderRequest) (*domain.Order, error) {
				return expectedOrder, nil
			},
		}

		publisher := &eventPublisherMock{
			publishFunc: func(
				context.Context,
				string,
				[]byte,
				[]byte,
			) error {
				return publishError
			},
		}

		service := newTestService(repo, publisher)

		id, err := service.Create(dto.CreateOrderRequest{})

		// Current implementation ignores publishing errors.
		require.NoError(t, err)
		assert.Equal(t, expectedOrder.ID, id)
		assert.True(t, publisher.called)
	})
}

// GetById tests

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
				assert.Equal(t, expectedOrder.ID, id)
				return expectedOrder, nil
			},
		}

		service := newTestService(repo, &eventPublisherMock{})

		response, err := service.GetById(expectedOrder.ID)

		require.NoError(t, err)
		require.NotNil(t, response)

		assert.Equal(t, expectedOrder.ID, response.ID)
	})

	t.Run("should return ErrOrderNotFound when order does not exist", func(t *testing.T) {
		repo := &orderRepositoryMock{
			findByIDFunc: func(string) (*domain.Order, error) {
				return nil, nil
			},
		}

		service := newTestService(repo, &eventPublisherMock{})

		response, err := service.GetById("non-existent-id")

		assert.Nil(t, response)
		require.ErrorIs(t, err, util.ErrOrderNotFound)
	})

	t.Run("should return repository error", func(t *testing.T) {
		expectedError := errors.New("database connection error")

		repo := &orderRepositoryMock{
			findByIDFunc: func(string) (*domain.Order, error) {
				return nil, expectedError
			},
		}

		service := newTestService(repo, &eventPublisherMock{})

		response, err := service.GetById("order-123")

		assert.Nil(t, response)
		require.ErrorIs(t, err, expectedError)
	})
}
