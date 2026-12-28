package craft

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/icons/lucide"
	"github.com/LLLin000/AsterUI/motion"
	"github.com/LLLin000/AsterUI/tokens"
)

func assertNoUntracked(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if untracked := tt.Untracked(); len(untracked) > 0 {
		t.Fatalf("unexpected untracked signal reads: %v", untracked)
	}
}

func TestPointInSafeTriangle(t *testing.T) {
	// Right-opening submenu: exit origin on left (100, 150), submenu left edge at x=200, y in [100, 220].
	origin := [2]float32{100, 150}
	topEdge := [2]float32{200, 100}
	botEdge := [2]float32{200, 220}

	cases := []struct {
		name string
		p    [2]float32
		a    [2]float32
		b    [2]float32
		c    [2]float32
		want bool
	}{
		{"inside right-opening corridor", [2]float32{160, 155}, origin, topEdge, botEdge, true},
		{"on origin vertex", origin, origin, topEdge, botEdge, true},
		{"on top-edge vertex", topEdge, origin, topEdge, botEdge, true},
		{"outside above corridor", [2]float32{150, 90}, origin, topEdge, botEdge, false},
		{"outside below corridor", [2]float32{150, 230}, origin, topEdge, botEdge, false},
		{"behind origin", [2]float32{80, 150}, origin, topEdge, botEdge, false},
		// Left-opening submenu: exit origin at (300, 150), submenu right edge at x=200, y in [100, 220].
		{"inside left-opening corridor", [2]float32{240, 155}, [2]float32{300, 150}, [2]float32{200, 100}, [2]float32{200, 220}, true},
		{"outside left-opening below", [2]float32{240, 225}, [2]float32{300, 150}, [2]float32{200, 100}, [2]float32{200, 220}, false},
	}

	for _, tc := range cases {
		if got := PointInSafeTriangle(tc.p, tc.a, tc.b, tc.c); got != tc.want {
			t.Errorf("%s: PointInSafeTriangle(%v, %v, %v, %v) = %t, want %t", tc.name, tc.p, tc.a, tc.b, tc.c, got, tc.want)
		}
	}
}

func TestSurfacesAndOpticalLightAndDark(t *testing.T) {
	for _, dark := range []bool{false, true} {
		name := "light"
		if dark {
			name = "dark"
		}
		t.Run(name, func(t *testing.T) {
			actionClicks := 0
			inlineClicks := 0

			tt := ui.NewTesterWith(func() {
				tok := tokens.TokensFor(tokens.PresetPaper, dark, true)
				ui.Column().Style(s.Width(600), s.Padding(16), s.Gap(12), tokens.CanvasStyle(tok)).Children(func() {
					ElevationCard(tok).Label("elev-card").Style(s.Padding(12), s.Gap(8)).Children(func() {
						ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
							IconBox(tok, lucide.FlaskConical(), tok.Accent).Label("icon-box")
							ui.Text("Protocol Card").Style(s.TextColor(tok.Text))
						})
						RecessedWell(tok).Label("recessed-well").Style(s.Padding(4, 8)).Children(func() {
							ShortcutKeycaps(tok, "Ctrl", "K")
							Keycap(tok, "Cmd+Shift+P / F1")
						})
					})

					ElevationFloating(tok).Label("elev-floating").Style(s.Padding(8)).Children(func() {
						ui.Text("Floating Surface").Style(s.TextColor(tok.Text))
					})

					EmptyBanner(tok, EmptyBannerOptions{
						Icon:        lucide.Inbox(),
						Title:       "No Runs Yet",
						Subtitle:    "Create your first experiment run.",
						ActionLabel: "New Run",
						Shortcuts:   []string{"Ctrl", "N"},
						OnAction:    func() { actionClicks++ },
					})

					InlineBanner(tok, InlineBannerOptions{
						Icon:        lucide.TriangleAlert(),
						Tone:        BannerWarning,
						Message:     "Check incubation temperature",
						ActionLabel: "Inspect",
						OnAction:    func() { inlineClicks++ },
					})
				})
			}, 640, 600, ui.TesterOptions{Dark: dark})

			assertNoUntracked(t, tt)

			if _, ok := tt.Find("elev-card"); !ok {
				t.Fatal("missing elev-card")
			}
			if _, ok := tt.Find("elev-floating"); !ok {
				t.Fatal("missing elev-floating")
			}
			if _, ok := tt.Find("recessed-well"); !ok {
				t.Fatal("missing recessed-well")
			}
			ib, ok := tt.Find("icon-box")
			if !ok {
				t.Fatal("missing icon-box")
			}
			if ib.W != 24 || ib.H != 24 {
				t.Fatalf("IconBox size = %gx%g, want 24x24", ib.W, ib.H)
			}

			if !tt.HasText("No Runs Yet") || !tt.HasText("Check incubation temperature") {
				t.Fatalf("missing banner texts in %v", tt.Texts())
			}

			if err := tt.Click("New Run"); err != nil {
				t.Fatalf("Click New Run: %v", err)
			}
			if err := tt.Click("Inspect"); err != nil {
				t.Fatalf("Click Inspect: %v", err)
			}
			if actionClicks != 1 || inlineClicks != 1 {
				t.Fatalf("clicks = (%d, %d), want (1, 1)", actionClicks, inlineClicks)
			}
		})
	}

	if got := MiddleTruncate("EXP-2026-Plate01-WellA01.csv", 16); got != "EXP-20…llA01.csv" {
		t.Fatalf("MiddleTruncate = %q", got)
	}
}

func TestApplyElevationPreservesRowDirection(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, level := range []Elevation{LevelSurface, LevelCard, LevelFloating} {
			tt := ui.NewTesterWith(func() {
				tok := tokens.TokensFor(tokens.PresetPaper, dark, true)
				ui.Column().Style(s.Width(400), s.Padding(16)).Children(func() {
					ApplyElevation(ui.Row().Label("elev-row"), tok, level).Style(
						s.Width(s.Fill),
						s.Padding(float32(tok.Spacing12)),
						s.Gap(float32(tok.Spacing8)),
						s.Align(s.Center),
					).Children(func() {
						ui.Box().Label("row-left").Style(s.Width(80), s.Height(24))
						ui.Box().Label("row-right").Style(s.Width(80), s.Height(24))
					})
				})
			}, 420, 160, ui.TesterOptions{Dark: dark})

			assertNoUntracked(t, tt)

			left, ok := tt.Find("row-left")
			if !ok {
				t.Fatalf("dark=%t level=%d: missing row-left", dark, level)
			}
			right, ok := tt.Find("row-right")
			if !ok {
				t.Fatalf("dark=%t level=%d: missing row-right", dark, level)
			}
			if right.X <= left.X || right.Y != left.Y {
				t.Fatalf("dark=%t level=%d: ApplyElevation broke horizontal Row layout: left=%+v right=%+v", dark, level, left, right)
			}
		}
	}
}

func TestSharedPillAndNumericRoll(t *testing.T) {
	defer motion.SetReduceMotion(false)
	motion.SetReduceMotion(false)

	var tab *ui.Signal[string]
	var count *ui.Signal[int]

	tt := ui.NewTester(func() {
		tok := tokens.LightTokens()
		tab = ui.NewSignal("overview")
		count = ui.NewSignal(12)

		ui.Column().Style(s.Width(400), s.Padding(16), s.Gap(12)).Children(func() {
			SharedPill(tok, tab, []SharedPillOption[string]{
				{Value: "overview", Label: "Overview"},
				{Value: "samples", Label: "Samples"},
				{Value: "plate", Label: "Plate", Disabled: true},
			}, SharedPillOptions{Label: "View Mode"})
			NumericRollInt(tok, count, "%d runs")
		})
	}, 420, 200)

	assertNoUntracked(t, tt)
	if !tt.HasText("12 runs") {
		t.Fatalf("expected initial '12 runs', got %v", tt.Texts())
	}

	if err := tt.Click("Samples"); err != nil {
		t.Fatalf("Click Samples: %v", err)
	}
	if tab.Peek() != "samples" {
		t.Fatalf("tab = %q, want samples", tab.Peek())
	}
	if !tt.Animating() {
		t.Fatal("expected SharedPill transition to animate")
	}
	tt.Advance(500 * time.Millisecond)
	if tt.Animating() {
		t.Fatal("expected SharedPill animation to settle after 500ms")
	}

	// Disabled option should not activate.
	if err := tt.Click("Plate"); err == nil && tab.Peek() == "plate" {
		t.Fatal("disabled SharedPill option should not select")
	}

	count.Set(48)
	tt.Frame()
	if !tt.HasText("48 runs") {
		t.Fatalf("expected updated '48 runs', got %v", tt.Texts())
	}
	tt.Advance(500 * time.Millisecond)
}

func TestScrubNumberDragAndInlineEdit(t *testing.T) {
	var val *ui.Signal[float64]
	var committedFrom, committedTo float64
	commits := 0

	tt := ui.NewTester(func() {
		tok := tokens.LightTokens()
		val = ui.NewSignal(10.0)
		ui.Row().Style(s.Width(300), s.Padding(16)).Children(func() {
			ScrubNumber(tok, val, ScrubNumberOptions{
				Label:       "Conc",
				Unit:        "mM",
				Min:         0,
				Max:         100,
				Step:        1,
				Decimals:    0,
				Sensitivity: 4,
				Width:       180,
				OnCommit: func(from, to float64) {
					commits++
					committedFrom, committedTo = from, to
				},
			})
		})
	}, 320, 120)

	assertNoUntracked(t, tt)
	box, ok := tt.Find("Conc 10 mM")
	if !ok {
		t.Fatalf("missing scrub pill, texts=%v", tt.Texts())
	}

	// Drag right 40px -> +10 steps (4px per step) => 20.
	from := box.Center()
	to := ui.Point{X: from.X + 40, Y: from.Y}
	tt.Drag(from, to)
	if val.Peek() != 20 {
		t.Fatalf("after drag val = %g, want 20", val.Peek())
	}
	if commits != 1 || committedFrom != 10 || committedTo != 20 {
		t.Fatalf("OnCommit = (count=%d, from=%g, to=%g), want (1, 10, 20)", commits, committedFrom, committedTo)
	}

	// Click without dragging enters inline edit mode.
	if err := tt.Click("Conc 20 mM"); err != nil {
		t.Fatalf("Click scrub pill for edit: %v", err)
	}
	if _, ok := tt.Find("确认"); !ok {
		t.Fatal("expected inline edit confirm button")
	}
	// Replace value via keyboard typing (SelectAll / Backspace or direct Set? TextInput auto-focuses).
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("42")
	tt.Key(0, ui.KeyEnter)
	if val.Peek() != 42 {
		t.Fatalf("after inline edit Enter val = %g, want 42", val.Peek())
	}
	if commits != 2 || committedFrom != 20 || committedTo != 42 {
		t.Fatalf("after inline edit OnCommit = (count=%d, from=%g, to=%g), want (2, 20, 42)", commits, committedFrom, committedTo)
	}

	// Shift = 10x step: 4px drag -> +10 steps => 52.
	box, ok = tt.Find("Conc 42 mM")
	if !ok {
		t.Fatalf("missing updated scrub pill, texts=%v", tt.Texts())
	}
	p := box.Center()
	tt.PressButton(p, 0, 1)
	tt.HoldModifiers(ui.Shift)
	tt.MoveTo(ui.Point{X: p.X + 4, Y: p.Y})
	if val.Peek() != 52 {
		t.Fatalf("after Shift drag val = %g, want 52", val.Peek())
	}
	// Alt = 0.1x (40px per step): 20px drag does not step, 40px drag steps +1 => 53.
	tt.HoldModifiers(ui.Alt)
	tt.MoveTo(ui.Point{X: p.X + 24, Y: p.Y})
	if val.Peek() != 52 {
		t.Fatalf("after 20px Alt drag val = %g, want 52", val.Peek())
	}
	tt.MoveTo(ui.Point{X: p.X + 44, Y: p.Y})
	if val.Peek() != 53 {
		t.Fatalf("after 40px Alt drag val = %g, want 53", val.Peek())
	}
	tt.HoldModifiers(0)
	tt.ReleaseButton(ui.Point{X: p.X + 44, Y: p.Y}, 0)
	if commits != 3 || committedFrom != 42 || committedTo != 53 {
		t.Fatalf("after modifier drag OnCommit = (count=%d, from=%g, to=%g), want (3, 42, 53)", commits, committedFrom, committedTo)
	}
}

func TestListItemProgressiveDisclosureAndFilterBar(t *testing.T) {
	clicked := 0
	var fb *FilterBarState

	tt := ui.NewTester(func() {
		tok := tokens.LightTokens()
		fb = NewFilterBarState()
		ui.Column().Style(s.Width(720), s.Padding(16), s.Gap(12)).Children(func() {
			FilterBar(tok, fb, []FilterField{
				{
					Key:   "status",
					Label: "Status",
					Options: []FilterOption{
						{Value: "ready", Label: "Ready"},
						{Value: "archived", Label: "Archived"},
					},
				},
			}, []SavedFilterView{
				{ID: "all", Label: "All"},
				{ID: "ready", Label: "Ready Only", Filters: []ActiveFilter{{FieldKey: "status", Value: "ready"}}},
			}, "Search items...")

			ListItem(tok, ListItemOptions{
				Title:    "Protocol Alpha",
				Subtitle: "24 wells · PBS",
				EndSlot: func() {
					ui.Text("StaticMeta")
				},
				HoverEndSlot: func() {
					ui.Text("QuickRun")
				},
				OnClick: func() { clicked++ },
			})
		})
	}, 760, 420)

	assertNoUntracked(t, tt)

	if !tt.HasText("StaticMeta") || tt.HasText("QuickRun") {
		t.Fatalf("expected StaticMeta before hover, texts=%v", tt.Texts())
	}
	if err := tt.Hover("Protocol Alpha"); err != nil {
		t.Fatalf("Hover ListItem: %v", err)
	}
	if !tt.HasText("QuickRun") || tt.HasText("StaticMeta") {
		t.Fatalf("expected QuickRun on hover, texts=%v", tt.Texts())
	}

	if err := tt.Click("Protocol Alpha"); err != nil {
		t.Fatalf("Click ListItem: %v", err)
	}
	if clicked != 1 {
		t.Fatalf("clicked = %d, want 1", clicked)
	}

	// Saved view & filter popover interaction.
	if err := tt.Click("Ready Only"); err != nil {
		t.Fatalf("Click Ready Only: %v", err)
	}
	if len(fb.Active.Peek()) != 1 || fb.Active.Peek()[0].Value != "ready" {
		t.Fatalf("active filters = %+v", fb.Active.Peek())
	}
	if err := tt.Click("清空筛选"); err != nil {
		t.Fatalf("Click 清空筛选: %v", err)
	}
	if len(fb.Active.Peek()) != 0 {
		t.Fatalf("expected empty filters after clear, got %+v", fb.Active.Peek())
	}

	if err := tt.Click("+ 筛选"); err != nil {
		t.Fatalf("Click + 筛选: %v", err)
	}
	if err := tt.Click("Archived"); err != nil {
		t.Fatalf("Click Archived option: %v", err)
	}
	if !fb.HasFilter("status", "archived") {
		t.Fatal("expected status=archived filter active")
	}
}

func TestSidePeekDesktopAndMobile(t *testing.T) {
	var open *ui.Signal[bool]

	tt := ui.NewTester(func() {
		tok := tokens.LightTokens()
		open = ui.NewSignal(false)
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Text("Workspace")
		})
		SidePeek(tok, open, SidePeekOptions{
			Title:     "Run Inspector",
			Subtitle:  "Sample A1",
			BackLabel: "Back",
		}, func() {
			ui.Text("Inspector Body")
		})
	}, 1024, 768)

	assertNoUntracked(t, tt)

	open.Set(true)
	tt.Frame()
	if !tt.HasText("Run Inspector") || !tt.HasText("Inspector Body") {
		t.Fatalf("desktop SidePeek not rendered: %v", tt.Texts())
	}
	// Escape closes SidePeek.
	tt.Key(0, ui.KeyEscape)
	tt.Advance(300 * time.Millisecond)
	if open.Peek() {
		t.Fatal("expected Escape to close SidePeek")
	}

	// Resize to mobile 402x874 and reopen.
	tt.Resize(402, 874)
	open.Set(true)
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText("Back") || !tt.HasText("Run Inspector") {
		t.Fatalf("mobile SidePeek not rendered: %v", tt.Texts())
	}
	if err := tt.Click("Back"); err != nil {
		t.Fatalf("Click Back: %v", err)
	}
	if open.Peek() {
		t.Fatal("expected Back button to close mobile SidePeek")
	}
}

func TestDesktopContextMenuSafeTriangleAndDelays(t *testing.T) {
	copied := 0
	exportedCSV := 0

	tt := ui.NewTester(func() {
		tok := tokens.LightTokens()
		ui.Box().Style(s.Width(800), s.Height(600), s.Padding(24)).Children(func() {
			target := ui.ButtonBase().Label("target-row").Style(
				s.Width(160), s.Height(40),
				s.Background(tok.Elevated),
			).Children(func() {
				ui.Text("Target Row")
			})
			ContextMenu(tok, target, func(m *Menu) {
				m.Group("Actions", func(g *Menu) {
					g.Item("Copy").Icon(lucide.Copy()).Shortcut("Ctrl+C").OnClick(func() { copied++ })
					g.Item("Pinned").Checked(true)
				})
				m.Submenu("Export", func(sub *Menu) {
					sub.Item("CSV").OnClick(func() { exportedCSV++ })
					sub.Item("JSON")
				})
				m.Separator()
				m.Item("Delete").Danger()
			})
		})
	}, 800, 600)

	assertNoUntracked(t, tt)

	if err := tt.RightClick("target-row"); err != nil {
		t.Fatalf("RightClick: %v", err)
	}
	if !tt.HasText("Actions") || !tt.HasText("Copy") || !tt.HasText("Ctrl+C") || !tt.HasText("Export") || !tt.HasText("Delete") {
		t.Fatalf("context menu items missing: %v", tt.Texts())
	}

	// Hover Export: native PopoverMenu opens the cascading submenu.
	if err := tt.Hover("Export"); err != nil {
		t.Fatalf("Hover Export: %v", err)
	}
	if !tt.HasText("CSV") || !tt.HasText("JSON") {
		t.Fatalf("submenu did not open on hover; texts=%v", tt.Texts())
	}

	// Move pointer inside the safe triangle toward CSV panel: submenu stays open.
	expRect, _ := tt.Find("Export")
	csvRect, _ := tt.Find("CSV")
	midTriangle := ui.Point{
		X: (expRect.X + expRect.W + csvRect.X) * 0.5,
		Y: expRect.Center().Y + 4,
	}
	tt.MoveTo(midTriangle)
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("CSV") {
		t.Fatal("submenu closed while pointer was inside safe triangle")
	}

	// Move pointer outside safe triangle onto "Delete": submenu closes.
	if err := tt.Hover("Delete"); err != nil {
		t.Fatalf("Hover Delete: %v", err)
	}
	tt.Advance(350 * time.Millisecond)
	if tt.HasText("CSV") {
		t.Fatal("submenu stayed open after moving onto Delete")
	}

	// Click Copy and verify handler + close.
	if err := tt.Click("Copy"); err != nil {
		t.Fatalf("Click Copy: %v", err)
	}
	if copied != 1 {
		t.Fatalf("copied = %d, want 1", copied)
	}
	tt.Advance(200 * time.Millisecond)
	if tt.HasText("Delete") {
		t.Fatal("context menu should close after clicking item")
	}

	// Resize to 402x874 mobile viewport and trigger long-press context menu sheet.
	tt.Resize(402, 874)
	rowRect, ok := tt.Find("target-row")
	if !ok {
		t.Fatal("missing target-row on mobile")
	}
	tt.FingerDown(rowRect.Center())
	tt.Advance(600 * time.Millisecond)
	tt.FingerUp(rowRect.Center())
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText("Export · CSV") || !tt.HasText("取消") {
		t.Fatalf("mobile context sheet items missing: %v", tt.Texts())
	}
	if err := tt.Click("Export · CSV"); err != nil {
		t.Fatalf("Click Export · CSV: %v", err)
	}
	if exportedCSV != 1 {
		t.Fatalf("exportedCSV = %d, want 1", exportedCSV)
	}
}

func TestMobileSpec402x874LightAndDark(t *testing.T) {
	for _, dark := range []bool{false, true} {
		name := "light"
		if dark {
			name = "dark"
		}
		t.Run(name, func(t *testing.T) {
			var sheetOpen *ui.Signal[bool]
			var saveDisabled *ui.Signal[bool]
			canceled := 0
			saved := 0
			rowTapped := 0

			tt := ui.NewTesterWith(func() {
				tok := tokens.TokensFor(tokens.PresetPaper, dark, false)
				if tok.Scrim.R != 0 || tok.Scrim.G != 0 || tok.Scrim.B != 0 {
					t.Fatalf("tok.Scrim must be pure black RGB(0,0,0,a), got %+v", tok.Scrim)
				}
				sheetOpen = ui.NewSignal(false)
				saveDisabled = ui.NewSignal(false)

				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), tokens.CanvasStyle(tok)).Children(func() {
					MobileNavBar(tok, MobileNavBarOptions{
						Title:        "Edit Step",
						CancelLabel:  "Cancel",
						SaveLabel:    "Save",
						SaveDisabled: saveDisabled.Get,
						UseSafeArea:  true,
						OnCancel:     func() { canceled++ },
						OnSave:       func() { saved++ },
					})

					MobileListGroup(tok, "Settings", []MobileListRow{
						{
							Label:         "row-temperature",
							Title:         "Temperature",
							Subtitle:      "CO2 incubator",
							TrailingValue: "37 °C",
							Disclosure:    true,
							OnClick:       func() { rowTapped++ },
						},
						{
							Label:       "row-delete",
							Title:       "Delete Step",
							Destructive: true,
							Disabled:    true,
							OnClick:     func() { rowTapped += 10 },
						},
					})

					ui.ButtonBase().Label("Open Sheet").OnClick(func() {
						sheetOpen.Set(true)
					}).Style(s.Height(48), s.Padding(0, 16)).Children(func() {
						ui.Text("Open Sheet")
					})
				})

				MobileSheet(tok, sheetOpen, MobileSheetOptions{Label: "Step Actions"}, func() {
					ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
						ui.Text("Sheet Content").Style(s.TextColor(tok.Text))
					})
				})
			}, 402, 874, ui.TesterOptions{Dark: dark})

			tt.SetInsets(44, 0, 34, 0)
			tt.Frame()
			assertNoUntracked(t, tt)

			if !tt.HasText("Cancel") || !tt.HasText("Edit Step") || !tt.HasText("Save") {
				t.Fatalf("MobileNavBar missing expected texts: %v", tt.Texts())
			}
			rowRect, ok := tt.Find("row-temperature")
			if !ok {
				t.Fatal("missing row-temperature")
			}
			if rowRect.H < 48 {
				t.Fatalf("mobile row height = %g, want >= 48dp", rowRect.H)
			}

			if err := tt.Click("Cancel"); err != nil {
				t.Fatalf("Click Cancel: %v", err)
			}
			if err := tt.Click("Save"); err != nil {
				t.Fatalf("Click Save: %v", err)
			}
			if canceled != 1 || saved != 1 {
				t.Fatalf("nav callbacks = (%d, %d), want (1, 1)", canceled, saved)
			}

			saveDisabled.Set(true)
			tt.Frame()
			_ = tt.Click("Save")
			if saved != 1 {
				t.Fatalf("disabled Save should not fire, got saved=%d", saved)
			}

			if err := tt.Click("row-temperature"); err != nil {
				t.Fatalf("Click row-temperature: %v", err)
			}
			_ = tt.Click("row-delete")
			if rowTapped != 1 {
				t.Fatalf("rowTapped = %d, want 1", rowTapped)
			}

			if err := tt.Click("Open Sheet"); err != nil {
				t.Fatalf("Click Open Sheet: %v", err)
			}
			tt.Advance(400 * time.Millisecond)
			if !tt.HasText("Sheet Content") {
				t.Fatalf("MobileSheet content not visible: %v", tt.Texts())
			}
			tt.Key(0, ui.KeyEscape)
			tt.Advance(400 * time.Millisecond)
			if sheetOpen.Peek() {
				t.Fatal("expected Escape to dismiss MobileSheet")
			}
		})
	}
}
