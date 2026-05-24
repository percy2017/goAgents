package agent

import (
	"context"
	"fmt"

	"github.com/percy/go-agents/internal/permission"
	"github.com/percy/go-agents/internal/provider"
	"github.com/percy/go-agents/internal/tool"
)

type Agent struct {
	provider provider.Provider
	registry *tool.Registry
	gate     *permission.Gate
	messages []provider.Message
}

func New(p provider.Provider, reg *tool.Registry, gate *permission.Gate, systemPrompt string) *Agent {
	return &Agent{
		provider: p,
		registry: reg,
		gate:     gate,
		messages: []provider.Message{
			{Role: provider.RoleSystem, Content: systemPrompt},
		},
	}
}

func (a *Agent) Loop(ctx context.Context, input string) (promptTokens, evalTokens int, err error) {
	a.messages = append(a.messages, provider.Message{Role: provider.RoleUser, Content: input})

	for i := 0; i < 10; i++ {
		result, err := a.provider.Send(ctx, a.messages, a.registry.Definitions())
		if err != nil {
			return promptTokens, evalTokens, fmt.Errorf("error del modelo: %w", err)
		}

		promptTokens += result.PromptTokens
		evalTokens += result.EvalTokens

		if result.Thinking != "" {
			fmt.Println("\033[2m" + result.Thinking + "\033[0m")
		}

		if len(result.ToolCalls) == 0 {
			a.messages = append(a.messages, provider.Message{Role: provider.RoleAssistant, Content: result.Content})
			fmt.Println("🤖 " + result.Content)
			return promptTokens, evalTokens, nil
		}

		assistantMsg := provider.Message{
			Role:      provider.RoleAssistant,
			ToolCalls: result.ToolCalls,
		}
		a.messages = append(a.messages, assistantMsg)

		for _, tc := range result.ToolCalls {
			t, ok := a.registry.Get(tc.Name)
			if !ok {
				respStr := fmt.Sprintf("Error: la herramienta '%s' no existe", tc.Name)
				fmt.Println("⚠️  " + respStr)
				a.messages = append(a.messages, provider.Message{Role: provider.RoleTool, Content: respStr, ToolCallID: tc.ID})
				continue
			}

			fmt.Printf("🔍  %s %s\n", tc.Name, string(tc.Input))

			if !a.gate.Ask(fmt.Sprintf("Ejecutar %s?", tc.Name)) {
				respStr := "El usuario rechazó ejecutar esta herramienta"
				a.messages = append(a.messages, provider.Message{Role: provider.RoleTool, Content: respStr, ToolCallID: tc.ID})
				continue
			}

			toolResult := t.Execute(ctx, tc.Input)
			respStr := toolResult.Output
			if toolResult.Error != "" {
				respStr = "Error: " + toolResult.Error
			}

			fmt.Println("📄  " + respStr)
			a.messages = append(a.messages, provider.Message{Role: provider.RoleTool, Content: respStr, ToolCallID: tc.ID})
		}
	}

	return promptTokens, evalTokens, fmt.Errorf("demasiadas iteraciones de tool calling")
}
