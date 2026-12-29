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
	entryQuickStrip
)

type menuEntry struct {
	kind  menuEntryKind
	item  *MenuItem
	label string
	sub   func(m *Menu)
	quick []QuickAction
}

// QuickAction configures a compact icon or short-glyph button in Zone 0 (Menu.QuickStrip).
type QuickAction struct {
	Icon     *ui.SVG
	Text     string // Optional short glyph fallback when Icon is nil (e.g. "B", "I", "$")
	Label    string // Accessible label; falls back to Tooltip then Text
	Tooltip  string // Hover/focus tooltip (may include ui.ShortcutText)
	Disabled bool
	Active   bool // Highlights gently when the current selection already matches this format
	Danger   bool // Styles as a destructive action when enabled
	OnClick  func()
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

// Menu collects items, separators, groups, submenus, and quick-action strips for ContextMenu.
type Menu struct {
	entries []menuEntry
}

// QuickStrip mounts a compact horizontal row of equal-width icon actions at the top of the menu
// (28px height on desktop; elevated to a 44px touch strip inside MobileSheet on mobile).
func (m *Menu) QuickStrip(actions ...QuickAction) {
	if len(actions) == 0 {
		return
	}
	cp := make([]QuickAction, len(actions))
	copy(cp, actions)
	m.entries = append(m.entries, menuEntry{kind: entryQuickStrip, quick: cp})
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

const (
	quickStripDesktopHeight = float32(28)
	quickStripMobileHeight  = float32(44)
)

func quickActionLabel(a QuickAction) string {
	if s := strings.TrimSpace(a.Label); s != "" {
		return s
	}
	if s := strings.TrimSpace(a.Tooltip); s != "" {
		return s
	}
	return strings.TrimSpace(a.Text)
}

func nextEnabledQuickIndex(actions []QuickAction, cur, delta int) int {
	n := len(actions)
	if n == 0 {
		return -1
	}
	if cur < 0 || cur >= n {
		if delta >= 0 {
			for i := 0; i < n; i++ {
				if !actions[i].Disabled {
					return i
				}
			}
			return -1
		}
		for i := n - 1; i >= 0; i-- {
			if !actions[i].Disabled {
				return i
			}
		}
		return -1
	}
	for step := 1; step <= n; step++ {
		idx := (cur + delta*step + n*step) % n
		if !actions[idx].Disabled {
			return idx
		}
	}
	return -1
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
		case entryQuickStrip:
			if len(e.quick) == 0 {
				continue
			}
			emitSep()
			shown = true
			needSep = true
			actions := e.quick
			firstEnabled := nextEnabledQuickIndex(actions, -1, 1)
			selectedIdx := ui.NewSignal(firstEnabled)
			hoveredIdx := ui.NewSignal(-1)

			uiItem := um.Item("快捷操作").ID("craft-quick-strip")
			if firstEnabled < 0 {
				uiItem.Disabled(true)
			} else {
				uiItem.OnClick(func() {
					idx := selectedIdx.Peek()
					if idx < 0 || idx >= len(actions) || actions[idx].Disabled {
						idx = firstEnabled
					}
					if idx >= 0 && idx < len(actions) && !actions[idx].Disabled && actions[idx].OnClick != nil {
						actions[idx].OnClick()
					}
				})
			}
			uiItem.Content(func(mc ui.MenuItemContent) {
				c := ui.Current()
				ui.Row().Style(
					s.Width(s.Fill),
					s.Align(s.Center),
					s.Gap(float32(tok.Spacing4)),
					s.Background(tok.Surface),
					s.Radius(tok.InnerPanelRadius(tok.Spacing4)),
				).Children(func() {
					// Zero-size focusable key sink so Left/Right navigate inside the strip while
					// Up/Down/Enter/Space/Escape bubble natively to the PopoverMenu panel.
					keySink := ui.Box().Focusable().FocusRing(false).Style(
						s.Width(0),
						s.Height(0),
						s.NoShrink(true),
					)
					keySink.OnKey(func(k ui.KeyEvent) bool {
						if k.Mods&^ui.Shift != 0 {
							return false
						}
						switch k.Key {
						case ui.KeyRight:
							if next := nextEnabledQuickIndex(actions, selectedIdx.Peek(), 1); next >= 0 {
								selectedIdx.Set(next)
							}
							return true
						case ui.KeyLeft:
							if prev := nextEnabledQuickIndex(actions, selectedIdx.Peek(), -1); prev >= 0 {
								selectedIdx.Set(prev)
							}
							return true
						default:
							return false
						}
					})
					ui.Effect(func() {
						hi := mc.Highlighted.Get()
						if hi && firstEnabled >= 0 && c != nil {
							c.Post(func() {
								if mc.Highlighted.Peek() && keySink.Valid() {
									keySink.Focus()
								}
							})
						}
					})

					for idx, act := range actions {
						idx, act := idx, act
						lbl := quickActionLabel(act)
						cell := ui.Box().Label(lbl).Role(ui.RoleButton)
						if act.Tooltip != "" {
							cell.Tooltip(act.Tooltip)
						}
						if act.Disabled {
							cell.Disabled(true).AccessDisabled(true)
						} else {
							cell.OnHover(func(in bool) {
								if in {
									hoveredIdx.Set(idx)
									selectedIdx.Set(idx)
								} else if hoveredIdx.Peek() == idx {
									hoveredIdx.Set(-1)
								}
							})
							cell.OnPointerMove(func(float32, float32) {
								if selectedIdx.Peek() != idx {
									selectedIdx.Set(idx)
								}
							})
						}
						cell.Style(
							s.Grow(1),
							s.MinWidth(quickStripDesktopHeight),
							s.Height(quickStripDesktopHeight),
							s.Radius(float32(tok.ControlRadius)),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.Dynamic(func() s.Attr {
								if act.Disabled {
									return s.Of(s.Opacity(0.35), s.Background(s.Transparent))
								}
								isHov := hoveredIdx.Get() == idx
								isKeySel := mc.Highlighted.Get() && selectedIdx.Get() == idx
								switch {
								case isHov || isKeySel:
									return s.Background(tok.SelectedRow)
								case act.Active:
									return s.Background(tok.AccentSoftBg)
								default:
									return s.Background(s.Transparent)
								}
							}),
						).Children(func() {
							fgAttr := s.Dynamic(func() s.Attr {
								if act.Disabled {
									return s.TextColor(tok.TextDisabled)
								}
								if act.Danger {
									return s.TextColor(tok.DangerText)
								}
								if act.Active {
									return s.TextColor(tok.Accent)
								}
								return s.TextColor(tok.Text)
							})
							if act.Icon != nil {
								ui.Icon(act.Icon).Style(
									s.Width(float32(tok.IconSm)),
									s.Height(float32(tok.IconSm)),
									s.NoShrink(true),
									fgAttr,
								)
							} else {
								txt := act.Text
								if txt == "" {
									txt = lbl
								}
								ui.Text(txt).Style(
									s.FontSize(float32(tok.TextData)),
									s.FontWeight(s.Semibold),
									s.SingleLine(true),
									fgAttr,
								)
							}
						})
					}
				})
			})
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

	var quickActions []QuickAction
	var flatten func(entries []menuEntry, group string) []MobileListRow
	flatten = func(entries []menuEntry, group string) []MobileListRow {
		var rows []MobileListRow
		for _, e := range entries {
			switch e.kind {
			case entryQuickStrip:
				quickActions = append(quickActions, e.quick...)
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
			if len(quickActions) > 0 {
				ui.Box().Style(s.Width(s.Fill), s.Padding(0, float32(tok.Spacing16))).Children(func() {
					ui.Row().Label("快捷操作条").Style(
						s.Width(s.Fill),
						s.Padding(float32(tok.Spacing4)),
						s.Gap(float32(tok.Spacing4)),
						s.Radius(float32(tok.PanelRadius)),
						s.Background(tok.Elevated),
						s.BorderWidth(1),
						s.BorderColor(tok.HairlineDivider),
						s.Align(s.Center),
					).Children(func() {
						for _, act := range quickActions {
							act := act
							lbl := quickActionLabel(act)
							btnBg := s.Transparent
							if act.Active && !act.Disabled {
								btnBg = tok.AccentSoftBg
							}
							fg := tok.Text
							if act.Disabled {
								fg = tok.TextDisabled
							} else if act.Danger {
								fg = tok.DangerText
							} else if act.Active {
								fg = tok.Accent
							}
							btn := ui.ButtonBase().Label(lbl).Disabled(act.Disabled).OnClick(func() {
								if act.Disabled {
									return
								}
								if act.OnClick != nil {
									act.OnClick()
								}
								open.Set(false)
							}).Style(
								motion.TactilePress(),
								s.Grow(1),
								s.MinWidth(quickStripMobileHeight),
								s.MinHeight(quickStripMobileHeight),
								s.Radius(tok.InnerPanelRadius(tok.Spacing4)),
								s.Background(btnBg),
								s.Align(s.Center),
								s.Justify(s.Center),
								s.Hover(s.Background(tok.SelectedRow)),
								s.Pressed(s.Background(tok.Fill3)),
								s.Disabled(s.Opacity(0.35)),
							)
							if act.Tooltip != "" {
								btn.Tooltip(act.Tooltip)
							}
							btn.Children(func() {
								if act.Icon != nil {
									ui.Icon(act.Icon).Style(
										s.Width(float32(tok.IconMd)),
										s.Height(float32(tok.IconMd)),
										s.TextColor(fg),
										s.NoShrink(true),
									)
								} else {
									txt := act.Text
									if txt == "" {
										txt = lbl
									}
									ui.Text(txt).Style(
										s.FontSize(float32(tok.TextBody)),
										s.FontWeight(s.Semibold),
										s.TextColor(fg),
										s.SingleLine(true),
									)
								}
							})
						}
					})
				})
			}
			if len(rows) > 0 {
				ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
					MobileListGroup(tok, "", rows)
				})
			}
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
