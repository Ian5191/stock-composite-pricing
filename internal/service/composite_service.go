package service

type CompositeService struct {
	StockService *StockService
	Weights      map[string]float64
}

func NewCompositeService(
	stockService *StockService,
	weights map[string]float64,
) *CompositeService {
	return &CompositeService{
		StockService: stockService,
		Weights:      weights,
	}
}

func (c *CompositeService) GetCompositePrice() (float64, error) {
	var total float64

	for symbol, weight := range c.Weights {
		price, err := c.StockService.GetStockPrice(symbol)
		if err != nil {
			return 0, err
		}
		total += price * weight
	}

	return total, nil
}
