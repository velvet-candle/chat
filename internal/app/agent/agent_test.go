package agent

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"top1logic/chat/internal/app/port"
	"top1logic/chat/internal/domain"
)

// scriptedLLM trả lần lượt các response đã soạn sẵn.
type scriptedLLM struct {
	replies []port.LLMResponse
	reqs    []port.LLMRequest
}

func (s *scriptedLLM) Complete(_ context.Context, req port.LLMRequest, onText func(string) error) (port.LLMResponse, error) {
	s.reqs = append(s.reqs, req)
	r := s.replies[0]
	s.replies = s.replies[1:]
	if r.Content != "" {
		if err := onText(r.Content); err != nil {
			return r, err
		}
	}
	return r, nil
}

type echoTool struct{}

func (echoTool) Spec() port.ToolSpec { return port.ToolSpec{Name: "echo"} }
func (echoTool) Call(_ context.Context, args json.RawMessage) (any, error) {
	var a struct{ Fail bool }
	_ = json.Unmarshal(args, &a)
	if a.Fail {
		return nil, errors.New("boom")
	}
	return map[string]string{"ok": "yes"}, nil
}

func TestRunCallsToolThenAnswers(t *testing.T) {
	llm := &scriptedLLM{replies: []port.LLMResponse{
		{ToolCalls: []domain.ToolCall{{ID: "c1", Name: "echo", Arguments: `{}`}, {ID: "c2", Name: "echo", Arguments: `{"fail":true}`}}},
		{Content: "done"},
	}}
	var events []Event
	msgs, err := New(llm, NewRegistry(echoTool{}), 4).Run(context.Background(), "m",
		[]domain.Message{{Role: domain.RoleUser, Content: "hi"}},
		func(e Event) error { events = append(events, e); return nil })
	if err != nil {
		t.Fatal(err)
	}
	// assistant(tool calls), tool c1, tool c2, assistant(done)
	if len(msgs) != 4 || msgs[1].ToolCallID != "c1" || msgs[3].Content != "done" {
		t.Fatalf("msgs = %+v", msgs)
	}
	if !strings.Contains(msgs[2].Content, "boom") {
		t.Errorf("tool error should go back to the model: %q", msgs[2].Content)
	}
	// lượt 2 phải gửi lại history + 3 tin vừa sinh
	if n := len(llm.reqs[1].Messages); n != 4 {
		t.Errorf("second request has %d messages", n)
	}
	var types []string
	for _, e := range events {
		types = append(types, string(e.Type))
	}
	if got := strings.Join(types, ","); got != "tool_call,tool_result,tool_call,tool_result,token" {
		t.Errorf("events = %s", got)
	}
	if !events[3].IsError {
		t.Error("second tool_result should be an error")
	}
}

func TestRunLastStepHasNoTools(t *testing.T) {
	call := []domain.ToolCall{{ID: "c", Name: "echo"}}
	llm := &scriptedLLM{replies: []port.LLMResponse{{ToolCalls: call}, {Content: "final"}}}
	_, err := New(llm, NewRegistry(echoTool{}), 2).Run(context.Background(), "m", nil, func(Event) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	if llm.reqs[0].Tools == nil || llm.reqs[1].Tools != nil {
		t.Error("tools must be offered except on the last step")
	}
}

func TestRunEmptyAnswer(t *testing.T) {
	llm := &scriptedLLM{replies: []port.LLMResponse{{}}}
	if _, err := New(llm, NewRegistry(), 3).Run(context.Background(), "m", nil, func(Event) error { return nil }); !errors.Is(err, ErrEmptyAnswer) {
		t.Fatalf("err = %v", err)
	}
}

func TestRunStopsWhenEmitFails(t *testing.T) {
	gone := errors.New("client gone")
	llm := &scriptedLLM{replies: []port.LLMResponse{{Content: "x"}}}
	if _, err := New(llm, NewRegistry(), 3).Run(context.Background(), "m", nil, func(Event) error { return gone }); !errors.Is(err, gone) {
		t.Fatalf("err = %v", err)
	}
}
