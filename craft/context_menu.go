package craft

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/asterui/icons/lucide"
	"github.com/LLLin000/asterui/motion"
	"github.com/LLLin000/asterui/tokens"
)

const (
	// SubmenuOpenDelay is the desktop hover dwell before opening a cascading submenu.
	SubmenuOpenDelay = 120 * time.Millisecond
	// SubmenuCloseDelay is the grace delay before closing an open submenu when the
	// pointer leaves the safe triangle.
	SubmenuCloseDelay = 260 * time.Millisecond

	safeTrianglePadY = float32(6)
)

func triSign(p1, p2, p3 [2]float32) float32 {
	return (p1[0]-p3[0])*(p2[1]-p3[1]) - (p2[0]-p3[0])*(p1[1]-p3[1])
}

// PointInSafeTriangle reports whether pointer p lies inside triangle (a, b, c),
// supporting both right-opening and left-opening cascading submenus.
func PointInSafeTriangle(p, a, b, c [2]float32) bool {
	d1 := triSign(p, a, b)
	d2 := triSign(p, b, c)
	d3 := triSign(p, c, a)
	hasNeg := d1 < 0 || d2 < 0 || d3 < 0
	hasPos := d1 > 0 || d2 > 0 || d3 > 0
	return !(hasNeg && hasPos)
}

type menuEntryKind uint8

const (
	entryItem menuEntryKind = iota
	entrySeparator
	entryGroup
	entrySubmenu
)

type menuEntry struct {
	kind  menuEntryKind
	item  *MenuItem
	label string
	sub   func(m *Menu)
}

// MenuItem configures a context menu entry.
type MenuItem struct {
	label    string
	shortcut string
	icon     *ui.SVG
	disabled bool
	checked  bool
	hasCheck bool
	danger   bool
	onClick  func()
}

// Disabled marks the menu item as disabled.
func (it *MenuItem) Disabled(d bool) *MenuItem {
	it.disabled = d
	return it
}

// Checked marks the menu item as a checkable item with state on.
func (it *MenuItem) Checked(on bool) *MenuItem {
	it.hasCheck = true
	it.checked = on
	return it
}

// Danger styles the menu item as a destructive action.
func (it *MenuItem) Danger() *MenuItem {
	it.danger = true
	return it
}

// Shortcut attaches a visual keyboard chord hint (e.g. "Ctrl+K").
func (it *MenuItem) Shortcut(chord string) *MenuItem {
	it.shortcut = chord
	return it
}

// Icon attaches a leading icon to the menu item.
func (it *MenuItem) Icon(icon *ui.SVG) *MenuItem {
	it.icon = icon
	return it
}

// OnClick sets the handler invoked when the item is activated.
func (it *MenuItem) OnClick(fn func()) *MenuItem {
	it.onClick = fn
	return it
}

// Menu collects items, separators, groups, and submenus for ContextMenu.
type Menu struct {
	entries []menuEntry
}

// Item appends a clickable menu item and returns it for fluent configuration.
func (m *Menu) Item(label string) *MenuItem {
	it := &MenuItem{label: label}
	m.entries = append(m.entries, menuEntry{kind: entryItem, item: it})
	return it
}

// Separator inserts a hairline divider between menu groups.
func (m *Menu) Separator() {
	m.entries = append(m.entries, menuEntry{kind: entrySeparator})
}

// Group appends a labeled section containing items built by build.
func (m *Menu) Group(label string, build func(m *Menu)) {
	m.entries = append(m.entries, menuEntry{kind: entryGroup, label: label, sub: build})
}

// Submenu appends a cascading submenu entry (degrading to a labeled group on mobile sheets).
func (m *Menu) Submenu(label string, build func(sub *Menu)) {
	if build == nil {
		return
	}
	m.entries = append(m.entries, menuEntry{kind: entrySubmenu, label: label, sub: build})
}

type contextMenuRuntime struct {
	c       *ui.Context
	open    *ui.Signal[bool]
	openSub *ui.Signal[string]

	panelRef   ui.Element
	subPanel   ui.Element
	subTrigger ui.Element

	globalPointer [2]float32
	exitOrigin    [2]float32
	hasExitOrigin bool
	subHovered    bool

	pendingOpen string
	cancelOpen  func()

	pendingClose string
	cancelClose  func()
}

func (rt *contextMenuRuntime) stopOpenTimer() {
	if rt.cancelOpen != nil {
		rt.cancelOpen()
		rt.cancelOpen = nil
	}
	rt.pendingOpen = ""
}

func (rt *contextMenuRuntime) stopCloseTimer() {
	if rt.cancelClose != nil {
		rt.cancelClose()
		rt.cancelClose = nil
	}
	rt.pendingClose = ""
}

func (rt *contextMenuRuntime) stopAllTimers() {
	rt.stopOpenTimer()
	rt.stopCloseTimer()
}

func (rt *contextMenuRuntime) currentSafeTriangle() bool {
	if rt.openSub.Peek() == "" || !rt.subPanel.Valid() {
		return false
	}
	sb := rt.subPanel.Bounds()
	if sb.W <= 0 || sb.H <= 0 {
		return false
	}
	origin := rt.exitOrigin
	if !rt.hasExitOrigin && rt.subTrigger.Valid() {
		tb := rt.subTrigger.Bounds()
		if tb.W > 0 {
			origin = [2]float32{tb.X + tb.W*0.5, tb.Y + tb.H*0.5}
		}
	}
	edgeX := sb.X
	if rt.panelRef.Valid() {
		pb := rt.panelRef.Bounds()
		if pb.W > 0 && sb.X+sb.W <= pb.X+pb.W*0.5 {
			edgeX = sb.X + sb.W
		}
	}
	topEdge := [2]float32{edgeX, sb.Y - safeTrianglePadY}
	botEdge := [2]float32{edgeX, sb.Y + sb.H + safeTrianglePadY}
	return PointInSafeTriangle(rt.globalPointer, origin, topEdge, botEdge)
}

func (rt *contextMenuRuntime) scheduleOpen(label string, trigger ui.Element) {
	if rt.openSub.Peek() == label {
		rt.stopCloseTimer()
		rt.stopOpenTimer()
		return
	}
	if rt.pendingOpen == label {
		return
	}
	rt.stopOpenTimer()
	rt.pendingOpen = label
	rt.cancelOpen = rt.c.After(SubmenuOpenDelay, func() {
		rt.pendingOpen = ""
		rt.cancelOpen = nil
		if !rt.open.Peek() {
			return
		}
		rt.stopCloseTimer()
		rt.subTrigger = trigger
		rt.exitOrigin = rt.globalPointer
		rt.hasExitOrigin = true
		rt.openSub.Set(label)
	})
}

func (rt *contextMenuRuntime) scheduleClose() {
	cur := rt.openSub.Peek()
	if cur == "" {
		return
	}
	if rt.subHovered || rt.currentSafeTriangle() {
		rt.stopCloseTimer()
		return
	}
	if rt.pendingClose == cur {
		return
	}
	rt.stopCloseTimer()
	rt.pendingClose = cur
	rt.cancelClose = rt.c.After(SubmenuCloseDelay, func() {
		target := rt.pendingClose
		rt.pendingClose = ""
		rt.cancelClose = nil
		if rt.subHovered || rt.currentSafeTriangle() {
			return
		}
		if rt.openSub.Peek() == target {
			rt.openSub.Set("")
			rt.hasExitOrigin = false
		}
	})
}

func (rt *contextMenuRuntime) openNow(label string, trigger ui.Element) {
	rt.stopAllTimers()
	rt.subTrigger = trigger
	tb := trigger.Bounds()
	rt.exitOrigin = [2]float32{tb.X + tb.W*0.5, tb.Y + tb.H*0.5}
	rt.hasExitOrigin = true
	rt.openSub.Set(label)
}

// ContextMenu attaches a right-click / keyboard context menu on desktop with 120ms hover
// open, 260ms close delay, and PointInSafeTriangle submenu corridor protection, and
// degrades cleanly to a MobileSheet on mobile viewports (< 680dp) or mobile OS.
func ContextMenu(tok tokens.Tokens, target ui.Element, build func(m *Menu)) {
	if build == nil {
		return
	}
	c := ui.Current()
	open := ui.NewSignal(false)
	asSheet := ui.NewSignal(false)
	anchorPos := ui.NewSignal(ui.Point{})

	openDesktopAt := func(pt ui.Point) {
		if target.Valid() {
			// Check disabled state? MyGo elements track disabled, allow if interactive.
		}
		anchorPos.Set(pt)
		asSheet.Set(isMobileOS())
		open.Set(true)
	}

	openKeyboard := func() {
		b := target.Bounds()
		anchorPos.Set(ui.Point{X: b.X, Y: b.Y + b.H})
		asSheet.Set(isMobileViewport(c, defaultMobileBreakpoint))
		open.Set(true)
	}

	target.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress && ev.Button == 1 {
			if isMobileOS() {
				asSheet.Set(true)
				open.Set(true)
				return
			}
			openDesktopAt(ev.Window)
		}
	})
	target.OnMenuPress(func(at ui.Point) {
		if isMobileOS() {
			asSheet.Set(true)
			open.Set(true)
			return
		}
		openDesktopAt(at)
	})
	target.OnLongPress(func() {
		if isMobileViewport(c, defaultMobileBreakpoint) {
			asSheet.Set(true)
			open.Set(true)
		}
	})
	target.OnShortcut(0, ui.KeyContextMenu, openKeyboard)
	target.OnShortcut(ui.Shift, ui.KeyF10, openKeyboard)

	ui.Show(open, func() {
		ui.Show(asSheet, func() {
			renderContextMenuSheet(tok, open, build)
		}, func() {
			renderDesktopContextMenu(c, tok, open, anchorPos, build)
		})
	})
}

func renderDesktopContextMenu(c *ui.Context, tok tokens.Tokens, open *ui.Signal[bool], anchorPos *ui.Signal[ui.Point], build func(m *Menu)) {
	openSub := ui.NewSignal("")
	rt := &contextMenuRuntime{
		c:       c,
		open:    open,
		openSub: openSub,
	}
	ui.OnCleanup(rt.stopAllTimers)

	m := &Menu{}
	build(m)

	ui.Overlay(func() {
		ui.Shortcut(0, ui.KeyEscape, func() {
			if openSub.Peek() != "" {
				openSub.Set("")
				rt.stopAllTimers()
				return
			}
			open.Set(false)
		})

		backdrop := ui.Box().Style(
			s.Position(s.Absolute),
			s.Top(0), s.Right(0), s.Bottom(0), s.Left(0),
		)
		backdrop.OnPointerMove(func(x, y float32) {
			rt.globalPointer = [2]float32{x, y}
		})
		backdrop.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerPress {
				open.Set(false)
			}
		})

		panel := ElevationFloating(tok).
			Role(ui.RoleMenu).
			Focusable().
			Style(
				motion.AnchoredPopoverTransition(),
				s.Position(s.Absolute),
				s.MinWidth(180),
				s.MaxWidth(360),
				s.Padding(float32(tok.Spacing4)),
				s.Gap(1),
				s.TextColor(tok.Text),
				s.Dynamic(func() s.Attr {
					pt := anchorPos.Get()
					win := c.Size().Get()
					x, y := pt.X, pt.Y
					if pb := rt.panelRef.Bounds(); pb.W > 0 && win.Width > 0 {
						if x+pb.W > win.Width-4 {
							x = max(4, win.Width-pb.W-4)
						}
						if y+pb.H > win.Height-4 {
							y = max(4, win.Height-pb.H-4)
						}
					}
					return s.Of(s.Left(x), s.Top(y))
				}),
			)
		rt.panelRef = panel

		panel.OnPointerMove(func(x, y float32) {
			wx, wy := panel.LocalToWindow(x, y)
			rt.globalPointer = [2]float32{wx, wy}
			if openSub.Peek() != "" && !rt.subHovered && !rt.currentSafeTriangle() && rt.pendingOpen == "" {
				rt.scheduleClose()
			}
		})

		panel.Children(func() {
			renderMenuEntries(c, tok, rt, m.entries, false)
		})
	})
}

func renderMenuEntries(c *ui.Context, tok tokens.Tokens, rt *contextMenuRuntime, entries []menuEntry, isSub bool) {
	shown := false
	needSep := false
	emitSep := func() {
		if needSep && shown {
			ui.Box().Style(
				s.Width(s.Fill),
				s.Height(1),
				s.Margin(float32(tok.Spacing4), float32(tok.Spacing8)),
				s.Background(tok.HairlineDivider),
				s.NoShrink(true),
			)
		}
		needSep = false
	}

	for _, e := range entries {
		e := e
		switch e.kind {
		case entrySeparator:
			needSep = true
		case entryGroup:
			emitSep()
			shown = true
			ui.Text(e.label).Style(
				s.FontSize(float32(tok.TextMeta)),
				s.TextColor(tok.TextMuted),
				s.Padding(float32(tok.Spacing8), float32(tok.Spacing8), float32(tok.Spacing4), float32(tok.Spacing8)),
				s.SingleLine(true),
				s.Ellipsis("…"),
			)
			if e.sub != nil {
				gm := &Menu{}
				e.sub(gm)
				renderMenuEntries(c, tok, rt, gm.entries, isSub)
			}
		case entrySubmenu:
			emitSep()
			shown = true
			renderSubmenuEntry(c, tok, rt, e.label, e.sub)
		case entryItem:
			emitSep()
			shown = true
			renderDesktopMenuItem(tok, rt, e.item, isSub)
		}
	}
}

func renderDesktopMenuItem(tok tokens.Tokens, rt *contextMenuRuntime, it *MenuItem, isSub bool) {
	if it == nil {
		return
	}
	role := ui.RoleMenuItem
	if it.hasCheck {
		role = ui.RoleMenuItemCheckBox
	}
	fg := tok.Text
	if it.disabled {
		fg = tok.TextDisabled
	} else if it.danger {
		fg = tok.DangerText
	}

	btn := ui.ButtonBase().
		Role(role).
		Label(it.label).
		Disabled(it.disabled).
		Style(
			ui.Animate(&ui.Transition{Animation: motion.Effective(motion.Instant), Colors: true}),
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Padding(float32(tok.Spacing4), float32(tok.Spacing8)),
			s.Radius(tok.InnerPanelRadius(tok.Spacing4)),
			s.Justify(s.Start),
			s.Align(s.Center),
			s.Gap(float32(tok.Spacing8)),
			s.Background(s.Transparent),
			s.TextColor(fg),
			s.Disabled(s.Opacity(0.5)),
		)
	if !it.disabled {
		btn.Style(
			s.Hover(s.Background(tok.GhostHover)),
			s.Focused(s.Background(tok.GhostHover)),
		)
	}
	if it.hasCheck {
		btn.Checked(it.checked)
	}
	if !it.disabled {
		btn.OnClick(func() {
			if it.onClick != nil {
				it.onClick()
			}
			rt.open.Set(false)
		})
	}
	if !isSub {
		btn.OnPointerMove(func(x, y float32) {
			wx, wy := btn.LocalToWindow(x, y)
			rt.globalPointer = [2]float32{wx, wy}
		})
		btn.OnHover(func(in bool) {
			if in {
				if rt.openSub.Peek() != "" && !rt.subHovered && !rt.currentSafeTriangle() {
					rt.stopOpenTimer()
					rt.scheduleClose()
				}
			}
		})
	}

	btn.Children(func() {
		if it.hasCheck {
			ui.Box().Style(
				s.Width(float32(tok.Spacing12)),
				s.Height(float32(tok.Spacing12)),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.NoShrink(true),
			).Children(func() {
				if it.checked {
					ui.Icon(lucide.Check()).Style(
						s.Width(float32(tok.Spacing12)),
						s.Height(float32(tok.Spacing12)),
						s.TextColor(tok.Accent),
					)
				}
			})
		} else if it.icon != nil {
			ui.Icon(it.icon).Style(
				s.Width(float32(tok.IconSm)),
				s.Height(float32(tok.IconSm)),
				s.TextColor(fg),
				s.NoShrink(true),
			)
		}
		ui.Text(it.label).Style(
			s.Grow(1),
			s.MinWidth(0),
			s.SingleLine(true),
			s.Ellipsis("…"),
			s.FontSize(float32(tok.TextData)),
			s.TextColor(fg),
		)
		if it.shortcut != "" {
			Keycap(tok, it.shortcut)
		}
	})
}

func renderSubmenuEntry(c *ui.Context, tok tokens.Tokens, rt *contextMenuRuntime, label string, build func(sub *Menu)) {
	isOpen := func() bool { return rt.openSub.Get() == label }

	var trigger ui.Element
	trigger = ui.ButtonBase().
		Role(ui.RoleMenuItem).
		Label(label).
		Expanded(isOpen).
		Style(
			ui.Animate(&ui.Transition{Animation: motion.Effective(motion.Instant), Colors: true}),
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Padding(float32(tok.Spacing4), float32(tok.Spacing8)),
			s.Radius(tok.InnerPanelRadius(tok.Spacing4)),
			s.Justify(s.Start),
			s.Align(s.Center),
			s.Gap(float32(tok.Spacing8)),
			s.Background(s.Transparent),
			s.TextColor(tok.Text),
			s.Hover(s.Background(tok.GhostHover)),
			s.When(isOpen, s.Background(tok.GhostHover)),
		)

	trigger.OnPointerMove(func(x, y float32) {
		wx, wy := trigger.LocalToWindow(x, y)
		rt.globalPointer = [2]float32{wx, wy}
		if rt.openSub.Peek() == label {
			rt.exitOrigin = rt.globalPointer
			rt.hasExitOrigin = true
		}
	})
	trigger.OnHover(func(in bool) {
		if in {
			if rt.openSub.Peek() == label {
				rt.stopCloseTimer()
				rt.exitOrigin = rt.globalPointer
				rt.hasExitOrigin = true
				return
			}
			if rt.currentSafeTriangle() {
				return
			}
			if rt.openSub.Peek() != "" {
				rt.scheduleClose()
				return
			}
			rt.scheduleOpen(label, trigger)
		} else {
			if rt.pendingOpen == label {
				rt.stopOpenTimer()
			}
			if rt.openSub.Peek() == label {
				rt.exitOrigin = rt.globalPointer
				rt.hasExitOrigin = true
				rt.scheduleClose()
			}
		}
	})
	trigger.OnClick(func() {
		rt.openNow(label, trigger)
	})
	trigger.OnShortcut(0, ui.KeyRight, func() {
		rt.openNow(label, trigger)
	})

	trigger.Children(func() {
		ui.Text(label).Style(
			s.Grow(1),
			s.MinWidth(0),
			s.SingleLine(true),
			s.Ellipsis("…"),
			s.FontSize(float32(tok.TextData)),
			s.TextColor(tok.Text),
		)
		ui.Icon(lucide.ChevronRight()).Style(
			s.Width(float32(tok.IconSm)),
			s.Height(float32(tok.IconSm)),
			s.TextColor(tok.TextMuted),
			s.NoShrink(true),
		)
	})

	ui.Show(isOpen, func() {
		subMenu := &Menu{}
		build(subMenu)
		ui.AttachTo(trigger, ui.Placement{Side: ui.SideRight, Align: s.Start, Offset: 2}, func(subPanel ui.Element) {
			rt.subPanel = subPanel
			ApplyElevation(subPanel, tok, LevelFloating)
			subPanel.Role(ui.RoleMenu).Focusable().Style(
				motion.AnchoredPopoverTransition(),
				s.MinWidth(168),
				s.MaxWidth(320),
				s.Padding(float32(tok.Spacing4)),
				s.Gap(1),
				s.TextColor(tok.Text),
			)
			subPanel.OnHover(func(in bool) {
				rt.subHovered = in
				if in {
					rt.stopCloseTimer()
				} else if !rt.currentSafeTriangle() {
					rt.scheduleClose()
				}
			})
			subPanel.OnPointerMove(func(x, y float32) {
				wx, wy := subPanel.LocalToWindow(x, y)
				rt.globalPointer = [2]float32{wx, wy}
			})
			subPanel.OnShortcut(0, ui.KeyLeft, func() {
				rt.openSub.Set("")
				rt.stopAllTimers()
				trigger.Focus()
			})
			subPanel.Children(func() {
				renderMenuEntries(c, tok, rt, subMenu.entries, true)
			})
		})
	})
}

func renderContextMenuSheet(tok tokens.Tokens, open *ui.Signal[bool], build func(m *Menu)) {
	m := &Menu{}
	build(m)

	var flatten func(entries []menuEntry, group string) []MobileListRow
	flatten = func(entries []menuEntry, group string) []MobileListRow {
		var rows []MobileListRow
		for _, e := range entries {
			switch e.kind {
			case entryGroup, entrySubmenu:
				if e.sub != nil {
					sub := &Menu{}
					e.sub(sub)
					rows = append(rows, flatten(sub.entries, e.label)...)
				}
			case entryItem:
				it := e.item
				if it == nil {
					continue
				}
				title := it.label
				if group != "" {
					title = group + " · " + title
				}
				danger := it.danger || strings.Contains(it.label, "删除") || strings.Contains(it.label, "移入回收站")
				var leading func()
				if it.hasCheck {
					leading = func() {
						ui.Box().Style(s.Width(float32(tok.Spacing16)), s.Height(float32(tok.Spacing16)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
							if it.checked {
								ui.Icon(lucide.Check()).Style(s.Width(float32(tok.IconMd)), s.Height(float32(tok.IconMd)), s.TextColor(tok.Accent))
							}
						})
					}
				} else if it.icon != nil {
					ico := it.icon
					leading = func() {
						IconBox(tok, ico, tok.TextMuted)
					}
				}
				rows = append(rows, MobileListRow{
					Label:       it.label,
					Title:       title,
					Leading:     leading,
					Destructive: danger,
					Disabled:    it.disabled,
					OnClick: func() {
						if it.onClick != nil {
							it.onClick()
						}
						open.Set(false)
					},
				})
			}
		}
		return rows
	}

	rows := flatten(m.entries, "")
	MobileSheet(tok, open, MobileSheetOptions{Label: "操作菜单"}, func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.Padding(float32(tok.Spacing4), 0, float32(tok.Spacing12), 0),
			s.Gap(float32(tok.Spacing8)),
		).Children(func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				MobileListGroup(tok, "", rows)
			})
			ui.Box().Style(s.Width(s.Fill), s.Padding(0, float32(tok.Spacing16))).Children(func() {
				ui.ButtonBase().Label("取消").OnClick(func() { open.Set(false) }).Style(
					motion.TactilePress(),
					s.Width(s.Fill),
					s.MinHeight(mobileTouchMinHeight),
					s.Radius(float32(tok.PanelRadius)),
					s.Background(tok.Elevated),
					s.BorderWidth(1),
					s.BorderColor(tok.HairlineDivider),
					s.Align(s.Center),
					s.Justify(s.Center),
				).Children(func() {
					ui.Text("取消").Style(
						s.FontSize(float32(tok.TextBody)),
						s.FontWeight(s.Bold),
						s.TextColor(tok.Accent),
					)
				})
			})
		})
	})
}
