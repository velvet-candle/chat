// Package httpserver: http.Server có Run(ctx) chạy tới khi ctx bị huỷ rồi tắt êm.
package httpserver

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"top1logic/chat/internal/platform/config"
)

type Server struct {
	srv             *http.Server
	shutdownTimeout time.Duration
}

func New(c config.HTTP, h http.Handler) *Server {
	return &Server{
		srv:             &http.Server{Addr: ":" + c.Port, Handler: h, ReadHeaderTimeout: 10 * time.Second},
		shutdownTimeout: c.ShutdownTimeout,
	}
}

func (s *Server) Run(ctx context.Context) error {
	errc := make(chan error, 1)
	go func() { errc <- s.srv.ListenAndServe() }()
	slog.Info("http listening", "addr", s.srv.Addr)

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), s.shutdownTimeout)
	defer cancel()
	if err := s.srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	slog.Info("http stopped")
	return nil
}
