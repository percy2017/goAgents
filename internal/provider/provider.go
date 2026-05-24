package provider

import (
	"context"
	"encoding/json"
)

const (
	RoleUser      = "user"
	RoleAssistant = "assistant"
	RoleSystem    = "system"
	RoleTool      = "tool"
)

type ToolDef struct {
	Name        string
	Description string
	InputSchema map[string]any
}

type ToolCall struct {
	ID    string
	Name  string
	Input json.RawMessage
}

type Message struct {
	Role        string
	Content     string
	ToolCalls   []ToolCall
	ToolCallID  string
}

type Result struct {
	Content      string
	Thinking     string
	ToolCalls    []ToolCall
	PromptTokens int
	EvalTokens   int
}

type Provider interface {
	Send(ctx context.Context, messages []Message, tools []ToolDef) (Result, error)
}
