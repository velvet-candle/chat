// Package view: struct phẳng trả về từ query. Không import gì trong project.
package view

import "time"

type ConversationSummary struct {
	ID        string
	Title     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Conversation struct {
	ConversationSummary
	Messages []Message
}

type Message struct {
	Role       string
	Content    string
	ToolCalls  []ToolCall
	ToolCallID string
	CreatedAt  time.Time
}

type ToolCall struct {
	ID, Name, Arguments string
}

type Model struct {
	ID      string
	Label   string
	Default bool
}
