// Package sse: ghi Server-Sent Events lên http.ResponseWriter.
// Header chỉ được ghi ở event đầu tiên, nên trước đó handler vẫn trả được JSON lỗi bình thường.
package sse

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type Writer struct {
	w       http.ResponseWriter
	ctx     context.Context
	started bool
}

func New(ctx context.Context, w http.ResponseWriter) *Writer { return &Writer{w: w, ctx: ctx} }

// Started: đã ghi header (và ít nhất một event) chưa.
func (s *Writer) Started() bool { return s.started }

// Send ghi "event: <name>\ndata: <json>\n\n" rồi flush.
// Trả lỗi khi client đã ngắt (ctx bị huỷ), để caller dừng việc đang làm.
func (s *Writer) Send(event string, data any) error {
	if !s.started {
		s.started = true
		h := s.w.Header()
		h.Set("Content-Type", "text/event-stream")
		h.Set("Cache-Control", "no-cache")
		h.Set("X-Accel-Buffering", "no") // tắt buffer nếu đứng sau nginx
		s.w.WriteHeader(http.StatusOK)
	}
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(s.w, "event: %s\ndata: %s\n\n", event, b); err != nil {
		return err
	}
	if f, ok := s.w.(http.Flusher); ok {
		f.Flush()
	}
	return s.ctx.Err()
}
