package ui

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
)

type modelState int

const (
	stateIdle modelState = iota
	stateRunning
)

const (
	sidebarTotalWidth = 28
	sidebarGap        = 0
)

type AppendMsg string
type AgentDoneMsg struct{}

type Model struct {
	viewport viewport.Model
	input    textinput.Model
	sp       spinner.Model
	state    modelState

	output       *strings.Builder
	followBottom bool

	history []string
	histIdx int

	width  int
	height int

	startTime    time.Time
	sessionStart time.Time

	modelName string
	endpoint  string
	msgCount  int

	timeoutSec    int
	contextWindow int
	promptTokens  int
	evalTokens    int
	toolNames     []string
	currentDir    string

	runner   func(context.Context, string)
	runnerMu sync.Mutex
	program  *tea.Program

	requestCancel context.CancelFunc
}

func leftPanelWidth(totalWidth int) int {
	return totalWidth - sidebarTotalWidth - sidebarGap
}

func bannerHeight(lw int) int {
	lines := 3
	if lw >= 72 {
		lines += 6
	} else {
		lines += 3
	}
	return lines
}
