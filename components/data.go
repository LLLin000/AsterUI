package components

import (
	"github.com/LLLin000/AsterUI/icons/lucide"
	"github.com/LLLin000/AsterUI/motion"
	"github.com/LLLin000/AsterUI/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// List builds a virtualized vertical list styled with AsterUI row metrics and selection colors.
func List[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, row func(item T, r ui.ListRow)) *ui.ListElement[T, K] {
	tok := peekTokens()
	l := ui.List(items, key, row).
		RowHeight(float32(tok.RowHeight)).
		SelectionColor(ldSelectedRow).
		SelectionTextColor(ldText).
		RowStyle(s.Of(
			s.Padding(0, float32(tok.Spacing12)),
			s.Radius(float32(tok.ControlRadius)),
		))
	l.Style(themeStyle(func(tok tokens.Tokens) s.Attr {
		return s.Of(
			s.Background(tok.Surface),
			s.Radius(float32(tok.PanelRadius)),
		)
	}))
	return l
}

// Table builds a virtualized data table with subtle hairline row dividers and zebra striping.
func Table[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, columns []ui.TableColumn, cell func(item T, col int)) *ui.TableElement[T, K] {
	tok := peekTokens()
	tb := ui.Table(items, key, columns, cell).
		RowHeight(float32(tok.RowHeight)).
		CellsStyle(ui.CellsStyle{
			Row:    ldSelectedRow,
			Stripe: ldTableStripe,
		}).
		HeaderCell(func(cellEl ui.Element, col int) {
			cellEl.Style(themeStyle(func(tok tokens.Tokens) s.Attr {
				return s.Of(
					s.FontSize(float32(tok.TextMeta)),
					s.FontWeight(s.Semibold),
					s.TextColor(tok.TextMuted),
				)
			}))
		})
	if tb.Rows != nil {
		tb.Rows.SelectionColor(ldSelectedRow).
			SelectionTextColor(ldText).
			RowStyle(s.Radius(float32(tok.ControlRadius)))
	}
	tb.Style(themeStyle(func(tok tokens.Tokens) s.Attr {
		borderAttr := s.Of(s.BorderWidth(1), s.BorderColor(tok.BorderSubtle))
		if tok.Dark {
			borderAttr = tokens.TopLitBorder(tok, 1)
		}
		return s.Of(
			s.Background(tok.Surface),
			borderAttr,
			s.Radius(float32(tok.PanelRadius)),
		)
	}))
	return tb
}

// Tree builds a hierarchical expandable tree backed by ui.TreeBase.
func Tree[T any, K comparable, V ui.ListValue[T]](roots V, key func(T) K, children func(T) []T, row func(item T, r ui.TreeRow)) *ui.TreeElement[T, K] {
	tok := peekTokens()
	tr := ui.TreeBase(roots, key, children, func(item T, r ui.TreeRow) {
		indent := float32(r.Depth())*float32(tok.Spacing16) + float32(tok.Spacing8)
		ui.Row().Style(
			s.Width(s.Fill),
			s.MinHeight(float32(tok.RowHeight)),
			s.Align(s.Center),
			s.Padding(0, float32(tok.Spacing8), 0, indent),
			s.Gap(float32(tok.Spacing4)),
		).Children(func() {
			if r.HasChildren() {
				ui.ButtonBase().Label("Toggle").OnClick(r.Toggle).BaseStyle(
					s.Width(float32(tok.IconBoxSize)),
					s.Height(float32(tok.IconBoxSize)),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Cursor(s.CursorPointer),
					s.NoShrink(true),
				).Style(
					themeStyle(func(tok tokens.Tokens) s.Attr {
						return s.Of(
							s.Radius(float32(tok.ControlRadius)),
							s.Hover(s.Background(tok.GhostHover)),
						)
					}),
				).Children(func() {
					ui.Icon(lucide.ChevronRight()).Style(
						s.Width(float32(tok.IconSm)),
						s.Height(float32(tok.IconSm)),
						ui.Animate(&ui.Transition{Animation: motion.Effective(motion.Snappy), Pose: true}),
						s.When(r.Expanded, s.Rotate(90)),
						themeStyle(func(tok tokens.Tokens) s.Attr {
							return s.TextColor(tok.TextMuted)
						}),
					)
				})
			} else {
				ui.Box().Style(s.Width(float32(tok.IconBoxSize)), s.NoShrink(true))
			}
			if row != nil {
				row(item, r)
			}
		})
	}).RowHeight(float32(tok.RowHeight))
	tr.RowStyle(s.Radius(float32(tok.ControlRadius))).
		SelectionColor(ldSelectedRow).
		SelectionTextColor(ldText)
	tr.Style(themeStyle(func(tok tokens.Tokens) s.Attr {
		return s.Of(
			s.Padding(float32(tok.Spacing4)),
			s.Background(tok.Surface),
			s.Radius(float32(tok.PanelRadius)),
		)
	}))
	return tr
}

// Split builds a horizontal split pane backed by ui.Split.
func Split(size *ui.Signal[float32], first, second func()) *ui.SplitElement {
	sp := ui.Split(size, first, second)
	sp.Style(s.Width(s.Fill), s.Height(s.Fill))
	return sp
}

// SplitVertical builds a vertical split pane backed by ui.SplitVertical.
func SplitVertical(size *ui.Signal[float32], first, second func()) *ui.SplitElement {
	sp := ui.SplitVertical(size, first, second)
	sp.Style(s.Width(s.Fill), s.Height(s.Fill))
	return sp
}

// Sidebar builds a navigation sidebar backed by ui.Sidebar with AsterUI chrome surface and hairline border.
func Sidebar(selected *ui.Signal[string], fn func()) ui.Element {
	sb := ui.Sidebar(selected, fn)
	sb.Style(themeStyle(func(tok tokens.Tokens) s.Attr {
		return s.Of(
			s.Width(220),
			s.Padding(float32(tok.Spacing8)),
			s.Gap(float32(tok.Spacing4)),
			s.Background(tok.SidebarBackground),
			s.BorderWidth(0, 1, 0, 0),
			s.BorderColor(tok.BorderSubtle),
		)
	}))
	return sb
}

// SidebarSection builds a collapsible section inside a Sidebar.
func SidebarSection(title string, open *ui.Signal[bool], fn func()) ui.Element {
	return ui.SidebarSection(title, open, fn)
}

// SidebarItem builds an item inside a Sidebar or SidebarSection.
func SidebarItem(id string, icon *ui.SVG, label string) ui.Element {
	it := ui.SidebarItem(id, icon, label)
	it.Style(themeStyle(func(tok tokens.Tokens) s.Attr {
		return s.Of(
			s.MinHeight(float32(tok.RowHeight)),
			s.Padding(float32(tok.Spacing4), float32(tok.Spacing8)),
			s.Radius(float32(tok.ControlRadius)),
			s.Gap(float32(tok.Spacing8)),
		)
	}))
	return it
}

// SettingsRowOptions configures optional subtitle or leading icon for Settings rows.
type SettingsRowOptions struct {
	Subtitle string
	Icon     *ui.SVG
}

// SettingsGroup renders a single grouped settings container whose rows are separated
// by 1px BorderSubtle hairline dividers with zero nested card boxes.
func SettingsGroup(title string, fn func()) ui.Element {
	root := ui.Column().BaseStyle(s.Width(s.Fill)).Style(
		themeStyle(func(tok tokens.Tokens) s.Attr {
			return s.Gap(float32(tok.Spacing8))
		}),
	)
	root.Children(func() {
		if title != "" {
			ui.Text(title).Style(themeStyle(func(tok tokens.Tokens) s.Attr {
				return s.Of(
					s.FontSize(float32(tok.TextMeta)),
					s.FontWeight(s.Semibold),
					s.TextColor(tok.TextMuted),
					s.Padding(0, float32(tok.Spacing4)),
				)
			}))
		}
		ui.Column().Style(
			s.Width(s.Fill),
			s.Gap(1),
			themeStyle(func(tok tokens.Tokens) s.Attr {
				borderAttr := s.Of(s.BorderWidth(1), s.BorderColor(tok.BorderSubtle))
				if tok.Dark {
					borderAttr = tokens.TopLitBorder(tok, 1)
				}
				return s.Of(
					s.Background(tok.Surface),
					borderAttr,
					s.Radius(float32(tok.PanelRadius)),
				)
			}),
		).Dividers(s.Rule{Width: 1, Color: ldBorderSubtle}).Children(fn)
	})
	return root
}

// SettingsRow renders a flat borderless setting row inside a SettingsGroup.
func SettingsRow(title string, control func(), opts ...SettingsRowOptions) ui.Element {
	var opt SettingsRowOptions
	if len(opts) > 0 {
		opt = opts[0]
	}
	return ui.Row().BaseStyle(
		s.Direction(s.Horizontal),
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
	).Style(
		themeStyle(func(tok tokens.Tokens) s.Attr {
			return s.Of(
				s.MinHeight(48),
				s.Padding(float32(tok.Spacing12), float32(tok.Spacing16)),
				s.Gap(float32(tok.Spacing16)),
			)
		}),
	).Children(func() {
		ui.Row().Style(
			s.Align(s.Center),
			s.Grow(1),
			themeStyle(func(tok tokens.Tokens) s.Attr {
				return s.Gap(float32(tok.Spacing12))
			}),
		).Children(func() {
			if opt.Icon != nil {
				IconBox(opt.Icon, s.Palette.TextMuted)
			}
			ui.Column().Style(s.Gap(2), s.Grow(1)).Children(func() {
				ui.Text(title).Style(themeStyle(func(tok tokens.Tokens) s.Attr {
					return s.Of(
						s.FontSize(float32(tok.TextBody)),
						s.FontWeight(s.Medium),
						s.TextColor(tok.Text),
					)
				}))
				if opt.Subtitle != "" {
					ui.Text(opt.Subtitle).Style(themeStyle(func(tok tokens.Tokens) s.Attr {
						return s.Of(
							s.FontSize(float32(tok.TextMeta)),
							s.TextColor(tok.TextMuted),
						)
					}))
				}
			})
		})
		if control != nil {
			ui.Row().Style(
				s.Align(s.Center),
				s.NoShrink(true),
				themeStyle(func(tok tokens.Tokens) s.Attr {
					return s.Gap(float32(tok.Spacing8))
				}),
			).Children(control)
		}
	})
}

// SettingsToggle renders a SettingsRow with a Switch control.
func SettingsToggle(title string, on *ui.Signal[bool], opts ...SettingsRowOptions) ui.Element {
	return SettingsRow(title, func() {
		Switch(on, "").Label(title)
	}, opts...)
}

// SettingsSelect renders a SettingsRow with a Select control.
func SettingsSelect[T comparable](title string, selected *ui.Signal[T], options []SelectOption[T], opts ...SettingsRowOptions) ui.Element {
	return SettingsRow(title, func() {
		Select(selected, options, title)
	}, opts...)
}

// SettingsAction renders a SettingsRow with an action Button.
func SettingsAction(title string, actionLabel string, onClick func(), opts ...SettingsRowOptions) ui.Element {
	return SettingsRow(title, func() {
		Button(actionLabel, ButtonSecondary).OnClick(onClick)
	}, opts...)
}
