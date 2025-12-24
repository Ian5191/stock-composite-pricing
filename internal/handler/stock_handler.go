package handler

import (
	"net/http"

	"stock-composite/internal/service"

	"github.com/gin-gonic/gin"
)

type StockHandler struct {
	CompositeService *service.CompositeService
}

func NewStockHandler(cs *service.CompositeService) *StockHandler {
	return &StockHandler{CompositeService: cs}
}

func (h *StockHandler) GetCompositePrice(c *gin.Context) {
	price, err := h.CompositeService.GetCompositePrice()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"composite_price": price,
	})
}
