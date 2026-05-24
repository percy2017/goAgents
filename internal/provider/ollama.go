package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Ollama struct {
	endpoint string
	model    string
	think    bool
	client   *http.Client
}

func NewOllama(endpoint, model string, think bool) *Ollama {
	return &Ollama{
		endpoint: endpoint,
		model:    model,
		think:    think,
		client:   &http.Client{},
	}
}

type ollamaMessage struct {
	Role      string           `json:"role"`
	Content   string           `json:"content"`
	ToolCalls []ollamaToolCall `json:"tool_calls,omitempty"`
}

type ollamaTool struct {
	Type     string         `json:"type"`
	Function ollamaFunction `json:"function"`
}

type ollamaFunction struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

type ollamaToolCall struct {
	Function ollamaToolCallFunction `json:"function"`
}

type ollamaToolCallFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type ollamaRequest struct {
	Model    string          `json:"model"`
	Messages []ollamaMessage `json:"messages"`
	Tools    []ollamaTool    `json:"tools,omitempty"`
	Think    bool            `json:"think"`
	Stream   bool            `json:"stream"`
}

type ollamaResponseMessage struct {
	Role      string           `json:"role"`
	Content   string           `json:"content"`
	Thinking  string           `json:"thinking"`
	ToolCalls []ollamaToolCall `json:"tool_calls,omitempty"`
}

type ollamaResponse struct {
	Message         ollamaResponseMessage `json:"message"`
	PromptEvalCount int                   `json:"prompt_eval_count"`
	EvalCount       int                   `json:"eval_count"`
}

func (o *Ollama) Send(ctx context.Context, messages []Message, tools []ToolDef) (Result, error) {
	reqMessages := make([]ollamaMessage, 0, len(messages))
	for _, m := range messages {
		om := ollamaMessage{Role: m.Role, Content: m.Content}
		if len(m.ToolCalls) > 0 {
			om.ToolCalls = make([]ollamaToolCall, len(m.ToolCalls))
			om.Content = ""
			for i, tc := range m.ToolCalls {
				om.ToolCalls[i] = ollamaToolCall{
					Function: ollamaToolCallFunction{
						Name:      tc.Name,
						Arguments: string(tc.Input),
					},
				}
			}
		}
		reqMessages = append(reqMessages, om)
	}

	ollamaTools := make([]ollamaTool, 0, len(tools))
	for _, t := range tools {
		ollamaTools = append(ollamaTools, ollamaTool{
			Type: "function",
			Function: ollamaFunction{
				Name:        t.Name,
				Description: t.Description,
				Parameters:  t.InputSchema,
			},
		})
	}

	body := ollamaRequest{
		Model:    o.model,
		Messages: reqMessages,
		Tools:    ollamaTools,
		Think:    o.think,
		Stream:   false,
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return Result{}, fmt.Errorf("marshal request: %w", err)
	}

	url := o.endpoint + "/api/chat"
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(payload))
	if err != nil {
		return Result{}, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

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
		return Result{}, fmt.Errorf("ollama returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var ollamaResp ollamaResponse
	if err := json.Unmarshal(respBody, &ollamaResp); err != nil {
		return Result{}, fmt.Errorf("unmarshal response: %w", err)
	}

	result := Result{
		Content:      ollamaResp.Message.Content,
		Thinking:     ollamaResp.Message.Thinking,
		PromptTokens: ollamaResp.PromptEvalCount,
		EvalTokens:   ollamaResp.EvalCount,
	}

	if len(ollamaResp.Message.ToolCalls) > 0 {
		result.ToolCalls = make([]ToolCall, len(ollamaResp.Message.ToolCalls))
		for i, tc := range ollamaResp.Message.ToolCalls {
			id := tc.Function.Name + "_" + fmt.Sprint(i)
			result.ToolCalls[i] = ToolCall{
				ID:    id,
				Name:  tc.Function.Name,
				Input: json.RawMessage(tc.Function.Arguments),
			}
		}
	}

	return result, nil
}
