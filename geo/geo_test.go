package geo

import (
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/icons/lucide"
	"github.com/LLLin000/AsterUI/tokens"
)

func countNonUniformPixels(img *image.RGBA) int {
	if img == nil {
		return 0
	}
	b := img.Bounds()
	if b.Empty() {
		return 0
	}
	ref := img.RGBAAt(b.Min.X, b.Min.Y)
	diff := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			px := img.RGBAAt(x, y)
			if px != ref {
				diff++
			}
		}
	}
	return diff
}

func assertNoUntracked(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if untracked := tt.Untracked(); len(untracked) > 0 {
		t.Fatalf("unexpected untracked signal reads: %v", untracked)
	}
}

func TestAllPrimitivesRenderNonEmptyPixels(t *testing.T) {
	for _, preset := range []tokens.Preset{tokens.PresetPaper, tokens.PresetWarm, tokens.PresetAmber, tokens.PresetZinc} {
		for _, dark := range []bool{false, true} {
			tok := tokens.TokensForConfig(preset, tokens.DensityDefault, dark, true, 1.0)
			tt := ui.NewTesterWith(func() {
				sel := ui.NewSignal("run")
				ui.Column().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Background(tok.Surface),
					s.Padding(12),
					s.Gap(8),
				).Children(func() {
					ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
						StatusGlyph(tok, StatusDraft)
						StatusGlyph(tok, StatusPlanned)
						StatusGlyph(tok, StatusActive, WithStatusProgress(0.65))
						StatusGlyph(tok, StatusDone)
						StatusGlyph(tok, StatusDone, WithSignalDone())
						StatusGlyph(tok, StatusExcluded)
						StatusGlyph(tok, StatusBlocked)
						StatusGlyph(tok, StatusOverdue)
						StatusGlyph(tok, StatusDanger)
						StatusGlyph(tok, StatusLocked)
					})
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						ProgressRing(tok, 0.0)
						ProgressRing(tok, 0.5)
						ProgressRing(tok, 1.0)
						ProgressRing(tok, 0.72, WithProgressStyle(StyleRing), WithProgressSize(24))
						ProgressRing(tok, 0.90, WithProgressStyle(StyleRing), WithCountdownWarn(true), WithProgressSize(34))
					})
					RatioBar(tok, []RatioSegment{
						{Fraction: 0.80, Color: tok.TextMuted},
						{Fraction: 0.19, Color: tok.Accent},
						{Fraction: 0.01, Color: tok.Warning}, // <2% trace
					}, WithOverfill(0.15), WithRatioWidth(220))
					RangeGauge(tok, 50, 20, 80, WithRangeWidth(200))
					RangeGauge(tok, 5, 20, 80, WithOutOfRangeState(RangeBelow), WithRangeWidth(200))
					RangeGauge(tok, 120, 20, 80, WithOutOfRangeState(RangeAbove), WithRangeWidth(200))
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						DotMatrix(tok, 3, 3, WithRole(DotControl))
						DotMatrix(tok, 4, 2, WithRole(DotTreatment))
						DotMatrix(tok, 2, 2, WithRole(DotBlank))
						DotMatrix(tok, 1, 9) // automatic pseudoreplication warning
					})
					SegmentIconBar(tok, sel, []SegmentIconOption[string]{
						{Value: "edit", Icon: lucide.Pencil(), Label: "编辑"},
						{Value: "run", Icon: lucide.FlaskConical(), Label: "执行"},
						{Value: "review", Icon: lucide.RotateCcwClock(), Label: "回顾"},
					})
					StepRail(tok, []StepRailNode{
						{Label: "Prepare", State: StatusDone},
						{Label: "Mix", State: StatusActive, Progress: 0.5, Active: true},
						{Label: "QC", State: StatusBlocked},
					})
					StepRail(tok, []StepRailNode{
						{Index: "01", Label: "Seed", Meta: "Done", State: StatusDone},
						{Index: "02", Label: "Treat", Meta: "50%", State: StatusActive, Progress: 0.5, Active: true},
						{Index: "03", Label: "Read", Meta: "Next", State: StatusPlanned},
					}, WithStepAxis(AxisVertical))
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						DensityMeter(tok, 0.0)
						DensityMeter(tok, 0.2)
						DensityMeter(tok, 0.85)
						DensityMeter(tok, 0.6, WithDensityStyle(DensityDiscrete), WithDensityBars(5))
					})
				})
			}, 480, 460, ui.TesterOptions{Dark: dark})

			tt.Advance(100 * time.Millisecond)
			assertNoUntracked(t, tt)
			img := tt.Image()
			if img == nil {
				t.Fatalf("preset=%s dark=%t: nil rendered image", preset, dark)
			}
			if got := countNonUniformPixels(img); got < 500 {
				t.Fatalf("preset=%s dark=%t: expected rich rendered geometry, got only %d non-uniform pixels", preset, dark, got)
			}
		}
	}
}

func TestSegmentIconBarInteractionAndModes(t *testing.T) {
	tok := tokens.TokensForConfig(tokens.PresetPaper, tokens.DensityDefault, false, true, 1.0)
	sel := ui.NewSignal("edit")
	mode := ui.NewSignal(ModeActiveExpanded)

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Background(tok.Surface), s.Padding(16), s.Gap(12)).Children(func() {
			ui.DynamicOn(mode.Get, func(m SegmentBarMode) {
				SegmentIconBar(tok, sel, []SegmentIconOption[string]{
					{Value: "edit", Icon: lucide.Pencil(), Label: "编辑", Short: "编辑"},
					{Value: "run", Icon: lucide.FlaskConical(), Label: "执行", Short: "执行"},
					{Value: "review", Icon: lucide.RotateCcwClock(), Label: "回顾", Short: "回顾"},
				}, WithSegmentMode(m), WithSegmentLabel("Workspace Mode"))
			})
		})
	}, 400, 120)

	tt.Advance(120 * time.Millisecond)
	assertNoUntracked(t, tt)
	editR, ok := tt.Find("编辑")
	if !ok {
		t.Fatal("expected button '编辑'")
	}
	runR, ok := tt.Find("执行")
	if !ok {
		t.Fatal("expected button '执行'")
	}
	if editR.W <= runR.W+8 {
		t.Fatalf("ModeActiveExpanded: expected active '编辑' width (%.1f) > inactive '执行' width (%.1f)", editR.W, runR.W)
	}

	if err := tt.Click("执行"); err != nil {
		t.Fatalf("click '执行': %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	assertNoUntracked(t, tt)
	if got := sel.Peek(); got != "run" {
		t.Fatalf("selected signal = %q, want %q", got, "run")
	}
	editR, _ = tt.Find("编辑")
	runR, _ = tt.Find("执行")
	if runR.W <= editR.W+8 {
		t.Fatalf("ModeActiveExpanded after click: expected active '执行' width (%.1f) > inactive '编辑' width (%.1f)", runR.W, editR.W)
	}

	// Switch to ModeIconOnly: all buttons compact & equal width.
	mode.Set(ModeIconOnly)
	tt.Advance(120 * time.Millisecond)
	assertNoUntracked(t, tt)
	editR, _ = tt.Find("编辑")
	runR, _ = tt.Find("执行")
	if editR.W > 36 || runR.W > 36 {
		t.Fatalf("ModeIconOnly: expected compact icon-only widths <=36, got edit=%.1f run=%.1f", editR.W, runR.W)
	}

	// Switch to ModeAlwaysLabel: all buttons expanded with visible labels.
	mode.Set(ModeAlwaysLabel)
	tt.Advance(120 * time.Millisecond)
	assertNoUntracked(t, tt)
	for _, lbl := range []string{"编辑", "执行", "回顾"} {
		r, ok := tt.Find(lbl)
		if !ok || r.W < 42 {
			t.Fatalf("ModeAlwaysLabel: expected expanded button %q width >=42, got ok=%t w=%.1f", lbl, ok, r.W)
		}
	}
}

func TestEdgeCasesNoPanics(t *testing.T) {
	tok := tokens.TokensForConfig(tokens.PresetAmber, tokens.DensityDefault, true, true, 1.0)
	tt := ui.NewTesterWith(func() {
		ui.Column().Style(s.Width(s.Fill), s.Background(tok.Surface), s.Padding(8), s.Gap(8)).Children(func() {
			// Extreme / degenerate progress values.
			ProgressRing(tok, -1.5)
			ProgressRing(tok, 2.5)
			ProgressRing(tok, 0, WithProgressStyle(StyleRing))
			ProgressRing(tok, 1, WithProgressStyle(StyleRing))
			// Empty & trace ratio bars.
			RatioBar(tok, nil)
			RatioBar(tok, []RatioSegment{{Fraction: 0.001, Color: tok.Warning}, {Fraction: 0, Color: tok.Accent}}, WithOverfill(0.5))
			// Inverted / degenerate range bounds.
			RangeGauge(tok, 50, 80, 20)
			RangeGauge(tok, 50, 50, 50)
			RangeGauge(tok, -999, 10, 90, WithRangeBounds(0, 100))
			RangeGauge(tok, 999, 10, 90, WithRangeBounds(0, 100))
			// Zero & large dot matrices (truncation caps).
			DotMatrix(tok, 0, 0)
			DotMatrix(tok, 1, 9) // pseudoreplication
			DotMatrix(tok, 12, 20)
			// Empty step rails.
			StepRail(tok, nil)
			StepRail(tok, nil, WithStepAxis(AxisVertical))
			// Extreme density meters.
			DensityMeter(tok, -0.5)
			DensityMeter(tok, 1.8)
			DensityMeter(tok, 0.0, WithDensityStyle(DensityDiscrete), WithDensityBars(6))
			DensityMeter(tok, 1.0, WithDensityStyle(DensityDiscrete), WithDensityBars(6))
		})
	}, 320, 420, ui.TesterOptions{Dark: true})

	tt.Advance(100 * time.Millisecond)
	assertNoUntracked(t, tt)
	if tt.Image() == nil {
		t.Fatal("nil image on edge cases")
	}
}

func TestStepRailClickCallback(t *testing.T) {
	tok := tokens.LightTokens()
	clicked := -1
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(320), s.Background(tok.Surface), s.Padding(8)).Children(func() {
			StepRail(tok, []StepRailNode{
				{Label: "Alpha", State: StatusDone},
				{Label: "Beta", State: StatusActive, Active: true},
				{Label: "Gamma", State: StatusPlanned},
			}, WithStepNodeClick(func(idx int, _ StepRailNode) {
				clicked = idx
			}))
		})
	}, 360, 120)

	tt.Frame()
	if err := tt.Click("Beta"); err != nil {
		t.Fatalf("click Beta: %v", err)
	}
	if clicked != 1 {
		t.Fatalf("clicked = %d, want 1", clicked)
	}
}
