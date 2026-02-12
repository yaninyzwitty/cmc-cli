package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type coingeckoProvider struct {
	baseURL    string
	httpClient *http.Client
}

type coingeckoOption func(*coingeckoProvider)

func WithBaseURL(url string) coingeckoOption {
	return func(c *coingeckoProvider) {
		if url != "" {
			c.baseURL = url
		}
	}
}

func WithHTTPClient(client *http.Client) coingeckoOption {
	return func(c *coingeckoProvider) {
		if client != nil {
			c.httpClient = client
		}
	}
}

func NewCoinGecko(opts ...coingeckoOption) Provider {
	p := &coingeckoProvider{
		baseURL: "https://api.coingecko.com/api/v3",
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
	for _, opt := range opts {
		opt(p)
	}
	return p
}

func (c *coingeckoProvider) Name() string {
	return "coingecko"
}

type coinGeckoResponse struct {
	ID                       string  `json:"id"`
	Symbol                   string  `json:"symbol"`
	Name                     string  `json:"name"`
	CurrentPrice             float64 `json:"current_price"`
	MarketCap                float64 `json:"market_cap"`
	PriceChange24h           float64 `json:"price_change_24h"`
	PriceChangePercentage24h float64 `json:"price_change_percentage_24h"`
	SparklineIn7d            struct {
		Price []float64 `json:"price"`
	} `json:"sparkline_in_7d"`
}

func (c *coingeckoProvider) GetPrices(ctx context.Context, symbols []string, currency string) ([]PriceData, error) {
	ids := c.resolveIDs(symbols)
	url := fmt.Sprintf("%s/coins/markets?vs_currency=%s&ids=%s&sparkline=true&price_change_percentage=24h",
		c.baseURL, strings.ToLower(currency), strings.Join(ids, ","))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching prices: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("api returned status %d", resp.StatusCode)
	}

	var results []coinGeckoResponse
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	return c.mapResults(results, currency), nil
}

func (c *coingeckoProvider) resolveIDs(symbols []string) []string {
	idMap := map[string]string{
		"BTC":   "bitcoin",
		"ETH":   "ethereum",
		"SOL":   "solana",
		"XRP":   "ripple",
		"ADA":   "cardano",
		"DOGE":  "dogecoin",
		"DOT":   "polkadot",
		"MATIC": "matic-network",
		"LINK":  "chainlink",
		"AVAX":  "avalanche-2",
		"ATOM":  "cosmos",
		"UNI":   "uniswap",
		"LTC":   "litecoin",
		"NEAR":  "near",
		"APT":   "aptos",
		"ARB":   "arbitrum",
		"OP":    "optimism",
	}

	ids := make([]string, len(symbols))
	for i, s := range symbols {
		upper := strings.ToUpper(s)
		if id, ok := idMap[upper]; ok {
			ids[i] = id
		} else {
			ids[i] = strings.ToLower(s)
		}
	}
	return ids
}

func (c *coingeckoProvider) mapResults(results []coinGeckoResponse, currency string) []PriceData {
	data := make([]PriceData, 0, len(results))
	for _, r := range results {
		data = append(data, PriceData{
			Symbol:         strings.ToUpper(r.Symbol),
			Name:           r.Name,
			CurrentPrice:   r.CurrentPrice,
			MarketCap:      r.MarketCap,
			PriceChange24h: r.PriceChange24h,
			PriceChangePct: r.PriceChangePercentage24h,
			Sparkline:      r.SparklineIn7d.Price,
			Currency:       strings.ToUpper(currency),
		})
	}
	return data
}
