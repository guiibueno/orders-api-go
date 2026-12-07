package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/guiibueno/orders-api-go/internal/adapters/inbound/rest"
	"github.com/guiibueno/orders-api-go/internal/adapters/outbound/kafka"
	"github.com/guiibueno/orders-api-go/internal/adapters/outbound/mongodb"
	"github.com/guiibueno/orders-api-go/internal/application/service"
	"github.com/guiibueno/orders-api-go/internal/infrastructure/config"
	mongodbInfra "github.com/guiibueno/orders-api-go/internal/infrastructure/database/mongodb"
	"github.com/guiibueno/orders-api-go/internal/infrastructure/middleware"
	"github.com/joho/godotenv"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	err := godotenv.Load()
	if err != nil {
		logger.Error("Unable to load environment variables")
	}

	mongoClient, err := mongodbInfra.NewClient(config.GetMongoDBURI())
	if err != nil {
		logger.Error("Failed to initialize MongoDB", "error", err)
		return
	}
	defer mongoClient.Disconnect()

	producer := kafka.NewProducer(config.GetKafkaBrokers(), logger)
	defer producer.Close()

	orderRepository := mongodb.NewOrderRepository(mongoClient.GetClient(), logger)
	orderService := service.NewOrderService(orderRepository, producer, logger)
	orderHandler := rest.NewOrderHandler(orderService)

	r := gin.New()

	r.Use(middleware.LoggerMiddleware(logger))
	r.Use(gin.Recovery())

	rest.RegisterOrderRoutes(r, orderHandler)

	// Liveness probe
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Start the server on localhost:8080
	if err := r.Run(); err != nil {
		logger.Error("failed to run server", "error", err)
	}
}
