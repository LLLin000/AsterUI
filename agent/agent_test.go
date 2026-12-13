package agent

import (
	"strings"
	"testing"
	"time"

	"github.com/LLLin000/AsterUI/tokens"
	"github.com/egoist/mygo/ui"
)

func TestMaskSecret(t *testing.T) {
	if got := MaskSecret(""); got != "" {
		t.Fatalf("empty secret: got %q", got)
	}
	if got := MaskSecret("short"); got != "••••" {
		t.Fatalf("short secret: got %q", got)
	}
	got := MaskSecret("sk-proj-1234567890abcdef")
	if got != "••••cdef" {
		t.Fatalf("long secret: got %q, want ••••cdef", got)
	}
	if strings.Contains(got, "sk-proj") {
		t.Fatalf("MaskSecret leaked prefix: %q", got)
	}
}

func TestUsageSnapshotSummary(t *testing.T) {
	u := UsageSnapshot{
		InputTokens:   1000,
		CachedTokens:  800,
		OutputTokens:  250,
		ToolSteps:     3,
		MaxToolSteps:  24,
		BudgetWarning: false,
	}
	if r := u.CacheHitRatio(); r != 0.8 {
		t.Fatalf("CacheHitRatio = %v, want 0.8", r)
	}
	compact := u.SummaryLine(UsageCompact)
	if !strings.Contains(compact, "1250 tok") || !strings.Contains(compact, "80% cached") {
		t.Fatalf("unexpected compact summary: %q", compact)
	}
	detailed := u.SummaryLine(UsageDetailed)
	if !strings.Contains(detailed, "steps 3/24") {
		t.Fatalf("unexpected detailed summary: %q", detailed)
	}
}

func TestNewTurnModelAndEffortLevels(t *testing.T) {
	mine := NewTurnModel("t1", true, "hello")
	if !mine.Done.Peek() || mine.Status.Peek() != StatusCompleted {
		t.Fatalf("expected user turn completed immediately")
	}
	asst := NewTurnModel("t2", false, "")
	if asst.Done.Peek() || asst.Status.Peek() != StatusRunning {
		t.Fatalf("expected assistant turn running")
	}
	if len(EffortLevels()) != 4 {
		t.Fatalf("expected 4 effort levels")
	}
	if got := effortIndex(EffortHigh); got != 3 {
		t.Fatalf("effortIndex(high) = %d, want 3", got)
	}
}

func TestAsterOrbAndWelcomeHeroRender(t *testing.T) {
	for _, tc := range []struct {
		name string
		tok  tokens.Tokens
	}{
		{"light", tokens.LightTokens()},
		{"dark", tokens.DarkTokens()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTesterWith(func() {
				ui.Column().Children(func() {
					ui.Row().Children(func() {
						AsterOrb(tc.tok, OrbOptions{Size: 60, State: OrbIdle, Static: true})
						AsterOrb(tc.tok, OrbOptions{Size: 60, UseMorph: true, Morph: 0.35, Static: true})
						AsterOrb(tc.tok, OrbOptions{Size: 60, UseMorph: true, Morph: 0.65, Static: true})
						AsterOrb(tc.tok, OrbOptions{Size: 60, State: OrbThinking, Static: true})
						AsterOrb(tc.tok, OrbOptions{Size: 60, State: OrbApproval, Static: true})
						AsterOrb(tc.tok, OrbOptions{Size: 22, State: OrbIdle, Static: true})
					})
					FloatingOrbButton(tc.tok, OrbOptions{Size: 60, State: OrbApproval, Static: true}, nil)
					WelcomeHero(tc.tok, []StarterPrompt{{Title: "Dilution", Prompt: "calc"}}, true, nil)
				})
			}, 520, 460, ui.TesterOptions{Dark: tc.name == "dark"})
			tt.Advance(100 * time.Millisecond)
			if tt.Image() == nil {
				t.Fatal("expected non-nil rendered image for AsterOrb")
			}
		})
	}
}
