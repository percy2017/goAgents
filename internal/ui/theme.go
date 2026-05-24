package ui

import (
	"os"

	"github.com/charmbracelet/lipgloss"
)

type Theme struct {
	Primary lipgloss.Color
	Muted   lipgloss.Color
	Dim     lipgloss.Color
	Success lipgloss.Color
	Warning lipgloss.Color
	Error   lipgloss.Color
	Banner  lipgloss.Color
}

var CurrentTheme = Theme{
	Primary: lipgloss.Color("63"),
	Muted:   lipgloss.Color("240"),
	Dim:     lipgloss.Color("251"),
	Success: lipgloss.Color("46"),
	Warning: lipgloss.Color("208"),
	Error:   lipgloss.Color("196"),
	Banner:  lipgloss.Color("63"),
}

func LoadTheme() Theme {
	t := CurrentTheme
	if v := os.Getenv("THEME_PRIMARY"); v != "" {
		t.Primary = lipgloss.Color(v)
	}
	if v := os.Getenv("THEME_MUTED"); v != "" {
		t.Muted = lipgloss.Color(v)
	}
	if v := os.Getenv("THEME_DIM"); v != "" {
		t.Dim = lipgloss.Color(v)
	}
	if v := os.Getenv("THEME_SUCCESS"); v != "" {
		t.Success = lipgloss.Color(v)
	}
	if v := os.Getenv("THEME_WARNING"); v != "" {
		t.Warning = lipgloss.Color(v)
	}
	if v := os.Getenv("THEME_ERROR"); v != "" {
		t.Error = lipgloss.Color(v)
	}
	if v := os.Getenv("THEME_BANNER"); v != "" {
		t.Banner = lipgloss.Color(v)
	}
	return t
}

func init() {
	// inicial con defaults, se sobreescribe en main.go tras godotenv.Load()
}
