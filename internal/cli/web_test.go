package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/web"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubWebServer struct {
	startCalled bool
	port        int
	autoOpen    bool
	startErr    error
}

func (s *stubWebServer) Start(context.Context) error {
	s.startCalled = true
	return s.startErr
}

func (s *stubWebServer) Addr() string {
	return ""
}

func TestWebCmd_HelpDocumentsFlags(t *testing.T) {
	cmd := NewRootCmd()
	stdout := new(bytes.Buffer)
	stderr := new(bytes.Buffer)
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)
	cmd.SetArgs([]string{"web", "--help"})

	err := cmd.Execute()
	require.NoError(t, err)

	out := stdout.String() + stderr.String()
	assert.Contains(t, out, "whet web")
	assert.Contains(t, out, "--port")
	assert.Contains(t, out, "--no-open")
}

func TestWebCmd_RespectsConfigAndFlags(t *testing.T) {
	testCases := []struct {
		name         string
		configBody   string
		args         []string
		wantPort     int
		wantAutoOpen bool
	}{
		{
			name:         "default config",
			args:         []string{"web"},
			wantPort:     4269,
			wantAutoOpen: true,
		},
		{
			name:       "config port",
			configBody: "[web]\nport = 9999\n",
			args:       []string{"web", "--no-open"},
			wantPort:   9999,
		},
		{
			name:       "flag overrides config",
			configBody: "[web]\nport = 9999\n",
			args:       []string{"web", "--port", "4321", "--no-open"},
			wantPort:   4321,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			dir := prepareWebDataDir(t, tc.configBody)
			stub := &stubWebServer{}
			withWebServerFactory(t, func(port int, autoOpen bool, _ ...web.Option) webServer {
				stub.port = port
				stub.autoOpen = autoOpen
				return stub
			})

			cmd := NewRootCmd()
			stdout := new(bytes.Buffer)
			stderr := new(bytes.Buffer)
			cmd.SetOut(stdout)
			cmd.SetErr(stderr)
			cmd.SetArgs(append([]string{"--data-dir", dir}, tc.args...))

			err := cmd.Execute()
			require.NoError(t, err)
			assert.True(t, stub.startCalled)
			assert.Equal(t, tc.wantPort, stub.port)
			assert.Equal(t, tc.wantAutoOpen, stub.autoOpen)
			assert.Empty(t, stderr.String())
		})
	}
}

func TestWebCmd_PortCollision_ReturnsRenderedError(t *testing.T) {
	dir := prepareWebDataDir(t, "")
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = ln.Close() })

	_, portStr, err := net.SplitHostPort(ln.Addr().String())
	require.NoError(t, err)

	cmd := NewRootCmd()
	stdout := new(bytes.Buffer)
	stderr := new(bytes.Buffer)
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)
	cmd.SetArgs([]string{"--data-dir", dir, "web", "--port", strings.TrimSpace(portStr), "--no-open"})

	err = cmd.Execute()
	require.Error(t, err)
	assert.True(t, IsRenderedError(err))
	assert.Contains(t, strings.ToLower(stderr.String()), "listen on 127.0.0.1")
}

// TestWebCmd_NoSelfRecord verifies that whet web fails clearly when the DB has
// no self record (PRD-PM-012a).
func TestWebCmd_NoSelfRecord(t *testing.T) {
	dir := t.TempDir()
	// Do NOT run whet init — leave the DB uninitialized.
	cmd := NewRootCmd()
	stdout := new(bytes.Buffer)
	stderr := new(bytes.Buffer)
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)
	cmd.SetArgs([]string{"--data-dir", dir, "web", "--no-open"})

	err := cmd.Execute()
	require.Error(t, err)
	assert.True(t, IsRenderedError(err))
	errOut := stdout.String() + stderr.String()
	assert.Contains(t, strings.ToLower(errOut), "init")
}

// TestWebCmd_RealServicesWired starts the server with real services and asserts
// that the read endpoints return 200 with valid JSON.
func TestWebCmd_RealServicesWired(t *testing.T) {
	dir := prepareWebDataDir(t, "")

	// Add a non-self person so the person list is non-empty.
	addCmd := NewRootCmd()
	addCmd.SetOut(new(bytes.Buffer))
	addCmd.SetErr(new(bytes.Buffer))
	addCmd.SetArgs([]string{"--data-dir", dir, "person", "add", "--name", "Alice Tester", "--relationship", "report"})
	require.NoError(t, addCmd.Execute())

	// Find a free port.
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	require.NoError(t, err)
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()

	// Start the server in a background goroutine and cancel it after assertions.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		cmd := NewRootCmd()
		cmd.SetOut(new(bytes.Buffer))
		cmd.SetErr(new(bytes.Buffer))
		cmd.SetArgs([]string{"--data-dir", dir, "web", "--port", fmt.Sprintf("%d", port), "--no-open"})
		cmd.SetContext(ctx)
		errCh <- cmd.Execute()
	}()

	// Wait for server to be ready.
	base := fmt.Sprintf("http://127.0.0.1:%d", port)
	require.Eventually(t, func() bool {
		resp, err := http.Get(base + "/healthz")
		if err != nil {
			return false
		}
		_ = resp.Body.Close()
		return resp.StatusCode == http.StatusOK
	}, 5*time.Second, 50*time.Millisecond)

	t.Run("GET /api/persons returns 200", func(t *testing.T) {
		resp, err := http.Get(base + "/api/persons")
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Contains(t, resp.Header.Get("Content-Type"), "application/json")
		var body any
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	})

	t.Run("GET /api/status returns 200", func(t *testing.T) {
		resp, err := http.Get(base + "/api/status")
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Contains(t, resp.Header.Get("Content-Type"), "application/json")
		var body map[string]any
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
		assert.Contains(t, body, "generated_at")
	})

	t.Run("GET /api/persons/{id}/prep returns 200", func(t *testing.T) {
		// Resolve Alice's ID via the persons list.
		resp, err := http.Get(base + "/api/persons")
		require.NoError(t, err)
		var persons []map[string]any
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&persons))
		_ = resp.Body.Close()
		require.NotEmpty(t, persons)

		var aliceID string
		for _, p := range persons {
			if name, _ := p["name"].(string); name == "Alice Tester" {
				aliceID, _ = p["id"].(string)
				break
			}
		}
		require.NotEmpty(t, aliceID)

		resp2, err := http.Get(fmt.Sprintf("%s/api/persons/%s/prep", base, aliceID))
		require.NoError(t, err)
		defer func() { _ = resp2.Body.Close() }()
		assert.Equal(t, http.StatusOK, resp2.StatusCode)
		assert.Contains(t, resp2.Header.Get("Content-Type"), "application/json")
		var body map[string]any
		require.NoError(t, json.NewDecoder(resp2.Body).Decode(&body))
		assert.Contains(t, body, "person")
	})

	// Shut down the server gracefully.
	cancel()
	select {
	case <-errCh:
	case <-time.After(5 * time.Second):
		t.Fatal("server did not shut down in time")
	}
}

// TestWebCmd_RealServices_NoteRoundTrip tests that POST /notes followed by
// GET /notes reflects the new note (one round-trip write+read test).
func TestWebCmd_RealServices_NoteRoundTrip(t *testing.T) {
	dir := prepareWebDataDir(t, "")

	addCmd := NewRootCmd()
	addCmd.SetOut(new(bytes.Buffer))
	addCmd.SetErr(new(bytes.Buffer))
	addCmd.SetArgs([]string{"--data-dir", dir, "person", "add", "--name", "Bob Tester", "--relationship", "report"})
	require.NoError(t, addCmd.Execute())

	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	require.NoError(t, err)
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		cmd := NewRootCmd()
		cmd.SetOut(new(bytes.Buffer))
		cmd.SetErr(new(bytes.Buffer))
		cmd.SetArgs([]string{"--data-dir", dir, "web", "--port", fmt.Sprintf("%d", port), "--no-open"})
		cmd.SetContext(ctx)
		errCh <- cmd.Execute()
	}()

	base := fmt.Sprintf("http://127.0.0.1:%d", port)
	require.Eventually(t, func() bool {
		resp, err := http.Get(base + "/healthz")
		if err != nil {
			return false
		}
		_ = resp.Body.Close()
		return resp.StatusCode == http.StatusOK
	}, 5*time.Second, 50*time.Millisecond)

	// Resolve Bob's ID.
	resp, err := http.Get(base + "/api/persons")
	require.NoError(t, err)
	var persons []map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&persons))
	_ = resp.Body.Close()

	var bobID string
	for _, p := range persons {
		if name, _ := p["name"].(string); name == "Bob Tester" {
			bobID, _ = p["id"].(string)
			break
		}
	}
	require.NotEmpty(t, bobID)

	// POST a note for Bob (CSRF guard allows requests without Origin header).
	noteBody := `{"content":"integration test note","category":"observation","visibility":"private"}`
	postResp, err := http.Post(
		fmt.Sprintf("%s/api/persons/%s/notes", base, bobID),
		"application/json",
		strings.NewReader(noteBody),
	)
	require.NoError(t, err)
	defer func() { _ = postResp.Body.Close() }()
	assert.Equal(t, http.StatusCreated, postResp.StatusCode)

	// GET /notes and confirm the note appears.
	getResp, err := http.Get(fmt.Sprintf("%s/api/persons/%s/notes", base, bobID))
	require.NoError(t, err)
	defer func() { _ = getResp.Body.Close() }()
	assert.Equal(t, http.StatusOK, getResp.StatusCode)

	var notes []map[string]any
	require.NoError(t, json.NewDecoder(getResp.Body).Decode(&notes))
	require.Len(t, notes, 1)
	assert.Equal(t, "integration test note", notes[0]["content"])

	cancel()
	select {
	case <-errCh:
	case <-time.After(5 * time.Second):
		t.Fatal("server did not shut down in time")
	}
}

func prepareWebDataDir(t *testing.T, configBody string) string {
	t.Helper()

	dir := t.TempDir()
	initCmd := NewRootCmd()
	initCmd.SetOut(new(bytes.Buffer))
	initCmd.SetErr(new(bytes.Buffer))
	initCmd.SetArgs([]string{"--data-dir", dir, "init", "--name", "Test User"})
	require.NoError(t, initCmd.Execute())

	if strings.TrimSpace(configBody) != "" {
		err := os.WriteFile(filepath.Join(dir, "config.toml"), []byte(configBody), 0o600)
		require.NoError(t, err)
	}

	return dir
}

func withWebServerFactory(t *testing.T, factory func(int, bool, ...web.Option) webServer) {
	t.Helper()

	previous := newWebServer
	newWebServer = factory
	t.Cleanup(func() {
		newWebServer = previous
	})
}
