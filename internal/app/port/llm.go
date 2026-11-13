package port

import (
	"context"
	"encoding/json"

	"top1logic/chat/internal/domain"
)

// ToolSpec: mô tả tool gửi cho model. Parameters là JSON Schema.
type ToolSpec struct {
	Name        string
	Description string
	Parameters  json.RawMessage
}

// LLMRequest: type trung lập, không phụ thuộc nhà cung cấp.
// Model là model id trong danh mục (adapter tự đổi sang tên của nhà cung cấp).
type LLMRequest struct {
	Model    string
	System   string
	Messages []domain.Message
	Tools    []ToolSpec
}

// LLMResponse: một lượt trả lời đã ghép đủ (chữ + tool call hoàn chỉnh).
type LLMResponse struct {
	Content      string
	ToolCalls    []domain.ToolCall
	FinishReason string
}

// LLM: gọi model, stream chữ qua onText, trả về lượt trả lời đầy đủ.
// onText trả lỗi thì dừng (ví dụ client đã ngắt kết nối).
type LLM interface {
	Complete(ctx context.Context, req LLMRequest, onText func(string) error) (LLMResponse, error)
}
