# openflow — agente de coding desde terminal

## Stack
- **Lenguaje:** Go 1.25
- **TUI:** `charmbracelet/bubbletea` + `bubbles` + `lipgloss`
- **LLM local:** Ollama (OpenAI-compatible API) con tool calling nativo
- **Config:** `.env` via `joho/godotenv`

## Estructura del proyecto

```
cmd/openflow/main.go          ← entry point, pipe trick, tea.Program
internal/
├── agent/agent.go            ← Loop() — inner loop (call → tool → repeat)
├── provider/
│   ├── provider.go           ← interfaz Provider, Message, Result, ToolDef, ToolCall
│   ├── mock.go               ← mock para desarrollo sin LLM
│   └── ollama.go             ← llama a Ollama vía HTTP con tools nativos
├── tool/
│   ├── tool.go               ← interfaz Tool (Name, Definition, Execute), Registry
│   └── webfetch.go           ← herramienta webfetch con schema JSON
├── ui/
│   ├── banner.go             ← banner ASCII (ANSI Shadow) + PlainBannerText()
│   ├── model.go              ← Model struct, types, constants
│   ├── update.go             ← NewModel, Update, key handlers
│   ├── view.go               ← View() + refreshViewport()
│   ├── sidebar.go            ← renderSidebar() (modelo, ctx/barra, estado, msgs, directorio, tokens, herramientas)
│   └── theme.go              ← Theme struct + LoadTheme() desde .env
└── permission/permission.go  ← permission gate (ConsoleGate, AutoGate)
```

## Cómo ejecutar

```bash
openflow                          # si está en $PATH
# o
go run ./cmd/openflow/            # desde el repo
```

## Comandos del TUI
- Escribir mensaje + Enter → enviar al LLM
- ↑↓ → navegar historial
- Ctrl+C → cancelar solicitud en curso
- Ctrl+D → salir del programa
- Escribir "salir"/"exit"/"quit" → salir

## .env

```env
OLLAMA_ENDPOINT=http://localhost:11434
OLLAMA_MODEL=lfm2.5-thinking:1.2b
OLLAMA_TIMEOUT=0                 # 0 = sin timeout
MODEL_CONTEXT=32768              # ventana de contexto del modelo
THEME_PRIMARY=63                 # color primario
THEME_MUTED=240                  # texto secundario
THEME_DIM=251                    # texto tenue
THEME_SUCCESS=46                 # color éxito (barra <70%)
THEME_WARNING=208                # color advertencia (barra 70-90%)
THEME_ERROR=196                  # color error (barra >90%)
THEME_BANNER=63                  # color del banner ASCII
```

## Arquitectura — Dos loops anidados

Siguiendo el patrón del curso [Build Your Own Coding Agent](https://www.byoharness.dev/), el sistema tiene dos loops:

### Outer loop (REPL) — `tea.Program / main.go`

Lee input del usuario, delega al inner loop, renderiza resultado. Corre una vez por mensaje.

```
loop forever:
    read input         ← textinput de bubbletea
    update state       → idle → running
    run inner loop     → goroutine llama a agent.Loop()
    render             ← pipe trick + AppendMsg al viewport
    wait for next input
```

### Inner loop (Agent Loop) — `agent.Loop()`

Llama al modelo, ejecuta tools si las pide, repite hasta obtener texto.

```
agent.Loop(input):
    append {role:"user", content:input}

    for i < 10:
        result = provider.Send(messages, registry.Definitions())
                   │
                   ▼
        ┌── ¿tiene tool_calls? ──no──┐
        │   (estructurados,          │
        │    no parseados)            │
        │   │                         │
        │  yes                        │
        │   │                         │
        │   ▼                         ▼
        │  append assistant msg   print text
        │  con tool_calls          append assistant msg
        │   │                      return (tokens, nil)
        │   ▼
        │  for each tool_call:
        │    get tool del registry
        │    permission gate? (opcional)
        │    tool.Execute(ctx, input)
        │    append {role:"tool", content:result}
        │   │
        │   ▼
        └── repeat loop ──────────────┐
                                      │
                                      ▼
                               (max 10 iteraciones)
```

### Pipe trick

`os.Stdout` se redirige a un `os.Pipe()`. Una goroutine lee del pipe y envía `AppendMsg` al programa Bubble Tea. Así el agente usa `fmt.Println` sin saber que hay TUI.

### Tool calling nativo (Ollama)

A diferencia de la versión anterior que parseaba `{"tool":"..."}` del texto, ahora el provider envía `tools` en el body del request a Ollama y recibe `tool_calls` estructurados en la respuesta:

```
Request:  POST /api/chat  {tools: [{function: {name, description, parameters}}], ...}
Response: {message: {tool_calls: [{function: {name, arguments: "{\"url\":\"...\"}"}}]}}
```

Cada tool implementa `Definition() provider.ToolDef` que devuelve su schema JSON para ser enviado al modelo.

### Sidebar

Panel derecho de 28 chars con:
- modelo, ctx (con barra de progreso de tokens █ verde/amarillo/rojo)
- estado (● idle / ● running)
- mensajes, directorio actual
- tokens in/out
- herramientas disponibles

### Cancelación

- `Ctrl+C` durante `running` → cancela el context de la solicitud, muestra "⚠️ Cancelado"
- `Ctrl+D` en cualquier estado → sale del programa

## Dependencias clave
- `github.com/charmbracelet/bubbletea` — framework TUI
- `github.com/charmbracelet/bubbles` — viewport, textinput, spinner
- `github.com/charmbracelet/lipgloss` — estilos
- `github.com/joho/godotenv` — carga de .env
- `golang.org/x/term` — detección de terminal (ancho, TTY)

## How to add a new tool

1. Crear archivo en `internal/tool/` (ej. `bash.go`)
2. Implementar interfaz `tool.Tool`:
   - `Name() string`
   - `Definition() provider.ToolDef` — schema JSON con `InputSchema`
   - `Execute(ctx, json.RawMessage) ToolResult`
3. Registrar en `main.go`: `reg.Register(tool.NewBash())`