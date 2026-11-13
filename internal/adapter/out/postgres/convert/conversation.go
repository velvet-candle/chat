// Package convert: chuyển đổi app ↔ sqlc (params, row). Repo / read model chỉ gọi convert.
//
// Quy ước tên, luôn gọi theo type của app (domain / view / port):
//
//	To<AppType>    sqlc row → app
//	From<AppType>  app → sqlc params
package convert

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"top1logic/chat/internal/adapter/out/postgres/sqlc"
	"top1logic/chat/internal/app/view"
	"top1logic/chat/internal/domain"
)

// toolCallJSON: dạng lưu trong cột messages.tool_calls (jsonb).
type toolCallJSON struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// FromID: id dạng chuỗi → uuid; sai định dạng coi như không tìm thấy.
func FromID(id string) (uuid.UUID, error) {
	u, err := uuid.Parse(id)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("%w: conversation %q", domain.ErrNotFound, id)
	}
	return u, nil
}

func ToConversation(r sqlc.Conversation) domain.Conversation {
	return domain.Conversation{ID: r.ID.String(), Title: r.Title, CreatedAt: r.CreatedAt.UTC(), UpdatedAt: r.UpdatedAt.UTC()}
}

func ToConversationSummary(r sqlc.Conversation) view.ConversationSummary {
	return view.ConversationSummary{ID: r.ID.String(), Title: r.Title, CreatedAt: r.CreatedAt.UTC(), UpdatedAt: r.UpdatedAt.UTC()}
}

func ToConversationSummaries(rows []sqlc.Conversation) []view.ConversationSummary {
	out := make([]view.ConversationSummary, len(rows))
	for i, r := range rows {
		out[i] = ToConversationSummary(r)
	}
	return out
}

func FromMessage(conversationID uuid.UUID, m domain.Message) (sqlc.InsertMessageParams, error) {
	p := sqlc.InsertMessageParams{
		ConversationID: conversationID, Role: string(m.Role), Content: m.Content, CreatedAt: m.CreatedAt,
		ToolCallID: pgtype.Text{String: m.ToolCallID, Valid: m.ToolCallID != ""},
	}
	if len(m.ToolCalls) > 0 {
		calls := make([]toolCallJSON, len(m.ToolCalls))
		for i, c := range m.ToolCalls {
			calls[i] = toolCallJSON(c)
		}
		b, err := json.Marshal(calls)
		if err != nil {
			return p, err
		}
		p.ToolCalls = b
	}
	return p, nil
}

func ToMessage(r sqlc.ListMessagesRow) (domain.Message, error) {
	m := domain.Message{Role: domain.Role(r.Role), Content: r.Content, ToolCallID: r.ToolCallID.String, CreatedAt: r.CreatedAt.UTC()}
	calls, err := decodeToolCalls(r.ToolCalls)
	for _, c := range calls {
		m.ToolCalls = append(m.ToolCalls, domain.ToolCall(c))
	}
	return m, err
}

func ToMessageView(r sqlc.ListMessagesRow) (view.Message, error) {
	m := view.Message{Role: r.Role, Content: r.Content, ToolCallID: r.ToolCallID.String, CreatedAt: r.CreatedAt.UTC()}
	calls, err := decodeToolCalls(r.ToolCalls)
	for _, c := range calls {
		m.ToolCalls = append(m.ToolCalls, view.ToolCall(c))
	}
	return m, err
}

func decodeToolCalls(b []byte) ([]toolCallJSON, error) {
	if len(b) == 0 {
		return nil, nil
	}
	var calls []toolCallJSON
	if err := json.Unmarshal(b, &calls); err != nil {
		return nil, fmt.Errorf("decode tool_calls: %w", err)
	}
	return calls, nil
}
