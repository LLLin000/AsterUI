package craft

import (
	"testing"
	"time"

	"github.com/LLLin000/AsterUI/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCopyMorphAndChecklistRow(t *testing.T) {
	calledCopy := 0
	toggled := false
	copiedSig := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		tok := tokens.LightTokens()
		ui.Column().Style(s.Width(360), s.Padding(float32(tok.Spacing12)), s.Gap(float32(tok.Spacing8))).Children(func() {
			CopyMorphButton(tok, "copy-btn", copiedSig, "复制结果", "已复制", func() {
				calledCopy++
			})
			CheckableChecklistRow(tok, "chk-row-1", "样本裂解与分流", "前置步骤完成 · 20 min", "待确认", toggled, false, func() {
				toggled = !toggled
			})
		})
	}, 400, 240)
	tt.Frame()
	if !tt.HasText("复制结果") || !tt.HasText("样本裂解与分流") || !tt.HasText("待确认") {
		t.Fatalf("missing initial texts: %v", tt.Texts())
	}
	if err := tt.Click("复制结果"); err != nil {
		t.Fatalf("click copy: %v", err)
	}
	tt.Frame()
	if calledCopy != 1 || !copiedSig.Peek() || !tt.HasText("已复制") {
		t.Fatalf("expected copy morph state, called=%d copied=%v texts=%v", calledCopy, copiedSig.Peek(), tt.Texts())
	}
	tt.Advance(1700 * time.Millisecond)
	if copiedSig.Peek() || !tt.HasText("复制结果") {
		t.Fatalf("expected copy morph state to revert via c.After, copied=%v texts=%v", copiedSig.Peek(), tt.Texts())
	}
	if err := tt.Click("样本裂解与分流"); err != nil {
		t.Fatalf("click checklist row: %v", err)
	}
	tt.Frame()
	if !toggled {
		t.Fatalf("expected checklist row toggled true")
	}
}
