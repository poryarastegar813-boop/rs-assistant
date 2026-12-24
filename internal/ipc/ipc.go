package ipc

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/rs-assistant/rs/internal/core"
)

// Request is a newline-delimited JSON RPC envelope over the private Unix domain socket.
type Request struct {
	Method string          `json:"method"`
	Params json.RawMessage `json:"params,omitempty"`
}

// Response is the reply envelope from the RS Unix-socket daemon.
type Response struct {
	OK    bool   `json:"ok"`
	Data  any    `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}

// Server serves RS core RPC strictly over a 0600 Unix Domain Socket (local user only).
type Server struct {
	socketPath string
	engine     *core.Engine
	ln         net.Listener
}

// NewServer creates a Unix-socket IPC server bound to socketPath.
func NewServer(socketPath string, engine *core.Engine) *Server {
	return &Server{socketPath: socketPath, engine: engine}
}

// Start listens with restrictive 0600 permissions and dispatches requests.
func (s *Server) Start(ctx context.Context) error {
	if err := os.MkdirAll(filepath.Dir(s.socketPath), 0o700); err != nil {
		return err
	}
	_ = os.Remove(s.socketPath)
	ln, err := net.Listen("unix", s.socketPath)
	if err != nil {
		return fmt.Errorf("listen unix %s: %w", s.socketPath, err)
	}
	if err := os.Chmod(s.socketPath, 0o600); err != nil {
		_ = ln.Close()
		return err
	}
	s.ln = ln

	go func() {
		<-ctx.Done()
		_ = ln.Close()
		_ = os.Remove(s.socketPath)
	}()

	for {
		conn, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		go s.handleConn(ctx, conn)
	}
}

func (s *Server) handleConn(ctx context.Context, conn net.Conn) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(90 * time.Second))

	sc := bufio.NewScanner(conn)
	sc.Buffer(make([]byte, 64*1024), 512*1024)
	if !sc.Scan() {
		return
	}
	var req Request
	if err := json.Unmarshal(sc.Bytes(), &req); err != nil {
		writeResp(conn, Response{OK: false, Error: "invalid JSON request"})
		return
	}

	switch req.Method {
	case "status":
		writeResp(conn, Response{OK: true, Data: s.engine.Status()})
	case "analyze":
		var p struct {
			Text    string `json:"text"`
			AutoRun bool   `json:"auto_run"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			writeResp(conn, Response{OK: false, Error: err.Error()})
			return
		}
		writeResp(conn, Response{OK: true, Data: s.engine.Analyze(ctx, p.Text, p.AutoRun)})
	case "execute":
		var p struct {
			PlanID   string `json:"plan_id"`
			Approved bool   `json:"approved"`
			Phrase   string `json:"phrase"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			writeResp(conn, Response{OK: false, Error: err.Error()})
			return
		}
		writeResp(conn, Response{OK: true, Data: s.engine.ExecutePlan(ctx, p.PlanID, p.Approved, p.Phrase, nil)})
	case "unload_llm":
		err := s.engine.UnloadLLM()
		writeResp(conn, Response{OK: err == nil, Error: errString(err)})
	case "verify_audit":
		n, err := s.engine.VerifyAudit()
		writeResp(conn, Response{OK: err == nil, Data: map[string]int{"verified_entries": n}, Error: errString(err)})
	default:
		writeResp(conn, Response{OK: false, Error: "unknown IPC method: " + req.Method})
	}
}

// Call sends a single RPC request to a running RS daemon over the Unix socket.
func Call(socketPath, method string, params any) (Response, error) {
	conn, err := net.DialTimeout("unix", socketPath, 2*time.Second)
	if err != nil {
		return Response{}, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(90 * time.Second))

	rawParams, _ := json.Marshal(params)
	reqBytes, _ := json.Marshal(Request{Method: method, Params: rawParams})
	if _, err := conn.Write(append(reqBytes, '\n')); err != nil {
		return Response{}, err
	}
	sc := bufio.NewScanner(conn)
	sc.Buffer(make([]byte, 64*1024), 2*1024*1024)
	if !sc.Scan() {
		return Response{}, fmt.Errorf("no response from RS daemon")
	}
	var resp Response
	if err := json.Unmarshal(sc.Bytes(), &resp); err != nil {
		return Response{}, err
	}
	return resp, nil
}

func writeResp(conn net.Conn, r Response) {
	b, _ := json.Marshal(r)
	_, _ = conn.Write(append(b, '\n'))
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
