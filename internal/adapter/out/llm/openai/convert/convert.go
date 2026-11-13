// Package convert: port (type trung lập) ↔ định dạng OpenAI.
//
// Quy ước tên: From<AppType> (app → OpenAI), To<AppType> (OpenAI → app).
package convert

import (
	"top1logic/chat/internal/adapter/out/llm/openai/dto"
	"top1logic/chat/internal/app/port"
	"top1logic/chat/internal/domain"
)

// FromLLMRequest: providerModel là tên model thật (đã tra từ danh mục).
func FromLLMRequest(r port.LLMRequest, providerModel string) dto.ChatRequest {
	out := dto.ChatRequest{Model: providerModel, Stream: true}
	if r.System != "" {
		out.Messages = append(out.Messages, dto.ChatMessage{Role: "system", Content: r.System})
	}
	for _, m := range r.Messages {
		out.Messages = append(out.Messages, FromMessage(m))
	}
	for _, t := range r.Tools {
		out.Tools = append(out.Tools, dto.ChatTool{Type: "function", Function: dto.ToolFunction{
			Name: t.Name, Description: t.Description, Parameters: t.Parameters,
		}})
	}
	return out
}

func FromMessage(m domain.Message) dto.ChatMessage {
	out := dto.ChatMessage{Role: string(m.Role), Content: m.Content, ToolCallID: m.ToolCallID}
	for _, c := range m.ToolCalls {
		out.ToolCalls = append(out.ToolCalls, dto.ToolCall{
			ID: c.ID, Type: "function", Function: dto.CallFunction{Name: c.Name, Arguments: c.Arguments},
		})
	}
	return out
}

// ToToolCall: tool call đã ghép xong từ các mảnh stream.
func ToToolCall(c dto.ToolCall) domain.ToolCall {
	args := c.Function.Arguments
	if args == "" {
		args = "{}"
	}
	return domain.ToolCall{ID: c.ID, Name: c.Function.Name, Arguments: args}
}
