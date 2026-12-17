package display

const ansiReset = "\033[0m"

var colorCodes = map[string]string{
	"header":      "\033[1;37m",
	"person-name": "\033[1;36m",
	"overdue":     "\033[31m",
	"approaching": "\033[33m",
	"completed":   "\033[32m",
	"date":        "\033[2m",
	"label":       "\033[35m",
	"normal":      "",
}

// ColorCode returns the ANSI code for a semantic color role.
func (r Renderer) ColorCode(role string) string {
	if !r.Color {
		return ""
	}

	return colorCodes[role]
}

// Colorize wraps text in the ANSI color for the given role when enabled.
func (r Renderer) Colorize(role, text string) string {
	code := r.ColorCode(role)
	if code == "" {
		return text
	}

	return code + text + ansiReset
}
