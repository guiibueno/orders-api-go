package util

import "errors"

var ErrEventBroker = errors.New("event broker error")

var ErrPersistence = errors.New("persistence error")

var ErrOrderNotFound = errors.New("order not found")
