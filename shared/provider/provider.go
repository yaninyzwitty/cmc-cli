package provider

import "context"

type PriceData struct {
	Symbol         string
	Name           string
	CurrentPrice   float64
	MarketCap      float64
	PriceChange24h float64
	PriceChangePct float64
	Sparkline      []float64
	Currency       string
}

type Provider interface {
	GetPrices(ctx context.Context, symbols []string, currency string) ([]PriceData, error)
	Name() string
}
