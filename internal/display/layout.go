package display

import (
	"fmt"
	"strings"
)

// TopBorder renders the top border for a box with optional ANSI-decorated
// left and right labels, measuring their visible width without counting
// escape sequences.
func (r Renderer) TopBorder(left, right string, width int) string {
	leftCorner, horizontal, rightCorner := borderRunes(r.Unicode, true)
	insideWidth := width - 2
	if insideWidth <= 0 {
		return leftCorner + rightCorner
	}

	leftLabel := borderLabel(left)
	rightLabel := borderLabel(right)
	if visibleWidth(leftLabel)+visibleWidth(rightLabel) > insideWidth {
		return leftCorner + strings.Repeat(horizontal, insideWidth) + rightCorner
	}

	fillWidth := insideWidth - visibleWidth(leftLabel) - visibleWidth(rightLabel)
	return leftCorner + leftLabel + strings.Repeat(horizontal, fillWidth) + rightLabel + rightCorner
}

// BottomBorder renders the bottom border for a box.
func (r Renderer) BottomBorder(width int) string {
	leftCorner, horizontal, rightCorner := borderRunes(r.Unicode, false)
	if width <= 2 {
		return leftCorner + rightCorner
	}

	return leftCorner + strings.Repeat(horizontal, width-2) + rightCorner
}

// ProgressBar renders a fixed-width progress bar with a value/max suffix.
func (r Renderer) ProgressBar(value, maxValue, barWidth int) string {
	filledGlyph, emptyGlyph := progressRunes(r.Unicode)
	if barWidth < 0 {
		barWidth = 0
	}
	if maxValue <= 0 {
		return strings.Repeat(emptyGlyph, barWidth) + "  0/0"
	}

	clamped := clampInt(value, 0, maxValue)
	filledWidth := clamped * barWidth / maxValue
	emptyWidth := barWidth - filledWidth

	return fmt.Sprintf(
		"%s%s  %d/%d",
		strings.Repeat(filledGlyph, filledWidth),
		strings.Repeat(emptyGlyph, emptyWidth),
		clamped,
		maxValue,
	)
}

// Truncate limits text to a maximum number of lines and appends an ellipsis when truncated.
func Truncate(text string, maxLines int) string {
	if maxLines <= 0 {
		return ""
	}

	lines := strings.Split(text, "\n")
	if len(lines) <= maxLines {
		return text
	}

	truncated := append([]string(nil), lines[:maxLines]...)
	truncated[maxLines-1] += "..."
	return strings.Join(truncated, "\n")
}

// PadRight pads or truncates plain text to the requested width. Callers
// should pad first, then colorize the resulting text.
func PadRight(value string, width int) string {
	if width <= 0 {
		return ""
	}

	runes := []rune(value)
	if len(runes) >= width {
		return string(runes[:width])
	}

	return value + strings.Repeat(" ", width-len(runes))
}

func visibleWidth(value string) int {
	width := 0
	state := ansiStateText
	pending := 0
	for _, r := range value {
		switch state {
		case ansiStateEscape:
			pending++
			if r == '[' {
				state = ansiStateCSI
				continue
			}
			width += pending
			state = ansiStateText
			pending = 0
		case ansiStateCSI:
			pending++
			if r >= 0x40 && r <= 0x7e {
				state = ansiStateText
				pending = 0
			}
			continue
		default:
			if r == '\x1b' {
				state = ansiStateEscape
				pending = 1
				continue
			}
			width++
		}
	}
	if state != ansiStateText {
		width += pending
	}
	return width
}

const (
	ansiStateText = iota
	ansiStateEscape
	ansiStateCSI
)

func borderRunes(unicode, top bool) (string, string, string) {
	if !unicode {
		return "+", "-", "+"
	}
	if top {
		return "\u256d", "\u2500", "\u256e"
	}

	return "\u2570", "\u2500", "\u256f"
}

func borderLabel(value string) string {
	if value == "" {
		return ""
	}

	return " " + value + " "
}

func progressRunes(unicode bool) (string, string) {
	if unicode {
		return "\u2588", "\u2591"
	}

	return "#", "-"
}

func clampInt(value, lower, upper int) int {
	if value < lower {
		return lower
	}
	if value > upper {
		return upper
	}

	return value
}
