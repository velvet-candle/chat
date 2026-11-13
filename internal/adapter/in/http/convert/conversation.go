// Package convert: chuyển đổi contract HTTP (api/chat/oapigen/server) ↔ app.
//
// Quy ước tên, luôn gọi theo type của app (domain / view / query / command):
//
//	To<AppType>    contract → app
//	From<AppType>  app → contract
package convert

import (
	"github.com/google/uuid"

	"top1logic/api/chat/oapigen/server"
	"top1logic/chat/internal/app/query"
	"top1logic/chat/internal/app/view"
)

func ToListConversationsQuery(p server.ListConversationsParams) query.ListConversations {
	var q query.ListConversations
	if p.Limit != nil {
		q.Limit = *p.Limit
	}
	if p.Offset != nil {
		q.Offset = *p.Offset
	}
	return q
}

func FromConversationSummary(c view.ConversationSummary) server.ConversationSummary {
	return server.ConversationSummary{Id: uuid.MustParse(c.ID), Title: c.Title, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt}
}

func FromConversationSummaries(in []view.ConversationSummary) []server.ConversationSummary {
	out := make([]server.ConversationSummary, len(in))
	for i, c := range in {
		out[i] = FromConversationSummary(c)
	}
	return out
}

func FromConversation(c view.Conversation) server.Conversation {
	out := server.Conversation{
		Id: uuid.MustParse(c.ID), Title: c.Title, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
		Messages: make([]server.Message, len(c.Messages)),
	}
	for i, m := range c.Messages {
		out.Messages[i] = FromMessage(m)
	}
	return out
}

func FromMessage(m view.Message) server.Message {
	out := server.Message{Role: server.MessageRole(m.Role), Content: m.Content, CreatedAt: m.CreatedAt}
	if m.ToolCallID != "" {
		id := m.ToolCallID
		out.ToolCallId = &id
	}
	if len(m.ToolCalls) > 0 {
		calls := make([]server.ToolCall, len(m.ToolCalls))
		for i, c := range m.ToolCalls {
			calls[i] = server.ToolCall{Id: c.ID, Name: c.Name, Arguments: c.Arguments}
		}
		out.ToolCalls = &calls
	}
	return out
}

func FromModels(in []view.Model) []server.Model {
	out := make([]server.Model, len(in))
	for i, m := range in {
		out[i] = server.Model{Id: m.ID, Label: m.Label, Default: m.Default}
	}
	return out
}
