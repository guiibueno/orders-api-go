package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/guiibueno/orders-api-go/internal/application/dto"
	"github.com/guiibueno/orders-api-go/internal/application/port/inbound"
)

type OrderHandler struct {
	service inbound.OrderInputPort
}

func NewOrderHandler(service inbound.OrderInputPort) *OrderHandler {
	return &OrderHandler{service: service}
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var order dto.CreateOrderRequest

	if err := c.ShouldBindJSON(&order); err != nil {
		c.Header("Content-Type", "application/problem+json")
		c.JSON(http.StatusBadRequest, gin.H{
			"title":    "Bad Request",
			"status":   http.StatusBadRequest,
			"detail":   "Invalid request body",
			"instance": c.Request.URL.Path,
		})
		return
	}

	orderID, err := h.service.Create(order)
	if err != nil {
		c.Header("Content-Type", "application/problem+json")
		c.JSON(http.StatusInternalServerError, gin.H{
			"title":    "Internal Server Error",
			"status":   http.StatusInternalServerError,
			"detail":   "An unexpected error occurred",
			"instance": c.Request.URL.Path,
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id": orderID,
	})
}

func (h *OrderHandler) GetOrderByID(c *gin.Context) {
	id := c.Param("id")
	order, err := h.service.GetById(id)

	if err != nil {
		c.Header("Content-Type", "application/problem+json")
		c.JSON(http.StatusNotFound, gin.H{
			"title":    "Not Found",
			"status":   http.StatusNotFound,
			"detail":   "The requested order was not found",
			"instance": c.Request.URL.Path,
		})
		return
	}

	c.JSON(http.StatusOK, order)
}
