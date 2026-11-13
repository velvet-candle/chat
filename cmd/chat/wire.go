package main

import (
	"context"
	"fmt"

	modelsfile "top1logic/chat/config"
	"top1logic/chat/internal/adapter/out/catalog"
	"top1logic/chat/internal/adapter/out/llm/fake"
	"top1logic/chat/internal/adapter/out/llm/openai"
	"top1logic/chat/internal/adapter/out/market"
	"top1logic/chat/internal/adapter/out/postgres"
	"top1logic/chat/internal/agent"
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
	llm, err := newLLM(cfg.LLM, models)
	if err != nil {
		return app.App{}, nil, err
	}
	marketClient, err := market.New(market.Config{BaseURL: cfg.Market.URL, Timeout: cfg.Market.Timeout})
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
		MarketData:             marketClient,
		LLM:                    llm,
		AgentLimits: agent.Limits{
			MaxSteps:           cfg.Agent.MaxSteps,
			ToolTimeout:        cfg.Agent.ToolTimeout,
			MaxToolResultBytes: cfg.Agent.MaxToolResultBytes,
			MaxHistoryMessages: cfg.Agent.MaxHistoryMessages,
		},
	})
	return a, pool.Close, nil
}

// newLLM chọn adapter theo LLM_PROVIDER.
func newLLM(c config.LLM, models *catalog.Catalog) (agent.LLM, error) {
	switch c.Provider {
	case "openai":
		if c.BaseURL == "" {
			return nil, fmt.Errorf("config: LLM_BASE_URL is required when LLM_PROVIDER=openai")
		}
		return openai.New(openai.Config{
			BaseURL: c.BaseURL, APIKey: c.APIKey, Timeout: c.Timeout,
			MaxRetries: c.MaxRetries, RetryWait: c.RetryWait, MaxRetryWait: c.MaxRetryWait,
		}, models.ProviderModel), nil
	case "fake":
		return fake.New(), nil
	}
	return nil, fmt.Errorf("config: unknown LLM_PROVIDER %q (openai | fake)", c.Provider)
}
