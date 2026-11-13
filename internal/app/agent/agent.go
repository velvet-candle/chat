package agent

import (
	"context"
	"errors"
	"fmt"
	"time"

	"top1logic/chat/internal/app/agent/prompts"
	"top1logic/chat/internal/app/port"
	"top1logic/chat/internal/domain"
)

var ErrEmptyAnswer = errors.New("agent: model returned an empty answer")

type Agent struct {
	llm      port.LLM
	tools    *Registry
	maxSteps int
	now      func() time.Time
}

func New(llm port.LLM, tools *Registry, maxSteps int) *Agent {
	if maxSteps < 1 {
		maxSteps = 6
	}
	return &Agent{llm: llm, tools: tools, maxSteps: maxSteps, now: time.Now}
}

// Run: hỏi LLM với history, chạy tool model yêu cầu, lặp tới khi có câu trả lời bằng chữ.
// Trả các tin mới sinh ra (assistant, tool…) theo thứ tự để caller lưu.
// Bước cuối không gửi tool, buộc model trả lời bằng chữ.
func (a *Agent) Run(ctx context.Context, model string, history []domain.Message, emit func(Event) error) ([]domain.Message, error) {
	var produced []domain.Message
	for step := 1; step <= a.maxSteps; step++ {
		req := port.LLMRequest{
			Model:    model,
			System:   prompts.System(a.now()),
			Messages: append(append([]domain.Message{}, history...), produced...),
		}
		if step < a.maxSteps {
			req.Tools = a.tools.Specs()
		}

		resp, err := a.llm.Complete(ctx, req, func(s string) error {
			return emit(Event{Type: EventToken, Text: s})
		})
		if err != nil {
			return produced, err
		}
		msg, err := domain.NewAssistantMessage(resp.Content, resp.ToolCalls, a.now())
		if err != nil {
			return produced, ErrEmptyAnswer
		}
		produced = append(produced, msg)
		if len(resp.ToolCalls) == 0 {
			return produced, nil
		}

		for _, call := range resp.ToolCalls {
			call := call
			if err := emit(Event{Type: EventToolCall, ToolCall: &call}); err != nil {
				return produced, err
			}
			content, toolErr := a.tools.Call(ctx, call.Name, call.Arguments)
			if err := emit(Event{Type: EventToolResult, ToolCall: &call, Result: content, IsError: toolErr != nil}); err != nil {
				return produced, err
			}
			toolMsg, err := domain.NewToolMessage(call.ID, content, a.now())
			if err != nil {
				return produced, err
			}
			produced = append(produced, toolMsg)
		}
	}
	return produced, fmt.Errorf("agent: no answer after %d steps", a.maxSteps)
}
