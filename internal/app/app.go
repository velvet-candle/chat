// Package app: các use case của chat, tách ghi (command) và đọc (query).
package app

import (
	"top1logic/chat/internal/app/port"
	"top1logic/chat/internal/app/query"
)

type App struct {
	Commands Commands
	Queries  Queries
}

// Commands: thêm SendMessage ở bước 3e.
type Commands struct{}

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
}

func New(d Deps) App {
	return App{
		Queries: Queries{
			ListConversations: query.NewListConversationsHandler(d.ConversationReadModel),
			GetConversation:   query.NewGetConversationHandler(d.ConversationReadModel),
			ListModels:        query.NewListModelsHandler(d.ModelCatalog),
		},
	}
}
