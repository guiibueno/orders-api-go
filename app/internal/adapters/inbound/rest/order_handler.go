package rest

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/guiibueno/orders-api-go/internal/application/dto"
	"github.com/guiibueno/orders-api-go/internal/application/port/inbound"
	"github.com/guiibueno/orders-api-go/internal/application/util"
)

type OrderHandler struct {
	service inbound.OrderInputPort
}

func NewOrderHandler(service inbound.OrderInputPort) *OrderHandler {
	return &OrderHandler{service: service}
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var request dto.CreateOrderRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		h.respondProblem(
			c,
			http.StatusBadRequest,
			"Bad Request",
			"Invalid request body",
		)
		return
	}

	orderID, err := h.service.Create(request)

	if err != nil {
		h.respondProblem(
			c,
			http.StatusInternalServerError,
			"Internal Server Error",
			"An unexpected error occurred",
		)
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
		if errors.Is(err, util.ErrOrderNotFound) {
			h.respondProblem(
				c,
				http.StatusNotFound,
				"Not Found",
				"The requested order was not found",
			)
			return
		}

		h.respondProblem(
			c,
			http.StatusInternalServerError,
			"Internal Server Error",
			"An unexpected error occurred",
		)
		return
	}

	c.JSON(http.StatusOK, order)
}

func (h *OrderHandler) respondProblem(
	c *gin.Context,
	status int,
	title string,
	detail string,
) {
	c.Header("Content-Type", "application/problem+json")

	c.JSON(status, gin.H{
		"title":    title,
		"status":   status,
		"detail":   detail,
		"instance": c.Request.URL.Path,
	})
}
