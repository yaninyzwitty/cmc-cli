package service

import (
	"context"
	"errors"

	"github.com/yaninyzwitty/cmc-cli/shared/provider"
)

type PriceService struct {
	provider provider.Provider
}

var ErrNilProvider = errors.New("PriceService: nil provider")

func NewPriceService(p provider.Provider) (*PriceService, error) {
	if p == nil {
		return nil, ErrNilProvider
	}
	return &PriceService{provider: p}, nil
}

func (s *PriceService) GetPrices(ctx context.Context, symbols []string, currency string) ([]provider.PriceData, error) {
	if s == nil || s.provider == nil {
		return nil, ErrNilProvider
	}
	return s.provider.GetPrices(ctx, symbols, currency)
}

func (s *PriceService) ProviderName() string {
	if s == nil || s.provider == nil {
		return "unknown"
	}
	return s.provider.Name()
}
