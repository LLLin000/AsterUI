package components

import (
	"github.com/LLLin000/AsterUI/icons/lucide"
	"github.com/LLLin000/AsterUI/motion"
	"github.com/LLLin000/AsterUI/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TabsVariant selects the presentation of Tabs.
type TabsVariant uint8

const (
	TabsHighlight TabsVariant = iota // Horizontal tabs with magnetic active highlight/indicator
	TabsSegmented                    // RecessedWell track with elevated pill segments
)

type tabMatchKey struct {
	id any
}

// Tabs builds a tab bar backed by ui.TabsBase (TabsHighlight) or ui.SegmentedBase (TabsSegmented).
func Tabs(selected *ui.Signal[int], labels []string, variant ...TabsVariant) ui.Element {
	v := firstOr(variant, TabsHighlight)
	if v == TabsSegmented {
		return buildSegmentedTabs(selected, labels)
	}
	return buildHighlightTabs(selected, labels)
}

// Segmented builds a RecessedWell segmented control backed by ui.SegmentedBase.
func Segmented(selected *ui.Signal[int], labels ...string) ui.Element {
	return buildSegmentedTabs(selected, labels)
}

func buildSegmentedTabs(selected *ui.Signal[int], labels []string) ui.Element {
	seg := ui.SegmentedBase(selected)
	matchKey := tabMatchKey{id: seg}
	seg.Group.BaseStyle(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.NoShrink(true),
	).Style(
		themeStyle(func(tok tokens.Tokens) s.Attr {
			return s.Of(
				tokens.RecessedWellStyle(tok),
				s.BorderWidth(0),
				s.Padding(float32(tok.Spacing4)),
				s.Gap(float32(tok.Spacing4)),
				s.Radius(float32(tok.PanelRadius)),
			)
		}),
	)
	seg.Group.Children(func() {
		for i, lbl := range labels {
			idx := i
			name := lbl
			seg.Segment().Label(name).BaseStyle(
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Cursor(s.CursorPointer),
				s.NoWrap(true),
			).Style(
				motion.TactilePress(),
				ui.Animate(&ui.Transition{Animation: motion.Effective(motion.Snappy), Colors: true, Pose: true}),
				themeStyle(func(tok tokens.Tokens) s.Attr {
					pad := tok.Spacing4
					innerRadius := tok.InnerPanelRadius(pad)
					return s.Of(
						s.Padding(float32(pad), float32(tok.Spacing12)),
						s.Radius(innerRadius),
						s.BorderWidth(0),
						s.FontSize(float32(tok.TextData)),
						s.FontWeight(s.Medium),
						s.TextColor(tok.TextMuted),
						s.Hover(s.Background(tok.GhostHover), s.TextColor(tok.Text)),
						s.Pressed(s.Background(tok.GhostActive), s.TextColor(tok.Text)),
						s.FocusVisible(s.BorderWidth(1), s.BorderColor(tok.BorderFocused)),
						s.Disabled(s.TextColor(tok.TextDisabled), s.Cursor(s.CursorDefault)),
						s.Checked(
							s.TextColor(tok.Text),
							s.FontWeight(s.Semibold),
						),
					)
				}),
			).Children(func() {
				ui.Show(func() bool { return selected.Get() == idx }, func() {
					ui.Box().Style(
						s.Position(s.Absolute),
						s.Top(0), s.Right(0), s.Bottom(0), s.Left(0),
						motion.SharedPillTransition(matchKey),
						themeStyle(func(tok tokens.Tokens) s.Attr {
							innerRadius := tok.InnerPanelRadius(tok.Spacing4)
							checkedShadow := s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: tok.ShadowAmbient})
							if tok.Dark {
								checkedShadow = s.Shadow(
									s.BoxShadow{Y: 1, Color: tok.SpecularRimTop, Inset: true},
									s.BoxShadow{Y: 1, Blur: 3, Color: tok.ShadowAmbient},
								)
							}
							return s.Of(
								s.Radius(innerRadius),
								s.Background(tok.Surface),
								checkedShadow,
							)
						}),
					)
				})
				ui.Text(name).Style(s.SingleLine(true))
			})
		}
	})
	return seg.Group
}

func buildHighlightTabs(selected *ui.Signal[int], labels []string) ui.Element {
	tabs := ui.TabsBase(selected)
	matchKey := tabMatchKey{id: tabs}
	tabs.List.BaseStyle(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.NoShrink(true),
	).Style(
		themeStyle(func(tok tokens.Tokens) s.Attr {
			return s.Of(
				s.Gap(float32(tok.Spacing4)),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(tok.BorderSubtle),
			)
		}),
	)
	tabs.List.Children(func() {
		for i, lbl := range labels {
			idx := i
			name := lbl
			tabs.Tab().Label(name).BaseStyle(
				s.Direction(s.Vertical),
				s.Align(s.Center),
				s.Cursor(s.CursorPointer),
				s.NoWrap(true),
			).Style(
				motion.TactilePress(),
				ui.Animate(&ui.Transition{Animation: motion.Effective(motion.Instant), Colors: true}),
				themeStyle(func(tok tokens.Tokens) s.Attr {
					return s.Of(
						s.Padding(float32(tok.Spacing8), float32(tok.Spacing12)),
						s.Radius(float32(tok.ControlRadius)),
						s.Gap(float32(tok.Spacing4)),
						s.FontSize(float32(tok.TextData)),
						s.TextColor(tok.TextMuted),
						s.Hover(s.Background(tok.GhostHover), s.TextColor(tok.Text)),
						s.Pressed(s.Background(tok.GhostActive), s.TextColor(tok.Text)),
						s.FocusVisible(s.Background(tok.GhostHover), s.TextColor(tok.Text)),
						s.Disabled(s.TextColor(tok.TextDisabled), s.Cursor(s.CursorDefault)),
						s.Checked(s.Background(tok.SelectedRow), s.TextColor(tok.Text), s.FontWeight(s.Semibold)),
					)
				}),
			).Children(func() {
				ui.Text(name).Style(s.SingleLine(true))
				ui.Show(func() bool { return selected.Get() == idx }, func() {
					ui.Box().Style(
						s.Width(s.Fill),
						s.Height(2),
						motion.SharedPillTransition(matchKey),
						themeStyle(func(tok tokens.Tokens) s.Attr {
							return s.Of(
								s.Radius(float32(tok.PillRadius)),
								s.Background(tok.Accent),
							)
						}),
					)
				})
			})
		}
	})
	return tabs.List
}

// Spinner builds an activity indicator styled with muted text tokens.
func Spinner(label ...string) ui.Element {
	sp := ui.Spinner().Style(
		themeStyle(func(tok tokens.Tokens) s.Attr {
			return s.TextColor(tok.TextMuted)
		}),
	)
	if len(label) > 0 && label[0] != "" {
		sp.Label(label[0])
	}
	return sp
}

// Breadcrumbs builds a hierarchical navigation trail backed by ui.Breadcrumbs.
func Breadcrumbs[V ui.ListValue[string]](items V, choose func(i int), label ...string) ui.Element {
	bc := ui.Breadcrumbs(items, choose).Style(
		themeStyle(func(tok tokens.Tokens) s.Attr {
			return s.Of(
				s.FontSize(float32(tok.TextData)),
				s.TextColor(tok.TextMuted),
				s.Gap(float32(tok.Spacing4)),
			)
		}),
	)
	if len(label) > 0 && label[0] != "" {
		bc.Label(label[0])
	}
	return bc
}

// Collapsible builds an expandable disclosure section backed by ui.CollapsibleBase.
func Collapsible(label string, open *ui.Signal[bool], fn func()) ui.Element {
	root := ui.Column().BaseStyle(s.NoShrink(true))
	root.Children(func() {
		co := ui.CollapsibleBase(open)
		co.Trigger.Label(label).BaseStyle(
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.Cursor(s.CursorPointer),
		).Style(
			motion.TactilePress(),
			themeStyle(func(tok tokens.Tokens) s.Attr {
				return s.Of(
					s.Padding(float32(tok.Spacing8), float32(tok.Spacing12)),
					s.Radius(float32(tok.ControlRadius)),
					s.Gap(float32(tok.Spacing8)),
					s.Hover(s.Background(tok.GhostHover)),
					s.Pressed(s.Background(tok.GhostActive)),
					s.FocusVisible(s.Background(tok.GhostHover)),
					s.Disabled(s.TextColor(tok.TextDisabled), s.Cursor(s.CursorDefault)),
				)
			}),
		).Children(func() {
			ui.Icon(lucide.ChevronRight()).Style(
				s.NoShrink(true),
				ui.Animate(&ui.Transition{Animation: motion.Effective(motion.Snappy), Pose: true}),
				s.When(open, s.Rotate(90)),
				themeStyle(func(tok tokens.Tokens) s.Attr {
					return s.Of(
						s.Width(float32(tok.IconSm)),
						s.Height(float32(tok.IconSm)),
						s.TextColor(tok.TextMuted),
					)
				}),
			)
			ui.Text(label).Style(
				s.SingleLine(true),
				themeStyle(func(tok tokens.Tokens) s.Attr {
					return s.Of(
						s.FontSize(float32(tok.TextBody)),
						s.FontWeight(s.Medium),
						s.TextColor(tok.Text),
					)
				}),
			)
		})
		co.Panel(func(panel ui.Element) {
			panel.Style(
				motion.AccordionTransition(),
				themeStyle(func(tok tokens.Tokens) s.Attr {
					return s.Of(
						s.Padding(float32(tok.Spacing4), float32(tok.Spacing12), float32(tok.Spacing12), float32(tok.Spacing24)),
						s.Gap(float32(tok.Spacing8)),
					)
				}),
			)
			if fn != nil {
				fn()
			}
		})
	})
	return root
}
