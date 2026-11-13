package port

import (
	"context"
	"time"
)

// MarketData: dữ liệu thị trường chat cần, type riêng của chat (không dùng type sinh từ api/market).
type MarketData interface {
	// GetCandles: nến ngày, tăng dần theo thời gian. Mã sai trả domain.ErrInvalidInput.
	GetCandles(ctx context.Context, q CandleQuery) ([]Candle, error)
	ListSeries(ctx context.Context, symbols []string) ([]Series, error)
}

type CandleQuery struct {
	Symbol   string
	From, To *time.Time
	Limit    int // 0 = mặc định của market
}

type Candle struct {
	Time                   time.Time
	Open, High, Low, Close float64
	Volume                 float64
}

type Series struct {
	Symbol, Timeframe string
	Count             int64
	First, Last       time.Time
}
