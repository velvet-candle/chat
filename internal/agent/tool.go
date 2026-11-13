package agent

import (
	"context"
	"encoding/json"
	"fmt"
)

// Tool: một khả năng model được gọi. Call nhận arguments JSON, kết quả sẽ được encode JSON.
type Tool interface {
	Spec() ToolSpec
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

func (r *Registry) Specs() []ToolSpec {
	out := make([]ToolSpec, len(r.order))
	for i, n := range r.order {
		out[i] = r.tools[n].Spec()
	}
	return out
}

// call chạy tool trong giới hạn của Limits và trả nội dung JSON gửi lại cho model.
// Lỗi của tool cũng là kết quả ({"error": ...}) để model tự sửa.
func (r *Registry) call(ctx context.Context, lim Limits, name, args string) (content string, toolErr error) {
	t, ok := r.tools[name]
	if !ok {
		toolErr = fmt.Errorf("unknown tool %q", name)
		return errorJSON(toolErr), toolErr
	}
	if args == "" {
		args = "{}"
	}
	if lim.ToolTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, lim.ToolTimeout)
		defer cancel()
	}
	res, err := t.Call(ctx, json.RawMessage(args))
	if err != nil {
		return errorJSON(err), err
	}
	b, err := json.Marshal(res)
	if err != nil {
		return errorJSON(err), err
	}
	if lim.MaxToolResultBytes > 0 && len(b) > lim.MaxToolResultBytes {
		toolErr = fmt.Errorf("tool result too large (%d bytes, max %d): ask for less data", len(b), lim.MaxToolResultBytes)
		return errorJSON(toolErr), toolErr
	}
	return string(b), nil
}

func errorJSON(err error) string {
	b, _ := json.Marshal(map[string]string{"error": err.Error()})
	return string(b)
}
