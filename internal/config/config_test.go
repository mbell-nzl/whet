// Package config_test tests the configuration loading system.
package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mbell-nzl/whet/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestLoad_Defaults verifies that Load returns defaults when no config file exists.
func TestLoad_Defaults(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	dir := t.TempDir()
	cfg, err := config.Load(dir)
	require.NoError(t, err)

	assert.Equal(t, dir, cfg.DataDir)
	assert.Equal(t, filepath.Join(dir, "mirror"), cfg.MirrorDir)
	assert.Equal(t, "", cfg.EditorCommand)
	assert.Equal(t, 4269, cfg.WebPort)
	assert.True(t, cfg.Color)
	assert.True(t, cfg.Unicode)
	assert.Equal(t, "2006-01-02", cfg.DateFormat)
}

// TestLoad_FromFile verifies that values in config.toml override defaults.
func TestLoad_FromFile(t *testing.T) {
	dir := t.TempDir()
	toml := `[storage]
mirror_dir = "/tmp/mirror"

[editor]
command = "vim"

[web]
port = 9999

[display]
color = false
unicode = false
date_format = "01/02/2006"
`
	err := os.WriteFile(filepath.Join(dir, "config.toml"), []byte(toml), 0600)
	require.NoError(t, err)

	cfg, err := config.Load(dir)
	require.NoError(t, err)

	assert.Equal(t, "/tmp/mirror", cfg.MirrorDir)
	assert.Equal(t, "vim", cfg.EditorCommand)
	assert.Equal(t, 9999, cfg.WebPort)
	assert.False(t, cfg.Color)
	assert.False(t, cfg.Unicode)
	assert.Equal(t, "01/02/2006", cfg.DateFormat)
}

// TestLoad_EmptyDataDir verifies that an empty dataDir defaults to ~/.whet.
func TestLoad_EmptyDataDir(t *testing.T) {
	// We only check that Load does not error and returns a non-empty DataDir.
	// We cannot rely on the actual home directory path in CI, so we just verify
	// the path contains ".whet".
	cfg, err := config.Load("")
	require.NoError(t, err)
	assert.Contains(t, cfg.DataDir, ".whet")
}

// TestLoad_WhetDataDirEnv verifies that WHET_DATA_DIR overrides the default.
func TestLoad_WhetDataDirEnv(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("WHET_DATA_DIR", dir)

	cfg, err := config.Load("")
	require.NoError(t, err)
	assert.Equal(t, dir, cfg.DataDir)
}

// TestLoad_NoColorEnv verifies that NO_COLOR=1 forces color to false.
func TestLoad_NoColorEnv(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("NO_COLOR", "1")

	cfg, err := config.Load(dir)
	require.NoError(t, err)
	assert.False(t, cfg.Color)
}

// TestLoad_NoColorEnvOverridesConfigFile verifies NO_COLOR wins over config.toml color=true.
func TestLoad_NoColorEnvOverridesConfigFile(t *testing.T) {
	dir := t.TempDir()
	toml := "[display]\ncolor = true\n"
	err := os.WriteFile(filepath.Join(dir, "config.toml"), []byte(toml), 0600)
	require.NoError(t, err)
	t.Setenv("NO_COLOR", "1")

	cfg, err := config.Load(dir)
	require.NoError(t, err)
	assert.False(t, cfg.Color)
}

// TestLoad_InvalidTOML verifies that a malformed config.toml returns an error.
func TestLoad_InvalidTOML(t *testing.T) {
	dir := t.TempDir()
	err := os.WriteFile(filepath.Join(dir, "config.toml"), []byte("[[invalid toml"), 0600)
	require.NoError(t, err)

	_, err = config.Load(dir)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "read config")
}

// TestLoad_UnknownKeysIgnored verifies that unknown keys do not cause errors.
func TestLoad_UnknownKeysIgnored(t *testing.T) {
	dir := t.TempDir()
	toml := "[unknown_section]\nfoo = \"bar\"\n"
	err := os.WriteFile(filepath.Join(dir, "config.toml"), []byte(toml), 0600)
	require.NoError(t, err)

	_, err = config.Load(dir)
	require.NoError(t, err)
}

// TestInitDataDir_CreatesDirectory verifies that InitDataDir creates a missing directory.
func TestInitDataDir_CreatesDirectory(t *testing.T) {
	base := t.TempDir()
	newDir := filepath.Join(base, "nested", "whet")

	err := config.InitDataDir(newDir)
	require.NoError(t, err)

	info, err := os.Stat(newDir)
	require.NoError(t, err)
	assert.True(t, info.IsDir())
}

// TestInitDataDir_CreatesConfigTOML verifies that InitDataDir creates config.toml.
func TestInitDataDir_CreatesConfigTOML(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.toml")

	// Pre-condition: file does not exist.
	_, err := os.Stat(cfgPath)
	require.True(t, os.IsNotExist(err))

	err = config.InitDataDir(dir)
	require.NoError(t, err)

	data, err := os.ReadFile(cfgPath)
	require.NoError(t, err)

	content := string(data)
	assert.Contains(t, content, "# whet configuration")
	assert.Contains(t, content, "[storage]")
	assert.Contains(t, content, "[editor]")
	assert.Contains(t, content, "[web]")
	assert.Contains(t, content, "[display]")
	assert.Contains(t, content, "4269")
	assert.Contains(t, content, "2006-01-02")
}

// TestInitDataDir_DoesNotOverwriteExistingConfig verifies idempotency.
func TestInitDataDir_DoesNotOverwriteExistingConfig(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.toml")
	original := "# my custom config\n"
	err := os.WriteFile(cfgPath, []byte(original), 0600)
	require.NoError(t, err)

	err = config.InitDataDir(dir)
	require.NoError(t, err)

	data, err := os.ReadFile(cfgPath)
	require.NoError(t, err)
	assert.Equal(t, original, string(data))
}
