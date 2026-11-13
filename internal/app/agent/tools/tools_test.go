package tools

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"top1logic/chat/internal/app/port"
)

type fakeMarket struct{ got port.CandleQuery }

func (f *fakeMarket) GetCandles(_ context.Context, q port.CandleQuery) ([]port.Candle, error) {
	f.got = q
	return []port.Candle{{Time: time.Date(2026, 11, 12, 0, 0, 0, 0, time.UTC), Close: 10}}, nil
}
func (f *fakeMarket) ListSeries(context.Context, []string) ([]port.Series, error) { return nil, nil }

func TestGetCandlesArgs(t *testing.T) {
	m := &fakeMarket{}
	res, err := NewGetCandles(m).Call(context.Background(), json.RawMessage(`{"symbol":"AAPL","to":"2026-11-12","limit":500}`))
	if err != nil {
		t.Fatal(err)
	}
	if m.got.Limit != maxCandles || m.got.To == nil || m.got.To.Day() != 12 || m.got.To.Hour() != 23 {
		t.Errorf("query = %+v", m.got)
	}
	b, _ := json.Marshal(res)
	if string(b) != `{"candles":[{"date":"2026-11-12","open":0,"high":0,"low":0,"close":10,"volume":0}],"symbol":"AAPL","timeframe":"1d"}` {
		t.Errorf("result = %s", b)
	}
	if _, err := NewGetCandles(m).Call(context.Background(), json.RawMessage(`{"symbol":"AAPL","from":"12/11/2026"}`)); err == nil {
		t.Error("bad date must fail")
	}
}
