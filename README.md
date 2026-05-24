# openflow

Agente de coding desde la terminal con tool calling nativo, interfaz TUI y soporte para LLMs locales vía Ollama o modelos en la nube vía OpenRouter.

![License: MIT](https://img.shields.io/badge/license-MIT-blue)
![Go version](https://img.shields.io/badge/go-1.25-blue)

## Características

- **Arquitectura de dos loops** — loop externo (REPL con Bubble Tea) impulsa un loop interno (llamar LLM → ejecutar tools → repetir) por cada mensaje
- **Tool calling nativo** — `tool_calls` estructurados vía Ollama o APIs compatibles con OpenAI; sin parseo frágil de JSON
- **Soporte dual** — modelos locales con [Ollama](https://ollama.com) o en la nube con [OpenRouter](https://openrouter.ai)
- **TUI con sidebar** — modelo, barra de contexto, contador de tokens, herramientas disponibles e indicadores de estado en tiempo real
- **Permission gates** — `ConsoleGate` (pregunta por cada llamada) o `AutoGate` (aprobación automática)
- **Pipe trick** — el agente escribe a `stdout` sin saber de la TUI; una goroutine canaliza la salida al viewport
- **Solicitudes cancelables** — `Ctrl+C` cancela la petición al LLM sin cerrar el programa
- **Tema configurable** — colores vía `.env`

## Vista previa

```
┌──────────────────────────────────────────────────────┬──────────┐
│  ███████╗██████╗ ███████╗███╗   ██╗███████╗██╗      │ modelo   │
│  ██╔═══██╗██╔══██╗██╔════╝████╗  ██║██╔════╝██║      │ ollama   │
│  ██║   ██║██████╔╝█████╗  ██╔██╗ ██║█████╗  ██║      │ ctx ████ │
│  ██║   ██║██╔═══╝ ██╔══╝  ██║╚██╗██║██╔══╝  ██║      │ ● idle   │
│  ╚██████╔╝██║     ██║     ██║ ╚████║██║     ██║      │ 5 msgs   │
│   ╚═════╝ ╚═╝     ╚═╝     ╚═╝  ╚═══╝╚═╝     ╚═╝      │ tokens   │
│                                                        │ webfetch │
│  > escribe tu mensaje aquí...                          │          │
└──────────────────────────────────────────────────────┴──────────┘
```

## Inicio rápido

### Requisitos

- Go 1.25+
- [Ollama](https://ollama.com) (opcional, para LLMs locales)
- Una API key de OpenRouter (opcional, para modelos en la nube)

### Instalar

```bash
git clone https://github.com/percy/go-agents.git
cd go-agents
go build -o openflow ./cmd/openflow/
```

### Configurar

```bash
cp .example.env .env
# editar .env según tu proveedor
```

### Ejecutar

```bash
./openflow
# o
go run ./cmd/openflow/
```

## Uso

| Tecla | Acción |
|---|---|
| Escribir mensaje + `Enter` | Enviar prompt al LLM |
| `↑` / `↓` | Navegar historial |
| `Ctrl+C` | Cancelar solicitud en curso |
| `Ctrl+D` | Salir |
| `salir` / `exit` / `quit` | Salir |

## Arquitectura

### Dos loops anidados

**Loop externo** — REPL de Bubble Tea (`main.go`):
```
loop forever:
    leer input         ← textinput de bubbletea
    actualizar estado  → idle → running
    ejecutar loop interno → goroutine llama a agent.Loop()
    renderizar         ← pipe trick → AppendMsg al viewport
    esperar siguiente input
```

**Loop interno** — Agent loop (`internal/agent/agent.go`):
```
agent.Loop(input):
    agregar mensaje de usuario al historial
    for i < 10:
        result = provider.Send(messages, definiciones de tools)
        si hay tool_calls en la respuesta:
            por cada tool_call:
                ejecutar vía Registry
                agregar resultado al historial
        si no:
            imprimir texto, devolver conteo de tokens
```

### Pipe trick

`os.Stdout` se redirige a un `os.Pipe()`. Una goroutine lee del pipe y envía `AppendMsg` al programa Bubble Tea. Esto permite que el agente use `fmt.Println` sin saber que hay una TUI.

### Tool calling nativo

Las tools se definen como schemas JSON y se envían en el body del request. El LLM responde con `tool_calls` estructurados:

```
Request:  POST /api/chat  {tools: [{function: {name, description, parameters}}], ...}
Response: {message: {tool_calls: [{function: {name, arguments: "{\"url\":\"...\"}"}}]}}
```

Cada tool implementa la interfaz `Tool` (`internal/tool/tool.go`).

### Sidebar

Panel derecho de 28 caracteres con:
- Modelo y endpoint
- Barra de uso de contexto (verde/amarillo/rojo)
- Indicador de estado (● idle / ● running)
- Contador de mensajes
- Directorio actual
- Tokens usados (entrada/salida)
- Herramientas disponibles

## Configuración

Toda la configuración se hace vía `.env`:

| Variable | Por defecto | Descripción |
|---|---|---|
| `PROVIDER` | `ollama` | Proveedor de LLM (`ollama` o `openrouter`) |
| `OLLAMA_ENDPOINT` | `http://localhost:11434` | URL de la API de Ollama |
| `OLLAMA_MODEL` | — | Nombre del modelo en Ollama |
| `OLLAMA_TIMEOUT` | `0` | Timeout en segundos (0 = sin timeout) |
| `OLLAMA_THINK` | `false` | Mostrar pensamiento del modelo |
| `OPENROUTER_ENDPOINT` | `https://openrouter.ai/api/v1` | URL de la API de OpenRouter |
| `OPENROUTER_MODEL` | — | ID del modelo en OpenRouter |
| `OPENROUTER_API_KEY` | — | API key de OpenRouter |
| `MODEL_CONTEXT` | `32768` | Tamaño de la ventana de contexto |
| `SYSTEM_PROMPT` | — | Prompt del sistema personalizado |
| `THEME_PRIMARY` | `39` | Color primario |
| `THEME_MUTED` | `245` | Color de texto secundario |
| `THEME_DIM` | `253` | Color de texto tenue |
| `THEME_SUCCESS` | `82` | Color para uso de <70% del contexto |
| `THEME_ERROR` | `160` | Color para uso de >90% del contexto |
| `THEME_BANNER` | `39` | Color del banner ASCII |

## Agregar una herramienta nueva

1. Crear archivo en `internal/tool/` (ej. `bash.go`)
2. Implementar la interfaz `tool.Tool`:
   - `Name() string`
   - `Definition() provider.ToolDef` — schema JSON para el LLM
   - `Execute(ctx, json.RawMessage) ToolResult`
3. Registrar en `cmd/openflow/main.go`:
   ```go
   reg.Register(tool.NewBash())
   ```

## Dependencias

- `github.com/charmbracelet/bubbletea` — framework TUI
- `github.com/charmbracelet/bubbles` — viewport, textinput, spinner
- `github.com/charmbracelet/lipgloss` — estilos
- `github.com/joho/godotenv` — carga de .env
- `golang.org/x/term` — detección de terminal

## Licencia

MIT
