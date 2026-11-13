//go:build eval

// Package evals: kiểm hành vi agent với LLM và market thật.
// Mỗi file trong cases/ là một câu hỏi + điều kiện (tool phải gọi, tham số, ý phải có trong câu trả lời).
//
//	go test -tags eval -v ./evals/                    # mọi case, model mặc định
//	EVAL_MODEL=gpt-oss go test -tags eval -v ./evals/ # model khác trong config/models.yaml
//	EVAL_CASE=coverage go test -tags eval -v ./evals/ # một case
//	EVAL_PAUSE=10s …                                   # nghỉ giữa các case (mặc định 5s, tránh 429)
//
// Cần market đang chạy (MARKET_URL, mặc định http://localhost:8081) và LLM (LLM_BASE_URL, LLM_API_KEY).
package evals

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"encoding/json"

	"gopkg.in/yaml.v3"

	modelsfile "top1logic/chat/config"
	"top1logic/chat/internal/adapter/out/catalog"
	"top1logic/chat/internal/adapter/out/llm/openai"
	"top1logic/chat/internal/adapter/out/market"
	"top1logic/chat/internal/agent"
	"top1logic/chat/internal/domain"
	"top1logic/chat/internal/tools"
)

type evalCase struct {
	Name     string `yaml:"name"`
	Question string `yaml:"question"`
	Expect   struct {
		Tools             []string                       `yaml:"tools"`     // phải gọi tất cả
		ToolsAny          []string                       `yaml:"tools_any"` // phải gọi ít nhất một
		NoTools           bool                           `yaml:"no_tools"`
		Args              map[string]map[string]string   `yaml:"args"`      // tool → tham số phải có ở một lần gọi
		ArgsEach          map[string]map[string][]string `yaml:"args_each"` // mỗi giá trị phải xuất hiện ở một lần gọi
		AnswerContainsAny []string                       `yaml:"answer_contains_any"`
		AnswerContainsAll []string                       `yaml:"answer_contains_all"`
		AnswerNotContains []string                       `yaml:"answer_not_contains"`
	} `yaml:"expect"`
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func TestEvals(t *testing.T) {
	models, err := catalog.Parse(modelsfile.ModelsYAML)
	if err != nil {
		t.Fatal(err)
	}
	model := env("EVAL_MODEL", models.Default())
	llm := openai.New(openai.Config{
		BaseURL: env("LLM_BASE_URL", "http://localhost:13001/v1"), APIKey: os.Getenv("LLM_API_KEY"), Timeout: 2 * time.Minute,
		MaxRetries: 3, RetryWait: 10 * time.Second, MaxRetryWait: 2 * time.Minute, // gói free hay 429, eval chịu chờ
	}, models.ProviderModel)
	mk, err := market.New(market.Config{BaseURL: env("MARKET_URL", "http://localhost:8081"), Timeout: 10 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	ag := agent.New(llm, agent.NewRegistry(tools.NewGetCandles(mk), tools.NewListSeries(mk)), agent.Limits{})

	pause, _ := time.ParseDuration(env("EVAL_PAUSE", "5s"))
	files, _ := filepath.Glob("cases/*.yaml")
	for i, f := range files {
		if i > 0 {
			time.Sleep(pause)
		}
		var c evalCase
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if err := yaml.Unmarshal(b, &c); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		if only := os.Getenv("EVAL_CASE"); only != "" && only != c.Name {
			continue
		}
		t.Run(c.Name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
			defer cancel()
			start := time.Now()
			var calls []domain.ToolCall
			var usage agent.Usage
			msgs, err := ag.Run(ctx, model, nil, []domain.Message{{Role: domain.RoleUser, Content: c.Question, CreatedAt: time.Now()}},
				func(e agent.Event) error {
					switch e.Type {
					case agent.EventToolCall:
						calls = append(calls, *e.ToolCall)
					case agent.EventUsage:
						usage.PromptTokens += e.Usage.PromptTokens
						usage.CompletionTokens += e.Usage.CompletionTokens
					}
					return nil
				})
			if err != nil {
				t.Fatalf("run: %v", err)
			}
			answer := msgs[len(msgs)-1].Content
			t.Logf("model=%s took=%s tokens=%d/%d tools=%s\nanswer: %s", model, time.Since(start).Round(time.Millisecond),
				usage.PromptTokens, usage.CompletionTokens, describe(calls), oneLine(answer))
			for _, problem := range check(c, calls, answer) {
				t.Error(problem)
			}
		})
	}
}

// check trả danh sách điều kiện không đạt.
func check(c evalCase, calls []domain.ToolCall, answer string) []string {
	var problems []string
	called := map[string]bool{}
	for _, call := range calls {
		called[call.Name] = true
	}
	e := c.Expect
	if e.NoTools && len(calls) > 0 {
		problems = append(problems, "expected no tool calls, got "+describe(calls))
	}
	for _, name := range e.Tools {
		if !called[name] {
			problems = append(problems, "tool not called: "+name)
		}
	}
	if len(e.ToolsAny) > 0 && !slices.ContainsFunc(e.ToolsAny, func(n string) bool { return called[n] }) {
		problems = append(problems, fmt.Sprintf("none of %v was called", e.ToolsAny))
	}
	for tool, want := range e.Args {
		if !slices.ContainsFunc(calls, func(c domain.ToolCall) bool { return c.Name == tool && argsMatch(c.Arguments, want) }) {
			problems = append(problems, fmt.Sprintf("no %s call with %v", tool, want))
		}
	}
	for tool, fields := range e.ArgsEach {
		for field, values := range fields {
			for _, v := range values {
				want := map[string]string{field: v}
				if !slices.ContainsFunc(calls, func(c domain.ToolCall) bool { return c.Name == tool && argsMatch(c.Arguments, want) }) {
					problems = append(problems, fmt.Sprintf("no %s call with %s=%s", tool, field, v))
				}
			}
		}
	}
	low := strings.ToLower(answer)
	if len(e.AnswerContainsAny) > 0 && !slices.ContainsFunc(e.AnswerContainsAny, func(s string) bool { return strings.Contains(low, strings.ToLower(s)) }) {
		problems = append(problems, fmt.Sprintf("answer has none of %v", e.AnswerContainsAny))
	}
	for _, s := range e.AnswerContainsAll {
		if !strings.Contains(low, strings.ToLower(s)) {
			problems = append(problems, "answer missing "+s)
		}
	}
	for _, s := range e.AnswerNotContains {
		if strings.Contains(low, strings.ToLower(s)) {
			problems = append(problems, "answer must not contain "+s)
		}
	}
	return problems
}

// argsMatch: mọi khoá trong want có trong arguments (so sánh chữ hoa/thường không phân biệt).
func argsMatch(arguments string, want map[string]string) bool {
	var got map[string]any
	if json.Unmarshal([]byte(arguments), &got) != nil {
		return false
	}
	for k, v := range want {
		if !strings.EqualFold(fmt.Sprint(got[k]), v) {
			return false
		}
	}
	return true
}

func describe(calls []domain.ToolCall) string {
	var s []string
	for _, c := range calls {
		s = append(s, c.Name+c.Arguments)
	}
	return "[" + strings.Join(s, " ") + "]"
}

func oneLine(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len([]rune(s)) > 300 {
		s = string([]rune(s)[:300]) + "…"
	}
	return s
}
