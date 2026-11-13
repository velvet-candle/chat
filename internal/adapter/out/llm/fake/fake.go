// Package fake: agent.LLM chạy theo kịch bản, không gọi mạng.
// Dùng chung cho test, eval offline và chạy dev khi không có key (LLM_PROVIDER=fake).
package fake

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"unicode/utf8"

	"top1logic/chat/internal/agent"
	"top1logic/chat/internal/domain"
)

type LLM struct {
	mu       sync.Mutex
	replies  []agent.Response
	err      error
	requests []agent.Request
}

var _ agent.LLM = (*LLM)(nil)

// New: trả lần lượt replies; hết kịch bản thì chuyển sang hành vi dev (xem devReply).
func New(replies ...agent.Response) *LLM { return &LLM{replies: replies} }

// Failing: mọi lần gọi đều lỗi err.
func Failing(err error) *LLM { return &LLM{err: err} }

// Text, Calls: viết kịch bản ngắn gọn.
func Text(s string) agent.Response { return agent.Response{Content: s, FinishReason: "stop"} }

func Calls(calls ...domain.ToolCall) agent.Response {
	return agent.Response{ToolCalls: calls, FinishReason: "tool_calls"}
}

// Requests: các request đã nhận, để test kiểm tra.
func (f *LLM) Requests() []agent.Request {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]agent.Request{}, f.requests...)
}

func (f *LLM) Complete(ctx context.Context, req agent.Request, onText func(string) error) (agent.Response, error) {
	f.mu.Lock()
	f.requests = append(f.requests, req)
	var resp agent.Response
	switch {
	case f.err != nil:
		f.mu.Unlock()
		return agent.Response{}, f.err
	case len(f.replies) > 0:
		resp, f.replies = f.replies[0], f.replies[1:]
	default:
		resp = devReply(req)
	}
	f.mu.Unlock()

	// stream từng từ như model thật
	for _, w := range strings.SplitAfter(resp.Content, " ") {
		if w == "" {
			continue
		}
		if err := ctx.Err(); err != nil {
			return agent.Response{}, err
		}
		if onText != nil {
			if err := onText(w); err != nil {
				return agent.Response{}, err
			}
		}
	}
	resp.Usage = agent.Usage{PromptTokens: approxTokens(req), CompletionTokens: utf8.RuneCountInString(resp.Content) / 4}
	return resp, nil
}

// devReply: đủ để thử luồng mà không có model thật.
// Tin cuối là user và có tool → gọi tool đầu tiên; tin cuối là kết quả tool → tóm tắt nó.
func devReply(req agent.Request) agent.Response {
	if len(req.Messages) == 0 {
		return Text("Fake LLM: no messages.")
	}
	last := req.Messages[len(req.Messages)-1]
	switch {
	case last.Role == domain.RoleUser && len(req.Tools) > 0:
		return Calls(domain.ToolCall{ID: fmt.Sprintf("fake_%d", len(req.Messages)), Name: req.Tools[0].Name, Arguments: "{}"})
	case last.Role == domain.RoleTool:
		content := last.Content
		if len(content) > 200 {
			content = content[:200] + "…"
		}
		return Text("Fake LLM: tool returned " + content)
	}
	return Text("Fake LLM: you said \"" + last.Content + "\"")
}

func approxTokens(req agent.Request) int {
	n := utf8.RuneCountInString(req.System)
	for _, m := range req.Messages {
		n += utf8.RuneCountInString(m.Content)
	}
	return n / 4
}
