package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

type AlphaVantageProvider struct {
	ApiKey string
}

func (p *AlphaVantageProvider) GetPrice(symbol string) (float64, error) {
	url := fmt.Sprintf(
		"https://www.alphavantage.co/query?function=GLOBAL_QUOTE&symbol=%s&apikey=%s",
		symbol,
		p.ApiKey,
	)

	resp, err := http.Get(url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	var data struct {
		GlobalQuote map[string]string `json:"Global Quote"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return 0, err
	}

	priceStr := data.GlobalQuote["05. price"]
	return strconv.ParseFloat(priceStr, 64)
}
