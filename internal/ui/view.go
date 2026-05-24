package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

func (m *Model) refreshViewport() {
	cw := leftPanelWidth(m.width) - 2
	wrapped := lipgloss.NewStyle().Width(cw).Render(m.output.String())
	m.viewport.SetContent(wrapped)
	if m.followBottom {
		m.viewport.GotoBottom()
	}
}

func (m *Model) View() string {
	vp := m.viewport.View()

	lw := leftPanelWidth(m.width)

	spinnerLine := ""
	if m.state == stateRunning {
		elapsed := time.Since(m.startTime)
		elapsedStr := fmt.Sprintf("%.1fs", elapsed.Seconds())
		spinnerLine = "⏱ " + m.sp.View() + " " + elapsedStr + "  ·  Ctrl+C cancelar\n"
	}

	banner := BannerText(lw) + "\n"
	banner += "Escribe un mensaje o 'salir' para terminar.\n"
	banner += strings.Repeat("─", lw-4) + "\n"

	inputBorder := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(CurrentTheme.Primary).
		Padding(0, 1).
		Width(lw - 4)

	inputBox := inputBorder.Render(m.input.View())

	hint := lipgloss.NewStyle().
		Foreground(CurrentTheme.Muted).
		Italic(true).
		Width(lw).
		Render("enter: enviar · ↑↓: historial · ctrl-d: salir")

	leftPanel := lipgloss.JoinVertical(
		lipgloss.Left,
		banner,
		vp,
		spinnerLine,
		"\n",
		inputBox,
		hint,
	)

	sidebar := m.renderSidebar()

	return lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, sidebar)
}
