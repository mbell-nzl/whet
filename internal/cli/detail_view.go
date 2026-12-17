package cli

import (
	"strings"

	"github.com/mbell-nzl/whet/internal/display"
)

const ansiResetSequence = "\033[0m"

func colorizeDetailBlock(renderer display.Renderer, role string, block string) string {
	if role == "" || block == "" {
		return block
	}
	lines := strings.Split(block, "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = colorizeDetailLine(renderer, role, line)
		}
	}
	return strings.Join(lines, "\n")
}

func colorizeDetailLine(renderer display.Renderer, role string, line string) string {
	code := renderer.ColorCode(role)
	if code == "" || line == "" {
		return line
	}
	line = strings.ReplaceAll(line, ansiResetSequence, ansiResetSequence+code)
	return renderer.Colorize(role, line)
}
