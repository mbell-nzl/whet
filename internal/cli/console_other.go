//go:build !windows

package cli

// EnableUTF8Console is a no-op outside Windows.
func EnableUTF8Console() error {
	return nil
}
