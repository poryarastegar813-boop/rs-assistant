package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultInvariantsAndModelPreference(t *testing.T) {
	tmp := t.TempDir()
	cfgDir := filepath.Join(tmp, "cfg")
	dataDir := filepath.Join(tmp, "data")
	t.Setenv("XDG_CONFIG_HOME", cfgDir)
	t.Setenv("XDG_DATA_HOME", dataDir)

	cfg := Default()
	if cfg.Security.TelemetryEnabled {
		t.Fatal("telemetry must default to false")
	}
	if filepath.Base(cfg.Model.ModelPath) != DefaultModelName {
		t.Fatalf("expected default model %s, got %s", DefaultModelName, cfg.Model.ModelPath)
	}

	// Telemetry cannot be enabled even if tampered in config.
	cfg.Security.TelemetryEnabled = true
	if err := cfg.Validate(); err != nil {
		t.Fatalf("unexpected validate error: %v", err)
	}
	if cfg.Security.TelemetryEnabled {
		t.Fatal("Validate must force telemetry off")
	}

	// Atomic save & reload round-trip.
	if err := cfg.Save(); err != nil {
		t.Fatalf("save failed: %v", err)
	}
	loaded, err := Load(cfg.ConfigPath())
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if loaded.Security.SigningKeyHex == "" || len(loaded.Security.SigningKeyHex) != 64 {
		t.Fatalf("expected 64-char hex signing key, got len=%d", len(loaded.Security.SigningKeyHex))
	}
	info, err := os.Stat(cfg.ConfigPath())
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("expected config file mode 0600, got %o", info.Mode().Perm())
	}
}
