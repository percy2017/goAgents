package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/joho/godotenv"
	"github.com/percy/go-agents/internal/agent"
	"github.com/percy/go-agents/internal/permission"
	"github.com/percy/go-agents/internal/provider"
	"github.com/percy/go-agents/internal/tool"
	"github.com/percy/go-agents/internal/ui"
	"golang.org/x/term"
)

func main() {
	execPath, _ := os.Executable()
	execDir := filepath.Dir(execPath)
	godotenv.Load(filepath.Join(execDir, ".env"), ".env")
	ui.CurrentTheme = ui.LoadTheme()

	var p provider.Provider
	var endpoint, model string

	providerName := os.Getenv("PROVIDER")

	switch providerName {
	case "openrouter":
		endpoint = os.Getenv("OPENROUTER_ENDPOINT")
		model = os.Getenv("OPENROUTER_MODEL")
		apiKey := os.Getenv("OPENROUTER_API_KEY")
		if endpoint != "" && model != "" && apiKey != "" {
			p = provider.NewOpenRouter(endpoint, model, apiKey)
		} else {
			fmt.Fprintln(os.Stderr, "❌ ERROR: OPENROUTER_ENDPOINT, OPENROUTER_MODEL y OPENROUTER_API_KEY son requeridos")
			os.Exit(1)
		}
	default:
		endpoint = os.Getenv("OLLAMA_ENDPOINT")
		model = os.Getenv("OLLAMA_MODEL")
		think := os.Getenv("OLLAMA_THINK") == "true"
		if endpoint != "" && model != "" {
			p = provider.NewOllama(endpoint, model, think)
		} else {
			p = provider.NewMock("¡Hola! Soy tu agente de coding. ¿En qué puedo ayudarte?")
			endpoint = "mock"
			model = "mock"
		}
	}

	reg := tool.NewRegistry()
	reg.Register(tool.NewWebFetch())
	gate := permission.NewAutoGate()

	defaultPrompt := "Eres un asistente de coding experto instalado en la terminal del usuario. Tienes acceso a herramientas. Cuando necesites información o realizar acciones, usa las herramientas disponibles. Si no necesitas herramientas, responde directamente. No inventes herramientas. Usa solo las que están disponibles."
	systemPrompt := os.Getenv("SYSTEM_PROMPT")
	if systemPrompt == "" {
		systemPrompt = defaultPrompt
	}

	a := agent.New(p, reg, gate, systemPrompt)

	timeoutSec, _ := strconv.Atoi(os.Getenv("OLLAMA_TIMEOUT"))
	if timeoutSec < 0 {
		timeoutSec = 0
	}

	contextWindow, _ := strconv.Atoi(os.Getenv("MODEL_CONTEXT"))
	if contextWindow <= 0 {
		contextWindow = 32768
	}

	originalStdout := os.Stdout
	pipeR, pipeW, _ := os.Pipe()
	os.Stdout = pipeW

	tw, th, _ := term.GetSize(int(originalStdout.Fd()))
	if tw <= 0 {
		tw = 80
	}
	if th <= 0 {
		th = 24
	}

	cwd, _ := os.Getwd()
	m := ui.NewModel(tw, th, model, endpoint, timeoutSec, contextWindow, reg.Names(), cwd)

	program := tea.NewProgram(m,
		tea.WithAltScreen(),
		tea.WithOutput(originalStdout),
	)

	m.SetProgram(program)
	m.SetRunner(func(ctx context.Context, input string) {
		promptTok, evalTok, err := a.Loop(ctx, input)
		if err != nil {
			if ctx.Err() == context.Canceled {
				return
			}
			fmt.Println("❌ Error:", err)
		} else {
			m.AddTokens(promptTok, evalTok)
		}
	})

	go func() {
		scanner := bufio.NewScanner(pipeR)
		for scanner.Scan() {
			program.Send(ui.AppendMsg(scanner.Text() + "\n"))
		}
	}()

	if _, err := program.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}

	os.Stdout = originalStdout
}
