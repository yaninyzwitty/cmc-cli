package service

import (
	"context"

	"github.com/yaninyzwitty/cmc-cli/shared/provider"
)

type PriceService struct {
	provider provider.Provider
}

type serviceOption func(*PriceService)

func WithProvider(p provider.Provider) serviceOption {
	return func(s *PriceService) {
		if p != nil {
			s.provider = p
		}
	}
}

func NewPriceService(opts ...serviceOption) *PriceService {
	s := &PriceService{}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func (s *PriceService) GetPrices(ctx context.Context, symbols []string, currency string) ([]provider.PriceData, error) {
	return s.provider.GetPrices(ctx, symbols, currency)
}

func (s *PriceService) ProviderName() string {
	return s.provider.Name()
}
