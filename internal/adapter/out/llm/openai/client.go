// Package openai: implement agent.LLM cho endpoint OpenAI-compatible (FreeLLMAPI, OpenAI, Groq…).
package openai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"top1logic/chat/internal/adapter/out/llm/openai/convert"
	"top1logic/chat/internal/adapter/out/llm/openai/dto"
	"top1logic/chat/internal/agent"
)

type Config struct {
	BaseURL string // ví dụ http://localhost:13001/v1
	APIKey  string
	Timeout time.Duration // cả lượt stream
	// Thử lại khi 429/502/503 (trước khi có chữ nào được stream). Chờ theo Retry-After,
	// không có thì RetryWait × lần thử; quá MaxRetryWait thì bỏ cuộc luôn.
	MaxRetries   int
	RetryWait    time.Duration
	MaxRetryWait time.Duration
}

// ModelResolver: model id (danh mục) → tên model của nhà cung cấp.
type ModelResolver func(id string) (string, bool)

type Client struct {
	cfg     Config
	resolve ModelResolver
	http    *http.Client
}

var _ agent.LLM = (*Client)(nil)

func New(cfg Config, resolve ModelResolver) *Client {
	return &Client{cfg: cfg, resolve: resolve, http: &http.Client{Timeout: cfg.Timeout}}
}

func (c *Client) Complete(ctx context.Context, req agent.Request, onText func(string) error) (agent.Response, error) {
	model, ok := c.resolve(req.Model)
	if !ok {
		return agent.Response{}, fmt.Errorf("llm: unknown model %q", req.Model)
	}
	body, err := json.Marshal(convert.FromLLMRequest(req, model))
	if err != nil {
		return agent.Response{}, err
	}
	for attempt := 0; ; attempt++ {
		resp, err := c.post(ctx, body)
		if err != nil {
			return agent.Response{}, err
		}
		if resp.StatusCode == http.StatusOK {
			defer resp.Body.Close()
			return readStream(resp.Body, onText)
		}
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		resp.Body.Close()
		err = fmt.Errorf("llm: http %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
		wait, retry := c.retryAfter(resp, attempt)
		if !retry {
			return agent.Response{}, err
		}
		slog.WarnContext(ctx, "llm: retrying", "status", resp.StatusCode, "wait", wait, "attempt", attempt+1)
		select {
		case <-ctx.Done():
			return agent.Response{}, ctx.Err()
		case <-time.After(wait):
		}
	}
}

func (c *Client) post(ctx context.Context, body []byte) (*http.Response, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.cfg.BaseURL, "/")+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")
	if c.cfg.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	}
	resp, err := c.http.Do(httpReq)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return nil, fmt.Errorf("llm: %w", err)
	}
	return resp, nil
}

// retryAfter: có nên thử lại không và chờ bao lâu.
func (c *Client) retryAfter(resp *http.Response, attempt int) (time.Duration, bool) {
	switch resp.StatusCode {
	case http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable:
	default:
		return 0, false
	}
	if attempt >= c.cfg.MaxRetries {
		return 0, false
	}
	wait := c.cfg.RetryWait * time.Duration(attempt+1)
	if secs, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil {
		wait = time.Duration(secs) * time.Second
	}
	if c.cfg.MaxRetryWait > 0 && wait > c.cfg.MaxRetryWait {
		return 0, false // chờ quá lâu, báo lỗi luôn cho người dùng
	}
	return wait, true
}

// readStream đọc các dòng "data: {...}" tới "data: [DONE]".
// Tool call đến thành nhiều mảnh theo index: mảnh đầu có id + name, các mảnh sau nối thêm arguments.
func readStream(r io.Reader, onText func(string) error) (agent.Response, error) {
	var (
		out     agent.Response
		text    strings.Builder
		calls   []dto.ToolCall
		scanner = bufio.NewScanner(r)
	)
	scanner.Buffer(make([]byte, 64<<10), 4<<20)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		data, ok := strings.CutPrefix(line, "data:")
		if !ok {
			continue // dòng trống, comment ": ping", "event: ..."
		}
		data = strings.TrimSpace(data)
		if data == "[DONE]" {
			break
		}
		var chunk dto.StreamChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return out, fmt.Errorf("llm: decode chunk: %w", err)
		}
		if chunk.Error != nil {
			return out, fmt.Errorf("llm: %s", chunk.Error.Message)
		}
		if chunk.Usage != nil {
			out.Usage = agent.Usage{PromptTokens: chunk.Usage.PromptTokens, CompletionTokens: chunk.Usage.CompletionTokens}
		}
		for _, ch := range chunk.Choices {
			if ch.Delta.Content != "" {
				text.WriteString(ch.Delta.Content)
				if onText != nil {
					if err := onText(ch.Delta.Content); err != nil {
						return out, err
					}
				}
			}
			for _, tc := range ch.Delta.ToolCalls {
				i := len(calls)
				if tc.Index != nil {
					i = *tc.Index
				}
				for len(calls) <= i {
					calls = append(calls, dto.ToolCall{})
				}
				if tc.ID != "" {
					calls[i].ID = tc.ID
				}
				if tc.Function.Name != "" {
					calls[i].Function.Name = tc.Function.Name
				}
				calls[i].Function.Arguments += tc.Function.Arguments
			}
			if ch.FinishReason != nil {
				out.FinishReason = *ch.FinishReason
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return out, fmt.Errorf("llm: read stream: %w", err)
	}
	out.Content = text.String()
	for i, c := range calls {
		if c.ID == "" {
			c.ID = fmt.Sprintf("call_%d", i) // vài nhà cung cấp không gửi id
		}
		out.ToolCalls = append(out.ToolCalls, convert.ToToolCall(c))
	}
	return out, nil
}
