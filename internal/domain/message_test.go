package domain

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestNewUserMessage(t *testing.T) {
	now := time.Now()
	if m, err := NewUserMessage("  hi  ", now); err != nil || m.Content != "hi" || m.Role != RoleUser {
		t.Fatalf("got %+v %v", m, err)
	}
	for _, bad := range []string{"", "   ", strings.Repeat("a", MaxUserMessageRunes+1)} {
		if _, err := NewUserMessage(bad, now); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("want ErrInvalidInput for len %d", len(bad))
		}
	}
}

func TestNewAssistantMessage(t *testing.T) {
	now := time.Now()
	if _, err := NewAssistantMessage("", nil, now); !errors.Is(err, ErrInvalidInput) {
		t.Error("empty assistant message must fail")
	}
	if _, err := NewAssistantMessage("", []ToolCall{{ID: "1", Name: "get_candles"}}, now); err != nil {
		t.Error(err)
	}
	if _, err := NewAssistantMessage("", []ToolCall{{Name: "x"}}, now); err == nil {
		t.Error("tool call without id must fail")
	}
}

func TestNewToolMessage(t *testing.T) {
	if _, err := NewToolMessage("", "{}", time.Now()); err == nil {
		t.Error("want error")
	}
}

func TestTitleFrom(t *testing.T) {
	if got := TitleFrom("AAPL\n tuần  này?"); got != "AAPL tuần này?" {
		t.Errorf("got %q", got)
	}
	long := TitleFrom(strings.Repeat("ă", 100))
	if n := len([]rune(long)); n != 60 || !strings.HasSuffix(long, "…") {
		t.Errorf("len=%d %q", n, long)
	}
}
