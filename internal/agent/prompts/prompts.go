// Package prompts: system prompt của agent, nhúng vào binary.
package prompts

import (
	_ "embed"
	"strings"
	"time"
)

//go:embed system.md
var system string

// System: system prompt đã điền ngày hôm nay.
func System(now time.Time) string {
	return strings.ReplaceAll(system, "{{today}}", now.UTC().Format("2006-01-02 (Monday)"))
}
