package config

import "os"

func GetKafkaBrokers() []string {
	return []string{
		os.Getenv("KAFKA_BROKER"),
	}
}

func GetOrderCreatedTopic() string {
	return os.Getenv("KAFKA_ORDER_CREATED_TOPIC")
}
