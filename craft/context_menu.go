package craft

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/icons/lucide"
	"github.com/LLLin000/AsterUI/motion"
	"github.com/LLLin000/AsterUI/tokens"
)

const (
	// SubmenuOpenDelay is the legacy desktop hover dwell before opening a cascading submenu
	// (kept for API compatibility; native PopoverMenu manages submenu timing).
	SubmenuOpenDelay = 120 * time.Millisecond
	// SubmenuCloseDelay is the legacy grace delay before closing an open submenu
	// (kept for API compatibility; native PopoverMenu manages safe-triangle aiming).
	SubmenuCloseDelay = 260 * time.Millisecond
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

// ContextMenu attaches a right-click / keyboard context menu on desktop using MyGo's
// native PopoverMenu presentation (cascading submenus, safe-triangle aiming, edge flip,
// and typeahead) with AsterUI 90/10 paper styling, and degrades cleanly to a MobileSheet
// on mobile viewports (< 680dp) or mobile OS.
func ContextMenu(tok tokens.Tokens, target ui.Element, build func(m *Menu)) {
	if build == nil || !target.Valid() {
		return
	}
	c := ui.Current()
	c.SetMenuPresentation(ui.PopoverMenus)
	sheetOpen := ui.NewSignal(false)

	target.ContextMenu(func(um *ui.Menu) {
		if isMobileOS() || isMobileViewport(c, defaultMobileBreakpoint) {
			sheetOpen.Set(true)
			return
		}
		m := &Menu{}
		build(m)
		if len(m.entries) == 0 {
			return
		}
		um.MaxWidth(360)
		um.Style(
			ElevationStyle(tok, LevelFloating),
			motion.AnchoredPopoverTransition(),
			s.MinWidth(180),
			s.Padding(float32(tok.Spacing4)),
			s.Gap(1),
			s.TextColor(tok.Text),
		)
		um.ItemStyle(
			s.Padding(float32(tok.Spacing4), float32(tok.Spacing8)),
			s.Radius(tok.InnerPanelRadius(tok.Spacing4)),
			s.FontSize(float32(tok.TextData)),
		)
		um.SeparatorStyle(
			s.Height(1),
			s.Margin(float32(tok.Spacing4), float32(tok.Spacing8)),
			s.Background(tok.HairlineDivider),
		)
		populateUIMenu(tok, um, m.entries)
	})

	ui.Show(sheetOpen, func() {
		renderContextMenuSheet(tok, sheetOpen, build)
	})
}

func populateUIMenu(tok tokens.Tokens, um *ui.Menu, entries []menuEntry) {
	shown := false
	needSep := false
	emitSep := func() {
		if needSep && shown {
			um.Separator()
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
			label := e.label
			um.Item(label).Disabled(true).Content(func(ui.MenuItemContent) {
				ui.Text(label).Style(
					s.FontSize(float32(tok.TextMeta)),
					s.TextColor(tok.TextMuted),
					s.SingleLine(true),
					s.Ellipsis("…"),
				)
			})
			if e.sub != nil {
				gm := &Menu{}
				e.sub(gm)
				populateUIMenu(tok, um, gm.entries)
			}
		case entrySubmenu:
			emitSep()
			shown = true
			if e.sub != nil {
				subBuild := e.sub
				um.Submenu(e.label, func(subUM *ui.Menu) {
					sm := &Menu{}
					subBuild(sm)
					populateUIMenu(tok, subUM, sm.entries)
				})
			}
		case entryItem:
			emitSep()
			shown = true
			it := e.item
			if it == nil {
				continue
			}
			uiItem := um.Item(it.label)
			if it.disabled {
				uiItem.Disabled(true)
			}
			if it.hasCheck {
				uiItem.Checked(it.checked)
			}
			if it.danger {
				uiItem.Danger()
			}
			if it.shortcut != "" {
				uiItem.Trailing(it.shortcut)
			}
			if it.onClick != nil {
				uiItem.OnClick(it.onClick)
			}
			if it.icon != nil {
				ico := it.icon
				label := it.label
				danger := it.danger
				uiItem.Content(func(mc ui.MenuItemContent) {
					ui.Row().Style(s.Align(s.Center), s.Gap(float32(tok.Spacing8))).Children(func() {
						ui.Icon(ico).Style(
							s.Width(float32(tok.IconSm)),
							s.Height(float32(tok.IconSm)),
							s.NoShrink(true),
							s.Dynamic(func() s.Attr {
								if mc.Disabled {
									return s.TextColor(tok.TextDisabled)
								}
								if mc.Highlighted.Get() {
									return s.TextColor(tok.AccentText)
								}
								if danger {
									return s.TextColor(tok.DangerText)
								}
								return s.TextColor(tok.Text)
							}),
						)
						ui.Text(label).Style(
							s.FontSize(float32(tok.TextData)),
							s.SingleLine(true),
							s.Ellipsis("…"),
						)
					})
				})
			} else {
				label := it.label
				uiItem.Content(func(ui.MenuItemContent) {
					ui.Text(label).Style(
						s.FontSize(float32(tok.TextData)),
						s.SingleLine(true),
						s.Ellipsis("…"),
					)
				})
			}
		}
	}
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
