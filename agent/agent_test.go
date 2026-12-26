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

func TestComposerModelSwitcherAndAttachments(t *testing.T) {
	u := UsageSnapshot{InputTokens: 1000, CachedTokens: 500, OutputTokens: 200, ToolSteps: 2, MaxToolSteps: 24, EstimatedCostUSD: 0.0042}
	if !strings.Contains(u.SummaryLine(UsageDetailed), "$0.0042") {
		t.Fatalf("expected cost in detailed summary, got %q", u.SummaryLine(UsageDetailed))
	}

	sel := ui.NewSignal("deepseek-chat")
	open := ui.NewSignal(true)
	atts := ui.NewSignalFunc([]AttachmentChip{{ID: "a1", Name: "cd31.pdf", Kind: "pdf"}}, nil)
	in := ui.NewSignal("")
	streaming := ui.NewSignal(false)
	effort := ui.NewSignal(EffortMedium)
	usage := ui.NewSignal(u)
	picked := ""
	removed := ""

	tt := ui.NewTesterWith(func() {
		tok := tokens.LightTokens()
		Composer(tok, ComposerOptions{
			Input:     in,
			Streaming: streaming,
			Effort:    effort,
			Usage:     usage,
			UsageMode: UsageDetailed,
			Models: []ModelOption{
				{ID: "deepseek-chat", Label: "DeepSeek V3"},
				{ID: "gpt-4o", Label: "GPT-4o", SupportsVision: true},
			},
			SelectedModel:      sel,
			ModelPickerOpen:    open,
			OnSelectModel:      func(id string) { picked = id },
			Attachments:        atts,
			OnAttach:           func() {},
			OnRemoveAttachment: func(id string) { removed = id },
		})
	}, 640, 220, ui.TesterOptions{})
	tt.Frame()
	if !tt.HasText("cd31.pdf") || !tt.HasText("GPT-4o") {
		t.Fatalf("expected attachment chip and model picker, got %v", tt.Texts())
	}
	if err := tt.Click("Select model GPT-4o"); err != nil {
		t.Fatalf("click model option: %v", err)
	}
	tt.Frame()
	if picked != "gpt-4o" || sel.Peek() != "gpt-4o" || open.Peek() {
		t.Fatalf("unexpected model selection state: picked=%q sel=%q open=%v", picked, sel.Peek(), open.Peek())
	}
	if err := tt.Click("Remove cd31.pdf"); err != nil {
		t.Fatalf("remove attachment: %v", err)
	}
	if removed != "a1" {
		t.Fatalf("removed=%q, want a1", removed)
	}
}

func TestComposerTextAreaEnterAndShiftEnter(t *testing.T) {
	in := ui.NewSignal("")
	streaming := ui.NewSignal(false)
	var sent []string

	tt := ui.NewTester(func() {
		tok := tokens.LightTokens()
		Composer(tok, ComposerOptions{
			Input:     in,
			Streaming: streaming,
			OnSend:    func(s string) { sent = append(sent, s) },
		})
	}, 640, 220)
	tt.Frame()

	// Focus the TextArea via Tab and type line 1.
	tt.Key(0, ui.KeyTab)
	tt.Type("Line 1")
	// Shift+Enter inserts a newline instead of submitting.
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Type("Line 2")
	if len(sent) != 0 {
		t.Fatalf("Shift+Enter should not submit, got sent=%v", sent)
	}
	if in.Peek() != "Line 1\nLine 2" {
		t.Fatalf("Shift+Enter should insert newline, got %q", in.Peek())
	}

	// Plain Enter submits and clears the draft.
	tt.Key(0, ui.KeyEnter)
	if len(sent) != 1 || sent[0] != "Line 1\nLine 2" {
		t.Fatalf("Enter should submit multi-line draft, got sent=%v", sent)
	}
	if in.Peek() != "" {
		t.Fatalf("expected input cleared after submit, got %q", in.Peek())
	}
}

func TestApprovalCardEditorDiffAndFallback(t *testing.T) {
	tt := ui.NewTester(func() {
		tok := tokens.LightTokens()
		ui.Column().Children(func() {
			ApprovalCard(tok, ApprovalSpec{
				URI:          "protocol://p1",
				ExpectedHash: "abcdef123456",
				OldText:      "dose: 10 uM\nincubate: 20 min\n",
				NewText:      "dose: 20 uM\nincubate: 20 min\n",
			}, func() {}, func() {})
			ApprovalCard(tok, ApprovalSpec{
				URI:         "protocol://p2",
				DiffPreview: "- old reagent\n+ new reagent",
			}, func() {}, func() {})
		})
	}, 600, 480)
	tt.Frame()
	if tt.Image() == nil {
		t.Fatal("expected non-nil rendered image for ApprovalCard diffs")
	}
	if !tt.HasText("- old reagent") || !tt.HasText("+ new reagent") {
		t.Fatalf("expected bullet diff fallback text, got %v", tt.Texts())
	}
}

func TestAsterOrbIdleThrottledLiveFrame(t *testing.T) {
	tt := ui.NewTester(func() {
		AsterOrb(tokens.LightTokens(), OrbOptions{Size: 48, State: OrbIdle})
	}, 100, 100)
	tt.Advance(100 * time.Millisecond)
	if tt.Image() == nil {
		t.Fatal("expected non-nil rendered image for live idle AsterOrb")
	}
}

func TestAsterOrbUnreadStateAndBackwardCompat(t *testing.T) {
	// Verify backward-compatible enum order and distinct OrbUnread value.
	if OrbIdle != 0 || OrbThinking != 1 || OrbApproval != 2 || OrbOpen != 3 {
		t.Fatalf("existing OrbState constants changed: idle=%d thinking=%d approval=%d open=%d",
			OrbIdle, OrbThinking, OrbApproval, OrbOpen)
	}
	if OrbUnread == OrbIdle || OrbUnread == OrbThinking || OrbUnread == OrbApproval || OrbUnread == OrbOpen {
		t.Fatalf("OrbUnread (%d) must be distinct from existing OrbState values", OrbUnread)
	}

	for _, tc := range []struct {
		name string
		tok  tokens.Tokens
		dark bool
	}{
		{"light", tokens.LightTokens(), false},
		{"dark", tokens.DarkTokens(), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			renderOrb := func(st OrbState, size float32, static bool) []byte {
				tt := ui.NewTesterWith(func() {
					AsterOrb(tc.tok, OrbOptions{Size: size, State: st, Static: static})
				}, size+16, size+16, ui.TesterOptions{Dark: tc.dark})
				defer tt.Close()
				tt.Advance(100 * time.Millisecond)
				img := tt.Image()
				if img == nil {
					t.Fatalf("expected non-nil rendered image for state=%d size=%v", st, size)
				}
				cp := make([]byte, len(img.Pix))
				copy(cp, img.Pix)
				return cp
			}

			// Both large floating orb (60px) and compact rail/mobile orb (22px) must visibly
			// distinguish OrbUnread from OrbIdle.
			for _, sz := range []float32{60, 22} {
				idlePix := renderOrb(OrbIdle, sz, true)
				unreadPix := renderOrb(OrbUnread, sz, true)
				diffPixels := 0
				for i := 0; i+3 < len(idlePix) && i+3 < len(unreadPix); i += 4 {
					if idlePix[i] != unreadPix[i] || idlePix[i+1] != unreadPix[i+1] ||
						idlePix[i+2] != unreadPix[i+2] || idlePix[i+3] != unreadPix[i+3] {
						diffPixels++
					}
				}
				if diffPixels == 0 {
					t.Errorf("%s size=%v: OrbUnread rendered identically to OrbIdle (expected visible attention indicator)", tc.name, sz)
				}
			}

			// Live animated OrbUnread frame renders cleanly without panics or races.
			_ = renderOrb(OrbUnread, 48, false)
		})
	}
}

