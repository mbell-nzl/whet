package web

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path"
	"strings"
	"sync"
	"time"
)

const (
	defaultPort    = 4269
	listenHost     = "127.0.0.1"
	browserHost    = "localhost"
	readTimeout    = 5 * time.Second
	writeTimeout   = 10 * time.Second
	idleTimeout    = 60 * time.Second
	shutdownBudget = 5 * time.Second
)

// Option configures a Server.
type Option func(*Server)

// Server owns the local HTTP listener for the web UI scaffold.
type Server struct {
	mu                  sync.RWMutex
	port                int
	addr                string
	autoOpen            bool
	browserOpener       func(string) error
	assets              http.FileSystem
	fileServer          http.Handler
	personServicer      PersonServicer
	statusServicer      StatusServicer
	noteServicer        NoteServicer
	meetingServicer     MeetingServicer
	growthServicer      GrowthServicer
	onboardingServicer  OnboardingServicer
	prepServicer        PrepServicer
	noteWriteServicer   NoteWriteServicer
	goalWriteServicer   GoalWriteServicer
	actionWriteServicer ActionWriteServicer
	growthWriteServicer GrowthWriteServicer
}

// NewServer constructs a local-only HTTP server for the web UI scaffold.
func NewServer(port int, opts ...Option) *Server {
	srv := &Server{
		port:          port,
		autoOpen:      true,
		browserOpener: openBrowser,
		assets:        Assets,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(srv)
		}
	}
	if srv.browserOpener == nil {
		srv.browserOpener = openBrowser
	}
	if srv.assets == nil {
		srv.assets = Assets
	}
	srv.fileServer = http.FileServer(srv.assets)
	return srv
}

// WithAutoOpen controls whether Start opens the default browser.
func WithAutoOpen(autoOpen bool) Option {
	return func(s *Server) {
		s.autoOpen = autoOpen
	}
}

// WithBrowserOpener replaces the browser-opening function used by Start.
func WithBrowserOpener(opener func(string) error) Option {
	return func(s *Server) {
		s.browserOpener = opener
	}
}

// WithPersonServicer injects a PersonServicer for the /api/persons endpoints.
func WithPersonServicer(p PersonServicer) Option {
	return func(s *Server) {
		s.personServicer = p
	}
}

// WithStatusServicer injects a StatusServicer for the /api/status endpoint.
func WithStatusServicer(st StatusServicer) Option {
	return func(s *Server) {
		s.statusServicer = st
	}
}

// WithNoteServicer injects a NoteServicer for the /api/persons/{id}/notes endpoint.
func WithNoteServicer(n NoteServicer) Option {
	return func(s *Server) {
		s.noteServicer = n
	}
}

// WithMeetingServicer injects a MeetingServicer for the /api/persons/{id}/meetings endpoint.
func WithMeetingServicer(m MeetingServicer) Option {
	return func(s *Server) {
		s.meetingServicer = m
	}
}

// WithGrowthServicer injects a GrowthServicer for the /api/persons/{id}/growth endpoint.
func WithGrowthServicer(g GrowthServicer) Option {
	return func(s *Server) {
		s.growthServicer = g
	}
}

// WithOnboardingServicer injects an OnboardingServicer for the /api/persons/{id}/onboarding endpoint.
func WithOnboardingServicer(o OnboardingServicer) Option {
	return func(s *Server) {
		s.onboardingServicer = o
	}
}

// WithPrepServicer injects a PrepServicer for the /api/persons/{id}/prep endpoint.
func WithPrepServicer(p PrepServicer) Option {
	return func(s *Server) {
		s.prepServicer = p
	}
}

// WithNoteWriteServicer injects a NoteWriteServicer for POST /api/persons/{id}/notes.
func WithNoteWriteServicer(n NoteWriteServicer) Option {
	return func(s *Server) {
		s.noteWriteServicer = n
	}
}

// WithGoalWriteServicer injects a GoalWriteServicer for PATCH /api/goals/{id}.
func WithGoalWriteServicer(g GoalWriteServicer) Option {
	return func(s *Server) {
		s.goalWriteServicer = g
	}
}

// WithActionWriteServicer injects an ActionWriteServicer for PATCH /api/actions/{id}.
func WithActionWriteServicer(a ActionWriteServicer) Option {
	return func(s *Server) {
		s.actionWriteServicer = a
	}
}

// WithGrowthWriteServicer injects a GrowthWriteServicer for POST /api/persons/{id}/growth/{dim_id}/assessments.
func WithGrowthWriteServicer(g GrowthWriteServicer) Option {
	return func(s *Server) {
		s.growthWriteServicer = g
	}
}

// Addr returns the last bound listener address.
func (s *Server) Addr() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.addr
}

// Start binds the local listener, serves requests, and shuts down when ctx ends.
func (s *Server) Start(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}

	listener, err := net.Listen("tcp4", s.bindAddress())
	if err != nil {
		return fmt.Errorf("listen on %s: %w", s.bindAddress(), err)
	}
	s.setAddr(listener.Addr().String())

	server := &http.Server{
		Handler:           s.handler(),
		ReadTimeout:       readTimeout,
		ReadHeaderTimeout: readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	go s.shutdownWhenCanceled(runCtx, server)
	if s.autoOpen {
		go s.open(listener.Addr().String())
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- server.Serve(listener)
	}()

	err = <-errCh
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func (s *Server) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.handleHealthz)
	if s.personServicer != nil && s.statusServicer != nil {
		registerAPIHandlers(mux, apiServices{
			people:       s.personServicer,
			status:       s.statusServicer,
			notes:        s.noteServicer,
			meetings:     s.meetingServicer,
			growth:       s.growthServicer,
			onboarding:   s.onboardingServicer,
			prep:         s.prepServicer,
			noteWrite:    s.noteWriteServicer,
			goalWrite:    s.goalWriteServicer,
			actionWrite:  s.actionWriteServicer,
			growthWrite:  s.growthWriteServicer,
			listenerAddr: s.Addr,
		})
	}
	mux.HandleFunc("/", s.handleApp)
	return mux
}

func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func (s *Server) handleApp(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeAPIError(w, http.StatusNotFound, apiErrNotFound, "not found")
		return
	}
	if r.URL.Path != "/" && s.assetExists(r.URL.Path) {
		s.fileServer.ServeHTTP(w, r)
		return
	}
	s.serveIndex(w, r)
}

func (s *Server) serveIndex(w http.ResponseWriter, r *http.Request) {
	req := r.Clone(r.Context())
	req.URL.Path = "/"
	s.fileServer.ServeHTTP(w, req)
}

func (s *Server) assetExists(requestPath string) bool {
	name := strings.TrimPrefix(path.Clean("/"+strings.TrimPrefix(requestPath, "/")), "/")
	if name == "" || name == "." {
		return false
	}

	file, err := s.assets.Open(name)
	if err != nil {
		return false
	}
	defer func() { _ = file.Close() }()

	info, err := file.Stat()
	return err == nil && !info.IsDir()
}

func (s *Server) shutdownWhenCanceled(ctx context.Context, server *http.Server) {
	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownBudget)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
}

func (s *Server) open(listenerAddr string) {
	_, port, err := net.SplitHostPort(listenerAddr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Could not open browser automatically: %v\nOpen http://localhost manually.\n", err)
		return
	}

	url := browserURL(port)
	if err := s.browserOpener(url); err != nil {
		fmt.Fprintf(os.Stderr, "Could not open browser automatically: %v\nOpen %s manually.\n", err, url)
	}
}

func (s *Server) bindAddress() string {
	return net.JoinHostPort(listenHost, fmt.Sprintf("%d", s.port))
}

func (s *Server) setAddr(addr string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.addr = addr
}

func browserURL(port string) string {
	return "http://" + browserHost + ":" + port
}
