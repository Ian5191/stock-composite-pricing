package main

import (
	"os"

	"github.com/gin-gonic/gin"

	"stock-composite/internal/cache"
	"stock-composite/internal/handler"
	"stock-composite/internal/provider"
	"stock-composite/internal/service"
)

func main() {
	r := gin.Default()

	provider := &provider.AlphaVantageProvider{
		ApiKey: os.Getenv("ALPHA_VANTAGE_API_KEY"),
	}

	redisClient := cache.NewRedisClient("localhost:6379")

	stockService := service.NewStockService(provider, redisClient)

	weights := map[string]float64{
		"AAPL": 0.4,
		"MSFT": 0.6,
	}

	compositeService := service.NewCompositeService(stockService, weights)

	h := handler.NewStockHandler(compositeService)

	r.GET("/api/v1/composite-price", h.GetCompositePrice)

	r.Run(":8080")
}
