package agent

import (
	"context"
	"errors"
	"fmt"
	"time"

	"top1logic/chat/internal/domain"
)

var ErrEmptyAnswer = errors.New("agent: model returned an empty answer")

type Agent struct {
	llm   LLM
	tools *Registry
	lim   Limits
	now   func() time.Time
}

// New: Limits rỗng (trường = 0) thì lấy DefaultLimits.
func New(llm LLM, tools *Registry, lim Limits) *Agent {
	return &Agent{llm: llm, tools: tools, lim: lim.withDefaults(), now: time.Now}
}

// Run: history là các tin đã có, turn là tin của lượt này (thường là tin user mới).
// Hỏi LLM, chạy tool model yêu cầu, lặp tới khi có câu trả lời bằng chữ hoặc hết bước.
// Trả các tin agent sinh ra (assistant, tool…) theo thứ tự để caller lưu.
func (a *Agent) Run(ctx context.Context, model string, history, turn []domain.Message, emit func(Event) error) ([]domain.Message, error) {
	var produced []domain.Message
	specs := a.tools.Specs()
	for step := 1; step <= a.lim.MaxSteps; step++ {
		if err := emit(Event{Type: EventStep, Step: step}); err != nil {
			return produced, err
		}
		last := step == a.lim.MaxSteps
		req := buildRequest(model, a.now(), history, append(append([]domain.Message{}, turn...), produced...), specs, a.lim, !last)

		resp, err := a.llm.Complete(ctx, req, func(s string) error {
			return emit(Event{Type: EventToken, Text: s})
		})
		if err != nil {
			return produced, err
		}
		if err := emit(Event{Type: EventUsage, Step: step, Usage: resp.Usage}); err != nil {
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
			if err := emit(Event{Type: EventToolCall, Step: step, ToolCall: &call}); err != nil {
				return produced, err
			}
			content, toolErr := a.tools.call(ctx, a.lim, call.Name, call.Arguments)
			if err := emit(Event{Type: EventToolResult, Step: step, ToolCall: &call, Result: content, IsError: toolErr != nil}); err != nil {
				return produced, err
			}
			toolMsg, err := domain.NewToolMessage(call.ID, content, a.now())
			if err != nil {
				return produced, err
			}
			produced = append(produced, toolMsg)
		}
	}
	return produced, fmt.Errorf("agent: no answer after %d steps", a.lim.MaxSteps)
}
