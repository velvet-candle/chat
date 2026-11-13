package main

import (
	"context"

	modelsfile "top1logic/chat/config"
	"top1logic/chat/internal/adapter/out/catalog"
	"top1logic/chat/internal/adapter/out/postgres"
	"top1logic/chat/internal/app"
	"top1logic/chat/internal/platform/config"
	"top1logic/chat/internal/platform/database"
)

// wireApp là composition root: tạo adapter out rồi app.New. Không biết http.
func wireApp(ctx context.Context, cfg config.Chat) (a app.App, cleanup func(), err error) {
	models, err := catalog.Parse(modelsfile.ModelsYAML)
	if err != nil {
		return app.App{}, nil, err
	}

	pool, err := database.NewPool(ctx, cfg.DB)
	if err != nil {
		return app.App{}, nil, err
	}
	if err := postgres.Migrate(ctx, pool); err != nil {
		pool.Close()
		return app.App{}, nil, err
	}
	store := postgres.NewStore(pool)

	a = app.New(app.Deps{
		ConversationReadModel:  store,
		ConversationRepository: store,
		ModelCatalog:           models,
	})
	return a, pool.Close, nil
}
