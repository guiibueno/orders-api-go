package kafka

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"strconv"
	"testing"
	"time"

	"github.com/guiibueno/orders-api-go/internal/application/util"
	"github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	kafkamodule "github.com/testcontainers/testcontainers-go/modules/kafka"
)

func TestProducer_Publish(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	container, err := kafkamodule.Run(
		ctx,
		"confluentinc/confluent-local:7.5.0",
	)
	require.NoError(t, err)

	t.Cleanup(func() {
		require.NoError(t, container.Terminate(context.Background()))
	})

	brokers, err := container.Brokers(ctx)
	require.NoError(t, err)

	topic := "orders"

	// Create Kafka topic.
	conn, err := kafka.Dial("tcp", brokers[0])
	require.NoError(t, err)
	defer conn.Close()

	controller, err := conn.Controller()
	require.NoError(t, err)

	controllerConn, err := kafka.Dial(
		"tcp",
		net.JoinHostPort(
			controller.Host,
			strconv.Itoa(controller.Port),
		),
	)
	require.NoError(t, err)
	defer controllerConn.Close()

	err = controllerConn.CreateTopics(kafka.TopicConfig{
		Topic:             topic,
		NumPartitions:     1,
		ReplicationFactor: 1,
	})
	require.NoError(t, err)

	// Initialize producer.
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	producer := NewProducer(brokers, logger)

	t.Cleanup(func() {
		assert.NoError(t, producer.Close())
	})

	key := []byte("order-123")
	payload := []byte(`{"id":"order-123","status":"CREATED"}`)

	// Publish message.
	err = producer.Publish(ctx, topic, key, payload)
	require.NoError(t, err)

	// Consume message.
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     brokers,
		Topic:       topic,
		Partition:   0,
		StartOffset: kafka.FirstOffset,
	})

	defer func() {
		assert.NoError(t, reader.Close())
	}()

	message, err := reader.ReadMessage(ctx)
	require.NoError(t, err)

	// Assert message.
	assert.Equal(t, topic, message.Topic)
	assert.Equal(t, key, message.Key)
	assert.Equal(t, payload, message.Value)
}

func TestProducer_Close(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	producer := NewProducer(
		[]string{"localhost:9092"},
		logger,
	)

	err := producer.Close()

	require.NoError(t, err)
}

func TestProducer_Publish_Error(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	producer := NewProducer(
		[]string{"localhost:1"},
		logger,
	)

	defer producer.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	err := producer.Publish(
		ctx,
		"orders",
		[]byte("order-123"),
		[]byte(`{"status":"CREATED"}`),
	)

	require.Error(t, err)
	assert.True(t, errors.Is(err, util.ErrEventBroker))
}
