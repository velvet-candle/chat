package agent_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"top1logic/chat/internal/adapter/out/llm/fake"
	"top1logic/chat/internal/agent"
	"top1logic/chat/internal/domain"
)

type echoTool struct{}

func (echoTool) Spec() agent.ToolSpec { return agent.ToolSpec{Name: "echo"} }
func (echoTool) Call(ctx context.Context, args json.RawMessage) (any, error) {
	var a struct {
		Fail, Slow bool
		Size       int
	}
	_ = json.Unmarshal(args, &a)
	switch {
	case a.Fail:
		return nil, errors.New("boom")
	case a.Slow:
		<-ctx.Done()
		return nil, ctx.Err()
	case a.Size > 0:
		return strings.Repeat("x", a.Size), nil
	}
	return map[string]string{"ok": "yes"}, nil
}

func user(s string) []domain.Message { return []domain.Message{{Role: domain.RoleUser, Content: s}} }

func run(t *testing.T, llm agent.LLM, lim agent.Limits, history []domain.Message) ([]domain.Message, []agent.Event, error) {
	t.Helper()
	var events []agent.Event
	msgs, err := agent.New(llm, agent.NewRegistry(echoTool{}), lim).Run(context.Background(), "m", history, user("hi"),
		func(e agent.Event) error { events = append(events, e); return nil })
	return msgs, events, err
}

func types(events []agent.Event) string {
	var s []string
	for _, e := range events {
		s = append(s, string(e.Type))
	}
	return strings.Join(s, ",")
}

func TestRunCallsToolThenAnswers(t *testing.T) {
	llm := fake.New(
		fake.Calls(domain.ToolCall{ID: "c1", Name: "echo", Arguments: `{}`}, domain.ToolCall{ID: "c2", Name: "echo", Arguments: `{"fail":true}`}),
		fake.Text("done"),
	)
	msgs, events, err := run(t, llm, agent.Limits{}, nil)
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
	if n := len(llm.Requests()[1].Messages); n != 4 { // user + 3 tin vừa sinh
		t.Errorf("second request has %d messages", n)
	}
	want := "step,usage,tool_call,tool_result,tool_call,tool_result,step,token,usage"
	if got := types(events); got != want {
		t.Errorf("events =\n %s\nwant\n %s", got, want)
	}
}

func TestRunLastStepHasNoTools(t *testing.T) {
	llm := fake.New(fake.Calls(domain.ToolCall{ID: "c", Name: "echo"}), fake.Text("final"))
	if _, _, err := run(t, llm, agent.Limits{MaxSteps: 2}, nil); err != nil {
		t.Fatal(err)
	}
	reqs := llm.Requests()
	if reqs[0].Tools == nil || reqs[1].Tools != nil {
		t.Error("tools must be offered except on the last step")
	}
	if !strings.Contains(reqs[0].System, "Today is") {
		t.Error("system prompt missing")
	}
}

func TestRunToolLimits(t *testing.T) {
	llm := fake.New(
		fake.Calls(domain.ToolCall{ID: "slow", Name: "echo", Arguments: `{"slow":true}`}, domain.ToolCall{ID: "big", Name: "echo", Arguments: `{"size":100}`}),
		fake.Text("ok"),
	)
	start := time.Now()
	msgs, _, err := run(t, llm, agent.Limits{ToolTimeout: 20 * time.Millisecond, MaxToolResultBytes: 50}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if time.Since(start) > time.Second {
		t.Error("tool timeout not applied")
	}
	if !strings.Contains(msgs[1].Content, "deadline") || !strings.Contains(msgs[2].Content, "too large") {
		t.Errorf("tool results = %q / %q", msgs[1].Content, msgs[2].Content)
	}
}

func TestRunTrimsHistory(t *testing.T) {
	history := []domain.Message{
		{Role: domain.RoleUser, Content: "old q"},
		{Role: domain.RoleAssistant, ToolCalls: []domain.ToolCall{{ID: "x", Name: "echo"}}},
		{Role: domain.RoleTool, ToolCallID: "x", Content: "{}"},
		{Role: domain.RoleAssistant, Content: "old a"},
		{Role: domain.RoleUser, Content: "q2"},
		{Role: domain.RoleAssistant, Content: "a2"},
	}
	llm := fake.New(fake.Text("ok"))
	// giữ 3 tin cuối = [assistant "old a", user q2, assistant a2] → bỏ tin đầu không phải user
	if _, _, err := run(t, llm, agent.Limits{MaxHistoryMessages: 3}, history); err != nil {
		t.Fatal(err)
	}
	got := llm.Requests()[0].Messages
	if len(got) != 3 || got[0].Content != "q2" || got[2].Content != "hi" {
		t.Errorf("messages = %+v", got)
	}
}

func TestRunEmptyAnswerAndEmitFailure(t *testing.T) {
	if _, _, err := run(t, fake.New(agent.Response{}), agent.Limits{}, nil); !errors.Is(err, agent.ErrEmptyAnswer) {
		t.Fatalf("err = %v", err)
	}
	gone := errors.New("client gone")
	_, err := agent.New(fake.New(fake.Text("x")), agent.NewRegistry(), agent.Limits{}).Run(context.Background(), "m", nil, user("hi"),
		func(agent.Event) error { return gone })
	if !errors.Is(err, gone) {
		t.Fatalf("err = %v", err)
	}
}

func TestFakeDevMode(t *testing.T) {
	msgs, _, err := run(t, fake.New(), agent.Limits{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 3 || !strings.HasPrefix(msgs[2].Content, "Fake LLM: tool returned") {
		t.Errorf("msgs = %+v", msgs)
	}
}
