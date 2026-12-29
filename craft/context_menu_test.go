package craft

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/icons/lucide"
	"github.com/LLLin000/AsterUI/tokens"
)

func TestContextMenuQuickStripDesktopAndMobileLightDark(t *testing.T) {
	for _, dark := range []bool{false, true} {
		name := "light"
		if dark {
			name = "dark"
		}
		t.Run(name, func(t *testing.T) {
			cutCount := 0
			copyCount := 0
			pasteCount := 0
			boldCount := 0
			itemCount := 0

			tt := ui.NewTesterWith(func() {
				tok := tokens.TokensFor(tokens.PresetPaper, dark, true)
				ui.Box().Style(s.Width(800), s.Height(600), s.Padding(float32(tok.Spacing24))).Children(func() {
					target := ui.ButtonBase().Label("editor-canvas").Style(
						s.Width(200), s.Height(48),
						s.Background(tok.Elevated),
					).Children(func() {
						ui.Text("Editor Canvas")
					})
					ContextMenu(tok, target, func(m *Menu) {
						m.QuickStrip(
							QuickAction{
								Icon:    lucide.Scissors(),
								Label:   "剪切",
								Tooltip: "剪切 " + ui.ShortcutText(ui.Cmd, ui.KeyX),
								OnClick: func() { cutCount++ },
							},
							QuickAction{
								Icon:     lucide.ClipboardPaste(),
								Label:    "粘贴",
								Tooltip:  "粘贴 " + ui.ShortcutText(ui.Cmd, ui.KeyV),
								Disabled: true,
								OnClick:  func() { pasteCount++ },
							},
							QuickAction{
								Icon:    lucide.Copy(),
								Label:   "复制",
								Tooltip: "复制 " + ui.ShortcutText(ui.Cmd, ui.KeyC),
								OnClick: func() { copyCount++ },
							},
							QuickAction{
								Text:    "B",
								Label:   "加粗",
								Tooltip: "加粗 " + ui.ShortcutText(ui.Cmd, ui.KeyB),
								Active:  true,
								OnClick: func() { boldCount++ },
							},
						)
						m.Item("转为表格").OnClick(func() { itemCount++ })
					})
				})
			}, 800, 600, ui.TesterOptions{Dark: dark})

			assertNoUntracked(t, tt)

			// 1. Open desktop context menu via right-click and let enter transition settle.
			if err := tt.RightClick("editor-canvas"); err != nil {
				t.Fatalf("RightClick: %v", err)
			}
			tt.Advance(250 * time.Millisecond)
			if !tt.HasText("转为表格") || !tt.HasText("B") {
				t.Fatalf("expected QuickStrip glyph 'B' and item '转为表格', got %v", tt.Texts())
			}

			// 2. Verify horizontal equal-height layout of QuickStrip actions.
			cutRect, ok := tt.Find("剪切")
			if !ok {
				t.Fatal("missing QuickStrip button '剪切'")
			}
			copyRect, ok := tt.Find("复制")
			if !ok {
				t.Fatal("missing QuickStrip button '复制'")
			}
			boldRect, ok := tt.Find("加粗")
			if !ok {
				t.Fatal("missing QuickStrip button '加粗'")
			}
			if cutRect.H < 28 || copyRect.H < 28 || boldRect.H < 28 {
				t.Fatalf("expected desktop QuickStrip height >= 28px, got cut=%g copy=%g bold=%g", cutRect.H, copyRect.H, boldRect.H)
			}
			if !(cutRect.X < copyRect.X && copyRect.X < boldRect.X) {
				t.Fatalf("expected QuickStrip buttons left-to-right, got X=(%g, %g, %g)", cutRect.X, copyRect.X, boldRect.X)
			}
			if cutRect.Y != copyRect.Y || copyRect.Y != boldRect.Y {
				t.Fatalf("expected QuickStrip buttons aligned on single row, got Y=(%g, %g, %g)", cutRect.Y, copyRect.Y, boldRect.Y)
			}

			// 3. Clicking disabled QuickAction must NOT fire callback and must keep menu open.
			_ = tt.Click("粘贴")
			if pasteCount != 0 {
				t.Fatalf("disabled QuickAction fired: pasteCount=%d", pasteCount)
			}
			if !tt.HasText("转为表格") {
				t.Fatal("clicking disabled QuickAction should keep context menu open")
			}

			// 4. Clicking enabled QuickAction fires callback and closes menu.
			if err := tt.Click("复制"); err != nil {
				t.Fatalf("Click 复制: %v", err)
			}
			if copyCount != 1 {
				t.Fatalf("copyCount = %d, want 1", copyCount)
			}
			tt.Advance(200 * time.Millisecond)
			if tt.HasText("转为表格") {
				t.Fatal("menu should close after clicking QuickAction")
			}

			// 5. Keyboard navigation: Down highlights QuickStrip -> Right skips disabled 粘贴 to 复制 -> Enter triggers 复制.
			if err := tt.RightClick("editor-canvas"); err != nil {
				t.Fatalf("RightClick (keyboard): %v", err)
			}
			tt.Key(0, ui.KeyDown)
			tt.Frame()
			// Move right once: index 0 (剪切) -> skips index 1 (disabled 粘贴) -> lands on index 2 (复制).
			tt.Key(0, ui.KeyRight)
			tt.Frame()
			// Move right again -> index 3 (加粗).
			tt.Key(0, ui.KeyRight)
			tt.Frame()
			// Move left back to index 2 (复制).
			tt.Key(0, ui.KeyLeft)
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			tt.Advance(200 * time.Millisecond)
			if copyCount != 2 {
				t.Fatalf("keyboard Left/Right/Enter on QuickStrip: copyCount = %d, want 2 (cut=%d bold=%d)", copyCount, cutCount, boldCount)
			}
			if tt.HasText("转为表格") {
				t.Fatal("menu should close after keyboard Enter on QuickStrip")
			}

			// 6. Keyboard Down from QuickStrip reaches regular item below.
			if err := tt.RightClick("editor-canvas"); err != nil {
				t.Fatalf("RightClick (down to item): %v", err)
			}
			tt.Key(0, ui.KeyDown)
			tt.Frame()
			tt.Key(0, ui.KeyDown)
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			tt.Advance(200 * time.Millisecond)
			if itemCount != 1 {
				t.Fatalf("itemCount = %d, want 1", itemCount)
			}

			// 7. Mobile viewport (402x874) upgrades QuickStrip to 44px touch bar inside MobileSheet.
			tt.Resize(402, 874)
			targetRect, ok := tt.Find("editor-canvas")
			if !ok {
				t.Fatal("missing editor-canvas on mobile")
			}
			tt.FingerDown(targetRect.Center())
			tt.Advance(600 * time.Millisecond)
			tt.FingerUp(targetRect.Center())
			tt.Advance(400 * time.Millisecond)

			if _, ok := tt.Find("快捷操作条"); !ok {
				t.Fatalf("missing mobile QuickStrip bar; texts=%v", tt.Texts())
			}
			mBoldRect, ok := tt.Find("加粗")
			if !ok {
				t.Fatal("missing mobile QuickStrip button '加粗'")
			}
			if mBoldRect.H < 44 {
				t.Fatalf("mobile QuickStrip button height = %g, want >= 44dp", mBoldRect.H)
			}
			_ = tt.Click("粘贴")
			if pasteCount != 0 {
				t.Fatalf("mobile disabled QuickAction fired: pasteCount=%d", pasteCount)
			}
			if err := tt.Click("加粗"); err != nil {
				t.Fatalf("mobile Click 加粗: %v", err)
			}
			if boldCount != 1 {
				t.Fatalf("boldCount = %d, want 1", boldCount)
			}
		})
	}
}

func TestContextMenuQuickStripAllDisabledAndEmpty(t *testing.T) {
	itemCount := 0
	tt := ui.NewTester(func() {
		tok := tokens.LightTokens()
		ui.Box().Style(s.Width(600), s.Height(400), s.Padding(float32(tok.Spacing16))).Children(func() {
			target := ui.ButtonBase().Label("all-disabled-target").Style(s.Width(160), s.Height(40)).Children(func() {
				ui.Text("Target")
			})
			ContextMenu(tok, target, func(m *Menu) {
				m.QuickStrip() // empty no-op
				m.QuickStrip(
					QuickAction{Text: "X", Label: "剪切", Disabled: true},
					QuickAction{Text: "V", Label: "粘贴", Disabled: true},
				)
				m.Item("唯一可用项").OnClick(func() { itemCount++ })
			})
		})
	}, 600, 400)

	assertNoUntracked(t, tt)

	if err := tt.RightClick("all-disabled-target"); err != nil {
		t.Fatalf("RightClick: %v", err)
	}
	// Down skips all-disabled QuickStrip and lands directly on the enabled item.
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Advance(200 * time.Millisecond)
	if itemCount != 1 {
		t.Fatalf("itemCount = %d, want 1 (all-disabled QuickStrip should be skipped by keyboard)", itemCount)
	}
}
