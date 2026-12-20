package components

import (
	"testing"
	"time"

	"github.com/LLLin000/AsterUI/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSelectQuietRenderOpenSelectAndThemes(t *testing.T) {
	for _, dark := range []bool{false, true} {
		mode := ui.NewSignal("planned")
		unit := ui.NewSignal(1)

		statusOpts := []SelectOption[string]{
			{Value: "planned", Label: "计划中"},
			{Value: "in_progress", Label: "进行中"},
			{Value: "completed", Label: "已完成"},
			{Value: "archived", Label: "已归档", Disabled: true},
		}
		unitOpts := []SelectOption[int]{
			{Value: 1, Label: "μL"},
			{Value: 2, Label: "mL"},
			{Value: 3, Label: "L"},
		}

		tt := ui.NewTesterWith(func() {
			tokens.Apply(ui.Current())
			ui.Column().Style(s.Padding(16), s.Gap(12), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Text("状态")
					SelectQuietString(mode, statusOpts, "实验状态")
					SelectQuiet(unit, unitOpts, "体积单位")
				})
			})
		}, 480, 360, ui.TesterOptions{Dark: dark})

		assertNoUntracked(t, tt)

		// Initial render shows current labels, not popup-only options.
		if !tt.HasText("计划中") || !tt.HasText("μL") {
			t.Fatalf("dark=%t missing initial quiet select labels, texts=%v", dark, tt.Texts())
		}
		if tt.HasText("已完成") {
			t.Fatalf("dark=%t popup should start closed", dark)
		}

		// Trigger aligns vertically centered inside horizontal row (not AlignSelf(Start)).
		lblRect, ok := tt.Find("状态")
		if !ok {
			t.Fatalf("dark=%t missing row label", dark)
		}
		trigRect, ok := tt.Find("实验状态")
		if !ok {
			t.Fatalf("dark=%t missing SelectQuietString trigger", dark)
		}
		lblCenter := lblRect.Y + lblRect.H/2
		trigCenter := trigRect.Y + trigRect.H/2
		if diff := lblCenter - trigCenter; diff < -4 || diff > 4 {
			t.Fatalf("dark=%t trigger not centered with row label: lbl=%+v trig=%+v", dark, lblRect, trigRect)
		}

		// Open SelectQuietString popup and verify options are rendered.
		if err := tt.Click("实验状态"); err != nil {
			t.Fatalf("dark=%t open SelectQuietString: %v", dark, err)
		}
		tt.Advance(200 * time.Millisecond)
		if !tt.HasText("进行中") || !tt.HasText("已完成") {
			t.Fatalf("dark=%t popup options missing after open, texts=%v", dark, tt.Texts())
		}

		// Select an option via click and verify signal updates and popup closes.
		if err := tt.Click("已完成"); err != nil {
			t.Fatalf("dark=%t click option 已完成: %v", dark, err)
		}
		tt.Advance(200 * time.Millisecond)
		if mode.Peek() != "completed" {
			t.Fatalf("dark=%t mode = %q, want %q", dark, mode.Peek(), "completed")
		}
		if !tt.HasText("已完成") || tt.HasText("进行中") {
			t.Fatalf("dark=%t expected updated trigger label and closed popup, texts=%v", dark, tt.Texts())
		}

		// Flip theme dynamically and verify generic SelectQuiet[int] still opens and selects cleanly.
		tt.SetDark(!dark)
		tt.Frame()
		if err := tt.Click("体积单位"); err != nil {
			t.Fatalf("dark=%t open SelectQuiet after theme flip: %v", dark, err)
		}
		tt.Advance(200 * time.Millisecond)
		if !tt.HasText("mL") {
			t.Fatalf("dark=%t generic SelectQuiet popup missing option mL, texts=%v", dark, tt.Texts())
		}
		if err := tt.Click("mL"); err != nil {
			t.Fatalf("dark=%t select mL: %v", dark, err)
		}
		tt.Advance(200 * time.Millisecond)
		if unit.Peek() != 2 {
			t.Fatalf("dark=%t unit = %d, want 2", dark, unit.Peek())
		}
		if tt.Image() == nil {
			t.Fatalf("dark=%t nil image after render", dark)
		}
	}
}

func TestSelectQuietEmptyPlaceholderAndScrollCap(t *testing.T) {
	picked := ui.NewSignal("")
	many := make([]SelectOption[string], 24)
	for i := range many {
		label := "Option " + string(rune('A'+i))
		many[i] = SelectOption[string]{Value: label, Label: label}
	}

	tt := ui.NewTester(func() {
		tokens.Apply(ui.Current())
		ui.Column().Style(s.Padding(16), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			SelectQuietString(picked, many, "Long list")
		})
	}, 420, 480)

	assertNoUntracked(t, tt)
	if !tt.HasText("请选择…") {
		t.Fatalf("expected placeholder when value unselected, texts=%v", tt.Texts())
	}

	if err := tt.Click("Long list"); err != nil {
		t.Fatalf("open long SelectQuietString: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("Option A") {
		t.Fatalf("expected Option A visible in popup, texts=%v", tt.Texts())
	}
	if err := tt.Click("Option B"); err != nil {
		t.Fatalf("click Option B: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	if picked.Peek() != "Option B" {
		t.Fatalf("picked = %q, want %q", picked.Peek(), "Option B")
	}
}
