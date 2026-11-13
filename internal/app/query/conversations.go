package query

import (
	"context"
	"fmt"

	"top1logic/chat/internal/app/port"
	"top1logic/chat/internal/app/view"
	"top1logic/chat/internal/domain"
)

const (
	DefaultConversationLimit = 20
	MaxConversationLimit     = 100
)

type ListConversations struct{ Limit, Offset int }

type ListConversationsHandler struct{ rm port.ConversationReadModel }

func NewListConversationsHandler(rm port.ConversationReadModel) ListConversationsHandler {
	return ListConversationsHandler{rm: rm}
}

func (h ListConversationsHandler) Handle(ctx context.Context, q ListConversations) ([]view.ConversationSummary, error) {
	switch {
	case q.Limit == 0:
		q.Limit = DefaultConversationLimit
	case q.Limit < 0 || q.Limit > MaxConversationLimit:
		return nil, fmt.Errorf("%w: limit must be 1..%d", domain.ErrInvalidInput, MaxConversationLimit)
	}
	if q.Offset < 0 {
		return nil, fmt.Errorf("%w: offset must be >= 0", domain.ErrInvalidInput)
	}
	return h.rm.ListConversations(ctx, q.Limit, q.Offset)
}

type GetConversationHandler struct{ rm port.ConversationReadModel }

func NewGetConversationHandler(rm port.ConversationReadModel) GetConversationHandler {
	return GetConversationHandler{rm: rm}
}

func (h GetConversationHandler) Handle(ctx context.Context, id string) (view.Conversation, error) {
	return h.rm.GetConversation(ctx, id)
}
