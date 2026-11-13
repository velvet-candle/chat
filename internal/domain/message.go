package domain

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

const MaxUserMessageRunes = 4000

// ToolCall: model yêu cầu chạy tool Name với Arguments (JSON).
type ToolCall struct {
	ID        string
	Name      string
	Arguments string
}

// Message là một tin trong hội thoại. Lưu cả tool call và tool result
// để lượt sau dựng lại đủ ngữ cảnh cho LLM.
type Message struct {
	Role       Role
	Content    string
	ToolCalls  []ToolCall // role=assistant: các tool model muốn gọi
	ToolCallID string     // role=tool: trả lời cho call nào
	CreatedAt  time.Time
}

func NewUserMessage(text string, now time.Time) (Message, error) {
	text = strings.TrimSpace(text)
	switch n := utf8.RuneCountInString(text); {
	case n == 0:
		return Message{}, fmt.Errorf("%w: message is empty", ErrInvalidInput)
	case n > MaxUserMessageRunes:
		return Message{}, fmt.Errorf("%w: message longer than %d characters", ErrInvalidInput, MaxUserMessageRunes)
	}
	return Message{Role: RoleUser, Content: text, CreatedAt: now.UTC()}, nil
}

// NewAssistantMessage: phải có chữ hoặc ít nhất một tool call.
func NewAssistantMessage(content string, calls []ToolCall, now time.Time) (Message, error) {
	if strings.TrimSpace(content) == "" && len(calls) == 0 {
		return Message{}, fmt.Errorf("%w: assistant message has no content and no tool calls", ErrInvalidInput)
	}
	for _, c := range calls {
		if c.ID == "" || c.Name == "" {
			return Message{}, fmt.Errorf("%w: tool call without id or name", ErrInvalidInput)
		}
	}
	return Message{Role: RoleAssistant, Content: content, ToolCalls: calls, CreatedAt: now.UTC()}, nil
}

func NewToolMessage(callID, content string, now time.Time) (Message, error) {
	if callID == "" {
		return Message{}, fmt.Errorf("%w: tool message without call id", ErrInvalidInput)
	}
	return Message{Role: RoleTool, Content: content, ToolCallID: callID, CreatedAt: now.UTC()}, nil
}
