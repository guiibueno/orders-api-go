package mongodb

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type OrderDocument struct {
	ID        bson.ObjectID       `bson:"_id,omitempty"`
	Customer  CustomerDocument    `bson:"customer"`
	Items     []OrderItemDocument `bson:"items"`
	Timestamp time.Time           `bson:"timestamp"`
}

type CustomerDocument struct {
	ID string `bson:"id"`
}

type OrderItemDocument struct {
	ID        string  `bson:"id"`
	Quantity  int     `bson:"quantity"`
	UnitPrice float64 `bson:"unit_price"`
}
