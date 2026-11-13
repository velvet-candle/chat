package command

import (
	"context"
	"fmt"
	"time"

	"top1logic/chat/internal/agent"
	"top1logic/chat/internal/app/port"
	"top1logic/chat/internal/domain"
)

// EventConversation: event đầu tiên, báo hội thoại đang dùng (mới tạo nếu ConversationID rỗng).
const EventConversation agent.EventType = "conversation"

type SendMessage struct {
	ConversationID string // rỗng = tạo hội thoại mới
	Text           string
	Model          string // rỗng = model mặc định của danh mục
}

// Event: agent.Event + id hội thoại (chỉ có ở EventConversation).
type Event struct {
	agent.Event
	ConversationID string
}

type SendMessageHandler struct {
	repo    port.ConversationRepository
	catalog port.ModelCatalog
	agent   *agent.Agent
	now     func() time.Time
}

func NewSendMessageHandler(repo port.ConversationRepository, catalog port.ModelCatalog, a *agent.Agent) SendMessageHandler {
	return SendMessageHandler{repo: repo, catalog: catalog, agent: a, now: time.Now}
}

// Handle: kiểm tra input → lưu tin user → chạy agent (stream qua emit) → lưu các tin agent sinh ra.
// Chỉ trả error (CQS); tiến trình đi qua emit. Lỗi input xảy ra trước event đầu tiên.
func (h SendMessageHandler) Handle(ctx context.Context, cmd SendMessage, emit func(Event) error) error {
	model := cmd.Model
	if model == "" {
		model = h.catalog.Default()
	}
	if !h.catalog.Has(model) {
		return fmt.Errorf("%w: unknown model %q", domain.ErrInvalidInput, model)
	}
	userMsg, err := domain.NewUserMessage(cmd.Text, h.now())
	if err != nil {
		return err
	}

	conv, err := h.conversation(ctx, cmd.ConversationID, userMsg.Content)
	if err != nil {
		return err
	}
	history, err := h.repo.Messages(ctx, conv.ID)
	if err != nil {
		return err
	}
	if err := h.repo.Append(ctx, conv.ID, userMsg); err != nil {
		return err
	}
	if err := emit(Event{Event: agent.Event{Type: EventConversation}, ConversationID: conv.ID}); err != nil {
		return err
	}

	produced, err := h.agent.Run(ctx, model, history, []domain.Message{userMsg}, func(e agent.Event) error {
		return emit(Event{Event: e})
	})
	if err != nil {
		// Không lưu dở dang: tin user vẫn còn, lượt sau model thấy câu hỏi chưa được trả lời.
		return err
	}
	return h.repo.Append(ctx, conv.ID, produced...)
}

func (h SendMessageHandler) conversation(ctx context.Context, id, firstText string) (domain.Conversation, error) {
	if id == "" {
		return h.repo.Create(ctx, domain.TitleFrom(firstText))
	}
	return h.repo.Get(ctx, id)
}
