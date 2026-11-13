// Package agent: vòng lặp agent (hỏi LLM → chạy tool → hỏi lại) và registry tool.
// Không biết HTTP, DB hay nhà cung cấp LLM; chỉ dùng port.
package agent

import (
	"context"
	"encoding/json"
	"fmt"

	"top1logic/chat/internal/app/port"
)

// Tool: một khả năng model được gọi. Call nhận arguments JSON, trả kết quả sẽ được encode JSON.
type Tool interface {
	Spec() port.ToolSpec
	Call(ctx context.Context, args json.RawMessage) (any, error)
}

type Registry struct {
	order []string
	tools map[string]Tool
}

func NewRegistry(tools ...Tool) *Registry {
	r := &Registry{tools: map[string]Tool{}}
	for _, t := range tools {
		name := t.Spec().Name
		r.order = append(r.order, name)
		r.tools[name] = t
	}
	return r
}

func (r *Registry) Specs() []port.ToolSpec {
	out := make([]port.ToolSpec, len(r.order))
	for i, n := range r.order {
		out[i] = r.tools[n].Spec()
	}
	return out
}

// Call chạy tool và trả nội dung JSON gửi lại cho model.
// Lỗi của tool cũng là kết quả ({"error": ...}) để model tự sửa; chỉ trả error khi không encode được.
func (r *Registry) Call(ctx context.Context, name, args string) (content string, toolErr error) {
	t, ok := r.tools[name]
	if !ok {
		toolErr = fmt.Errorf("unknown tool %q", name)
		return errorJSON(toolErr), toolErr
	}
	if args == "" {
		args = "{}"
	}
	res, err := t.Call(ctx, json.RawMessage(args))
	if err != nil {
		return errorJSON(err), err
	}
	b, err := json.Marshal(res)
	if err != nil {
		return errorJSON(err), err
	}
	return string(b), nil
}

func errorJSON(err error) string {
	b, _ := json.Marshal(map[string]string{"error": err.Error()})
	return string(b)
}
