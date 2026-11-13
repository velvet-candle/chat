// Package app: các use case của chat, tách ghi (command) và đọc (query).
package app

import (
	"top1logic/chat/internal/app/agent"
	"top1logic/chat/internal/app/agent/tools"
	"top1logic/chat/internal/app/command"
	"top1logic/chat/internal/app/port"
	"top1logic/chat/internal/app/query"
)

type App struct {
	Commands Commands
	Queries  Queries
}

type Commands struct {
	SendMessage command.SendMessageHandler
}

type Queries struct {
	ListConversations query.ListConversationsHandler
	GetConversation   query.GetConversationHandler
	ListModels        query.ListModelsHandler
}

// Deps: các port app cần. Composition root (cmd/chat/wire.go) truyền adapter vào.
type Deps struct {
	ConversationReadModel  port.ConversationReadModel
	ConversationRepository port.ConversationRepository
	ModelCatalog           port.ModelCatalog
	LLM                    port.LLM
	MarketData             port.MarketData

	// cấu hình use case (không phải port)
	AgentMaxSteps int
}

func New(d Deps) App {
	registry := agent.NewRegistry(
		tools.NewGetCandles(d.MarketData),
		tools.NewListSeries(d.MarketData),
	)
	ag := agent.New(d.LLM, registry, d.AgentMaxSteps)

	return App{
		Commands: Commands{
			SendMessage: command.NewSendMessageHandler(d.ConversationRepository, d.ModelCatalog, ag),
		},
		Queries: Queries{
			ListConversations: query.NewListConversationsHandler(d.ConversationReadModel),
			GetConversation:   query.NewGetConversationHandler(d.ConversationReadModel),
			ListModels:        query.NewListModelsHandler(d.ModelCatalog),
		},
	}
}
