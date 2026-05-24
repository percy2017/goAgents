package ui

import (
	"context"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func NewModel(width, height int, modelName, endpoint string, timeoutSec, contextWindow int, toolNames []string, currentDir string) *Model {
	lw := leftPanelWidth(width)

	vpHeight := height - bannerHeight(lw) - 7
	if vpHeight < 1 {
		vpHeight = 1
	}
	vp := viewport.New(lw, vpHeight)
	vp.Style = lipgloss.NewStyle().Padding(0, 1)

	ti := textinput.New()
	ti.Placeholder = "escribe un mensaje..."
	ti.Prompt = "❯ "
	ti.Focus()
	ti.CharLimit = 2000
	ti.Width = lw - 6

	s := spinner.New()
	s.Style = lipgloss.NewStyle().Foreground(CurrentTheme.Primary)
	s.Spinner = spinner.Dot

	output := &strings.Builder{}

	return &Model{
		viewport:      vp,
		input:         ti,
		sp:            s,
		state:         stateIdle,
		output:        output,
		followBottom:  true,
		history:       nil,
		histIdx:       0,
		width:         width,
		height:        height,
		sessionStart:  time.Now(),
		modelName:     modelName,
		endpoint:      endpoint,
		timeoutSec:    timeoutSec,
		contextWindow: contextWindow,
		toolNames:     toolNames,
		currentDir:    currentDir,
	}
}

func (m *Model) SetProgram(p *tea.Program) {
	m.program = p
}

func (m *Model) SetRunner(runner func(context.Context, string)) {
	m.runnerMu.Lock()
	defer m.runnerMu.Unlock()
	m.runner = runner
}

func (m *Model) AddTokens(prompt, eval int) {
	m.promptTokens += prompt
	m.evalTokens += eval
}

func (m *Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		lw := leftPanelWidth(m.width)
		vpHeight := msg.Height - bannerHeight(lw) - 7
		if vpHeight < 1 {
			vpHeight = 1
		}
		m.viewport.Width = lw
		m.viewport.Height = vpHeight
		m.input.Width = lw - 6
		return m, nil

	case tea.KeyMsg:
		switch m.state {
		case stateIdle:
			return m.handleIdleKey(msg)
		case stateRunning:
			return m.handleRunningKey(msg)
		}

	case AppendMsg:
		m.output.WriteString(string(msg))
		m.refreshViewport()
		m.followBottom = m.viewport.AtBottom()
		return m, nil

	case AgentDoneMsg:
		m.requestCancel = nil
		m.state = stateIdle
		m.input.Focus()
		m.refreshViewport()
		return m, nil

	case spinner.TickMsg:
		if m.state == stateRunning {
			var cmd tea.Cmd
			m.sp, cmd = m.sp.Update(msg)
			return m, cmd
		}
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m *Model) handleIdleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEnter:
		input := strings.TrimSpace(m.input.Value())
		if input == "" {
			return m, nil
		}
		if input == "salir" || input == "exit" || input == "quit" {
			return m, tea.Quit
		}

		m.history = append(m.history, input)
		m.histIdx = len(m.history)
		m.msgCount++

		m.output.WriteString("\n  🧑 " + input + "\n")
		m.refreshViewport()

		m.startTime = time.Now()
		m.state = stateRunning
		m.input.Blur()
		m.input.SetValue("")

		var ctx context.Context
		if m.timeoutSec > 0 {
			ctx, m.requestCancel = context.WithTimeout(context.Background(), time.Duration(m.timeoutSec)*time.Second)
		} else {
			ctx, m.requestCancel = context.WithCancel(context.Background())
		}

		go func() {
			m.runnerMu.Lock()
			runner := m.runner
			m.runnerMu.Unlock()
			if runner != nil {
				runner(ctx, input)
			}
			if m.program != nil {
				m.program.Send(AgentDoneMsg{})
			}
		}()

		return m, tea.Batch(m.sp.Tick)

	case tea.KeyCtrlD, tea.KeyEsc:
		return m, tea.Quit

	case tea.KeyUp:
		if len(m.history) > 0 && m.histIdx > 0 {
			m.histIdx--
			m.input.SetValue(m.history[m.histIdx])
			m.input.CursorEnd()
		}

	case tea.KeyDown:
		if m.histIdx < len(m.history)-1 {
			m.histIdx++
			m.input.SetValue(m.history[m.histIdx])
			m.input.CursorEnd()
		} else {
			m.histIdx = len(m.history)
			m.input.SetValue("")
		}
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m *Model) handleRunningKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		if m.requestCancel != nil {
			m.requestCancel()
			m.requestCancel = nil
		}
		m.state = stateIdle
		m.input.Focus()
		m.output.WriteString("\n  ⚠️  Cancelado\n")
		m.refreshViewport()
		return m, nil
	case tea.KeyCtrlD:
		return m, tea.Quit
	}
	return m, nil
}
