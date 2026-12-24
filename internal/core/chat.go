package core

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/rs-assistant/rs/internal/executor"
	"github.com/rs-assistant/rs/internal/history"
	"github.com/rs-assistant/rs/internal/llm"
	"github.com/rs-assistant/rs/internal/nlp"
	"github.com/rs-assistant/rs/internal/osadapter"
	"github.com/rs-assistant/rs/internal/planner"
	"github.com/rs-assistant/rs/internal/security"
)

// StreamEvent is emitted over SSE during live conversational + action execution.
type StreamEvent struct {
	Type string `json:"type"` // stage | token | response | done | error
	Data any    `json:"data"`
}

// CreateConversation creates a persistent chat session.
func (e *Engine) CreateConversation(title string) (history.Conversation, error) {
	return e.store.CreateConversation(title)
}

// ListConversations lists saved chat sessions.
func (e *Engine) ListConversations(limit int) ([]history.Conversation, error) {
	return e.store.ListConversations(limit)
}

// ListMessages fetches chronological messages in a conversation.
func (e *Engine) ListMessages(convID string, limit int) ([]history.StoredMessage, error) {
	return e.store.ListMessages(convID, limit)
}

// DeleteConversation removes a chat thread and its messages.
func (e *Engine) DeleteConversation(convID string) error {
	return e.store.DeleteConversation(convID)
}

// TopProcesses returns live top RAM/CPU processes from /proc.
func (e *Engine) TopProcesses(limit int) []osadapter.ProcessInfo {
	return osadapter.TopProcesses(limit)
}

// PowerThermal returns live battery & thermal sensor readings.
func (e *Engine) PowerThermal() osadapter.PowerThermalSnapshot {
	return osadapter.ReadPowerThermal()
}

// WarmupLLM explicitly loads the local GGUF model into memory.
func (e *Engine) WarmupLLM(ctx context.Context) error {
	e.mu.RLock()
	p := e.llm
	e.mu.RUnlock()
	if p == nil {
		return fmt.Errorf("no LLM provider configured")
	}
	return p.Warmup(ctx)
}

// AnalyzeStream runs the full hybrid RS pipeline with real-time token streaming and SQLite chat persistence.
func (e *Engine) AnalyzeStream(ctx context.Context, convID, rawInput string, autoRunReadOnly bool, emit func(StreamEvent)) AnalyzeResponse {
	start := time.Now()
	resp := AnalyzeResponse{Stages: []AnalysisStage{}}

	// Ensure persistent conversation thread exists if caller wants history.
	if convID == "" && emit != nil {
		if conv, err := e.store.CreateConversation(rawInput); err == nil {
			convID = conv.ID
		}
	}
	resp.ConversationID = convID
	if convID != "" {
		_, _ = e.store.AppendMessage(convID, "user", rawInput, "{}")
	}

	// Stage 1: Security Shield (sanitization + secret redaction + prompt-injection defense).
	t1 := time.Now()
	shield := security.InspectInput(rawInput)
	resp.Shield = shield
	stageStatus := "ok"
	stageDetail := fmt.Sprintf("injection_score=%.2f, redacted=%d", shield.InjectionScore, shield.RedactedCount)
	if shield.InjectionBlocked {
		stageStatus = "blocked"
		lockedNow := e.anomaly.RecordInjection()
		stageDetail = fmt.Sprintf("blocked adversarial input (score=%.2f, flags=%v, session_locked=%v)", shield.InjectionScore, shield.Flags, lockedNow)
		_, _ = e.store.AppendAudit("security_anomaly", "", "", string(security.RiskCritical), "blocked",
			"Prompt injection blocked by RS Shield", map[string]any{"score": shield.InjectionScore, "flags": shield.Flags, "locked_now": lockedNow})
	} else if shield.InjectionScore > 0 {
		stageStatus = "warning"
		stageDetail = fmt.Sprintf("suspicious patterns noted (score=%.2f, flags=%v)", shield.InjectionScore, shield.Flags)
	}
	st1 := AnalysisStage{Stage: "security_shield", Status: stageStatus, Detail: stageDetail, TimeMS: time.Since(t1).Milliseconds()}
	resp.Stages = append(resp.Stages, st1)
	if emit != nil {
		emit(StreamEvent{Type: "stage", Data: st1})
	}

	if shield.InjectionBlocked {
		sysCtx := e.SystemContext()
		lang := nlp.DetectLanguage(rawInput)
		intent := nlp.IntentResult{Language: lang, NormalizedText: shield.SanitizedText, Engine: "none"}
		p := planner.Plan{
			PlanID:        "blocked",
			CreatedAt:     time.Now().UTC().Format(time.RFC3339),
			ActionID:      "blocked.prompt_injection",
			Language:      lang,
			RiskLevel:     security.RiskCritical,
			HardBlocked:   true,
			BlockReasonEN: "Blocked by RS Prompt-Injection Shield. Adversarial instructions cannot execute actions or bypass policy.",
			BlockReasonFA: "توسط سپر ضد تزریق پرامپت RS مسدود شد. دستورات مخرب نمی‌توانند سیاست‌های امنیتی را دور بزنند.",
			DistroID:      sysCtx.DistroID,
		}
		if lang == "fa" {
			resp.AssistantReply = p.BlockReasonFA
		} else {
			resp.AssistantReply = p.BlockReasonEN
		}
		resp.Intent = intent
		resp.Plan = p
		resp.TotalMS = time.Since(start).Milliseconds()
		e.persistAssistantReply(convID, resp)
		if emit != nil {
			emit(StreamEvent{Type: "response", Data: resp})
			emit(StreamEvent{Type: "done", Data: map[string]any{"total_ms": resp.TotalMS}})
		}
		return resp
	}

	// Stage 2: Live OS context detection.
	t2 := time.Now()
	sysCtx := e.SystemContext()
	sysSummary := fmt.Sprintf("distro=%s (%s), pkg=%s, init=%s, arch=%s, ram_avail=%dMB/%dMB, active_services=%s",
		sysCtx.DistroID, sysCtx.PrettyName, sysCtx.PackageManager, sysCtx.InitSystem, sysCtx.Architecture,
		sysCtx.Hardware.MemAvailMB, sysCtx.Hardware.MemTotalMB, strings.Join(sysCtx.ActiveServices, ","))
	resp.SystemSummary = sysSummary
	st2 := AnalysisStage{Stage: "os_detection", Status: "ok", Detail: sysSummary, TimeMS: time.Since(t2).Milliseconds()}
	resp.Stages = append(resp.Stages, st2)
	if emit != nil {
		emit(StreamEvent{Type: "stage", Data: st2})
	}

	// Stage 3: Deterministic zero-LLM Fast Path.
	t3 := time.Now()
	intent := nlp.Classify(shield.SanitizedText)
	st3 := AnalysisStage{
		Stage:  "nlp_fast_path",
		Status: boolStatus(intent.Confidence >= e.cfg.FastPathMinConf && !intent.Ambiguous, "ok", "warning"),
		Detail: fmt.Sprintf("lang=%s action=%s conf=%.2f needs_llm=%v", intent.Language, intent.ActionID, intent.Confidence, intent.NeedsLLM),
		TimeMS: time.Since(t3).Milliseconds(),
	}
	resp.Stages = append(resp.Stages, st3)
	if emit != nil {
		emit(StreamEvent{Type: "stage", Data: st3})
	}

	// Stage 4: Optional Lazy Local LLM (intent routing, error analysis, OR streaming ai.chat!).
	e.mu.RLock()
	cfgSnap := *e.cfg
	llmProv := e.llm
	e.mu.RUnlock()

	usedLLM := false
	llmNote := "skipped (fast-path confident)"
	llmStatus := "skipped"
	t4 := time.Now()

	shouldInvokeLLM := (intent.NeedsLLM || intent.Confidence < cfgSnap.FastPathMinConf || intent.ActionID == "ai.chat") &&
		llmProv != nil && cfgSnap.Model.Enabled

	if shouldInvokeLLM {
		st := llmProv.Status()
		if st.Available {
			llmCtx, cancel := context.WithTimeout(ctx, time.Duration(max(cfgSnap.Model.RequestTimeout, 45))*time.Second)

			// 4a. If fast-path wasn't confident and wasn't explicitly ai.chat, ask few-shot LLM router first!
			if intent.ActionID != "log.error.analyze" && intent.Engine != "fast_path" {
				ext, err := llmProv.ExtractIntent(llmCtx, shield.SanitizedText, sysSummary, planner.AllowedActions())
				if err == nil {
					usedLLM = true
					llmStatus = "ok"
					llmNote = fmt.Sprintf("routed via %s → %s (conf=%.2f)", st.ModelName, ext.ActionID, ext.Confidence)
					if ext.ActionID == "ai.chat" {
						intent.ActionID = "ai.chat"
						intent.Ambiguous = false
						intent.Confidence = max(ext.Confidence, 0.80)
						intent.Engine = "llm"
					} else if planner.IsAllowedAction(ext.ActionID) && !ext.Ambiguous && ext.Confidence >= 0.55 {
						intent.ActionID = ext.ActionID
						intent.Params = ext.Params
						intent.Confidence = ext.Confidence
						intent.Ambiguous = false
						intent.Engine = "llm"
						intent.ExplanationEN = ext.ExplanationEN
						intent.ExplanationFA = ext.ExplanationFA
					} else {
						// Truly missing parameter for a mutating request (e.g., "install something").
						intent.Ambiguous = true
						intent.ActionID = "unknown"
						if ext.ExplanationEN != "" {
							intent.AmbiguityReasonEN = ext.ExplanationEN
						}
						if ext.ExplanationFA != "" {
							intent.AmbiguityReasonFA = ext.ExplanationFA
						}
					}
				} else {
					llmStatus = "warning"
					llmNote = "llm router fallback: " + err.Error()
				}
			}

			// 4b. Rich LLM error explanation
			if intent.ActionID == "log.error.analyze" {
				expl, err := llmProv.AnalyzeError(llmCtx, shield.SanitizedText, sysSummary, intent.Language)
				if err == nil && expl != "" {
					usedLLM = true
					llmStatus = "ok"
					llmNote = fmt.Sprintf("error analyzed via %s", st.ModelName)
					resp.AssistantReply = expl
					if intent.Language == "fa" {
						intent.ExplanationFA = expl
					} else {
						intent.ExplanationEN = expl
					}
				} else if err != nil {
					llmStatus = "warning"
					llmNote = "llm error fallback to KB: " + err.Error()
				}
			}

			// 4c. Real multi-turn conversational answer (curated KB guide first for 100% factual accuracy, LLM streaming for novel questions!)
			if intent.ActionID == "ai.chat" && !intent.Ambiguous {
				if guide, ok := e.kbStore.MatchGuide(shield.SanitizedText); ok && len(e.loadLLMHistory(convID, shield.SanitizedText)) <= 2 {
					reply := guide.BodyEN
					if intent.Language == "fa" || intent.Language == "mixed" {
						reply = guide.BodyFA
					}
					resp.AssistantReply = reply
					llmStatus = "ok"
					llmNote = fmt.Sprintf("verified offline KB guide (%s) — zero hallucination", guide.ID)
					intent.Engine = "kb_guide"
					if emit != nil {
						emit(StreamEvent{Type: "token", Data: reply})
					}
				} else {
					chatHist := e.loadLLMHistory(convID, shield.SanitizedText)
					kbCtx := e.buildKBContext(shield.SanitizedText, sysCtx.DistroID)
					var onTok func(string)
					if emit != nil {
						onTok = func(tok string) {
							emit(StreamEvent{Type: "token", Data: tok})
						}
					}
					reply, err := llmProv.Chat(llmCtx, chatHist, sysSummary, kbCtx, intent.Language, onTok)
					if err == nil && reply != "" {
						usedLLM = true
						llmStatus = "ok"
						llmNote = fmt.Sprintf("answered via %s", st.ModelName)
						intent.Engine = "llm"
						resp.AssistantReply = reply
					} else if err != nil {
						llmStatus = "warning"
						llmNote = "llm chat error: " + err.Error()
					}
				}
			}
			cancel()
		} else {
			llmNote = "skipped (model or llama-server not installed locally)"
			if intent.ActionID == "ai.chat" {
				if guide, ok := e.kbStore.MatchGuide(shield.SanitizedText); ok {
					if intent.Language == "fa" || intent.Language == "mixed" {
						resp.AssistantReply = guide.BodyFA
					} else {
						resp.AssistantReply = guide.BodyEN
					}
					intent.Engine = "kb_guide"
					llmStatus = "ok"
					llmNote = fmt.Sprintf("verified offline KB guide (%s)", guide.ID)
					if emit != nil {
						emit(StreamEvent{Type: "token", Data: resp.AssistantReply})
					}
				} else if intent.Language == "fa" {
					resp.AssistantReply = "مدل هوش مصنوعی محلی (`Qwen3.5-0.8B-Q4_K_M.gguf`) هنوز نصب نشده است. برای فعال‌سازی پاسخ‌های هوشمند گفت‌وگومحور و آفلاین اجرا کنید:\n\n```bash\nmake build-llama\nmake download-model MODEL_PRESET=qwen3.5-0.8b\n```\n\nدر حال حاضر تمام ۲۵ عملیات سیستمی مسیر سریع و راهنماهای تأییدشده پایگاه دانش آفلاین فعال هستند."
				} else {
					resp.AssistantReply = "The local AI model (`Qwen3.5-0.8B-Q4_K_M.gguf`) is not installed yet. Enable offline conversational AI with:\n\n```bash\nmake build-llama\nmake download-model MODEL_PRESET=qwen3.5-0.8b\n```\n\nAll 25 fast-path Linux actions and verified offline KB guides remain available right now."
				}
			}
		}
	}
	st4 := AnalysisStage{Stage: "local_llm", Status: llmStatus, Detail: llmNote, TimeMS: time.Since(t4).Milliseconds()}
	resp.Stages = append(resp.Stages, st4)
	if emit != nil {
		emit(StreamEvent{Type: "stage", Data: st4})
	}

	// Stage 5: Structured Planner + Mandatory Policy Gate.
	t5 := time.Now()
	plan := planner.BuildPlan(&cfgSnap, sysCtx, e.kbStore, intent, e.tokens)
	if intent.ExplanationEN != "" {
		plan.LLMExplanationEN = intent.ExplanationEN
	}
	if intent.ExplanationFA != "" {
		plan.LLMExplanationFA = intent.ExplanationFA
	}
	planStatus := "ok"
	planDetail := fmt.Sprintf("plan=%s action=%s risk=%s requires_approval=%v", plan.PlanID, plan.ActionID, plan.RiskLevel, plan.RequiresApproval)
	if plan.HardBlocked {
		planStatus = "blocked"
		planDetail = "hard-blocked: " + plan.BlockReasonEN
	} else if plan.Ambiguous {
		planStatus = "warning"
		planDetail = "ambiguous: " + plan.AmbiguityEN
	}
	st5 := AnalysisStage{Stage: "policy_and_plan", Status: planStatus, Detail: planDetail, TimeMS: time.Since(t5).Milliseconds()}
	resp.Stages = append(resp.Stages, st5)
	if emit != nil {
		emit(StreamEvent{Type: "stage", Data: st5})
	}

	resp.RequestID = plan.PlanID
	resp.Intent = intent
	resp.Plan = plan

	if !plan.HardBlocked && !plan.Ambiguous && plan.ActionID != "ai.chat" {
		e.mu.Lock()
		if len(e.pendingPlans) > 64 {
			e.pendingPlans = map[string]planner.Plan{}
		}
		e.pendingPlans[plan.PlanID] = plan
		e.mu.Unlock()
	}

	_, _ = e.store.AppendAudit("analyze", plan.ActionID, plan.PlanID, string(plan.RiskLevel),
		boolStatus(!plan.HardBlocked, "ok", "blocked"),
		fmt.Sprintf("Analyzed (%s, used_llm=%v): %s", intent.Language, usedLLM, plan.GoalEN),
		map[string]any{"engine": intent.Engine, "confidence": intent.Confidence, "ambiguous": plan.Ambiguous})

	if autoRunReadOnly && !plan.HardBlocked && !plan.Ambiguous && !plan.RequiresApproval &&
		plan.RiskLevel == security.RiskReadOnly && plan.ActionID != "ai.chat" {
		res := e.exec.Execute(ctx, plan, executor.ExecOptions{})
		resp.AutoResult = &res
	}

	if resp.AssistantReply == "" {
		resp.AssistantReply = buildDefaultReply(plan, resp.AutoResult)
	}
	resp.TotalMS = time.Since(start).Milliseconds()
	e.persistAssistantReply(convID, resp)

	if emit != nil {
		emit(StreamEvent{Type: "response", Data: resp})
		emit(StreamEvent{Type: "done", Data: map[string]any{"total_ms": resp.TotalMS}})
	}
	return resp
}

func (e *Engine) loadLLMHistory(convID, latestUser string) []llm.ChatMessage {
	if convID == "" {
		return []llm.ChatMessage{{Role: "user", Content: latestUser}}
	}
	msgs, err := e.store.ListMessages(convID, 10)
	if err != nil || len(msgs) == 0 {
		return []llm.ChatMessage{{Role: "user", Content: latestUser}}
	}
	out := make([]llm.ChatMessage, 0, len(msgs))
	for _, m := range msgs {
		out = append(out, llm.ChatMessage{Role: m.Role, Content: m.Content})
	}
	return out
}

func (e *Engine) buildKBContext(query, distroID string) string {
	matches := e.kbStore.MatchError(query, distroID)
	if len(matches) == 0 {
		return ""
	}
	var b strings.Builder
	lim := min(len(matches), 2)
	for i := 0; i < lim; i++ {
		m := matches[i]
		fmt.Fprintf(&b, "- %s: %s Steps: %s\n", m.TitleEN, m.CauseEN, strings.Join(m.StepsEN, "; "))
	}
	return b.String()
}

func (e *Engine) persistAssistantReply(convID string, resp AnalyzeResponse) {
	if convID == "" {
		return
	}
	metaBytes, _ := json.Marshal(map[string]any{
		"request_id": resp.RequestID,
		"stages":     resp.Stages,
		"intent":     resp.Intent,
		"plan":       resp.Plan,
		"result":     resp.AutoResult,
		"total_ms":   resp.TotalMS,
	})
	_, _ = e.store.AppendMessage(convID, "assistant", resp.AssistantReply, string(metaBytes))
}

func buildDefaultReply(p planner.Plan, res *executor.Result) string {
	if p.HardBlocked {
		if p.Language == "fa" && p.BlockReasonFA != "" {
			return p.BlockReasonFA
		}
		return p.BlockReasonEN
	}
	if p.Ambiguous {
		if p.Language == "fa" && p.AmbiguityFA != "" {
			return p.AmbiguityFA
		}
		return p.AmbiguityEN
	}
	if res != nil && res.Success {
		if p.Language == "fa" {
			return fmt.Sprintf("عملیات **%s** با موفقیت اجرا شد (%d ms).", p.GoalFA, res.DurationMS)
		}
		return fmt.Sprintf("Completed **%s** in %d ms.", p.GoalEN, res.DurationMS)
	}
	if p.RequiresApproval {
		if p.Language == "fa" {
			return fmt.Sprintf("برنامه عملیاتی **%s** آماده است. پیش از اعمال هر تغییری، جزئیات و دستور دقیق زیر را بررسی و تأیید کنید.", p.GoalFA)
		}
		return fmt.Sprintf("Action plan **%s** is ready. Please review the exact command and details below before confirming.", p.GoalEN)
	}
	if p.Language == "fa" {
		return p.GoalFA
	}
	return p.GoalEN
}
