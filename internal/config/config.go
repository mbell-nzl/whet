// Package config provides configuration loading and data directory initialization.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

// Config holds all whet configuration values.
type Config struct {
	DataDir       string
	MirrorDir     string
	EditorCommand string
	WebPort       int
	Color         bool
	Unicode       bool
	DateFormat    string
}

// defaultConfigTOML is the initial config.toml written to a new data directory.
// All values are commented out so the defaults apply; the user uncomments only
// what they want to change.
const defaultConfigTOML = `# whet configuration
# Edit this file to customize whet's behavior.
# Changes take effect on the next command invocation.

[storage]
# data_dir = "~/.whet"            # Where whet stores its database and config
# mirror_dir = "~/.whet/mirror"   # Where 'whet sync' writes markdown files

[editor]
# command = ""                    # Editor for meeting notes (falls back to $EDITOR, $VISUAL, vi)

[web]
# port = 4269                     # Port for the web UI server

[display]
# color = true                    # Enable colored output (also respects NO_COLOR env var)
# unicode = true                  # Use unicode symbols (false for ASCII fallback)
# date_format = "2006-01-02"      # Go time format string for date display
`

// Load reads configuration from <dataDir>/config.toml using Viper.
//
// Precedence (highest to lowest): programmatic set > env vars > config file > defaults.
//
// If dataDir is empty, it is resolved from WHET_DATA_DIR env var, then defaults
// to ~/.whet/.
func Load(dataDir string) (Config, error) {
	v := viper.New()

	resolvedDir, err := resolveDataDir(dataDir)
	if err != nil {
		return Config{}, fmt.Errorf("resolve data dir: %w", err)
	}

	setDefaults(v, resolvedDir)

	v.SetConfigName("config")
	v.SetConfigType("toml")
	v.AddConfigPath(resolvedDir)
	v.SetEnvPrefix("WHET")
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	if err := v.ReadInConfig(); err != nil {
		// It is not an error if the config file simply does not exist.
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return Config{}, fmt.Errorf("read config: %w", err)
		}
	}

	cfg := Config{
		DataDir:       resolvedDir,
		MirrorDir:     v.GetString("storage.mirror_dir"),
		EditorCommand: v.GetString("editor.command"),
		WebPort:       v.GetInt("web.port"),
		Color:         v.GetBool("display.color"),
		Unicode:       v.GetBool("display.unicode"),
		DateFormat:    v.GetString("display.date_format"),
	}

	// NO_COLOR wins over any config file or default setting.
	if os.Getenv("NO_COLOR") != "" {
		cfg.Color = false
	}

	return cfg, nil
}

// setDefaults registers default values with the given Viper instance.
func setDefaults(v *viper.Viper, dataDir string) {
	v.SetDefault("storage.mirror_dir", filepath.Join(dataDir, "mirror"))
	v.SetDefault("editor.command", "")
	v.SetDefault("web.port", 4269)
	v.SetDefault("display.color", true)
	v.SetDefault("display.unicode", true)
	v.SetDefault("display.date_format", "2006-01-02")
}

// resolveDataDir returns the absolute data directory path.
// Priority: explicit arg > WHET_DATA_DIR env var > ~/.whet.
func resolveDataDir(dataDir string) (string, error) {
	if dataDir != "" {
		return dataDir, nil
	}

	if env := os.Getenv("WHET_DATA_DIR"); env != "" {
		return env, nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("get home dir: %w", err)
	}

	return filepath.Join(home, ".whet"), nil
}

// expandTilde replaces a leading ~ with the user's home directory.
func expandTilde(path string) (string, error) {
	if !strings.HasPrefix(path, "~") {
		return path, nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("get home dir: %w", err)
	}

	return filepath.Join(home, path[1:]), nil
}

// InitDataDir creates the data directory (and any parents) if it does not
// exist, and writes a default config.toml if one is not already present.
func InitDataDir(path string) error {
	expanded, err := expandTilde(path)
	if err != nil {
		return fmt.Errorf("expand data dir path: %w", err)
	}

	if err := os.MkdirAll(expanded, 0750); err != nil {
		return fmt.Errorf("create data dir: %w", err)
	}

	cfgPath := filepath.Join(expanded, "config.toml")
	if _, err := os.Stat(cfgPath); err == nil {
		// Config file already exists; do not overwrite.
		return nil
	}

	if err := os.WriteFile(cfgPath, []byte(defaultConfigTOML), 0600); err != nil {
		return fmt.Errorf("write default config: %w", err)
	}

	return nil
}
