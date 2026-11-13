// Package market: adapter port.MarketData, gọi market API qua client sinh từ api/market/openapi.yaml.
package market

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"top1logic/api/market/oapigen/client"
	"top1logic/chat/internal/adapter/out/market/convert"
	"top1logic/chat/internal/app/port"
	"top1logic/chat/internal/domain"
)

type Config struct {
	BaseURL string
	Timeout time.Duration
}

type Client struct{ c *client.ClientWithResponses }

var _ port.MarketData = (*Client)(nil)

func New(cfg Config) (*Client, error) {
	c, err := client.NewClientWithResponses(cfg.BaseURL, client.WithHTTPClient(&http.Client{Timeout: cfg.Timeout}))
	if err != nil {
		return nil, err
	}
	return &Client{c: c}, nil
}

func (m *Client) GetCandles(ctx context.Context, q port.CandleQuery) ([]port.Candle, error) {
	resp, err := m.c.GetCandlesWithResponse(ctx, convert.FromCandleQuery(q))
	if err != nil {
		return nil, fmt.Errorf("market: %w", err)
	}
	switch {
	case resp.JSON200 != nil:
		return convert.ToCandles(resp.JSON200.Candles), nil
	case resp.JSON400 != nil:
		return nil, fmt.Errorf("%w: %s", domain.ErrInvalidInput, strings.TrimPrefix(resp.JSON400.Error, "invalid input: "))
	}
	return nil, fmt.Errorf("market: get candles: http %d", resp.StatusCode())
}

func (m *Client) ListSeries(ctx context.Context, symbols []string) ([]port.Series, error) {
	resp, err := m.c.ListSeriesWithResponse(ctx, convert.FromSymbols(symbols))
	if err != nil {
		return nil, fmt.Errorf("market: %w", err)
	}
	switch {
	case resp.JSON200 != nil:
		return convert.ToSeries(resp.JSON200.Series), nil
	case resp.JSON400 != nil:
		return nil, fmt.Errorf("%w: %s", domain.ErrInvalidInput, strings.TrimPrefix(resp.JSON400.Error, "invalid input: "))
	}
	return nil, fmt.Errorf("market: list series: http %d", resp.StatusCode())
}
