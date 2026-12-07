package rest

import "github.com/gin-gonic/gin"

func RegisterOrderRoutes(router *gin.Engine, handler *OrderHandler) {
	router.POST("/orders", handler.CreateOrder)
	router.GET("/orders/:id", handler.GetOrderByID)
}
