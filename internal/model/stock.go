package model

type StockPrice struct {
	Symbol string  `json:"symbol"`
	Price  float64 `json:"price"`
}
