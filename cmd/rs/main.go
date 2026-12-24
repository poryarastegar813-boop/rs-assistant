package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/rs-assistant/rs/internal/config"
	"github.com/rs-assistant/rs/internal/core"
	"github.com/rs-assistant/rs/internal/executor"
	"github.com/rs-assistant/rs/internal/ipc"
	"github.com/rs-assistant/rs/internal/ui"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(2)
	}
	cmd := os.Args[1]
	args := os.Args[2:]

	// Fast version/help without opening DB.
	switch cmd {
	case "-v", "--version", "version":
		fmt.Printf("rs %s (offline local Linux assistant)\n", config.Version)
		return
	case "-h", "--help", "help":
		printUsage()
		return
	}

	cfg, err := config.Load("")
	if err != nil {
		fmt.Fprintf(os.Stderr, "rs: config error: %v\n", err)
		os.Exit(1)
	}
	engine, err := core.New(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "rs: init error: %v\n", err)
		os.Exit(1)
	}
	defer engine.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	switch cmd {
	case "ask":
		runAsk(ctx, engine, args)
	case "plan":
		runPlan(ctx, engine, args)
	case "doctor", "status":
		runStatus(engine, args)
	case "hw":
		runHW(ctx, engine, args)
	case "history":
		runHistory(engine, args)
	case "audit":
		runAudit(engine, args)
	case "rollback":
		runRollback(engine, args)
	case "kb":
		runKB(engine, args)
	case "model":
		runModel(engine, args)
	case "serve":
		runServe(ctx, engine, cfg, args)
	case "gui":
		runGUI(ctx, engine, args)
	default:
		fmt.Fprintf(os.Stderr, "rs: unknown command %q\n\n", cmd)
		printUsage()
		os.Exit(2)
	}
}

func runAsk(ctx context.Context, engine *core.Engine, args []string) {
	fs := flag.NewFlagSet("ask", flag.ExitOnError)
	asJSON := fs.Bool("json", false, "output structured JSON")
	autoRO := fs.Bool("auto", true, "auto-execute read-only actions")
	approve := fs.Bool("approve", false, "explicitly approve a mutating plan (requires --phrase for high risk)")
	phrase := fs.String("phrase", "", "typed confirmation phrase for high-risk actions (CONFIRM or تأیید)")
	_ = fs.Parse(args)

	query := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if query == "" {
		fmt.Fprintln(os.Stderr, "usage: rs ask [--json] [--approve] [--phrase CONFIRM] <request>")
		os.Exit(2)
	}

	resp := engine.Analyze(ctx, query, *autoRO && !*approve)
	if *asJSON {
		emitJSON(resp)
		exitForPlan(resp)
		return
	}

	printAnalysis(resp)
	if resp.Plan.HardBlocked {
		os.Exit(3)
	}
	if resp.Plan.Ambiguous {
		os.Exit(5)
	}
	if resp.Plan.ActionID == "ai.chat" {
		if resp.AssistantReply != "" {
			fmt.Println("\n" + resp.AssistantReply)
		}
		return
	}
	if resp.AutoResult != nil {
		printResult(*resp.AutoResult)
		if !resp.AutoResult.Success {
			os.Exit(max(resp.AutoResult.ExitCode, 1))
		}
		return
	}

	if resp.Plan.RequiresApproval {
		if *approve {
			res := engine.ExecutePlan(ctx, resp.Plan.PlanID, true, *phrase, nil)
			printResult(res)
			os.Exit(res.ExitCode)
		}
		// Interactive TTY confirmation prompt.
		if isTerminal() {
			fmt.Print("\nApprove and execute this plan? [y/N]: ")
			in, _ := bufio.NewReader(os.Stdin).ReadString('\n')
			in = strings.TrimSpace(strings.ToLower(in))
			if in == "y" || in == "yes" || in == "بله" {
				typed := *phrase
				if resp.Plan.RequiresPhrase && typed == "" {
					fmt.Print("HIGH RISK — Type CONFIRM or تأیید: ")
					typed, _ = bufio.NewReader(os.Stdin).ReadString('\n')
					typed = strings.TrimSpace(typed)
				}
				res := engine.ExecutePlan(ctx, resp.Plan.PlanID, true, typed, nil)
				printResult(res)
				os.Exit(res.ExitCode)
			}
			fmt.Println("Cancelled. No changes made.")
			os.Exit(4)
		}
		fmt.Printf("\nApproval required (exit=4). Re-run with --approve (and --phrase CONFIRM for high risk) after reviewing PlanID %s.\n", resp.Plan.PlanID)
		os.Exit(4)
	}

	res := engine.ExecutePlan(ctx, resp.Plan.PlanID, false, "", nil)
	printResult(res)
	os.Exit(res.ExitCode)
}

func runPlan(ctx context.Context, engine *core.Engine, args []string) {
	fs := flag.NewFlagSet("plan", flag.ExitOnError)
	asJSON := fs.Bool("json", false, "output structured JSON")
	_ = fs.Parse(args)
	query := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if query == "" {
		fmt.Fprintln(os.Stderr, "usage: rs plan [--json] <request>")
		os.Exit(2)
	}
	resp := engine.Analyze(ctx, query, false)
	if *asJSON {
		emitJSON(resp)
		exitForPlan(resp)
		return
	}
	printAnalysis(resp)
	exitForPlan(resp)
}

func runStatus(engine *core.Engine, args []string) {
	fs := flag.NewFlagSet("doctor", flag.ExitOnError)
	asJSON := fs.Bool("json", false, "output JSON")
	_ = fs.Parse(args)
	st := engine.Status()
	if *asJSON {
		emitJSON(st)
		return
	}
	sys := engine.SystemContext()
	llm := engine.LLMStatus()
	fmt.Printf("RS v%s | offline_only=%v | telemetry=OFF\n", config.Version, engine.Config().Security.OfflineOnly)
	fmt.Printf("OS: %s (%s) | Kernel: %s | Arch: %s\n", sys.PrettyName, sys.DistroID, sys.KernelVersion, sys.Architecture)
	fmt.Printf("Adapter: %s | PkgMgr: %s | Init: %s | Root: %v | Sudo: %v\n", sys.Profile.ID, sys.PackageManager, sys.InitSystem, sys.IsRoot, sys.CanSudo)
	fmt.Printf("Loaded Adapters: %s\n", strings.Join(sys.LoadedProfiles, ", "))
	fmt.Printf("RAM: %d/%d MB used (%.1f%%) | RS RSS: %d MB\n", sys.Hardware.MemUsedMB, sys.Hardware.MemTotalMB, sys.Hardware.MemUsedPct, sys.Hardware.RSProcessRSS)
	fmt.Printf("LLM: available=%v running=%v model=%s (%d MB) rss=%d MB\n", llm.Available, llm.Running, llm.ModelName, llm.ModelSizeMB, llm.RSSMB)
	if n, err := engine.VerifyAudit(); err == nil {
		fmt.Printf("Audit Chain: OK (%d entries verified)\n", n)
	} else {
		fmt.Printf("Audit Chain: FAILED (%v)\n", err)
	}
}

func runHW(ctx context.Context, engine *core.Engine, args []string) {
	fs := flag.NewFlagSet("hw", flag.ExitOnError)
	asJSON := fs.Bool("json", false, "output JSON")
	_ = fs.Parse(args)
	if *asJSON {
		emitJSON(engine.SystemContext().Hardware)
		return
	}
	resp := engine.Analyze(ctx, "show hardware info", true)
	if resp.AutoResult != nil {
		fmt.Print(resp.AutoResult.Stdout)
	}
}

func runHistory(engine *core.Engine, args []string) {
	fs := flag.NewFlagSet("history", flag.ExitOnError)
	limit := fs.Int("limit", 25, "max entries")
	query := fs.String("q", "", "search term")
	asJSON := fs.Bool("json", false, "output JSON")
	_ = fs.Parse(args)
	events, err := engine.History(*limit, *query)
	if err != nil {
		fmt.Fprintf(os.Stderr, "rs: %v\n", err)
		os.Exit(1)
	}
	if *asJSON {
		emitJSON(events)
		return
	}
	for _, e := range events {
		fmt.Printf("#%-4d %s  [%-10s] %-18s %-9s %s\n", e.ID, e.Timestamp[:19], e.Category, e.ActionID, e.Status, e.Summary)
	}
}

func runAudit(engine *core.Engine, args []string) {
	sub := "verify"
	if len(args) > 0 {
		sub = args[0]
	}
	if sub == "verify" {
		n, err := engine.VerifyAudit()
		if err != nil {
			fmt.Fprintf(os.Stderr, "FAIL: %v (checked %d entries)\n", err, n)
			os.Exit(1)
		}
		fmt.Printf("OK: SHA-256 hash chain verified across %d entries.\n", n)
		return
	}
	fmt.Fprintln(os.Stderr, "usage: rs audit verify")
	os.Exit(2)
}

func runRollback(engine *core.Engine, args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "usage: rs rollback <snapshot-or-plan-id>")
		os.Exit(2)
	}
	msg, err := engine.Rollback(args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "rs: rollback failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(msg)
}

func runKB(engine *core.Engine, args []string) {
	fs := flag.NewFlagSet("kb", flag.ExitOnError)
	asJSON := fs.Bool("json", false, "output JSON")
	_ = fs.Parse(args)
	q := strings.Join(fs.Args(), " ")
	res := engine.KnowledgeBase().Search(q)
	if *asJSON {
		emitJSON(res)
		return
	}
	fmt.Println("Offline Knowledge Base:")
	for _, a := range engine.KnowledgeBase().Actions {
		if q == "" || strings.Contains(strings.ToLower(a.ID+a.TitleEN+a.TitleFA), strings.ToLower(q)) {
			fmt.Printf("  %-22s [%-9s] %s / %s\n", a.ID, a.Risk, a.TitleEN, a.TitleFA)
		}
	}
}

func runModel(engine *core.Engine, args []string) {
	sub := "status"
	if len(args) > 0 {
		sub = args[0]
	}
	switch sub {
	case "status":
		emitJSON(engine.LLMStatus())
	case "unload":
		if err := engine.UnloadLLM(); err != nil {
			fmt.Fprintf(os.Stderr, "rs: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("LLM unloaded (0 MB model RAM).")
	case "verify":
		sum, ok, err := engine.VerifyModelSHA256()
		if err != nil {
			fmt.Fprintf(os.Stderr, "rs model verify: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("SHA-256: %s (verified=%v)\n", sum, ok)
	default:
		fmt.Fprintln(os.Stderr, "usage: rs model [status|verify|unload]")
		os.Exit(2)
	}
}

func runServe(ctx context.Context, engine *core.Engine, cfg *config.Config, args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	sock := fs.String("socket", cfg.SocketPath, "Unix domain socket path")
	_ = fs.Parse(args)
	srv := ipc.NewServer(*sock, engine)
	fmt.Printf("RS daemon listening on unix://%s (0600, offline)\n", *sock)
	if err := srv.Start(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "rs serve: %v\n", err)
		os.Exit(1)
	}
}

func runGUI(ctx context.Context, engine *core.Engine, args []string) {
	fs := flag.NewFlagSet("gui", flag.ExitOnError)
	port := fs.Int("port", 0, "loopback port (0 = ephemeral)")
	noOpen := fs.Bool("no-open", false, "do not launch browser/app window")
	_ = fs.Parse(args)

	srv, err := ui.NewServer(engine)
	if err != nil {
		fmt.Fprintf(os.Stderr, "rs gui: %v\n", err)
		os.Exit(1)
	}
	url, err := srv.Start(ctx, *port)
	if err != nil {
		fmt.Fprintf(os.Stderr, "rs gui: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("RS GUI running locally (loopback only, token-protected):\n%s\n", url)
	if !*noOpen {
		if app := ui.LaunchAppWindow(url); app != "" {
			fmt.Printf("Launched desktop window via %s\n", app)
		}
	}
	<-ctx.Done()
	fmt.Println("\nShutting down RS GUI cleanly.")
}

func printAnalysis(resp core.AnalyzeResponse) {
	fmt.Printf("── RS Analysis (%dms | engine=%s | lang=%s | conf=%.2f) ──\n",
		resp.TotalMS, resp.Intent.Engine, resp.Intent.Language, resp.Intent.Confidence)
	for _, st := range resp.Stages {
		fmt.Printf("  [%-7s] %-16s %s (%dms)\n", st.Status, st.Stage, st.Detail, st.TimeMS)
	}
	p := resp.Plan
	fmt.Printf("\n── Plan %s ──\n", p.PlanID)
	fmt.Printf("  Action:    %s  |  Risk: %s  |  Approval Required: %v\n", p.ActionID, strings.ToUpper(string(p.RiskLevel)), p.RequiresApproval)
	if p.HardBlocked {
		fmt.Printf("  BLOCKED:   %s\n", p.BlockReasonEN)
		if p.BlockReasonFA != "" {
			fmt.Printf("             %s\n", p.BlockReasonFA)
		}
		return
	}
	if p.Ambiguous {
		fmt.Printf("  AMBIGUOUS: %s\n", p.AmbiguityEN)
		if p.AmbiguityFA != "" {
			fmt.Printf("             %s\n", p.AmbiguityFA)
		}
		return
	}
	fmt.Printf("  Goal:      %s\n", p.GoalEN)
	if p.GoalFA != "" {
		fmt.Printf("             %s\n", p.GoalFA)
	}
	fmt.Printf("  Changes:   %s\n", p.ChangesEN)
	fmt.Printf("  Privilege: %v  |  Hash: %s\n", p.RequiresPrivilege, p.PlanHash[:24]+"...")
	for _, s := range p.Steps {
		fmt.Printf("  Command:   %s\n", s.DisplayCmd)
	}
	if len(p.Notes) > 0 {
		for _, n := range p.Notes {
			fmt.Printf("  Note:      %s\n", n)
		}
	}
	fmt.Printf("  Rollback:  %s\n", p.RollbackEN)
}

func printResult(res executor.Result) {
	fmt.Printf("\n── Execution Result (exit=%d | %dms) ──\n", res.ExitCode, res.DurationMS)
	if res.Stdout != "" {
		fmt.Print(res.Stdout)
		if !strings.HasSuffix(res.Stdout, "\n") {
			fmt.Println()
		}
	}
	if res.Stderr != "" {
		fmt.Fprintf(os.Stderr, "[stderr]\n%s\n", strings.TrimSpace(res.Stderr))
	}
	if res.Error != "" && !strings.Contains(res.Stderr, res.Error) {
		fmt.Fprintf(os.Stderr, "[error] %s\n", res.Error)
	}
	if res.SnapshotID != "" {
		fmt.Printf("Rollback snapshot saved: %s (restore with: rs rollback %s)\n", res.SnapshotID, res.SnapshotID)
	}
	if res.Redacted > 0 {
		fmt.Printf("Security notice: %d secret value(s) redacted from output.\n", res.Redacted)
	}
}

func emitJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func exitForPlan(resp core.AnalyzeResponse) {
	if resp.Plan.HardBlocked {
		os.Exit(3)
	}
	if resp.Plan.Ambiguous {
		os.Exit(5)
	}
	if resp.AutoResult != nil {
		os.Exit(resp.AutoResult.ExitCode)
	}
	if resp.Plan.RequiresApproval {
		os.Exit(4)
	}
}

func isTerminal() bool {
	fi, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}

func printUsage() {
	fmt.Print(`RS — Secure Offline Local Linux Assistant (FA/EN)

Usage:
  rs ask [--json] [--approve] [--phrase CONFIRM] <request>
  rs plan [--json] <request>
  rs gui [--port 0] [--no-open]
  rs serve [--socket PATH]
  rs doctor [--json]
  rs hw [--json]
  rs history [--limit 25] [-q term] [--json]
  rs audit verify
  rs rollback <snapshot-or-plan-id>
  rs kb [query] [--json]
  rs model [status|verify|unload]
  rs version

Exit Codes:
  0 success | 1 error | 2 usage | 3 security blocked | 4 approval required | 5 ambiguous
`)
}
