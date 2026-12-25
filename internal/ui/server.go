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
	"github.com/rs-assistant/rs/internal/executor"
)

//go:embed all:web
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
		}
		fileSrv.ServeHTTP(w, r)
	})

	// Core API routes (all require valid CSPRNG token).
	mux.HandleFunc("/api/status", s.auth(s.handleStatus))
	mux.HandleFunc("/api/processes", s.auth(s.handleProcesses))
	mux.HandleFunc("/api/power", s.auth(s.handlePower))
	mux.HandleFunc("/api/analyze", s.auth(s.handleAnalyze))
	mux.HandleFunc("/api/chat/stream", s.auth(s.handleChatStream))
	mux.HandleFunc("/api/execute", s.auth(s.handleExecute))
	mux.HandleFunc("/api/conversations", s.auth(s.handleConversations))
	mux.HandleFunc("/api/conversations/", s.auth(s.handleConversationByID))
	mux.HandleFunc("/api/history", s.auth(s.handleHistory))
	mux.HandleFunc("/api/snapshots", s.auth(s.handleSnapshots))
	mux.HandleFunc("/api/rollback", s.auth(s.handleRollback))
	mux.HandleFunc("/api/audit/verify", s.auth(s.handleVerifyAudit))
	mux.HandleFunc("/api/kb", s.auth(s.handleKB))
	mux.HandleFunc("/api/settings", s.auth(s.handleSettings))
	mux.HandleFunc("/api/llm/warmup", s.auth(s.handleWarmupLLM))
	mux.HandleFunc("/api/llm/unload", s.auth(s.handleUnloadLLM))
	mux.HandleFunc("/api/security/reset-lock", s.auth(s.handleResetLock))
	mux.HandleFunc("/api/security/audit", s.auth(s.handleSecurityAudit))
	mux.HandleFunc("/api/report/export", s.auth(s.handleReportExport))

	s.httpSrv = &http.Server{
		Handler:           s.securityMiddleware(mux),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      180 * time.Second, // Allow long local CPU token streams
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

// Token returns the session bearer token.
func (s *Server) Token() string { return s.token }

// Addr returns the bound loopback host:port.
func (s *Server) Addr() string { return s.addr }

func (s *Server) securityMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if host != s.addr && !strings.HasPrefix(host, "127.0.0.1:") {
			http.Error(w, "Forbidden host", http.StatusForbidden)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			if origin != "http://"+s.addr {
				http.Error(w, "Forbidden origin", http.StatusForbidden)
				return
			}
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; font-src 'self'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if !strings.HasPrefix(r.URL.Path, "/fonts/") {
			w.Header().Set("Cache-Control", "no-store")
		}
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

func (s *Server) handleProcesses(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"processes": s.engine.TopProcesses(20)})
}

func (s *Server) handlePower(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.engine.PowerThermal())
}

func (s *Server) handleAnalyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST required"})
		return
	}
	var req struct {
		ConversationID string `json:"conversation_id"`
		Text           string `json:"text"`
		AutoRun        bool   `json:"auto_run"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64*1024)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	resp := s.engine.AnalyzeStream(r.Context(), req.ConversationID, req.Text, req.AutoRun, nil)
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleChatStream(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST required"})
		return
	}
	var req struct {
		ConversationID string `json:"conversation_id"`
		Text           string `json:"text"`
		AutoRun        bool   `json:"auto_run"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64*1024)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		resp := s.engine.AnalyzeStream(r.Context(), req.ConversationID, req.Text, req.AutoRun, nil)
		writeJSON(w, http.StatusOK, resp)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	send := func(ev core.StreamEvent) {
		b, err := json.Marshal(ev)
		if err != nil {
			return
		}
		_, _ = fmt.Fprintf(w, "data: %s\n\n", b)
		flusher.Flush()
	}

	s.engine.AnalyzeStream(r.Context(), req.ConversationID, req.Text, req.AutoRun, send)
}

func (s *Server) handleConversations(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		list, err := s.engine.ListConversations(40)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"conversations": list})
	case http.MethodPost:
		var req struct {
			Title string `json:"title"`
		}
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req)
		conv, err := s.engine.CreateConversation(req.Title)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, conv)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET/POST only"})
	}
}

func (s *Server) handleConversationByID(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/conversations/")
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing conversation id"})
		return
	}
	id := parts[0]
	if r.Method == http.MethodDelete && len(parts) == 1 {
		if err := s.engine.DeleteConversation(id); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
		return
	}
	if r.Method == http.MethodGet && (len(parts) == 1 || (len(parts) == 2 && parts[1] == "messages")) {
		msgs, err := s.engine.ListMessages(id, 120)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"messages": msgs})
		return
	}
	writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "unsupported method"})
}

func (s *Server) handleExecute(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST required"})
		return
	}
	var req struct {
		PlanID       string `json:"plan_id"`
		Approved     bool   `json:"approved"`
		Phrase       string `json:"phrase"`
		OpenTerminal bool   `json:"open_terminal"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	res := s.engine.ExecutePlanWithOptions(r.Context(), req.PlanID, executor.ExecOptions{
		Approved:           req.Approved,
		ConfirmationPhrase: req.Phrase,
		OpenTerminal:       req.OpenTerminal,
	})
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

func (s *Server) handleWarmupLLM(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST required"})
		return
	}
	if err := s.engine.WarmupLLM(r.Context()); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "loaded", "llm": s.engine.LLMStatus()})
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

func (s *Server) handleSecurityAudit(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.engine.SecurityAudit())
}

func (s *Server) handleReportExport(w http.ResponseWriter, r *http.Request) {
	rep := s.engine.GenerateReport()
	if strings.EqualFold(r.URL.Query().Get("format"), "json") {
		w.Header().Set("Content-Disposition", `attachment; filename="rs-diagnostic-report.json"`)
		writeJSON(w, http.StatusOK, rep)
		return
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="rs-diagnostic-report.md"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(rep.FormatMarkdown()))
}

// LaunchAppWindow tries to open the authenticated RS GUI in a native chromeless desktop window.
func LaunchAppWindow(url string) string {
	browsers := []struct {
		bin  string
		args []string
	}{
		{"google-chrome", []string{"--app=" + url, "--new-window", "--window-size=1360,860"}},
		{"chromium", []string{"--app=" + url, "--new-window", "--window-size=1360,860"}},
		{"chromium-browser", []string{"--app=" + url, "--new-window", "--window-size=1360,860"}},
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
