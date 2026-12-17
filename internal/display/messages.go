package display

import (
	"fmt"
	"io"
)

// RenderSuccess writes a success confirmation with the configured symbol style.
func (r Renderer) RenderSuccess(w io.Writer, format string, args ...any) error {
	return r.renderLine(w, r.renderSuccessPrefix(), format, args...)
}

// RenderError writes a formatted error line with the configured symbol style.
func (r Renderer) RenderError(w io.Writer, format string, args ...any) error {
	return r.renderLine(w, r.renderErrorPrefix(), format, args...)
}

// RenderWarning writes a formatted warning line with the configured symbol style.
func (r Renderer) RenderWarning(w io.Writer, format string, args ...any) error {
	return r.renderLine(w, r.renderWarningPrefix(), format, args...)
}

func (r Renderer) renderLine(w io.Writer, prefix string, format string, args ...any) error {
	_, err := fmt.Fprintf(w, "%s %s\n", prefix, fmt.Sprintf(format, args...))
	return err
}

func (r Renderer) renderSuccessPrefix() string {
	return r.Colorize("completed", r.Symbol("success"))
}

func (r Renderer) renderErrorPrefix() string {
	return fmt.Sprintf("%s Error:", r.Colorize("overdue", r.Symbol("error")))
}

func (r Renderer) renderWarningPrefix() string {
	return fmt.Sprintf("%s Warning:", r.Colorize("approaching", r.Symbol("warning")))
}
