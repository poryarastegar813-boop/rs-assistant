package ui

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os/exec"
	"strings"
	"time"

	"github.com/rs-assistant/rs/internal/config"
	"github.com/rs-assistant/rs/internal/core"
)

//go:embed web/*
var webAssets embed.FS

// Server serves the embedded RTL/LTR RS Desktop GUI strictly on loopback with CSPRNG token auth.
type Server struct {
	engine   *core.Engine
	token    string
	addr     string
	listener net.Listener
	httpSrv  *http.Server
}

// NewServer prepares the embedded local GUI server.
func NewServer(engine *core.Engine) (*Server, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return nil, err
	}
	return &Server{
		engine: engine,
		token:  hex.EncodeToString(buf),
	}, nil
}

// Start binds an ephemeral loopback port (or configured port) and starts serving.
func (s *Server) Start(ctx context.Context, port int) (string, error) {
	bindAddr := fmt.Sprintf("127.0.0.1:%d", port)
	ln, err := net.Listen("tcp", bindAddr)
	if err != nil {
		return "", err
	}
	s.listener = ln
	s.addr = ln.Addr().String()

	sub, err := fs.Sub(webAssets, "web")
	if err != nil {
		_ = ln.Close()
		return "", err
	}
	fileSrv := http.FileServer(http.FS(sub))

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			// Accept bootstrap token via query param once and store in SameSite=Strict HttpOnly cookie.
			qTok := r.URL.Query().Get("token")
			if subtle.ConstantTimeCompare([]byte(qTok), []byte(s.token)) == 1 {
				http.SetCookie(w, &http.Cookie{
					Name:     "rs_session",
					Value:    s.token,
					Path:     "/",
					HttpOnly: true,
					SameSite: http.SameSiteStrictMode,
				})
				http.Redirect(w, r, "/", http.StatusSeeOther)
				return
			}
			// Inject token meta? No — serve cleanly using cookie auth so scripts stay 100% static CSP.
		}
		fileSrv.ServeHTTP(w, r)
	})

	// API routes (all require valid CSPRNG session token via Cookie or X-RS-Token header).
	mux.HandleFunc("/api/status", s.auth(s.handleStatus))
	mux.HandleFunc("/api/analyze", s.auth(s.handleAnalyze))
	mux.HandleFunc("/api/execute", s.auth(s.handleExecute))
	mux.HandleFunc("/api/history", s.auth(s.handleHistory))
	mux.HandleFunc("/api/snapshots", s.auth(s.handleSnapshots))
	mux.HandleFunc("/api/rollback", s.auth(s.handleRollback))
	mux.HandleFunc("/api/audit/verify", s.auth(s.handleVerifyAudit))
	mux.HandleFunc("/api/kb", s.auth(s.handleKB))
	mux.HandleFunc("/api/settings", s.auth(s.handleSettings))
	mux.HandleFunc("/api/llm/unload", s.auth(s.handleUnloadLLM))
	mux.HandleFunc("/api/security/reset-lock", s.auth(s.handleResetLock))

	s.httpSrv = &http.Server{
		Handler:           s.securityMiddleware(mux),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      90 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = s.httpSrv.Shutdown(shutCtx)
	}()

	go func() {
		_ = s.httpSrv.Serve(ln)
	}()

	return s.BootstrapURL(), nil
}

// BootstrapURL returns the authenticated one-time launch URL for the local GUI window.
func (s *Server) BootstrapURL() string {
	return fmt.Sprintf("http://%s/?token=%s", s.addr, s.token)
}

// Token returns the session bearer token (used by automated tests and CLI launcher).
func (s *Server) Token() string { return s.token }

// Addr returns the bound loopback host:port.
func (s *Server) Addr() string { return s.addr }

func (s *Server) securityMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Prevent DNS rebinding: only accept loopback Host matching our exact listener.
		host := r.Host
		if host != s.addr && !strings.HasPrefix(host, "127.0.0.1:") {
			http.Error(w, "Forbidden host", http.StatusForbidden)
			return
		}
		// Prevent CSRF from external browser tabs.
		if origin := r.Header.Get("Origin"); origin != "" {
			if origin != "http://"+s.addr {
				http.Error(w, "Forbidden origin", http.StatusForbidden)
				return
			}
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		candidate := r.Header.Get("X-RS-Token")
		if candidate == "" {
			if c, err := r.Cookie("rs_session"); err == nil {
				candidate = c.Value
			}
		}
		if subtle.ConstantTimeCompare([]byte(candidate), []byte(s.token)) != 1 {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized: open RS via bootstrap URL"})
			return
		}
		next(w, r)
	}
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.engine.Status())
}

func (s *Server) handleAnalyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST required"})
		return
	}
	var req struct {
		Text    string `json:"text"`
		AutoRun bool   `json:"auto_run"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64*1024)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	resp := s.engine.Analyze(r.Context(), req.Text, req.AutoRun)
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleExecute(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST required"})
		return
	}
	var req struct {
		PlanID   string `json:"plan_id"`
		Approved bool   `json:"approved"`
		Phrase   string `json:"phrase"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	res := s.engine.ExecutePlan(r.Context(), req.PlanID, req.Approved, req.Phrase, nil)
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	events, err := s.engine.History(80, q)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": events})
}

func (s *Server) handleSnapshots(w http.ResponseWriter, r *http.Request) {
	snaps, err := s.engine.Snapshots(30)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"snapshots": snaps})
}

func (s *Server) handleRollback(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST required"})
		return
	}
	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8*1024)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	msg, err := s.engine.Rollback(req.ID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": msg})
}

func (s *Server) handleVerifyAudit(w http.ResponseWriter, r *http.Request) {
	n, err := s.engine.VerifyAudit()
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"valid": false, "verified_entries": n, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"valid": true, "verified_entries": n})
}

func (s *Server) handleKB(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	writeJSON(w, http.StatusOK, s.engine.KnowledgeBase().Search(q))
}

func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		cfg := s.engine.Config()
		// Never leak signing key to browser UI!
		cfg.Security.SigningKeyHex = "[REDACTED]"
		writeJSON(w, http.StatusOK, cfg)
	case http.MethodPost:
		var incoming config.Config
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32*1024)).Decode(&incoming); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		cur := s.engine.Config()
		incoming.Security.SigningKeyHex = cur.Security.SigningKeyHex
		incoming.Security.TelemetryEnabled = false
		if err := s.engine.UpdateConfig(incoming); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "saved"})
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET/POST only"})
	}
}

func (s *Server) handleUnloadLLM(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST required"})
		return
	}
	if err := s.engine.UnloadLLM(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "unloaded", "llm": s.engine.LLMStatus()})
}

func (s *Server) handleResetLock(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST required"})
		return
	}
	s.engine.ResetSecurityLock()
	writeJSON(w, http.StatusOK, map[string]string{"status": "unlocked"})
}

// LaunchAppWindow tries to open the authenticated RS GUI in a native chromeless desktop window.
func LaunchAppWindow(url string) string {
	browsers := []struct {
		bin  string
		args []string
	}{
		{"google-chrome", []string{"--app=" + url, "--new-window", "--window-size=1280,820"}},
		{"chromium", []string{"--app=" + url, "--new-window", "--window-size=1280,820"}},
		{"chromium-browser", []string{"--app=" + url, "--new-window", "--window-size=1280,820"}},
		{"xdg-open", []string{url}},
	}
	for _, b := range browsers {
		if path, err := exec.LookPath(b.bin); err == nil {
			cmd := exec.Command(path, b.args...)
			if err := cmd.Start(); err == nil {
				return b.bin
			}
		}
	}
	return ""
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
