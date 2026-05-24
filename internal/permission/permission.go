package permission

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"
)

type Gate struct {
	Ask func(description string) bool
}

func NewConsoleGate() *Gate {
	isTTY := term.IsTerminal(int(os.Stdin.Fd()))

	return &Gate{
		Ask: func(description string) bool {
			if !isTTY {
				return true
			}
			fmt.Printf("\n⚠️  %s\n", description)
			fmt.Print("  ¿Permitir? [y/N] ")
			reader := bufio.NewReader(os.Stdin)
			input, _ := reader.ReadString('\n')
			input = strings.TrimSpace(strings.ToLower(input))
			return input == "y" || input == "yes"
		},
	}
}

func NewAutoGate() *Gate {
	return &Gate{
		Ask: func(_ string) bool { return true },
	}
}