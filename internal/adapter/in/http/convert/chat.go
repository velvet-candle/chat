package convert

import (
	"encoding/json"

	"top1logic/api/chat/oapigen/server"
	"top1logic/chat/internal/agent"
	"top1logic/chat/internal/app/command"
)

func ToSendMessageCommand(r server.ChatRequest) command.SendMessage {
	cmd := command.SendMessage{Text: r.Message}
	if r.ConversationId != nil {
		cmd.ConversationID = r.ConversationId.String()
	}
	if r.Model != nil {
		cmd.Model = *r.Model
	}
	return cmd
}

// FromEvent: event của command → (tên event SSE, data JSON). Định dạng ghi trong api/chat/openapi.yaml.
func FromEvent(e command.Event) (string, any) {
	switch e.Type {
	case command.EventConversation:
		return string(e.Type), map[string]string{"id": e.ConversationID}
	case agent.EventStep:
		return string(e.Type), map[string]int{"step": e.Step}
	case agent.EventToken:
		return string(e.Type), map[string]string{"text": e.Text}
	case agent.EventToolCall:
		return string(e.Type), map[string]any{"id": e.ToolCall.ID, "name": e.ToolCall.Name, "arguments": e.ToolCall.Arguments}
	case agent.EventToolResult:
		return string(e.Type), map[string]any{"id": e.ToolCall.ID, "name": e.ToolCall.Name, "content": json.RawMessage(e.Result), "error": e.IsError}
	case agent.EventUsage:
		return string(e.Type), map[string]int{"step": e.Step, "prompt_tokens": e.Usage.PromptTokens, "completion_tokens": e.Usage.CompletionTokens}
	}
	return string(e.Type), map[string]any{}
}
