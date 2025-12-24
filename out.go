package storyline

import (
	"os"

	"golang.org/x/term"
)

// Out returns a Protocol that targets os.Stdout and auto-detects TTY rendering.
func Out() Protocol {
	if term.IsTerminal(int(os.Stdout.Fd())) {
		return NewRenderer(os.Stdout)
	}
	return NewEncoder(os.Stdout)
}
