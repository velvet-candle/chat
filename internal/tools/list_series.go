package tools

import (
	"context"
	"encoding/json"

	"top1logic/chat/internal/agent"
	"top1logic/chat/internal/app/port"
)

type ListSeries struct{ market port.MarketData }

func NewListSeries(m port.MarketData) ListSeries { return ListSeries{market: m} }

func (ListSeries) Spec() agent.ToolSpec {
	return agent.ToolSpec{
		Name:        "list_series",
		Description: "Which symbols have data, with first/last date and candle count. Use it to check coverage.",
		Parameters: json.RawMessage(`{
  "type": "object",
  "properties": {
    "symbols": {"type": "array", "items": {"type": "string"}, "description": "Filter, e.g. [\"AAPL\",\"MSFT\"]. Empty: all"}
  }
}`),
	}
}

func (t ListSeries) Call(ctx context.Context, raw json.RawMessage) (any, error) {
	var a struct{ Symbols []string }
	if err := decode(raw, &a); err != nil {
		return nil, err
	}
	series, err := t.market.ListSeries(ctx, a.Symbols)
	if err != nil {
		return nil, err
	}
	type item struct {
		Symbol string `json:"symbol"`
		First  string `json:"first"`
		Last   string `json:"last"`
		Count  int64  `json:"count"`
	}
	out := make([]item, len(series))
	for i, s := range series {
		out[i] = item{Symbol: s.Symbol, First: s.First.Format("2006-01-02"), Last: s.Last.Format("2006-01-02"), Count: s.Count}
	}
	return map[string]any{"series": out}, nil
}
