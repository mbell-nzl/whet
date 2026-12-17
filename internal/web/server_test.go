package web

import (
	"context"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestServer_Start_ServesRoutesFromLocalhost(t *testing.T) {
	srv := NewServer(0, WithAutoOpen(false))
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	host, _, err := net.SplitHostPort(srv.Addr())
	require.NoError(t, err)
	assert.Equal(t, "127.0.0.1", host)

	cases := []struct {
		name           string
		path           string
		wantStatusCode int
		wantBody       string
		wantContent    string
	}{
		{
			name:           "health route",
			path:           "/healthz",
			wantStatusCode: http.StatusOK,
			wantBody:       `"status":"ok"`,
			wantContent:    "application/json",
		},
		{
			name:           "root shell",
			path:           "/",
			wantStatusCode: http.StatusOK,
			wantBody:       "The JSON API is available under",
			wantContent:    "text/html",
		},
		{
			name:           "spa fallback",
			path:           "/people/alex",
			wantStatusCode: http.StatusOK,
			wantBody:       "The JSON API is available under",
			wantContent:    "text/html",
		},
		{
			name:           "api path stays absent",
			path:           "/api/people",
			wantStatusCode: http.StatusNotFound,
			wantBody:       "not_found",
			wantContent:    "application/json",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp, body := fetchRoute(t, baseURL+tc.path)
			assert.Equal(t, tc.wantStatusCode, resp.StatusCode)
			assert.Contains(t, strings.ToLower(resp.Header.Get("Content-Type")), tc.wantContent)
			assert.Contains(t, body, tc.wantBody)
		})
	}
}

func TestServer_Start_OpensBrowserByDefault(t *testing.T) {
	opened := make(chan string, 1)
	srv := NewServer(0, WithBrowserOpener(func(url string) error {
		opened <- url
		return nil
	}))
	_, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	var openedURL string
	select {
	case openedURL = <-opened:
	case <-time.After(2 * time.Second):
		t.Fatal("browser opener was not called")
	}
	assert.Contains(t, openedURL, "http://localhost:")
	_, port, err := net.SplitHostPort(srv.Addr())
	require.NoError(t, err)
	assert.Equal(t, "http://localhost:"+port, openedURL)
}

func TestServer_Start_ShutsDownGracefully(t *testing.T) {
	srv := NewServer(0, WithAutoOpen(false))
	_, cancel, done := startTestServer(t, srv)

	cancel()
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("server did not shut down within the timeout")
	}
}

func TestServer_Start_ReturnsListenErrorWhenPortIsInUse(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = ln.Close() })

	_, port, err := net.SplitHostPort(ln.Addr().String())
	require.NoError(t, err)

	portNum, err := strconv.Atoi(port)
	require.NoError(t, err)

	srv := NewServer(portNum, WithAutoOpen(false))
	err = srv.Start(context.Background())
	require.Error(t, err)
	assert.Contains(t, strings.ToLower(err.Error()), "listen on 127.0.0.1")
}

func startTestServer(t *testing.T, srv *Server) (string, context.CancelFunc, <-chan error) {
	t.Helper()

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Start(ctx)
	}()

	require.Eventually(t, func() bool {
		if srv.Addr() == "" {
			return false
		}
		resp, err := http.Get("http://" + srv.Addr() + "/healthz")
		if err != nil {
			return false
		}
		defer func() { _ = resp.Body.Close() }()
		return resp.StatusCode == http.StatusOK
	}, 5*time.Second, 10*time.Millisecond)

	return "http://" + srv.Addr(), cancel, errCh
}

func fetchRoute(t *testing.T, url string) (*http.Response, string) {
	t.Helper()

	resp, err := http.Get(url)
	require.NoError(t, err)
	t.Cleanup(func() { _ = resp.Body.Close() })

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp, string(body)
}
