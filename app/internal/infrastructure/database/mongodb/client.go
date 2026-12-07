package mongodb

import (
	"context"
	"fmt"
	"time"

	driver "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Client struct {
	client *driver.Client
}

func NewClient(uri string) (*Client, error) {
	mongoClient, err := driver.Connect(
		options.Client().ApplyURI(uri),
	)
	if err != nil {
		return nil, fmt.Errorf("connecting to MongoDB: %w", err)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := mongoClient.Ping(ctx, nil); err != nil {
		disconnectCtx, disconnectCancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer disconnectCancel()

		_ = mongoClient.Disconnect(disconnectCtx)

		return nil, fmt.Errorf("pinging MongoDB: %w", err)
	}

	return &Client{client: mongoClient}, nil
}

func (c *Client) GetClient() *driver.Client {
	return c.client
}

func (c *Client) Disconnect() error {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	return c.client.Disconnect(ctx)
}
