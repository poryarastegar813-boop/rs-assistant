package ipc_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/rs-assistant/rs/internal/config"
	"github.com/rs-assistant/rs/internal/core"
	"github.com/rs-assistant/rs/internal/ipc"
)

func TestUnixSocketPermissionsAndRoundTrip(t *testing.T) {
	tmp := t.TempDir()
	cfg := config.Default()
	cfg.ConfigDir = filepath.Join(tmp, "cfg")
	cfg.DataDir = filepath.Join(tmp, "data")
	cfg.SocketPath = filepath.Join(tmp, "rs.sock")
	cfg.Model.Enabled = false
	cfg.Security.AllowedRoots = []string{tmp}

	eng, err := core.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	srv := ipc.NewServer(cfg.SocketPath, eng)
	go func() { _ = srv.Start(ctx) }()

	var ready bool
	for i := 0; i < 40; i++ {
		if _, err := os.Stat(cfg.SocketPath); err == nil {
			ready = true
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if !ready {
		t.Fatal("unix socket did not start in time")
	}

	info, err := os.Stat(cfg.SocketPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("expected unix socket perm 0600, got %o", info.Mode().Perm())
	}

	resp, err := ipc.Call(cfg.SocketPath, "status", map[string]any{})
	if err != nil || !resp.OK {
		t.Fatalf("status RPC failed: ok=%v err=%v", resp.OK, err)
	}
	resp2, err := ipc.Call(cfg.SocketPath, "analyze", map[string]any{"text": "check disk space", "auto_run": false})
	if err != nil || !resp2.OK {
		t.Fatalf("analyze RPC failed: ok=%v err=%v", resp2.OK, err)
	}
}
