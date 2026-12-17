//go:build windows

package cli

import (
	"fmt"

	"golang.org/x/sys/windows"
)

const utf8CodePage = 65001

// EnableUTF8Console switches the Windows console output code page to UTF-8.
func EnableUTF8Console() error {
	if err := windows.SetConsoleOutputCP(utf8CodePage); err != nil {
		return fmt.Errorf("set console output cp 65001: %w", err)
	}
	return nil
}
