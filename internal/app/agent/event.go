package agent

import "top1logic/chat/internal/domain"

type EventType string

const (
	EventToken      EventType = "token"       // một đoạn chữ của câu trả lời
	EventToolCall   EventType = "tool_call"   // model yêu cầu chạy tool
	EventToolResult EventType = "tool_result" // kết quả tool
)

// Event: thứ agent báo ra trong lúc chạy. Adapter vào (SSE…) quyết định gửi đi thế nào.
type Event struct {
	Type     EventType
	Text     string           // token
	ToolCall *domain.ToolCall // tool_call, tool_result (call gốc)
	Result   string           // tool_result: JSON trả về
	IsError  bool             // tool_result: tool lỗi
}
