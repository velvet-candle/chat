package domain

import (
	"strings"
	"time"
	"unicode/utf8"
)

const maxTitleRunes = 60

// Conversation: một cuộc hội thoại. ID do DB cấp (uuid).
type Conversation struct {
	ID        string
	Title     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// TitleFrom: tiêu đề = tin nhắn đầu, một dòng, tối đa 60 ký tự.
func TitleFrom(firstMessage string) string {
	t := strings.Join(strings.Fields(firstMessage), " ")
	if utf8.RuneCountInString(t) <= maxTitleRunes {
		return t
	}
	r := []rune(t)
	return strings.TrimSpace(string(r[:maxTitleRunes-1])) + "…"
}
