// Package tools: khả năng của agent. Mỗi tool một file, implement agent.Tool, chỉ dùng port của app.
package tools

import (
	"encoding/json"
	"fmt"
	"time"

	"top1logic/chat/internal/domain"
)

func decode(args json.RawMessage, v any) error {
	if err := json.Unmarshal(args, v); err != nil {
		return fmt.Errorf("%w: bad arguments: %v", domain.ErrInvalidInput, err)
	}
	return nil
}

// parseDate: "YYYY-MM-DD" → *time.Time UTC; rỗng → nil.
func parseDate(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return nil, fmt.Errorf("%w: date %q must be YYYY-MM-DD", domain.ErrInvalidInput, s)
	}
	return &t, nil
}
