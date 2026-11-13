// Package port: interface chiều ra mà app cần. Adapter out implement.
package port

import (
	"context"

	"top1logic/chat/internal/app/view"
	"top1logic/chat/internal/domain"
)

// ConversationRepository: phía ghi, làm việc với domain.
type ConversationRepository interface {
	Create(ctx context.Context, title string) (domain.Conversation, error)
	// Get trả domain.ErrNotFound nếu không có.
	Get(ctx context.Context, id string) (domain.Conversation, error)
	Messages(ctx context.Context, conversationID string) ([]domain.Message, error)
	// Append thêm tin theo thứ tự và cập nhật updated_at của hội thoại.
	Append(ctx context.Context, conversationID string, msgs ...domain.Message) error
}

// ConversationReadModel: phía đọc (CQRS), trả thẳng view.
type ConversationReadModel interface {
	ListConversations(ctx context.Context, limit, offset int) ([]view.ConversationSummary, error)
	// GetConversation trả domain.ErrNotFound nếu không có.
	GetConversation(ctx context.Context, id string) (view.Conversation, error)
}
