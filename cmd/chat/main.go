// chat: chatbot trên dữ liệu thị trường.
//
//	main.go  vòng đời: config → logging → wireApp → dựng và chạy các server → tắt êm
//	wire.go  composition root: adapter out → app.New(Deps)
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/sync/errgroup"

	httpin "top1logic/chat/internal/adapter/in/http"
	"top1logic/chat/internal/platform/config"
	"top1logic/chat/internal/platform/httpserver"
	"top1logic/chat/internal/platform/logging"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		slog.Error("chat exited", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load[config.Chat]()
	if err != nil {
		return err
	}
	logging.Setup(cfg.Log)

	a, cleanup, err := wireApp(ctx, cfg)
	if err != nil {
		return err
	}
	defer cleanup()

	// Adapter vào: mỗi server dùng chung App, tự có Run(ctx).
	g, ctx := errgroup.WithContext(ctx)

	// HTTP
	httpSrv := httpserver.New(cfg.HTTP, httpin.NewRouter(a, cfg.HTTP.CORSOrigins))
	g.Go(func() error { return httpSrv.Run(ctx) })

	return g.Wait()
}
