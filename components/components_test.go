package components

import (
	"slices"
	"testing"
	"time"

	"github.com/LLLin000/AsterUI/icons/lucide"
	"github.com/LLLin000/AsterUI/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/egoist/mygo/ui/command"
)

func assertNoUntracked(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if untracked := tt.Untracked(); len(untracked) > 0 {
		t.Fatalf("unexpected untracked signal reads: %v", untracked)
	}
}

func TestButtonsAndBadgesLightDark(t *testing.T) {
	for _, dark := range []bool{false, true} {
		clicks := ui.NewSignal(0)
		iconClicks := ui.NewSignal(0)

		tt := ui.NewTesterWith(func() {
			tokens.Apply(ui.Current())
			ui.Column().Style(s.Padding(16), s.Gap(8), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Row().Style(s.Gap(8)).Children(func() {
					Button("Primary", ButtonPrimary).OnClick(func() { clicks.Update(func(v int) int { return v + 1 }) })
					Button("Secondary", ButtonSecondary)
					Button("Outline", ButtonOutline)
					Button("Ghost", ButtonGhost)
					Button("Danger", ButtonDanger)
					ButtonWith("Save", ButtonOptions{
						Variant:      ButtonPrimary,
						LeadingIcon:  lucide.Check(),
						TrailingIcon: lucide.ChevronRight(),
					})
					IconButton(lucide.Plus(), "Add item", ButtonSecondary).OnClick(func() {
						iconClicks.Update(func(v int) int { return v + 1 })
					})
				})
				ui.Row().Style(s.Gap(8)).Children(func() {
					Badge("Neutral", BadgeNeutral)
					Badge("Accent", BadgeAccent)
					Badge("Success", BadgeSuccess)
					Badge("Warning", BadgeWarning)
					Badge("Danger", BadgeDanger)
				})
			})
		}, 720, 240, ui.TesterOptions{Dark: dark})

		assertNoUntracked(t, tt)

		if err := tt.Click("Primary"); err != nil {
			t.Fatalf("dark=%t click Primary: %v", dark, err)
		}
		if err := tt.Click("Add item"); err != nil {
			t.Fatalf("dark=%t click IconButton: %v", dark, err)
		}
		if clicks.Peek() != 1 || iconClicks.Peek() != 1 {
			t.Fatalf("dark=%t clicks=%d iconClicks=%d, want 1, 1", dark, clicks.Peek(), iconClicks.Peek())
		}

		// Verify dynamic theme flip renders cleanly without panicking.
		tt.SetDark(!dark)
		tt.Frame()
		if err := tt.Hover("Secondary"); err != nil {
			t.Fatalf("hover Secondary after theme switch: %v", err)
		}
		tt.Advance(200 * time.Millisecond)
		if tt.Image() == nil {
			t.Fatal("nil image after render")
		}
	}
}

func TestSelectionControls(t *testing.T) {
	checked := ui.NewSignal(false)
	switched := ui.NewSignal(false)
	sliderVal := ui.NewSignal(25.0)
	vertVal := ui.NewSignal(50.0)

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(16), s.Gap(12), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			Checkbox(checked, "Accept terms")
			Switch(switched, "Enable alerts")
			Slider(sliderVal, 0, 100, ui.SliderOptions{Step: 5}).Label("Volume")
			Slider(vertVal, 0, 100, ui.SliderOptions{Orientation: ui.Vertical, Step: 10}).Label("Gain")
		})
	}, 480, 360)

	assertNoUntracked(t, tt)

	if err := tt.Click("Accept terms"); err != nil {
		t.Fatalf("click checkbox: %v", err)
	}
	if !checked.Peek() {
		t.Fatal("checkbox should be checked after click")
	}

	if err := tt.Click("Enable alerts"); err != nil {
		t.Fatalf("click switch: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	if !switched.Peek() {
		t.Fatal("switch should be on after click")
	}

	if err := tt.Focus("Volume"); err != nil {
		t.Fatalf("focus slider: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if sliderVal.Peek() != 30.0 {
		t.Fatalf("slider value after KeyRight = %v, want 30", sliderVal.Peek())
	}

	if tt.Image() == nil {
		t.Fatal("nil image")
	}
}

func TestInputsAndSelectAndTagInput(t *testing.T) {
	name := ui.NewSignal("")
	notes := ui.NewSignal("line 1")
	count := ui.NewSignal(2.0)
	choice := ui.NewSignal("alpha")
	tags := ui.NewSignalFunc([]string{"go"}, slices.Equal[[]string])

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(16), s.Gap(12), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			TextBox(name, TextBoxOptions{Placeholder: "Enter name", Label: "Name"})
			TextArea(notes).Label("Notes")
			NumberInput(count, 1, 5, 1)
			SelectString(choice, []string{"alpha", "beta", "gamma"}, "Mode")
			TagInput(tags, "go", "mygo", "asterui").Label("Tags")
		})
	}, 520, 480)

	assertNoUntracked(t, tt)

	if err := tt.Focus("Name"); err != nil {
		t.Fatalf("focus TextBox: %v", err)
	}
	tt.Type("Aster")
	tt.Frame()
	if name.Peek() != "Aster" {
		t.Fatalf("name = %q, want %q", name.Peek(), "Aster")
	}

	if err := tt.Click("增加"); err != nil {
		t.Fatalf("click 增加: %v", err)
	}
	if count.Peek() != 3.0 {
		t.Fatalf("count after 增加 = %v, want 3", count.Peek())
	}
	if err := tt.Click("减少"); err != nil {
		t.Fatalf("click 减少: %v", err)
	}
	if count.Peek() != 2.0 {
		t.Fatalf("count after 减少 = %v, want 2", count.Peek())
	}

	if err := tt.Click("Mode"); err != nil {
		t.Fatalf("open Select: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	if err := tt.Click("beta"); err != nil {
		t.Fatalf("choose Select option: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	if choice.Peek() != "beta" {
		t.Fatalf("choice = %q, want %q", choice.Peek(), "beta")
	}

	if err := tt.Focus("Tags"); err != nil {
		t.Fatalf("focus TagInput: %v", err)
	}
	tt.Type("ui")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	gotTags := tags.Peek()
	if len(gotTags) != 2 || gotTags[1] != "ui" {
		t.Fatalf("tags = %v, want [go ui]", gotTags)
	}
}

func TestNavigationControls(t *testing.T) {
	tab := ui.NewSignal(0)
	seg := ui.NewSignal(0)
	open := ui.NewSignal(false)
	crumbIdx := -1

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(16), s.Gap(12), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			Tabs(tab, []string{"Overview", "Metrics"}, TabsHighlight)
			Tabs(seg, []string{"List", "Grid"}, TabsSegmented)
			Breadcrumbs([]string{"Home", "Projects", "Aster"}, func(i int) { crumbIdx = i }, "Path")
			Collapsible("Advanced", open, func() {
				ui.Text("Hidden details")
			})
			Spinner("Loading")
		})
	}, 520, 360)

	assertNoUntracked(t, tt)

	if err := tt.Click("Metrics"); err != nil {
		t.Fatalf("click tab Metrics: %v", err)
	}
	if tab.Peek() != 1 {
		t.Fatalf("tab = %d, want 1", tab.Peek())
	}

	if err := tt.Click("Grid"); err != nil {
		t.Fatalf("click segment Grid: %v", err)
	}
	if seg.Peek() != 1 {
		t.Fatalf("seg = %d, want 1", seg.Peek())
	}

	if err := tt.Click("Projects"); err != nil {
		t.Fatalf("click breadcrumb: %v", err)
	}
	if crumbIdx != 1 {
		t.Fatalf("crumbIdx = %d, want 1", crumbIdx)
	}

	if tt.HasText("Hidden details") {
		t.Fatal("collapsible panel should start closed")
	}
	if err := tt.Click("Advanced"); err != nil {
		t.Fatalf("click Collapsible: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	if !open.Peek() || !tt.HasText("Hidden details") {
		t.Fatal("collapsible panel should open after click")
	}
}

func TestOverlaysAndToasts(t *testing.T) {
	dialogOpen := ui.NewSignal(false)
	alertOpen := ui.NewSignal(false)
	popOpen := ui.NewSignal(false)
	confirmed := false

	tt := ui.NewTester(func() {
		Toasts()
		ui.Column().Style(s.Padding(16), s.Gap(12), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			Button("Open Dialog", ButtonPrimary).OnClick(func() { dialogOpen.Set(true) })
			Button("Open Alert", ButtonDanger).OnClick(func() { alertOpen.Set(true) })
			popBtn := Button("More", ButtonOutline).OnClick(func() { popOpen.Update(func(v bool) bool { return !v }) })
			Tooltip(popBtn, "More options", "Ctrl+M")

			Button("Notify", ButtonSecondary).OnClick(func() {
				PushToast(ui.Toast{
					Title:       "Saved",
					Description: "Changes written",
					Type:        "success",
				})
			})

			DialogWith(dialogOpen, DialogOptions{
				Title:     "Edit Item",
				Subtitle:  "Configure fields",
				ShowClose: true,
				Footer: func() {
					Button("Done", ButtonPrimary).OnClick(func() { dialogOpen.Set(false) })
				},
			}, func() {
				ui.Text("Dialog body")
			})

			AlertDialog(alertOpen, "Delete file?", "This cannot be undone.",
				AlertButton{Label: "Cancel"},
				AlertButton{Label: "Delete", Destructive: true, OnClick: func() { confirmed = true }},
			)

			Popover(popBtn, popOpen, func(panel ui.Element) {
				ui.Text("Popover content")
			})
		})
	}, 640, 480)

	assertNoUntracked(t, tt)

	// Dialog open and close
	if err := tt.Click("Open Dialog"); err != nil {
		t.Fatalf("open dialog: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText("Dialog body") {
		t.Fatal("dialog body not visible")
	}
	if err := tt.Click("关闭"); err != nil {
		t.Fatalf("close dialog: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	if dialogOpen.Peek() {
		t.Fatal("dialogOpen should be false after clicking Close")
	}

	// AlertDialog open and destructive action
	if err := tt.Click("Open Alert"); err != nil {
		t.Fatalf("open alert: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	if err := tt.Click("Delete"); err != nil {
		t.Fatalf("click Delete on alert: %v", err)
	}
	if !confirmed || alertOpen.Peek() {
		t.Fatalf("alert confirmed=%t alertOpen=%t, want true, false", confirmed, alertOpen.Peek())
	}

	// Popover open and dismiss
	if err := tt.Click("More"); err != nil {
		t.Fatalf("open popover: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("Popover content") {
		t.Fatal("popover content not visible")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(200 * time.Millisecond)
	if popOpen.Peek() {
		t.Fatal("popover should close on Escape")
	}

	// Tooltip hover (move pointer off "More" first so click-dismiss clears)
	tt.MoveTo(ui.Point{X: 0, Y: 0})
	if err := tt.Hover("More"); err != nil {
		t.Fatalf("hover More for tooltip: %v", err)
	}
	tt.Advance(700 * time.Millisecond)
	if !tt.HasText("More options") {
		t.Fatal("tooltip text not shown after hover delay")
	}

	// Toast push & automatic dismissal (passive Obsidian Notice is click-through, no × button)
	if err := tt.Click("Notify"); err != nil {
		t.Fatalf("click Notify: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("Saved") || !tt.HasText("Changes written") {
		t.Fatal("toast text not visible")
	}
	tt.Advance(5 * time.Second)
	if tt.HasText("Changes written") {
		t.Fatal("toast should auto-dismiss after timeout")
	}
}

func TestToastsObsidianNoticeThemesAndAction(t *testing.T) {
	prevPreset, prevGlass := tokens.ActiveLook()
	t.Cleanup(func() {
		tokens.SetActiveLook(prevPreset, prevGlass)
	})

	cases := []struct {
		name   string
		preset tokens.Preset
		dark   bool
	}{
		{name: "paper-light", preset: tokens.PresetPaper, dark: false},
		{name: "paper-dark", preset: tokens.PresetPaper, dark: true},
		{name: "warm-light", preset: tokens.PresetWarm, dark: false},
		{name: "darkroom", preset: tokens.PresetDarkroom, dark: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tokens.SetActiveLook(tc.preset, true)
			actionCalls := 0
			tt := ui.NewTesterWith(func() {
				tokens.Apply(ui.Current())
				Toasts()
				ui.Column().Style(s.Padding(16), s.Gap(8), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					Button("ShowAll", ButtonSecondary).OnClick(func() {
						PushToast(ui.Toast{Title: "Info note", Type: "info"})
						PushToast(ui.Toast{Title: "Warning note", Description: "Check value", Type: "warning"})
						PushToast(ui.Toast{
							Title:       "Error note",
							Description: "Write failed",
							Type:        "error",
							Action:      "Retry",
							OnAction:    func() { actionCalls++ },
						})
					})
				})
			}, 640, 480, ui.TesterOptions{Dark: tc.dark})

			assertNoUntracked(t, tt)

			if err := tt.Click("ShowAll"); err != nil {
				t.Fatalf("click ShowAll: %v", err)
			}
			tt.Advance(200 * time.Millisecond)
			// Stack is strictly capped to the newest 2 notices; oldest ("Info note") is evicted.
			if tt.HasText("Info note") {
				t.Fatalf("expected oldest toast 'Info note' evicted by 2-toast cap, texts=%v", tt.Texts())
			}
			for _, want := range []string{"Warning note", "Error note", "Retry"} {
				if !tt.HasText(want) {
					t.Fatalf("missing toast text %q", want)
				}
			}
			if tt.HasText("关闭") {
				t.Fatal("Obsidian-style toast should not render a close button")
			}
			if err := tt.Hover("Warning note"); err != nil {
				t.Fatalf("hover Warning note: %v", err)
			}
			tt.Frame()
			if tt.Image() == nil {
				t.Fatal("nil image after rendering toasts")
			}

			// Action button invokes OnAction and dismisses its toast.
			if err := tt.Click("Retry"); err != nil {
				t.Fatalf("click Retry: %v", err)
			}
			tt.Advance(200 * time.Millisecond)
			if actionCalls != 1 {
				t.Fatalf("actionCalls = %d, want 1", actionCalls)
			}
			if tt.HasText("Error note") {
				t.Fatal("error toast should be dismissed after clicking action")
			}

			// Remaining passive notice stays click-through and auto-dismisses after timeout.
			tt.Advance(5 * time.Second)
			if tt.HasText("Warning note") {
				t.Fatal("warning toast should auto-dismiss after timeout")
			}
		})
	}
}

func TestToastDedupSingleLineAndNonBlockingPlacement(t *testing.T) {
	headerClicks := 0
	tt := ui.NewTester(func() {
		Toasts()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
			// Simulate top-right page header CTA bar at y ~ 12..44px
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
				Button("PushDup", ButtonSecondary).OnClick(func() {
					PushToast(ui.Toast{Title: "  已复制路径  ", Type: "info"})
					PushToast(ui.Toast{Title: "已复制路径", Type: "info"})
					PushToast(ui.Toast{Title: "已复制路径\n", Type: "info"})
				})
				Button("PushLong", ButtonSecondary).OnClick(func() {
					PushToast(ui.Toast{
						Title:       "这是一条非常长的实验提示消息用于验证单行截断而不会折成两行或者三行遮挡页面按钮",
						Description: "附带同样很长的补充说明文字",
						Type:        "warning",
					})
				})
				Button("+ 新建笔记", ButtonPrimary).OnClick(func() { headerClicks++ })
			})
		})
	}, 960, 600)

	assertNoUntracked(t, tt)

	// 1. Repeated normalized pushes deduplicate to a single toast instance.
	if err := tt.Click("PushDup"); err != nil {
		t.Fatalf("click PushDup: %v", err)
	}
	tt.Advance(150 * time.Millisecond)
	count := 0
	for _, txt := range tt.Texts() {
		if txt == "已复制路径" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("expected deduplicated toast count=1, got %d (texts=%v)", count, tt.Texts())
	}

	// 2. Toast is anchored below desktop header CTA toolbar (>= 90px) and never blocks header clicks.
	toastRect, ok := tt.Find("已复制路径")
	if !ok {
		t.Fatalf("could not locate toast bounds")
	}
	if toastRect.Y < 88 {
		t.Fatalf("expected desktop toast below header CTA toolbar (Y >= 88), got Y=%.1f", toastRect.Y)
	}
	if err := tt.Click("+ 新建笔记"); err != nil {
		t.Fatalf("header CTA blocked by toast layer: %v", err)
	}
	if headerClicks != 1 {
		t.Fatalf("expected headerClicks=1, got %d", headerClicks)
	}

	// 3. Long toast text stays strictly single-line (compact height <= 44px).
	if err := tt.Click("PushLong"); err != nil {
		t.Fatalf("click PushLong: %v", err)
	}
	tt.Advance(150 * time.Millisecond)
	longRect, ok := tt.Find("这是一条非常长的实验提示消息用于验证单行截断而不会折成两行或者三行遮挡页面按钮")
	if !ok {
		t.Fatalf("long toast not found, texts=%v", tt.Texts())
	}
	if longRect.H > 44 {
		t.Fatalf("expected single-line toast height <= 44px, got %.1f", longRect.H)
	}
}

func TestTooltipSuppressedWhenContextMenuOrPopoverOpen(t *testing.T) {
	popOpen := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		c := ui.Current()
		c.SetMenuPresentation(ui.PopoverMenus)
		Toasts()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() {
			row := Button("TargetRow", ButtonOutline)
			Tooltip(row, "RowHoverTip")
			row.ContextMenu(func(m *ui.Menu) {
				m.Item("OpenNote")
				m.Item("DeleteNote")
			})
			popBtn := Button("PopTrigger", ButtonOutline).OnClick(func() { popOpen.Set(!popOpen.Peek()) })
			Tooltip(popBtn, "PopHoverTip")
			Popover(popBtn, popOpen, func(panel ui.Element) {
				ui.Text("PopoverBody")
			})
		})
	}, 640, 480)

	// Hover TargetRow -> tooltip appears normally when no menu is open.
	if err := tt.Hover("TargetRow"); err != nil {
		t.Fatalf("hover TargetRow: %v", err)
	}
	tt.Advance(700 * time.Millisecond)
	if !tt.HasText("RowHoverTip") {
		t.Fatalf("expected RowHoverTip visible before context menu opens, texts=%v", tt.Texts())
	}

	// Open context menu on TargetRow -> tooltip must immediately suppress.
	if err := tt.RightClick("TargetRow"); err != nil {
		t.Fatalf("right click TargetRow: %v", err)
	}
	tt.Frame()
	if !tt.HasText("OpenNote") {
		t.Fatalf("expected context menu item OpenNote visible, texts=%v", tt.Texts())
	}
	if tt.HasText("RowHoverTip") {
		t.Fatalf("tooltip RowHoverTip must be suppressed while context menu is open, texts=%v", tt.Texts())
	}

	// Dismiss context menu, open Popover -> hover tooltip on another button must stay suppressed.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if err := tt.Click("PopTrigger"); err != nil {
		t.Fatalf("click PopTrigger: %v", err)
	}
	tt.Frame()
	if err := tt.Hover("TargetRow"); err != nil {
		t.Fatalf("hover TargetRow with popover open: %v", err)
	}
	tt.Advance(700 * time.Millisecond)
	if tt.HasText("RowHoverTip") {
		t.Fatalf("tooltip RowHoverTip must stay suppressed while popover is open, texts=%v", tt.Texts())
	}
}

type sampleItem struct {
	ID   string
	Name string
}

type treeNode struct {
	ID       string
	Name     string
	Children []treeNode
}

func TestDataComponentsAndSettings(t *testing.T) {
	listItems := []sampleItem{{ID: "1", Name: "Alpha"}, {ID: "2", Name: "Beta"}}
	listSel := ui.NewSignal("1")
	tableSel := ui.NewSignal("1")
	roots := []treeNode{{
		ID:       "root",
		Name:     "Workspace",
		Children: []treeNode{{ID: "leaf", Name: "README.md"}},
	}}
	treeSel := ui.NewSignal("")
	expanded := ui.NewSet[string]()
	splitSize := ui.NewSignal(float32(200))
	navSel := ui.NewSignal("general")
	navOpen := ui.NewSignal(true)
	darkToggle := ui.NewSignal(false)
	density := ui.NewSignal("default")
	actionRan := false

	tt := ui.NewTesterWith(func() {
		tokens.ApplyThemes(ui.Current())
		Split(splitSize, func() {
			Sidebar(navSel, func() {
				SidebarSection("Workspace", navOpen, func() {
					SidebarItem("general", lucide.Info(), "General")
					SidebarItem("data", lucide.Search(), "Data")
				})
			})
		}, func() {
			ui.Column().Style(s.Padding(16), s.Gap(16), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				SettingsGroup("Preferences", func() {
					SettingsToggle("Dark Mode", darkToggle)
					SettingsSelect("Density", density, []SelectOption[string]{
						{Value: "compact", Label: "Compact"},
						{Value: "default", Label: "Default"},
					})
					SettingsAction("Reset", "Restore Defaults", func() { actionRan = true })
				})

				List(listItems, func(it sampleItem) string { return it.ID }, func(it sampleItem, _ ui.ListRow) {
					ui.Text(it.Name)
				}).Select(listSel).RowLabel(func(it sampleItem) string { return it.Name }).
					Style(s.Height(80), s.Width(s.Fill))

				Table(listItems, func(it sampleItem) string { return it.ID }, []ui.TableColumn{
					{Title: "ID", Width: 60},
					{Title: "Name"},
				}, func(it sampleItem, col int) {
					if col == 0 {
						ui.Text(it.ID)
					} else {
						ui.Text(it.Name)
					}
				}).Select(tableSel).Style(s.Height(110), s.Width(s.Fill))

				Tree(roots, func(n treeNode) string { return n.ID }, func(n treeNode) []treeNode { return n.Children }, func(n treeNode, _ ui.TreeRow) {
					ui.Text(n.Name)
				}).Expanded(expanded).Select(treeSel).RowLabel(func(n treeNode) string { return n.Name }).
					Style(s.Height(90), s.Width(s.Fill))
			})
		})
	}, 900, 800, ui.TesterOptions{Dark: false})

	assertNoUntracked(t, tt)

	if err := tt.Click("Data"); err != nil {
		t.Fatalf("click sidebar Data: %v", err)
	}
	if navSel.Peek() != "data" {
		t.Fatalf("navSel = %q, want data", navSel.Peek())
	}

	if err := tt.Click("Dark Mode"); err != nil {
		t.Fatalf("click SettingsToggle: %v", err)
	}
	if !darkToggle.Peek() {
		t.Fatal("darkToggle should be true after click")
	}

	if err := tt.Click("Restore Defaults"); err != nil {
		t.Fatalf("click SettingsAction: %v", err)
	}
	if !actionRan {
		t.Fatal("SettingsAction callback did not run")
	}

	if err := tt.Click("Density"); err != nil {
		t.Fatalf("open SettingsSelect: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	if err := tt.Click("Compact"); err != nil {
		t.Fatalf("choose Compact in SettingsSelect: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	if density.Peek() != "compact" {
		t.Fatalf("density = %q, want compact", density.Peek())
	}

	if err := tt.Click("Beta"); err != nil {
		t.Fatalf("click list row Beta: %v", err)
	}
	if listSel.Peek() != "2" {
		t.Fatalf("listSel = %q, want 2", listSel.Peek())
	}

	if err := tt.Click("Toggle"); err != nil {
		t.Fatalf("click tree Toggle: %v", err)
	}
	if !tt.HasText("README.md") {
		t.Fatal("tree child README.md not visible after expand")
	}

	tt.SetDark(true)
	tt.Frame()
	if tt.Image() == nil {
		t.Fatal("nil image in dark mode")
	}
}

func TestSplitPaneRects(t *testing.T) {
	splitSize := ui.NewSignal(float32(240))
	tt := ui.NewTester(func() {
		tokens.ApplyThemes(ui.Current())
		Split(splitSize, func() {
			ui.Box().Label("PaneA").Style(s.Width(s.Fill), s.Height(s.Fill))
		}, func() {
			ui.Box().Label("PaneB").Style(s.Width(s.Fill), s.Height(s.Fill))
		})
	}, 800, 400)

	assertNoUntracked(t, tt)

	a, ok := tt.Find("PaneA")
	if !ok {
		t.Fatal("PaneA not found")
	}
	b, ok := tt.Find("PaneB")
	if !ok {
		t.Fatal("PaneB not found")
	}
	if a.X+a.W >= b.X {
		t.Fatalf("horizontal Split panes not side-by-side: a=%+v b=%+v", a, b)
	}
	if a.H != b.H || a.H < 300 {
		t.Fatalf("horizontal Split panes should have equal full heights: a=%+v b=%+v", a, b)
	}

	vSize := ui.NewSignal(float32(150))
	vtt := ui.NewTester(func() {
		tokens.ApplyThemes(ui.Current())
		SplitVertical(vSize, func() {
			ui.Box().Label("TopPane").Style(s.Width(s.Fill), s.Height(s.Fill))
		}, func() {
			ui.Box().Label("BottomPane").Style(s.Width(s.Fill), s.Height(s.Fill))
		})
	}, 600, 400)

	assertNoUntracked(t, vtt)

	top, ok := vtt.Find("TopPane")
	if !ok {
		t.Fatal("TopPane not found")
	}
	bot, ok := vtt.Find("BottomPane")
	if !ok {
		t.Fatal("BottomPane not found")
	}
	if top.Y+top.H >= bot.Y {
		t.Fatalf("vertical Split panes not stacked: top=%+v bot=%+v", top, bot)
	}
	if top.W != bot.W || top.W < 500 {
		t.Fatalf("vertical Split panes should have equal full widths: top=%+v bot=%+v", top, bot)
	}
}

func TestPreviewCardAndCommandPaletteAndChartTheme(t *testing.T) {
	pal := NewCommandPaletteState()
	pal.Label = "Actions"
	chosenID := ""
	items := []command.Item{
		{ID: "open", Title: "Open Protocol", Detail: "Load experiment", Keywords: "load"},
		{ID: "export", Title: "Export CSV", Detail: "Save table"},
	}

	tt := ui.NewTesterWith(func() {
		tokens.ApplyThemes(ui.Current())
		CommandPalette(pal, items, func(id string) {
			chosenID = id
		})

		ui.Column().Style(s.Padding(16), s.Gap(12), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			trig := Button("Inspect Sample", ButtonOutline)
			PreviewCard(trig, func(panel ui.Element) {
				ui.Text("Sample S-01")
				ui.Text("24h incubation")
			})

			x := chart.NewBand("A", "B", "C").Padding(0.3, 0.15)
			y := chart.NewLinear(0, 100).Nice(4)
			ct := CurrentChartTheme()
			ChartPlot(chart.Axes{Left: y.Ticks(4), Bottom: x.Ticks(), Gap: 6}, func(area ui.Element) {
				area.Draw(func(p *ui.Painter, r ui.Rect) {
					ChartGridDraw(p, r, x.Ticks(), y.Ticks(4))
				})
				for i, v := range []float64{30, 75, 55} {
					chart.Rect(x.Band(i), y.Span(0, v)).Style(
						s.Background(ct.SeriesColor(i)),
						s.Radius(4),
					)
				}
			}).Style(s.Height(180), s.Width(s.Fill))
		})
	}, 640, 480, ui.TesterOptions{Dark: false})

	assertNoUntracked(t, tt)

	// Verify PreviewCard opens after 0.6s hover delay and closes after 0.3s leave delay.
	if err := tt.Hover("Inspect Sample"); err != nil {
		t.Fatalf("hover Inspect Sample: %v", err)
	}
	tt.Advance(650 * time.Millisecond)
	if !tt.HasText("Sample S-01") {
		t.Fatal("PreviewCard content not visible after 650ms hover")
	}
	tt.MoveTo(ui.Point{X: 0, Y: 0})
	tt.Advance(350 * time.Millisecond)
	if tt.HasText("Sample S-01") {
		t.Fatal("PreviewCard content should close after 350ms leave")
	}

	// Verify CommandPalette opens, filters, and chooses an item.
	pal.Open.Set(true)
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("Open Protocol") {
		t.Fatal("CommandPalette items not visible when open")
	}
	tt.Type("Export")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Advance(100 * time.Millisecond)
	if chosenID != "export" {
		t.Fatalf("chosenID = %q, want %q", chosenID, "export")
	}

	// Verify ChartTheme helpers in light & dark mode.
	lightCT := ChartThemeFor(tokens.LightTokens())
	darkCT := ChartThemeFor(tokens.DarkTokens())
	if len(lightCT.Series) == 0 || len(darkCT.Series) == 0 {
		t.Fatal("ChartTheme series palette should not be empty")
	}
	if lightCT.SeriesColor(0) != lightCT.SeriesColor(len(lightCT.Series)) {
		t.Fatal("SeriesColor should wrap cleanly")
	}
	if !lightCT.SeriesByKey("Control").IsSet() {
		t.Fatal("SeriesByKey returned unset color")
	}

	tt.SetDark(true)
	tt.Frame()
	if tt.Image() == nil {
		t.Fatal("nil image after dark mode switch")
	}
}

func TestBadgeOpticalCenterAndTabsSegmentedDarkMode(t *testing.T) {
	seg := ui.NewSignal(0)
	tt := ui.NewTesterWith(func() {
		tokens.Apply(ui.Current())
		ui.Column().Style(s.Padding(16), s.Gap(12), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			// Row deliberately omits s.Align(s.Center) to prove Badge.AlignSelf(s.Center) works.
			ui.Row().Label("bar").Style(s.Height(48), s.Gap(8), s.Width(320)).Children(func() {
				Badge("CenteredBadge", BadgeAccent)
			})
			Tabs(seg, []string{"Design", "Run", "Results"}, TabsSegmented)
		})
	}, 400, 200, ui.TesterOptions{Dark: true})

	assertNoUntracked(t, tt)

	bar, ok := tt.Find("bar")
	if !ok {
		t.Fatal("missing bar row")
	}
	badge, ok := tt.Find("CenteredBadge")
	if !ok {
		t.Fatal("missing CenteredBadge")
	}
	barMid := bar.Y + bar.H/2
	badgeMid := badge.Y + badge.H/2
	if badge.Y <= bar.Y || badgeMid < barMid-2 || badgeMid > barMid+2 {
		t.Fatalf("Badge not optically centered in horizontal bar: bar=%+v badge=%+v", bar, badge)
	}

	if err := tt.Click("Run"); err != nil {
		t.Fatalf("click TabsSegmented Run: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	if seg.Peek() != 1 {
		t.Fatalf("seg = %d, want 1", seg.Peek())
	}
	if tt.Image() == nil {
		t.Fatal("nil image in dark mode")
	}
}

func TestNativeWidgetsWrappers(t *testing.T) {
	openFind := ui.NewSignal(true)
	query := ui.NewSignal("cd31")
	match := ui.NewSignal(0)
	dt := ui.NewSignal(time.Date(2026, 6, 15, 9, 30, 0, 0, time.UTC))
	ks := ui.NewSignal(ui.KeyShortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyK})
	title := ui.NewSignal("Protocol A")
	committed := ""
	level := ui.NewSignal(0.72)

	tt := ui.NewTester(func() {
		tokens.Apply(ui.Current())
		ui.Column().Style(s.Padding(12), s.Gap(8), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			FindBar(openFind, query, func() int { return 3 }, match)
			Toolbar("Format", func() {
				Button("Bold", ButtonGhost)
				Button("Italic", ButtonGhost)
			})
			ui.Row().Style(s.Gap(8)).Children(func() {
				DateInput(dt).Label("Start date")
				TimeInput(dt).Label("Start time")
				ShortcutRecorder(ks).Label("Command palette")
			})
			EditableText(title, func(v string) { committed = v })
			Meter(level, 0, 1, &ui.MeterLevels{Warning: 0.7, Critical: 0.9}).Label("Quota")
			ProgressBar(level).Label("Upload")
			TooltipTruncated(ui.Text("Very long laboratory protocol title that truncates cleanly").Style(s.Width(100), s.MaxLines(1)))
		})
	}, 640, 420)

	assertNoUntracked(t, tt)
	tt.Frame()
	if !tt.HasText("Protocol A") {
		t.Fatalf("expected EditableText content, got %v", tt.Texts())
	}
	if !tt.HasText("Bold") || !tt.HasText("Italic") {
		t.Fatalf("expected Toolbar buttons, got %v", tt.Texts())
	}
	if _, ok := tt.Find("Quota"); !ok {
		t.Fatal("missing Meter element")
	}
	if _, ok := tt.Find("Upload"); !ok {
		t.Fatal("missing ProgressBar element")
	}
	if bar, ok := tt.Find("Find"); !ok {
		t.Fatal("missing FindBar toolbar")
	} else if bar.H < 34 {
		t.Fatalf("FindBar height = %v, want >= 34 (must not be vertically crushed)", bar.H)
	}
	if committed != "" {
		t.Fatalf("unexpected premature commit %q", committed)
	}
	if tt.Image() == nil {
		t.Fatal("nil rendered image for native widgets")
	}
}

func TestNumberInputAccessibilityAndLocalizedSteppers(t *testing.T) {
	male := ui.NewSignal(3.0)
	female := ui.NewSignal(4.0)
	weight := ui.NewSignal(22.5)

	tt := ui.NewTester(func() {
		tokens.Apply(ui.Current())
		ui.Column().Style(s.Padding(16), s.Gap(12), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			// Matches AsterLab callers: chained .Label(...), .Style(...).Label(...), and optional label parameter.
			NumberInput(male, 0, 100, 1).Label("雄性数量")
			NumberInput(female, 0, 100, 1).Style(s.Width(s.Fill)).Label("雌性数量")
			NumberInput(weight, 0, 25000, 0.1, "体重").Style(s.Width(s.Fill))
		})
	}, 520, 360)

	assertNoUntracked(t, tt)
	if writes := tt.OwnedWrites(); len(writes) > 0 {
		t.Fatalf("unexpected owned writes: %v", writes)
	}

	all := tt.AccessAll()
	textFields := map[string]bool{}
	buttons := map[string]bool{}
	for _, a := range all {
		if a.Name == "Decrease" || a.Name == "Increase" {
			t.Fatalf("found raw English stepper button label %q in AccessAll()", a.Name)
		}
		if a.Role == ui.RoleTextField {
			if a.Name == "" {
				t.Fatalf("found nameless RoleTextField in NumberInput: %+v", a)
			}
			textFields[a.Name] = true
		}
		if a.Role == ui.RoleButton {
			buttons[a.Name] = true
		}
	}
	for _, wantField := range []string{"雄性数量", "雌性数量", "体重"} {
		if !textFields[wantField] {
			t.Fatalf("missing named RoleTextField %q in AccessAll(); got %v", wantField, textFields)
		}
		if !buttons["减少"+wantField] || !buttons["增加"+wantField] {
			t.Fatalf("missing localized stepper buttons for %q; got buttons=%v", wantField, buttons)
		}
	}

	if err := tt.Click("增加雄性数量"); err != nil {
		t.Fatalf("click 增加雄性数量: %v", err)
	}
	if male.Peek() != 4 || female.Peek() != 4 {
		t.Fatalf("male=%v female=%v, want 4, 4", male.Peek(), female.Peek())
	}
	if err := tt.Click("减少雌性数量"); err != nil {
		t.Fatalf("click 减少雌性数量: %v", err)
	}
	if female.Peek() != 3 {
		t.Fatalf("female=%v, want 3", female.Peek())
	}
	if err := tt.Click("增加体重"); err != nil {
		t.Fatalf("click 增加体重: %v", err)
	}
	if weight.Peek() != 22.6 {
		t.Fatalf("weight=%v, want 22.6", weight.Peek())
	}
}

func TestToastsClickThroughToUnderlyingCTA(t *testing.T) {
	startClicks := 0
	undoClicks := 0

	tt := ui.NewTester(func() {
		tokens.Apply(ui.Current())
		ToastsWithRightInset(0)
		// Place trigger top-left and place "开始执行" directly under the desktop toast zone (top-right).
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Row().Style(s.Position(s.Absolute), s.Top(12), s.Left(12), s.Gap(8)).Children(func() {
				Button("触发轻提示", ButtonSecondary).OnClick(func() {
					PushToast(ui.Toast{
						Title:       "已切换至执行模式并同步计时状态",
						Description: "可立即开始步骤",
						Type:        "info",
					})
				})
				Button("触发撤销提示", ButtonSecondary).OnClick(func() {
					PushToast(ui.Toast{
						Title:    "已归档一条实验记录",
						Type:     "info",
						Action:   "撤销",
						OnAction: func() { undoClicks++ },
					})
				})
			})
			// Directly overlaps the desktop toast pill position (top=136, right=56).
			ui.Box().Style(s.Position(s.Absolute), s.Top(136), s.Right(56)).Children(func() {
				Button("开始执行", ButtonPrimary).Style(s.MinWidth(180)).OnClick(func() {
					startClicks++
				})
			})
		})
	}, 960, 600)

	assertNoUntracked(t, tt)

	// 1. Show a passive toast directly covering "开始执行".
	if err := tt.Click("触发轻提示"); err != nil {
		t.Fatalf("click 触发轻提示: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	toastRect, ok := tt.Find("已切换至执行模式并同步计时状态")
	if !ok {
		t.Fatalf("passive toast not visible, texts=%v", tt.Texts())
	}
	btnRect, ok := tt.Find("开始执行")
	if !ok {
		t.Fatal("missing 开始执行 button")
	}
	// Confirm geometric overlap so the test genuinely exercises click-through.
	if toastRect.X >= btnRect.X+btnRect.W || btnRect.X >= toastRect.X+toastRect.W ||
		toastRect.Y >= btnRect.Y+btnRect.H || btnRect.Y >= toastRect.Y+toastRect.H {
		t.Fatalf("expected passive toast %+v to overlap 开始执行 %+v", toastRect, btnRect)
	}

	// Clicking "开始执行" MUST succeed immediately on the very first click!
	if err := tt.Click("开始执行"); err != nil {
		t.Fatalf("开始执行 blocked by passive toast: %v", err)
	}
	if startClicks != 1 {
		t.Fatalf("startClicks = %d, want 1 on first click beneath passive toast", startClicks)
	}

	// 2. Show an actionable toast ("撤销") overlapping the same region:
	//    clicking the action button must still trigger OnAction and dismiss the toast.
	if err := tt.Click("触发撤销提示"); err != nil {
		t.Fatalf("click 触发撤销提示: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("撤销") {
		t.Fatalf("actionable toast not visible, texts=%v", tt.Texts())
	}
	if err := tt.Click("撤销"); err != nil {
		t.Fatalf("click 撤销 action button on toast: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	if undoClicks != 1 {
		t.Fatalf("undoClicks = %d, want 1", undoClicks)
	}
	if tt.HasText("已归档一条实验记录") {
		t.Fatal("actionable toast should dismiss after clicking action button")
	}

	if writes := tt.OwnedWrites(); len(writes) > 0 {
		t.Fatalf("unexpected owned writes during toast lifecycle: %v", writes)
	}
}

