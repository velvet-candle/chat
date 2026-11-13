// Package openai: adapter port.LLM cho endpoint OpenAI-compatible (FreeLLMAPI, OpenAI, Groq…).
package openai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"top1logic/chat/internal/adapter/out/llm/openai/convert"
	"top1logic/chat/internal/adapter/out/llm/openai/dto"
	"top1logic/chat/internal/app/port"
)

type Config struct {
	BaseURL string // ví dụ http://localhost:13001/v1
	APIKey  string
	Timeout time.Duration // cả lượt stream
}

// ModelResolver: model id (danh mục) → tên model của nhà cung cấp.
type ModelResolver func(id string) (string, bool)

type Client struct {
	cfg     Config
	resolve ModelResolver
	http    *http.Client
}

var _ port.LLM = (*Client)(nil)

func New(cfg Config, resolve ModelResolver) *Client {
	return &Client{cfg: cfg, resolve: resolve, http: &http.Client{Timeout: cfg.Timeout}}
}

func (c *Client) Complete(ctx context.Context, req port.LLMRequest, onText func(string) error) (port.LLMResponse, error) {
	model, ok := c.resolve(req.Model)
	if !ok {
		return port.LLMResponse{}, fmt.Errorf("llm: unknown model %q", req.Model)
	}
	body, err := json.Marshal(convert.FromLLMRequest(req, model))
	if err != nil {
		return port.LLMResponse{}, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.cfg.BaseURL, "/")+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return port.LLMResponse{}, err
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
		return port.LLMResponse{}, fmt.Errorf("llm: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		return port.LLMResponse{}, fmt.Errorf("llm: http %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	return readStream(resp.Body, onText)
}

// readStream đọc các dòng "data: {...}" tới "data: [DONE]".
// Tool call đến thành nhiều mảnh theo index: mảnh đầu có id + name, các mảnh sau nối thêm arguments.
func readStream(r io.Reader, onText func(string) error) (port.LLMResponse, error) {
	var (
		out     port.LLMResponse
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
