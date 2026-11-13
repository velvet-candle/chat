package openai

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"top1logic/chat/internal/agent"
	"top1logic/chat/internal/domain"
)

func resolver(id string) (string, bool) { return "provider-" + id, id == "fast" }

func TestCompleteStreamsTextAndAssemblesToolCalls(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer k" {
			t.Errorf("bad request: %s %q", r.URL.Path, r.Header.Get("Authorization"))
		}
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req["model"] != "provider-fast" || req["stream"] != true || req["stream_options"] == nil {
			t.Errorf("body: %v", req)
		}
		msgs := req["messages"].([]any)
		if msgs[0].(map[string]any)["role"] != "system" {
			t.Errorf("system prompt missing: %v", msgs[0])
		}
		w.Header().Set("Content-Type", "text/event-stream")
		for _, l := range []string{
			`{"choices":[{"delta":{"content":"Hel"}}]}`,
			`{"choices":[{"delta":{"content":"lo"}}]}`,
			`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"c1","type":"function","function":{"name":"get_candles","arguments":"{\"sym"}}]}}]}`,
			`{"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"bol\":\"AAPL\"}"}}]}}]}`,
			`{"choices":[{"delta":{},"finish_reason":"tool_calls"}]}`,
			`{"choices":[],"usage":{"prompt_tokens":12,"completion_tokens":5}}`,
		} {
			fmt.Fprintf(w, "data: %s\n\n", l)
		}
		fmt.Fprint(w, ": keep-alive\n\ndata: [DONE]\n\n")
	}))
	defer srv.Close()

	c := New(Config{BaseURL: srv.URL + "/v1", APIKey: "k", Timeout: time.Second}, resolver)
	var streamed strings.Builder
	res, err := c.Complete(context.Background(), agent.Request{
		Model: "fast", System: "be brief",
		Messages: []domain.Message{{Role: domain.RoleUser, Content: "hi"}},
		Tools:    []agent.ToolSpec{{Name: "get_candles", Parameters: json.RawMessage(`{"type":"object"}`)}},
	}, func(s string) error { streamed.WriteString(s); return nil })
	if err != nil {
		t.Fatal(err)
	}
	if res.Content != "Hello" || streamed.String() != "Hello" || res.FinishReason != "tool_calls" || res.Usage.PromptTokens != 12 {
		t.Errorf("res=%+v streamed=%q", res, streamed.String())
	}
	if len(res.ToolCalls) != 1 || res.ToolCalls[0].Arguments != `{"symbol":"AAPL"}` || res.ToolCalls[0].Name != "get_candles" {
		t.Errorf("tool calls = %+v", res.ToolCalls)
	}
}

func TestCompleteUnknownModelAndHTTPError(t *testing.T) {
	c := New(Config{BaseURL: "http://unused"}, resolver)
	if _, err := c.Complete(context.Background(), agent.Request{Model: "nope"}, nil); err == nil {
		t.Error("want unknown model error")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `{"error":{"message":"Invalid API key"}}`)
	}))
	defer srv.Close()
	c = New(Config{BaseURL: srv.URL, Timeout: time.Second}, resolver)
	_, err := c.Complete(context.Background(), agent.Request{Model: "fast"}, nil)
	if err == nil || !strings.Contains(err.Error(), "http 401") {
		t.Errorf("err = %v", err)
	}
}

func TestCompleteRetriesRateLimit(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		if calls == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"ok\"}}]}\n\ndata: [DONE]\n\n")
	}))
	defer srv.Close()
	c := New(Config{BaseURL: srv.URL, Timeout: time.Second, MaxRetries: 2, RetryWait: time.Millisecond, MaxRetryWait: time.Second}, resolver)
	res, err := c.Complete(context.Background(), agent.Request{Model: "fast"}, nil)
	if err != nil || res.Content != "ok" || calls != 2 {
		t.Fatalf("res=%+v err=%v calls=%d", res, err, calls)
	}

	// Retry-After quá MaxRetryWait thì không chờ
	calls = 0
	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		w.Header().Set("Retry-After", "120")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv2.Close()
	c = New(Config{BaseURL: srv2.URL, Timeout: time.Second, MaxRetries: 2, RetryWait: time.Millisecond, MaxRetryWait: time.Second}, resolver)
	if _, err := c.Complete(context.Background(), agent.Request{Model: "fast"}, nil); err == nil || calls != 1 {
		t.Fatalf("err=%v calls=%d", err, calls)
	}
}
