package ui

import (
	"fmt"
	"os"

	"github.com/charmbracelet/lipgloss"
	"golang.org/x/term"
)

const bannerWide = ` ██████╗ ██████╗ ███████╗███╗   ██╗███████╗██╗      ██████╗ ██╗    ██╗
██╔═══██╗██╔══██╗██╔════╝████╗  ██║██╔════╝██║     ██╔═══██╗██║    ██║
██║   ██║██████╔╝█████╗  ██╔██╗ ██║█████╗  ██║     ██║   ██║██║ █╗ ██║
██║   ██║██╔═══╝ ██╔══╝  ██║╚██╗██║██╔══╝  ██║     ██║   ██║██║███╗██║
╚██████╔╝██║     ███████╗██║ ╚████║██║     ███████╗╚██████╔╝╚███╔███╔╝
 ╚═════╝ ╚═╝     ╚══════╝╚═╝  ╚═══╝╚═╝     ╚══════╝ ╚═════╝  ╚══╝╚══╝`

const bannerNarrow = `  _ ___  ___ _ __  ___ _ _ | _| |_____ __ __
 / _ \ '_ \/ -_) ' \|  _| / _ \ V  V /
 \___/ .__/\___|_||_|_| |_\___/\_/\_/`

func BannerText(width int) string {
	style := lipgloss.NewStyle().Foreground(CurrentTheme.Banner)
	if width >= 72 {
		return style.Render(bannerWide)
	}
	return style.Render(bannerNarrow)
}

func PrintBanner() {
	fmt.Println(BannerText(termWidth()))
	// fmt.Println("\033[2m  agente de coding · terminal\033[0m")
	fmt.Println()
}

func termWidth() int {
	w, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return 0
	}
	return w
}

func PlainBannerText(width int) string {
	style := lipgloss.NewStyle().Foreground(CurrentTheme.Banner)
	if width >= 72 {
		return style.Render(bannerWide)
	}
	return style.Render(bannerNarrow)
}
