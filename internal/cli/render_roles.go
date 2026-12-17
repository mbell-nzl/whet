package cli

import (
	"fmt"
	"strings"

	"github.com/mbell-nzl/whet/internal/display"
)

func formatPersonName(renderer display.Renderer, name string) string {
	return renderer.Colorize("person-name", name)
}

func formatPersonNamePadded(renderer display.Renderer, name string, width int) string {
	clipped := clipPersonName(name, width, renderer.Unicode)
	padded := display.PadRight(clipped, width)
	if !renderer.Color {
		return padded
	}
	padding := strings.TrimPrefix(padded, clipped)
	return formatPersonName(renderer, clipped) + padding
}

func formatPersonScopedText(renderer display.Renderer, prefix string, name string, suffix string) string {
	return fmt.Sprintf("%s%s%s", prefix, formatPersonName(renderer, name), suffix)
}

func formatPersonScopedHeader(renderer display.Renderer, prefix string, name string, suffix string) string {
	return renderer.Colorize("header", prefix) + formatPersonName(renderer, name) + renderer.Colorize("header", suffix)
}

func formatPersonNameInText(renderer display.Renderer, text string, name string) string {
	if strings.TrimSpace(name) == "" {
		return text
	}
	return strings.ReplaceAll(text, name, formatPersonName(renderer, name))
}

func formatLabelToken(renderer display.Renderer, value string) string {
	return renderer.Colorize("label", "["+strings.TrimSpace(value)+"]")
}

func clipPersonName(name string, width int, unicode bool) string {
	runes := []rune(name)
	if width <= 0 || len(runes) <= width {
		if width <= 0 {
			return ""
		}
		return name
	}

	ellipsis := "..."
	ellipsisWidth := len([]rune(ellipsis))
	if unicode {
		ellipsis = "…"
		ellipsisWidth = 1
	}
	if width <= ellipsisWidth {
		return string(runes[:width])
	}
	return string(runes[:width-ellipsisWidth]) + ellipsis
}
