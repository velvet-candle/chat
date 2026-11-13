package tools

import (
	"context"
	"encoding/json"
	"time"

	"top1logic/chat/internal/agent"
	"top1logic/chat/internal/app/port"
)

const maxCandles = 120 // giữ kết quả gọn cho ngữ cảnh LLM

type GetCandles struct{ market port.MarketData }

func NewGetCandles(m port.MarketData) GetCandles { return GetCandles{market: m} }

func (GetCandles) Spec() agent.ToolSpec {
	return agent.ToolSpec{
		Name:        "get_candles",
		Description: "Daily OHLCV candles of a US stock, ascending by date. Use it for prices, moves and trends.",
		Parameters: json.RawMessage(`{
  "type": "object",
  "properties": {
    "symbol": {"type": "string", "description": "Ticker, e.g. AAPL"},
    "from":   {"type": "string", "description": "Start date YYYY-MM-DD (optional)"},
    "to":     {"type": "string", "description": "End date YYYY-MM-DD (optional, default latest)"},
    "limit":  {"type": "integer", "description": "Latest N candles in the range, 1-120, default 30"}
  },
  "required": ["symbol"]
}`),
	}
}

type candleOut struct {
	Date   string  `json:"date"`
	Open   float64 `json:"open"`
	High   float64 `json:"high"`
	Low    float64 `json:"low"`
	Close  float64 `json:"close"`
	Volume float64 `json:"volume"`
}

func (t GetCandles) Call(ctx context.Context, raw json.RawMessage) (any, error) {
	var a struct {
		Symbol, From, To string
		Limit            int
	}
	if err := decode(raw, &a); err != nil {
		return nil, err
	}
	q := port.CandleQuery{Symbol: a.Symbol, Limit: a.Limit}
	if q.Limit <= 0 {
		q.Limit = 30
	}
	q.Limit = min(q.Limit, maxCandles)
	var err error
	if q.From, err = parseDate(a.From); err != nil {
		return nil, err
	}
	if q.To, err = parseDate(a.To); err != nil {
		return nil, err
	}
	if q.To != nil {
		end := q.To.Add(24*time.Hour - time.Nanosecond) // tính cả ngày "to"
		q.To = &end
	}

	candles, err := t.market.GetCandles(ctx, q)
	if err != nil {
		return nil, err
	}
	out := make([]candleOut, len(candles))
	for i, c := range candles {
		out[i] = candleOut{Date: c.Time.Format("2006-01-02"), Open: c.Open, High: c.High, Low: c.Low, Close: c.Close, Volume: c.Volume}
	}
	return map[string]any{"symbol": a.Symbol, "timeframe": "1d", "candles": out}, nil
}
