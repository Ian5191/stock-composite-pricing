package service

import (
	"fmt"
	"strconv"
	"time"

	"stock-composite/internal/cache"
	"stock-composite/internal/provider"
)

type StockService struct {
	Provider provider.StockPriceProvider
	Redis    *cache.RedisClient
}

func NewStockService(
	p provider.StockPriceProvider,
	r *cache.RedisClient,
) *StockService {
	return &StockService{
		Provider: p,
		Redis:    r,
	}
}

func (s *StockService) GetStockPrice(symbol string) (float64, error) {
	key := fmt.Sprintf("stock:price:%s", symbol)

	// 1️⃣ try cache
	if val, err := s.Redis.Get(key); err == nil {
		return strconv.ParseFloat(val, 64)
	}

	// 2️⃣ fetch from API
	price, err := s.Provider.GetPrice(symbol)
	if err != nil {
		return 0, err
	}

	// 3️⃣ cache 30s
	_ = s.Redis.Set(key, fmt.Sprintf("%f", price), 30*time.Second)

	return price, nil
}
