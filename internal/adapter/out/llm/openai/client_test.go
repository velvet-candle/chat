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

	"top1logic/chat/internal/app/port"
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
		if req["model"] != "provider-fast" || req["stream"] != true {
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
		} {
			fmt.Fprintf(w, "data: %s\n\n", l)
		}
		fmt.Fprint(w, ": keep-alive\n\ndata: [DONE]\n\n")
	}))
	defer srv.Close()

	c := New(Config{BaseURL: srv.URL + "/v1", APIKey: "k", Timeout: time.Second}, resolver)
	var streamed strings.Builder
	res, err := c.Complete(context.Background(), port.LLMRequest{
		Model: "fast", System: "be brief",
		Messages: []domain.Message{{Role: domain.RoleUser, Content: "hi"}},
		Tools:    []port.ToolSpec{{Name: "get_candles", Parameters: json.RawMessage(`{"type":"object"}`)}},
	}, func(s string) error { streamed.WriteString(s); return nil })
	if err != nil {
		t.Fatal(err)
	}
	if res.Content != "Hello" || streamed.String() != "Hello" || res.FinishReason != "tool_calls" {
		t.Errorf("res=%+v streamed=%q", res, streamed.String())
	}
	if len(res.ToolCalls) != 1 || res.ToolCalls[0].Arguments != `{"symbol":"AAPL"}` || res.ToolCalls[0].Name != "get_candles" {
		t.Errorf("tool calls = %+v", res.ToolCalls)
	}
}

func TestCompleteUnknownModelAndHTTPError(t *testing.T) {
	c := New(Config{BaseURL: "http://unused"}, resolver)
	if _, err := c.Complete(context.Background(), port.LLMRequest{Model: "nope"}, nil); err == nil {
		t.Error("want unknown model error")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `{"error":{"message":"Invalid API key"}}`)
	}))
	defer srv.Close()
	c = New(Config{BaseURL: srv.URL, Timeout: time.Second}, resolver)
	_, err := c.Complete(context.Background(), port.LLMRequest{Model: "fast"}, nil)
	if err == nil || !strings.Contains(err.Error(), "http 401") {
		t.Errorf("err = %v", err)
	}
}
