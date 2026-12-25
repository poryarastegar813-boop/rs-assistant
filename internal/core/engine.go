package core

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"github.com/rs-assistant/rs/internal/config"
	"github.com/rs-assistant/rs/internal/executor"
	"github.com/rs-assistant/rs/internal/history"
	"github.com/rs-assistant/rs/internal/kb"
	"github.com/rs-assistant/rs/internal/llm"
	"github.com/rs-assistant/rs/internal/nlp"
	"github.com/rs-assistant/rs/internal/osadapter"
	"github.com/rs-assistant/rs/internal/planner"
	"github.com/rs-assistant/rs/internal/security"
)

// AnalysisStage tracks transparent pipeline execution shown in GUI and CLI.
type AnalysisStage struct {
	Stage   string `json:"stage"`
	Status  string `json:"status"` // ok | warning | blocked | skipped | error
	Detail  string `json:"detail"`
	TimeMS  int64  `json:"time_ms"`
}

// AnalyzeResponse returns the full analysis pipeline, security report, and immutable Plan.
type AnalyzeResponse struct {
	RequestID      string                `json:"request_id"`
	ConversationID string                `json:"conversation_id,omitempty"`
	Stages         []AnalysisStage       `json:"stages"`
	Shield         security.ShieldReport `json:"shield"`
	Intent         nlp.IntentResult      `json:"intent"`
	Plan           planner.Plan          `json:"plan"`
	SystemSummary  string                `json:"system_summary"`
	AssistantReply string                `json:"assistant_reply,omitempty"`
	TotalMS        int64                 `json:"total_ms"`
	AutoResult     *executor.Result      `json:"auto_result,omitempty"`
}

// Engine is the shared RS core used by CLI, Unix-socket daemon, and desktop GUI.
type Engine struct {
	mu           sync.RWMutex
	cfg          *config.Config
	kbStore      *kb.Store
	distroReg    *osadapter.Registry
	store        *history.Store
	tokens       *security.TokenManager
	anomaly      *security.AnomalyDetector
	exec         *executor.Executor
	llm          llm.Provider
	pendingPlans map[string]planner.Plan
}

// New initializes the complete RS core engine with hardened defaults.
func New(cfg *config.Config) (*Engine, error) {
	if cfg == nil {
		var err error
		cfg, err = config.Load("")
		if err != nil {
			return nil, err
		}
	}
	if err := cfg.EnsureDirs(); err != nil {
		return nil, err
	}
	key, err := cfg.SigningKeyBytes()
	if err != nil {
		return nil, err
	}
	kbStore, err := kb.Load()
	if err != nil {
		return nil, err
	}
	distroReg, err := osadapter.LoadRegistry(filepath.Join(cfg.ConfigDir, "distros"))
	if err != nil {
		return nil, err
	}
	store, err := history.Open(cfg.DBPath())
	if err != nil {
		return nil, err
	}

	tokens := security.NewTokenManager(key, time.Duration(cfg.Security.ApprovalTTLSec)*time.Second)
	anomaly := security.NewAnomalyDetector(cfg.Security.MaxInjectionsBeforeLock)
	execEngine := executor.New(cfg, store, tokens, anomaly)
	llmProvider := llm.NewLlamaServerProvider(cfg.Model)

	return &Engine{
		cfg:          cfg,
		kbStore:      kbStore,
		distroReg:    distroReg,
		store:        store,
		tokens:       tokens,
		anomaly:      anomaly,
		exec:         execEngine,
		llm:          llmProvider,
		pendingPlans: map[string]planner.Plan{},
	}, nil
}

// SetLLMProvider swaps the inference backend (used by tests & benchmarks).
func (e *Engine) SetLLMProvider(p llm.Provider) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.llm = p
}

// Close shuts down the lazy LLM subprocess and SQLite database cleanly.
func (e *Engine) Close() error {
	e.mu.RLock()
	p := e.llm
	st := e.store
	e.mu.RUnlock()
	if p != nil {
		_ = p.Unload()
	}
	if st != nil {
		return st.Close()
	}
	return nil
}

// Config returns a copy of current configuration.
func (e *Engine) Config() config.Config {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return *e.cfg
}

// UpdateConfig validates, persists, and propagates safe configuration updates.
func (e *Engine) UpdateConfig(next config.Config) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	// Always keep telemetry off and preserve signing key.
	next.Security.TelemetryEnabled = false
	if next.Security.SigningKeyHex == "" {
		next.Security.SigningKeyHex = e.cfg.Security.SigningKeyHex
	}
	if next.ConfigDir == "" {
		next.ConfigDir = e.cfg.ConfigDir
	}
	if next.DataDir == "" {
		next.DataDir = e.cfg.DataDir
	}
	if next.SocketPath == "" {
		next.SocketPath = e.cfg.SocketPath
	}
	if err := next.Validate(); err != nil {
		return err
	}
	if err := next.Save(); err != nil {
		return err
	}
	e.cfg = &next
	if lp, ok := e.llm.(*llm.LlamaServerProvider); ok {
		lp.UpdateConfig(next.Model)
	}
	e.tokens = security.NewTokenManager(mustKey(&next), time.Duration(next.Security.ApprovalTTLSec)*time.Second)
	e.exec = executor.New(&next, e.store, e.tokens, e.anomaly)
	_, _ = e.store.AppendAudit("model", "", "", "low", "ok", "Updated RS runtime configuration", map[string]any{
		"profile":    next.Security.Profile,
		"llm_enable": next.Model.Enabled,
		"offline":    next.Security.OfflineOnly,
	})
	return nil
}

func mustKey(c *config.Config) []byte {
	k, _ := c.SigningKeyBytes()
	return k
}

// SystemContext detects live OS, distro, hardware, mounts, and active adapter.
func (e *Engine) SystemContext() osadapter.SystemContext {
	e.mu.RLock()
	reg := e.distroReg
	ov := e.cfg.DistroOverride
	e.mu.RUnlock()
	return osadapter.DetectSystem(reg, ov)
}

// Analyze processes a Persian or English request through the hybrid security-first pipeline.
func (e *Engine) Analyze(ctx context.Context, rawInput string, autoRunReadOnly bool) AnalyzeResponse {
	return e.AnalyzeStream(ctx, "", rawInput, autoRunReadOnly, nil)
}

// ExecutePlan executes a previously generated plan with explicit approval verification.
func (e *Engine) ExecutePlan(ctx context.Context, planID string, approved bool, phrase string, suppliedToken *security.ApprovalToken) executor.Result {
	return e.ExecutePlanWithOptions(ctx, planID, executor.ExecOptions{
		Approved:           approved,
		ConfirmationPhrase: phrase,
		Token:              suppliedToken,
	})
}

// ExecutePlanWithOptions executes a plan with explicit confirmation and optional real terminal / interactive TTY mode.
func (e *Engine) ExecutePlanWithOptions(ctx context.Context, planID string, opts executor.ExecOptions) executor.Result {
	e.mu.RLock()
	plan, ok := e.pendingPlans[planID]
	execEngine := e.exec
	e.mu.RUnlock()

	if !ok {
		return executor.Result{
			PlanID:   planID,
			ExitCode: 1,
			Error:    "Plan not found or expired. Please re-analyze your request.",
		}
	}
	if opts.Token == nil {
		opts.Token = plan.ApprovalToken
	}
	res := execEngine.Execute(ctx, plan, opts)
	if res.Success || res.ExitCode == 3 {
		e.mu.Lock()
		delete(e.pendingPlans, planID)
		e.mu.Unlock()
	}
	return res
}

// PlanDirect constructs and stores a typed plan directly (used for CLI/API direct actions like safe file write).
func (e *Engine) PlanDirect(actionID string, params map[string]string, lang string) planner.Plan {
	e.mu.RLock()
	cfgSnap := *e.cfg
	e.mu.RUnlock()
	sysCtx := e.SystemContext()
	if lang == "" {
		lang = "en"
	}
	intent := nlp.IntentResult{
		Language:   lang,
		ActionID:   actionID,
		Params:     params,
		Confidence: 1.0,
		Engine:     "direct_typed",
	}
	plan := planner.BuildPlan(&cfgSnap, sysCtx, e.kbStore, intent, e.tokens)
	if !plan.HardBlocked && !plan.Ambiguous {
		e.mu.Lock()
		e.pendingPlans[plan.PlanID] = plan
		e.mu.Unlock()
	}
	return plan
}

// Rollback restores a reversible file snapshot.
func (e *Engine) Rollback(snapshotOrPlanID string) (string, error) {
	return e.exec.Rollback(snapshotOrPlanID)
}

// History returns tamper-evident audit records.
func (e *Engine) History(limit int, search string) ([]history.Event, error) {
	return e.store.List(limit, search)
}

// Snapshots lists rollback backups.
func (e *Engine) Snapshots(limit int) ([]history.SnapshotRecord, error) {
	return e.store.ListSnapshots(limit)
}

// VerifyAudit verifies the SHA-256 hash chain integrity.
func (e *Engine) VerifyAudit() (int, error) {
	return e.store.VerifyChain()
}

// KnowledgeBase returns the offline KB store.
func (e *Engine) KnowledgeBase() *kb.Store {
	return e.kbStore
}

// UnloadLLM releases 100% of local LLM RAM immediately.
func (e *Engine) UnloadLLM() error {
	e.mu.RLock()
	p := e.llm
	e.mu.RUnlock()
	if p == nil {
		return nil
	}
	return p.Unload()
}

// LLMStatus returns live runtime status of the local inference subprocess.
func (e *Engine) LLMStatus() llm.RuntimeStatus {
	e.mu.RLock()
	p := e.llm
	e.mu.RUnlock()
	if p == nil {
		return llm.RuntimeStatus{}
	}
	return p.Status()
}

// VerifyModelSHA256 verifies the configured GGUF model file's SHA-256 checksum.
func (e *Engine) VerifyModelSHA256() (string, bool, error) {
	e.mu.RLock()
	p := e.llm
	e.mu.RUnlock()
	lp, ok := p.(*llm.LlamaServerProvider)
	if !ok {
		return "", false, fmt.Errorf("active LLM provider does not support GGUF SHA-256 verification")
	}
	return lp.VerifyModelSHA256()
}

// ResetSecurityLock clears an anomaly-triggered read-only lock after explicit user action.
func (e *Engine) ResetSecurityLock() {
	e.anomaly.ResetLock()
	_, _ = e.store.AppendAudit("security_anomaly", "", "", "low", "ok", "User explicitly reset session security lock", nil)
}

// Status returns combined hardware, OS, LLM, security anomaly, and offline status.
func (e *Engine) Status() map[string]any {
	cfg := e.Config()
	sysCtx := e.SystemContext()
	return map[string]any{
		"version":       config.Version,
		"offline_only":  cfg.Security.OfflineOnly,
		"telemetry":     false,
		"system":        sysCtx,
		"llm":           e.LLMStatus(),
		"security":      e.anomaly.Stats(),
		"profile":       cfg.Security.Profile,
		"allow_priv":    cfg.Security.AllowPrivilegeAction,
		"allowed_roots": cfg.Security.AllowedRoots,
		"actions":       planner.AllowedActions(),
	}
}

func boolStatus(cond bool, okVal, alt string) string {
	if cond {
		return okVal
	}
	return alt
}
