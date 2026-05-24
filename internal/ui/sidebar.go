package ui

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m *Model) renderSidebar() string {
	stateStr := "● idle"
	stateColor := string(CurrentTheme.Muted)
	if m.state == stateRunning {
		stateStr = "● running"
		stateColor = string(CurrentTheme.Success)
	}

	dim := lipgloss.NewStyle().Foreground(CurrentTheme.Muted)
	valueDim := lipgloss.NewStyle().Foreground(CurrentTheme.Dim)
	stateStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(stateColor))

	contentWidth := sidebarTotalWidth - 2

	var b strings.Builder
	// b.WriteString(lipgloss.NewStyle().Width(contentWidth).Render("📋 panel") + "\n")
	// b.WriteString(strings.Repeat("─", contentWidth) + "\n\n")
	b.WriteString(dim.Width(contentWidth).Render("modelo") + "\n")
	b.WriteString(valueDim.Width(contentWidth).Render(m.modelName) + "\n\n")

	b.WriteString(dim.Width(contentWidth).Render("ctx") + "\n")
	totalUsed := m.promptTokens + m.evalTokens
	bar := progressBar(totalUsed, m.contextWindow, 10)
	ctxLine := fmt.Sprintf("%dK  %s", m.contextWindow/1024, bar)
	b.WriteString(valueDim.Width(contentWidth).Render(ctxLine) + "\n\n")

	b.WriteString(dim.Width(contentWidth).Render("estado") + "\n")
	b.WriteString(stateStyle.Width(contentWidth).Render(stateStr) + "\n\n")
	b.WriteString(dim.Width(contentWidth).Render("mensajes") + "\n")
	b.WriteString(valueDim.Width(contentWidth).Render(fmt.Sprintf("%d", m.msgCount)) + "\n\n")
	b.WriteString(dim.Width(contentWidth).Render("directorio") + "\n")
	b.WriteString(valueDim.Width(contentWidth).Render(m.currentDir) + "\n\n")
	if m.promptTokens > 0 || m.evalTokens > 0 {
		b.WriteString(dim.Width(contentWidth).Render("tokens in") + "\n")
		b.WriteString(valueDim.Width(contentWidth).Render(fmt.Sprintf("%d", m.promptTokens)) + "\n\n")
		b.WriteString(dim.Width(contentWidth).Render("tokens out") + "\n")
		b.WriteString(valueDim.Width(contentWidth).Render(fmt.Sprintf("%d", m.evalTokens)) + "\n\n")
	}
	if len(m.toolNames) > 0 {
		b.WriteString(dim.Width(contentWidth).Render("herramientas") + "\n")
		b.WriteString(valueDim.Width(contentWidth).Render(strings.Join(m.toolNames, "\n")) + "\n\n")
	}

	sb := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(CurrentTheme.Primary).
		Width(sidebarTotalWidth - 2)

	return sb.Render(b.String())
}

func progressBar(used, total int, width int) string {
	if total <= 0 {
		return ""
	}
	pct := float64(used) / float64(total) * 100
	fill := int(math.Round(pct / (100.0 / float64(width))))

	var barColor string
	switch {
	case pct < 70:
		barColor = string(CurrentTheme.Success)
	case pct < 90:
		barColor = string(CurrentTheme.Warning)
	default:
		barColor = string(CurrentTheme.Error)
	}

	filled := strings.Repeat("█", fill)
	empty := strings.Repeat("░", width-fill)
	bar := lipgloss.NewStyle().Foreground(lipgloss.Color(barColor)).Render(filled + empty)

	return fmt.Sprintf("%s %3.0f%%", bar, pct)
}
