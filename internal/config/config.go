package config

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// Version is the semantic version of RS.
const Version = "0.4.0"

// SecurityProfile controls non-overrideable operational boundaries.
type SecurityProfile string

const (
	ProfileStrict   SecurityProfile = "strict"
	ProfileBalanced SecurityProfile = "balanced"
	ProfileParanoid SecurityProfile = "paranoid"
)

// ModelConfig governs local, offline LLM inference via llama-server.
type ModelConfig struct {
	Enabled         bool   `json:"enabled"`
	LlamaServerPath string `json:"llama_server_path"`
	ModelPath       string `json:"model_path"`
	ModelSHA256     string `json:"model_sha256"`
	RequireSHA256   bool   `json:"require_sha256"`
	ContextSize     int    `json:"context_size"`
	Threads         int    `json:"threads"`
	MaxTokens       int    `json:"max_tokens"`
	IdleTimeoutSec  int    `json:"idle_timeout_sec"`
	UseQuantizedKV  bool   `json:"use_quantized_kv"`
	RequestTimeout  int    `json:"request_timeout_sec"`
}

// SecurityConfig defines practical runtime limits and execution preferences.
type SecurityConfig struct {
	Profile                 SecurityProfile `json:"profile"`
	AllowPrivilegeAction    bool            `json:"allow_privilege_action"`
	OpenTerminalOnApprove   bool            `json:"open_terminal_on_approve"`
	RequirePhraseHighRisk   bool            `json:"require_phrase_high_risk"`
	AllowedRoots            []string        `json:"allowed_roots"`
	CommandTimeoutSec       int             `json:"command_timeout_sec"`
	MaxOutputBytes          int             `json:"max_output_bytes"`
	ApprovalTTLSec          int             `json:"approval_ttl_sec"`
	MaxInjectionsBeforeLock int             `json:"max_injections_before_lock"`
	TelemetryEnabled        bool            `json:"telemetry_enabled"` // MUST always remain false
	OfflineOnly             bool            `json:"offline_only"`
	RedactSecrets           bool            `json:"redact_secrets"`
	SigningKeyHex           string          `json:"signing_key_hex"`
}

// Config is the root configuration persisted at ~/.config/rs/config.json.
type Config struct {
	Language      string         `json:"language"` // "auto" | "fa" | "en"
	DistroOverride string        `json:"distro_override"`
	DataDir       string         `json:"data_dir"`
	ConfigDir     string         `json:"config_dir"`
	SocketPath    string         `json:"socket_path"`
	FastPathMinConf float64      `json:"fast_path_min_conf"`
	Model         ModelConfig    `json:"model"`
	Security      SecurityConfig `json:"security"`
}

// DefaultDirs computes XDG-compliant private directories for RS.
func DefaultDirs() (configDir, dataDir, runtimeDir string) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		home = filepath.Join(os.TempDir(), "rs-user")
	}
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		configDir = filepath.Join(xdg, "rs")
	} else {
		configDir = filepath.Join(home, ".config", "rs")
	}
	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		dataDir = filepath.Join(xdg, "rs")
	} else {
		dataDir = filepath.Join(home, ".local", "share", "rs")
	}
	if xdg := os.Getenv("XDG_RUNTIME_DIR"); xdg != "" {
		runtimeDir = filepath.Join(xdg, "rs")
	} else {
		runtimeDir = filepath.Join(dataDir, "run")
	}
	return configDir, dataDir, runtimeDir
}

// Default returns a hardened offline-first configuration suitable for low-end CPUs.
func Default() *Config {
	cfgDir, dataDir, runDir := DefaultDirs()
	home, _ := os.UserHomeDir()
	allowedRoots := []string{}
	if home != "" {
		allowedRoots = append(allowedRoots, home)
	}
	allowedRoots = append(allowedRoots, "/tmp")
	if fi, err := os.Stat("/mnt"); err == nil && fi.IsDir() {
		allowedRoots = append(allowedRoots, "/mnt")
	}

	threads := runtime.NumCPU() / 2
	if threads < 2 {
		threads = 1
	}
	if threads > 4 {
		threads = 4
	}

	return &Config{
		Language:        "auto",
		DataDir:         dataDir,
		ConfigDir:       cfgDir,
		SocketPath:      filepath.Join(runDir, "rs.sock"),
		FastPathMinConf: 0.78,
		Model: ModelConfig{
			Enabled:         true,
			LlamaServerPath: findDefaultLlamaServer(dataDir),
			ModelPath:       findDefaultModel(dataDir),
			RequireSHA256:   false,
			ContextSize:     2048,
			Threads:         threads,
			MaxTokens:       256,
			IdleTimeoutSec:  120,
			UseQuantizedKV:  true,
			RequestTimeout:  60,
		},
		Security: SecurityConfig{
			Profile:                 ProfileBalanced,
			AllowPrivilegeAction:    true,  // Enabled so approved commands actually execute in terminal
			OpenTerminalOnApprove:   true,  // Open compact real terminal window on GUI approval
			RequirePhraseHighRisk:   false, // Practical 1-click confirmation by default (ON in paranoid mode)
			AllowedRoots:            allowedRoots,
			CommandTimeoutSec:       60,
			MaxOutputBytes:          256 * 1024, // 256 KiB cap prevents DoS
			ApprovalTTLSec:          300,        // 5 minutes
			MaxInjectionsBeforeLock: 3,
			TelemetryEnabled:        false, // Hard-coded off
			OfflineOnly:             true,
			RedactSecrets:           true,
		},
	}
}

func findDefaultLlamaServer(dataDir string) string {
	candidates := []string{
		filepath.Join(dataDir, "bin", "llama-server"),
		"/usr/lib/rs/llama-server",
		"/usr/local/bin/llama-server",
	}
	if exe, err := os.Executable(); err == nil {
		candidates = append([]string{filepath.Join(filepath.Dir(exe), "llama-server")}, candidates...)
	}
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c
		}
	}
	return filepath.Join(dataDir, "bin", "llama-server")
}

// DefaultModelName is the empirically recommended Apache-2.0 multilingual GGUF model (see docs/BENCHMARKS.md).
const DefaultModelName = "Qwen3.5-0.8B-Q4_K_M.gguf"

func findDefaultModel(dataDir string) string {
	modelDir := filepath.Join(dataDir, "models")
	preferred := []string{
		DefaultModelName,
		"Qwen3-0.6B-Q4_K_M.gguf",
		"qwen2.5-0.5b-instruct-q4_k_m.gguf",
	}
	for _, name := range preferred {
		candidate := filepath.Join(modelDir, name)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate
		}
	}
	if entries, err := os.ReadDir(modelDir); err == nil {
		for _, e := range entries {
			if !e.IsDir() && filepath.Ext(e.Name()) == ".gguf" {
				return filepath.Join(modelDir, e.Name())
			}
		}
	}
	return filepath.Join(modelDir, DefaultModelName)
}

// ConfigPath returns the canonical path to config.json.
func (c *Config) ConfigPath() string {
	return filepath.Join(c.ConfigDir, "config.json")
}

// DBPath returns the SQLite database path.
func (c *Config) DBPath() string {
	return filepath.Join(c.DataDir, "rs.db")
}

// SnapshotDir returns the directory used for file rollback backups.
func (c *Config) SnapshotDir() string {
	return filepath.Join(c.DataDir, "snapshots")
}

// EnsureDirs creates private RS directories with 0700 permissions.
func (c *Config) EnsureDirs() error {
	dirs := []string{
		c.ConfigDir,
		filepath.Join(c.ConfigDir, "distros"),
		c.DataDir,
		filepath.Join(c.DataDir, "models"),
		filepath.Join(c.DataDir, "bin"),
		c.SnapshotDir(),
		filepath.Dir(c.SocketPath),
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return fmt.Errorf("create dir %s: %w", d, err)
		}
		_ = os.Chmod(d, 0o700)
	}
	return nil
}

// EnsureSigningKey guarantees a CSPRNG 256-bit HMAC signing key exists.
func (c *Config) EnsureSigningKey() error {
	if len(c.Security.SigningKeyHex) == 64 {
		if _, err := hex.DecodeString(c.Security.SigningKeyHex); err == nil {
			return nil
		}
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Errorf("generate signing key: %w", err)
	}
	c.Security.SigningKeyHex = hex.EncodeToString(buf)
	return nil
}

// SigningKeyBytes returns the raw 32-byte HMAC key.
func (c *Config) SigningKeyBytes() ([]byte, error) {
	if err := c.EnsureSigningKey(); err != nil {
		return nil, err
	}
	return hex.DecodeString(c.Security.SigningKeyHex)
}

// Validate enforces non-negotiable configuration invariants.
func (c *Config) Validate() error {
	// Telemetry can never be turned on.
	c.Security.TelemetryEnabled = false
	if c.Model.ContextSize < 256 || c.Model.ContextSize > 8192 {
		c.Model.ContextSize = 2048
	}
	if c.Model.Threads < 1 || c.Model.Threads > 64 {
		c.Model.Threads = 2
	}
	if c.Model.MaxTokens < 32 || c.Model.MaxTokens > 1024 {
		c.Model.MaxTokens = 256
	}
	if c.Model.IdleTimeoutSec < 10 || c.Model.IdleTimeoutSec > 3600 {
		c.Model.IdleTimeoutSec = 120
	}
	if c.Security.CommandTimeoutSec < 1 || c.Security.CommandTimeoutSec > 300 {
		c.Security.CommandTimeoutSec = 30
	}
	if c.Security.MaxOutputBytes < 4096 || c.Security.MaxOutputBytes > 4*1024*1024 {
		c.Security.MaxOutputBytes = 256 * 1024
	}
	if c.Security.ApprovalTTLSec < 30 || c.Security.ApprovalTTLSec > 900 {
		c.Security.ApprovalTTLSec = 300
	}
	if c.FastPathMinConf < 0.5 || c.FastPathMinConf > 0.99 {
		c.FastPathMinConf = 0.78
	}
	switch c.Security.Profile {
	case ProfileStrict, ProfileBalanced, ProfileParanoid:
	default:
		return fmt.Errorf("invalid security profile: %q", c.Security.Profile)
	}
	return nil
}

// Load reads config from disk or initializes a secure default configuration.
func Load(overridePath string) (*Config, error) {
	cfg := Default()
	path := cfg.ConfigPath()
	if overridePath != "" {
		path = overridePath
		cfg.ConfigDir = filepath.Dir(path)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			if err := cfg.EnsureDirs(); err != nil {
				return nil, err
			}
			if err := cfg.EnsureSigningKey(); err != nil {
				return nil, err
			}
			_ = cfg.Save()
			return cfg, nil
		}
		return nil, fmt.Errorf("read config: %w", err)
	}

	if err := json.Unmarshal(raw, cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if err := cfg.EnsureDirs(); err != nil {
		return nil, err
	}
	if err := cfg.EnsureSigningKey(); err != nil {
		return nil, err
	}
	// Auto-heal stale paths after upgrades or newly downloaded models.
	if _, serr := os.Stat(cfg.Model.ModelPath); serr != nil {
		if found := findDefaultModel(cfg.DataDir); found != "" {
			if _, ferr := os.Stat(found); ferr == nil {
				cfg.Model.ModelPath = found
			}
		}
	}
	if _, serr := os.Stat(cfg.Model.LlamaServerPath); serr != nil {
		if found := findDefaultLlamaServer(cfg.DataDir); found != "" {
			if _, ferr := os.Stat(found); ferr == nil {
				cfg.Model.LlamaServerPath = found
			}
		}
	}
	return cfg, nil
}

// Save writes config atomically with 0600 permissions.
func (c *Config) Save() error {
	if err := c.Validate(); err != nil {
		return err
	}
	if err := c.EnsureDirs(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	tmp := fmt.Sprintf("%s.tmp.%d", c.ConfigPath(), time.Now().UnixNano())
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return fmt.Errorf("write temp config: %w", err)
	}
	if err := os.Rename(tmp, c.ConfigPath()); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("commit config: %w", err)
	}
	return nil
}
