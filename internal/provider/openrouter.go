package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type OpenRouter struct {
	endpoint string
	model    string
	apiKey   string
	client   *http.Client
}

func NewOpenRouter(endpoint, model, apiKey string) *OpenRouter {
	return &OpenRouter{
		endpoint: endpoint,
		model:    model,
		apiKey:   apiKey,
		client:   &http.Client{},
	}
}

type orMessage struct {
	Role       string           `json:"role"`
	Content    string           `json:"content,omitempty"`
	ToolCalls  []orToolCall     `json:"tool_calls,omitempty"`
	ToolCallID string           `json:"tool_call_id,omitempty"`
}

type orTool struct {
	Type     string       `json:"type"`
	Function orFunction   `json:"function"`
}

type orFunction struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

type orToolCall struct {
	ID       string         `json:"id"`
	Type     string         `json:"type"`
	Function orToolCallFunc `json:"function"`
}

type orToolCallFunc struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type orRequest struct {
	Model    string      `json:"model"`
	Messages []orMessage `json:"messages"`
	Tools    []orTool    `json:"tools,omitempty"`
}

type orResponse struct {
	Choices []orChoice `json:"choices"`
	Usage   orUsage    `json:"usage"`
}

type orChoice struct {
	Message orResponseMessage `json:"message"`
}

type orResponseMessage struct {
	Role      string       `json:"role"`
	Content   string       `json:"content"`
	ToolCalls []orToolCall `json:"tool_calls,omitempty"`
}

type orUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
}

func (o *OpenRouter) Send(ctx context.Context, messages []Message, tools []ToolDef) (Result, error) {
	reqMessages := make([]orMessage, 0, len(messages))
	for _, m := range messages {
		om := orMessage{Role: m.Role}
		if len(m.ToolCalls) > 0 {
			om.ToolCalls = make([]orToolCall, len(m.ToolCalls))
			for i, tc := range m.ToolCalls {
				om.ToolCalls[i] = orToolCall{
					ID:   tc.ID,
					Type: "function",
					Function: orToolCallFunc{
						Name:      tc.Name,
						Arguments: string(tc.Input),
					},
				}
			}
		}
		if m.Role == RoleTool {
			om.ToolCallID = m.ToolCallID
			om.Content = m.Content
		} else if m.Role != RoleAssistant || len(m.ToolCalls) == 0 {
			om.Content = m.Content
		}
		reqMessages = append(reqMessages, om)
	}

	orTools := make([]orTool, 0, len(tools))
	for _, t := range tools {
		orTools = append(orTools, orTool{
			Type: "function",
			Function: orFunction{
				Name:        t.Name,
				Description: t.Description,
				Parameters:  t.InputSchema,
			},
		})
	}

	body := orRequest{
		Model:    o.model,
		Messages: reqMessages,
		Tools:    orTools,
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return Result{}, fmt.Errorf("marshal request: %w", err)
	}

	url := o.endpoint + "/chat/completions"
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(payload))
	if err != nil {
		return Result{}, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+o.apiKey)

	resp, err := o.client.Do(httpReq)
	if err != nil {
		return Result{}, fmt.Errorf("http call: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return Result{}, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return Result{}, fmt.Errorf("openrouter returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var orResp orResponse
	if err := json.Unmarshal(respBody, &orResp); err != nil {
		return Result{}, fmt.Errorf("unmarshal response: %w", err)
	}

	if len(orResp.Choices) == 0 {
		return Result{}, fmt.Errorf("no choices in response")
	}

	msg := orResp.Choices[0].Message

	result := Result{
		Content:      msg.Content,
		PromptTokens: orResp.Usage.PromptTokens,
		EvalTokens:   orResp.Usage.CompletionTokens,
	}

	if len(msg.ToolCalls) > 0 {
		result.ToolCalls = make([]ToolCall, len(msg.ToolCalls))
		for i, tc := range msg.ToolCalls {
			result.ToolCalls[i] = ToolCall{
				ID:    tc.ID,
				Name:  tc.Function.Name,
				Input: json.RawMessage(tc.Function.Arguments),
			}
		}
	}

	return result, nil
}