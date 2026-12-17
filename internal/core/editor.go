package core

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

// ResolveEditorCommand picks the editor command using config, then EDITOR,
// then VISUAL, then vi.
func ResolveEditorCommand(configured string, getenv func(string) string) string {
	if trimmed := strings.TrimSpace(configured); trimmed != "" {
		return trimmed
	}
	if getenv != nil {
		if trimmed := strings.TrimSpace(getenv("EDITOR")); trimmed != "" {
			return trimmed
		}
		if trimmed := strings.TrimSpace(getenv("VISUAL")); trimmed != "" {
			return trimmed
		}
	}
	return "vi"
}

// OpenEditor runs the resolved editor command against the given draft path.
func OpenEditor(
	ctx context.Context,
	editorCommand string,
	draftPath string,
	stdin io.Reader,
	stdout io.Writer,
	stderr io.Writer,
) error {
	parts, err := splitCommandLine(editorCommand)
	if err != nil {
		return fmt.Errorf("open editor: %w", err)
	}
	if len(parts) == 0 {
		return fmt.Errorf("open editor: set editor.command or $EDITOR to a valid editor")
	}

	cmd := exec.CommandContext(ctx, parts[0], append(parts[1:], draftPath)...)
	cmd.Stdin = stdin
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	if err := cmd.Run(); err != nil {
		if isEditorNotFound(err) {
			return fmt.Errorf(
				"open editor: %q was not found; set editor.command or $EDITOR to a valid editor",
				parts[0],
			)
		}
		return fmt.Errorf("open editor: %w", err)
	}
	return nil
}

func splitCommandLine(command string) ([]string, error) {
	trimmed := strings.TrimSpace(command)
	if trimmed == "" {
		return nil, nil
	}

	var (
		args    []string
		current strings.Builder
		quote   rune
	)

	flush := func() {
		if current.Len() == 0 {
			return
		}
		args = append(args, current.String())
		current.Reset()
	}

	for _, r := range trimmed {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
				continue
			}
			current.WriteRune(r)
		case r == '\'' || r == '"':
			quote = r
		case r == ' ' || r == '\t' || r == '\n' || r == '\r':
			flush()
		default:
			current.WriteRune(r)
		}
	}

	if quote != 0 {
		return nil, fmt.Errorf("unterminated quote in editor command")
	}

	flush()
	return args, nil
}

func isEditorNotFound(err error) bool {
	if execErr, ok := err.(*exec.Error); ok {
		return execErr.Err == exec.ErrNotFound
	}
	return err == exec.ErrNotFound
}
