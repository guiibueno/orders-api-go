package kafka

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/guiibueno/orders-api-go/internal/application/util"
	"github.com/segmentio/kafka-go"
)

type Producer struct {
	writer *kafka.Writer
	logger *slog.Logger
}

func NewProducer(brokers []string, logger *slog.Logger) *Producer {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Balancer:     &kafka.Hash{},
		RequiredAcks: kafka.RequireAll,
		Async:        false,
	}

	return &Producer{
		writer: writer,
		logger: logger,
	}
}

func (p *Producer) Publish(
	ctx context.Context,
	topic string,
	key []byte,
	payload []byte,
) error {
	message := kafka.Message{
		Topic: topic,
		Key:   key,
		Value: payload,
	}

	if err := p.writer.WriteMessages(ctx, message); err != nil {
		adapterError := fmt.Errorf("%w: failed to publish kafka message: %w", util.ErrEventBroker, err)

		p.logger.Error(
			"Failed to publish kafka message",
			slog.Any("topic", topic),
			slog.Any("error", adapterError),
		)

		return adapterError
	}

	return nil
}

func (p *Producer) Close() error {
	if err := p.writer.Close(); err != nil {
		adapterError := fmt.Errorf("%w: failed to close kafka producer: %w", util.ErrEventBroker, err)

		p.logger.Error(
			"Failed to close kafka producer",
			slog.Any("error", adapterError),
		)

		return adapterError
	}

	return nil
}
