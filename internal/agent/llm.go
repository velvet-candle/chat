// Package agent là harness: vòng lặp hỏi LLM → chạy tool → lặp lại.
// Thuần Go, chỉ biết LLM và Tool; không biết HTTP, DB, market hay nhà cung cấp LLM cụ thể.
//
//	llm.go      interface LLM + type trung lập (Request, Response, ToolSpec, Usage)
//	tool.go     interface Tool + Registry
//	event.go    token, tool_call, tool_result, step, usage
//	context.go  dựng request: system prompt + cắt history cho vừa ngữ cảnh
//	limits.go   max steps, timeout mỗi tool, giới hạn kết quả tool, độ dài history
//	loop.go     Run
package agent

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

// Request: một lần gọi model. Model là model id trong danh mục (adapter tự đổi sang tên của nhà cung cấp).
type Request struct {
	Model    string
	System   string
	Messages []domain.Message
	Tools    []ToolSpec
}

type Usage struct {
	PromptTokens     int
	CompletionTokens int
}

// Response: một lượt trả lời đã ghép đủ (chữ + tool call hoàn chỉnh).
type Response struct {
	Content      string
	ToolCalls    []domain.ToolCall
	FinishReason string
	Usage        Usage // 0 nếu nhà cung cấp không báo
}

// LLM: gọi model, stream chữ qua onText, trả lượt trả lời đầy đủ.
// onText trả lỗi thì dừng (ví dụ client đã ngắt kết nối).
type LLM interface {
	Complete(ctx context.Context, req Request, onText func(string) error) (Response, error)
}
