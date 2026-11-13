// Package app: use case của chat, nối domain + agent + tools. Tách ghi (command) và đọc (query).
package app

import (
	"top1logic/chat/internal/agent"
	"top1logic/chat/internal/app/command"
	"top1logic/chat/internal/app/port"
	"top1logic/chat/internal/app/query"
	"top1logic/chat/internal/tools"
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

// Deps: port app cần + LLM cho agent. Composition root (cmd/chat/wire.go) truyền adapter vào.
type Deps struct {
	ConversationReadModel  port.ConversationReadModel
	ConversationRepository port.ConversationRepository
	ModelCatalog           port.ModelCatalog
	MarketData             port.MarketData
	LLM                    agent.LLM

	// cấu hình harness; trường bằng 0 lấy agent.DefaultLimits
	AgentLimits agent.Limits
}

func New(d Deps) App {
	registry := agent.NewRegistry(
		tools.NewGetCandles(d.MarketData),
		tools.NewListSeries(d.MarketData),
	)
	ag := agent.New(d.LLM, registry, d.AgentLimits)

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
