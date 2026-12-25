package executor

import (
	"strings"
	"testing"

	"github.com/rs-assistant/rs/internal/planner"
)

func TestShellQuote(t *testing.T) {
	got := shellQuote("hello 'world' && rm -rf /")
	want := `'hello '"'"'world'"'"' && rm -rf /'`
	if got != want {
		t.Fatalf("shellQuote mismatch:\ngot:  %s\nwant: %s", got, want)
	}
}

func TestBuildTerminalScript(t *testing.T) {
	p := planner.Plan{
		PlanID:   "rs-test123",
		ActionID: "pkg.install",
		GoalEN:   "Install package 'firefox' via pacman",
		Steps: []planner.ExecutionStep{
			{
				Kind:         "command",
				Bin:          "pacman",
				Args:         []string{"-S", "--needed", "firefox"},
				RequiresRoot: true,
				DisplayCmd:   "sudo pacman -S --needed firefox",
			},
		},
	}
	script := buildTerminalScript(p, false)
	if !strings.Contains(script, "sudo 'pacman' '-S' '--needed' 'firefox'") {
		t.Fatalf("expected properly quoted sudo command in script:\n%s", script)
	}
	if !strings.Contains(script, "trap 'rm -f \"$0\"' EXIT") {
		t.Fatalf("expected self-cleaning EXIT trap")
	}
	if !strings.Contains(script, "Press Enter to close") {
		t.Fatalf("expected pause prompt before window close")
	}
}
