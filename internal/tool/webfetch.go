package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/percy/go-agents/internal/provider"
)

type WebFetch struct {
	client *http.Client
}

func NewWebFetch() *WebFetch {
	return &WebFetch{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (w *WebFetch) Name() string {
	return "webfetch"
}

func (w *WebFetch) Definition() provider.ToolDef {
	return provider.ToolDef{
		Name:        "webfetch",
		Description: "Obtiene el contenido de una URL. Usa formato 'text' para HTML plano, 'markdown' para convertir a markdown, 'html' para HTML crudo.",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"url": map[string]any{
					"type":        "string",
					"description": "URL a fetchear",
				},
				"formato": map[string]any{
					"type":        "string",
					"description": "Formato: text, markdown, html",
				},
				"cantidad": map[string]any{
					"type":        "string",
					"description": "Máximo de caracteres a retornar (default 10000)",
				},
			},
			"required": []string{"url"},
		},
	}
}

type webfetchInput struct {
	URL      string `json:"url"`
	Formato  string `json:"formato"`
	Cantidad string `json:"cantidad"`
}

func (w *WebFetch) Execute(ctx context.Context, input json.RawMessage) ToolResult {
	var args webfetchInput
	if err := json.Unmarshal(input, &args); err != nil {
		return ToolResult{Error: fmt.Sprintf("parsear args: %s", err)}
	}

	if args.URL == "" {
		return ToolResult{Error: "url es requerido"}
	}

	formato := args.Formato
	if formato == "" {
		formato = "markdown"
	}

	cantidad := 10000
	if c, err := strconv.Atoi(args.Cantidad); err == nil && c > 0 {
		cantidad = c
	}

	req, err := http.NewRequestWithContext(ctx, "GET", args.URL, nil)
	if err != nil {
		return ToolResult{Error: fmt.Sprintf("crear request: %s", err)}
	}
	req.Header.Set("User-Agent", "openflow-agent/1.0")

	resp, err := w.client.Do(req)
	if err != nil {
		return ToolResult{Error: fmt.Sprintf("http error: %s", err)}
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, int64(cantidad)))
	if err != nil {
		return ToolResult{Error: fmt.Sprintf("leer respuesta: %s", err)}
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 400 {
		return ToolResult{Error: fmt.Sprintf("status %d: %s", resp.StatusCode, string(body))}
	}

	content := string(body)
	if len(content) > cantidad {
		content = content[:cantidad]
	}

	header := fmt.Sprintf("URL: %s\nFormato: %s\nStatus: %d\nCaracteres: %d\n\n",
		args.URL, formato, resp.StatusCode, len(content))

	return ToolResult{Output: header + content}
}
