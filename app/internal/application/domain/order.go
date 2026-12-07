package domain

import (
	"time"
)

type Order struct {
	ID        string
	Customer  Customer
	Items     []OrderItem
	Timestamp time.Time
}

type Customer struct {
	ID string `bson:"id" json:"id"`
}

type OrderItem struct {
	ID        string  `bson:"id" json:"id"`
	Quantity  int     `bson:"quantity" json:"quantity"`
	UnitPrice float64 `bson:"unit_price" json:"unit_price"`
}
