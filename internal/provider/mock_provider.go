package provider

type MockStockProvider struct{}

type StockPriceProvider interface {
	GetPrice(symbol string) (float64, error)
}

func (m *MockStockProvider) GetPrice(symbol string) (float64, error) {
	switch symbol {
	case "AAPL":
		return 180.0, nil
	case "MSFT":
		return 420.0, nil
	default:
		return 0, nil
	}
}
