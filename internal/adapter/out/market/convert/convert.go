// Package convert: client sinh từ api/market ↔ type của chat (anti-corruption layer).
//
// Quy ước tên: From<AppType> (chat → market), To<AppType> (market → chat).
package convert

import (
	"top1logic/api/market/oapigen/client"
	"top1logic/chat/internal/app/port"
)

func FromCandleQuery(q port.CandleQuery) *client.GetCandlesParams {
	p := &client.GetCandlesParams{Symbol: q.Symbol, From: q.From, To: q.To}
	if q.Limit > 0 {
		l := q.Limit
		p.Limit = &l
	}
	return p
}

func ToCandles(in []client.Candle) []port.Candle {
	out := make([]port.Candle, len(in))
	for i, c := range in {
		out[i] = port.Candle{Time: c.T, Open: c.O, High: c.H, Low: c.L, Close: c.C, Volume: c.V}
	}
	return out
}

func FromSymbols(symbols []string) *client.ListSeriesParams {
	p := &client.ListSeriesParams{}
	if len(symbols) > 0 {
		s := symbols
		p.Symbols = &s
	}
	return p
}

func ToSeries(in []client.Series) []port.Series {
	out := make([]port.Series, len(in))
	for i, s := range in {
		out[i] = port.Series{Symbol: s.Symbol, Timeframe: string(s.Timeframe), Count: s.Count, First: s.First, Last: s.Last}
	}
	return out
}
