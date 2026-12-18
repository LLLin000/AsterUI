package craft

import (
	"runtime"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/icons/lucide"
	"github.com/LLLin000/AsterUI/motion"
	"github.com/LLLin000/AsterUI/tokens"
)

const (
	defaultMobileBreakpoint = float32(680)
	mobileTouchMinHeight    = float32(48)
)

func isMobileOS() bool {
	return runtime.GOOS == "ios" || runtime.GOOS == "android"
}

func isMobileViewport(c *ui.Context, breakpoint float32) bool {
	if isMobileOS() {
		return true
	}
	if c == nil {
		return false
	}
	if breakpoint <= 0 {
		breakpoint = defaultMobileBreakpoint
	}
	w := c.Size().Get().Width
	return w > 0 && w < breakpoint
}

// MobileNavBarOptions configures an Obsidian-style Cancel | Title | Save mobile navigation bar.
type MobileNavBarOptions struct {
	Title        string
	CancelLabel  string
	SaveLabel    string
	SaveDisabled func() bool
	UseSafeArea  bool
	OnCancel     func()
	OnSave       func()
}

// MobileNavBar renders an Obsidian-style full-width mobile navigation header
// with Cancel on the left, centered Title, Save on the right, and a 1px hairline divider.
func MobileNavBar(tok tokens.Tokens, opts MobileNavBarOptions) ui.Element {
	cancelLbl := opts.CancelLabel
	if cancelLbl == "" {
		cancelLbl = "取消"
	}
	saveLbl := opts.SaveLabel
	if saveLbl == "" {
		saveLbl = "保存"
	}
	saveDisabled := func() bool {
		if opts.SaveDisabled != nil {
			return opts.SaveDisabled()
		}
		return false
	}

	var safe ui.Reader[ui.Insets]
	if opts.UseSafeArea {
		safe = ui.Current().SafeArea()
	}

	bar := ui.Column().Role(ui.RoleNavigation).BaseStyle(
		s.Width(s.Fill),
		s.Background(tok.Surface),
	)
	bar.Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Dynamic(func() s.Attr {
				var topPad, leftPad, rightPad float32
				if safe != nil {
					sa := safe.Get()
					topPad = sa.Top
					leftPad = sa.Left
					rightPad = sa.Right
				}
				return s.Of(
					s.Padding(float32(tok.Spacing4)+topPad, float32(tok.Spacing12)+rightPad, float32(tok.Spacing4), float32(tok.Spacing12)+leftPad),
					s.MinHeight(44+topPad),
				)
			}),
			s.Align(s.Center),
			s.Gap(float32(tok.Spacing8)),
		).Children(func() {
			ui.ButtonBase().Label(cancelLbl).OnClick(func() {
				if opts.OnCancel != nil {
					opts.OnCancel()
				}
			}).Style(
				motion.TactilePress(),
				s.MinHeight(44),
				s.Padding(0, float32(tok.Spacing8)),
				s.Radius(float32(tok.ControlRadius)),
				s.Align(s.Center),
				s.Justify(s.Start),
				s.Hover(s.Background(tok.GhostHover)),
				s.Pressed(s.Background(tok.GhostActive)),
				s.NoShrink(true),
			).Children(func() {
				ui.Text(cancelLbl).Style(
					s.FontSize(float32(tok.TextBody)),
					s.TextColor(tok.TextMuted),
					s.SingleLine(true),
				)
			})

			ui.Text(opts.Title).Style(
				s.Grow(1),
				s.MinWidth(0),
				s.TextAlign(s.Center),
				s.FontSize(float32(tok.TextSection)),
				s.FontWeight(s.Bold),
				s.TextColor(tok.Text),
				s.SingleLine(true),
				s.Ellipsis("…"),
			)

			saveEnabled := func() bool { return !saveDisabled() }
			ui.ButtonBase().Label(saveLbl).Disabled(saveDisabled).OnClick(func() {
				if saveEnabled() && opts.OnSave != nil {
					opts.OnSave()
				}
			}).Style(
				motion.TactilePress(),
				s.MinHeight(44),
				s.Padding(0, float32(tok.Spacing8)),
				s.Radius(float32(tok.ControlRadius)),
				s.Align(s.Center),
				s.Justify(s.End),
				s.When(saveEnabled,
					s.Hover(s.Background(tok.GhostHover)),
					s.Pressed(s.Background(tok.GhostActive)),
				),
				s.Disabled(s.Opacity(0.45)),
				s.NoShrink(true),
			).Children(func() {
				ui.Text(saveLbl).Style(
					s.FontSize(float32(tok.TextBody)),
					s.FontWeight(s.Semibold),
					s.TextColor(func() s.Color {
						if saveDisabled() {
							return tok.TextDisabled
						}
						return tok.Accent
					}),
					s.SingleLine(true),
				)
			})
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(tok.HairlineDivider))
	})
	return bar
}

// MobileSheetOptions configures MobileSheet.
type MobileSheetOptions struct {
	Label             string
	MaxHeightFraction float32
	NoGrabber         bool
	Background        s.Color
}

// MobileSheet renders a bottom sheet anchored to the bottom of the screen with
// a pure-black tok.Scrim backdrop (never tok.Text.Alpha), SafeArea bottom padding,
// optional grabber pill, and motion.Sheet spring entrance.
func MobileSheet(tok tokens.Tokens, open *ui.Signal[bool], opts MobileSheetOptions, content func()) {
	if open == nil {
		return
	}
	maxFrac := opts.MaxHeightFraction
	if maxFrac <= 0 || maxFrac > 0.96 {
		maxFrac = 0.88
	}
	c := ui.Current()
	safe := c.SafeArea()

	sheetAnim := motion.Effective(motion.Sheet)
	sheetTransition := s.Of(
		ui.Animate(&ui.Transition{
			Animation:    sheetAnim,
			Pose:         true,
			Opacity:      true,
			ExitDuration: 180 * time.Millisecond,
			ExitEase:     ui.EaseOut,
		}),
		s.Enter(s.TranslatePercent(0, 100)),
		s.Exit(s.TranslatePercent(0, 100)),
	)
	if motion.ReducedMotionEnabled() {
		sheetTransition = motion.MobileOverlayFadeTransition()
	}

	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(
			motion.MobileOverlayFadeTransition(),
			s.Background(tok.Scrim),
			s.Justify(s.End),
			s.Align(s.Stretch),
			s.Padding(0),
		)

		panelBg := tok.Surface
		if opts.Background.IsSet() {
			panelBg = opts.Background
		}
		panel.Role(ui.RoleDialog).Style(
			sheetTransition,
			s.Width(s.Fill),
			s.MaxHeight(s.Percent(maxFrac*100)),
			s.Background(panelBg),
			s.Radius(float32(tok.DialogRadius), float32(tok.DialogRadius), 0, 0),
			TopLitBorder(tok, 1),
			s.Shadow(s.BoxShadow{Y: -4, Blur: 20, Color: tok.ShadowAmbient}),
			s.Overflow(s.Clip),
		)
		if opts.Label != "" {
			panel.Label(opts.Label)
		}

		if !opts.NoGrabber {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Padding(float32(tok.Spacing8), 0, float32(tok.Spacing4), 0),
				s.Justify(s.Center),
				s.NoShrink(true),
			).Children(func() {
				ui.Box().Style(
					s.Width(36),
					s.Height(4),
					s.Radius(float32(tok.PillRadius)),
					s.Background(tok.BorderStrong),
				)
			})
		}

		ui.Column().Style(
			s.Width(s.Fill),
			s.Grow(1),
			s.MinHeight(0),
			s.Dynamic(func() s.Attr {
				return s.Padding(0, 0, safe.Get().Bottom, 0)
			}),
		).Children(func() {
			if content != nil {
				content()
			}
		})
	})
}

// MobileListRow configures one full-bleed row inside MobileListGroup.
type MobileListRow struct {
	Label         string
	Title         string
	Subtitle      string
	Leading       func()
	Trailing      func()
	TrailingValue string
	Disclosure    bool
	Destructive   bool
	Disabled      bool
	OnClick       func()
}

// MobileListGroup renders full-bleed mobile rows separated by 1px tok.HairlineDivider
// lines (zero nested card borders) with >= 48dp touch targets.
func MobileListGroup(tok tokens.Tokens, header string, rows []MobileListRow) ui.Element {
	rowMinH := float32(tok.Spacing48)
	if rowMinH < mobileTouchMinHeight {
		rowMinH = mobileTouchMinHeight
	}

	return ui.Column().BaseStyle(
		s.Width(s.Fill),
		s.Gap(float32(tok.Spacing4)),
	).Children(func() {
		if header != "" {
			ui.Text(header).Style(
				s.Padding(float32(tok.Spacing8), float32(tok.Spacing16), float32(tok.Spacing4), float32(tok.Spacing16)),
				s.FontSize(float32(tok.TextMeta)),
				s.FontWeight(s.Semibold),
				s.TextColor(tok.TextMuted),
				s.SingleLine(true),
			)
		}

		ui.Column().Role(ui.RoleList).Style(
			s.Width(s.Fill),
			s.Background(tok.Surface),
		).Children(func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(tok.HairlineDivider))
			for i, row := range rows {
				row := row
				if i > 0 {
					ui.Row().Style(s.Width(s.Fill), s.Padding(0, 0, 0, float32(tok.Spacing16))).Children(func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(tok.HairlineDivider))
					})
				}

				btn := ui.ButtonBase().
					Role(ui.RoleListItem).
					Disabled(row.Disabled).
					Style(
						motion.TactileRowPress(),
						s.Width(s.Fill),
						s.MinHeight(rowMinH),
						s.Padding(float32(tok.Spacing12), float32(tok.Spacing16)),
						s.Justify(s.Start),
						s.Align(s.Center),
						s.Gap(float32(tok.Spacing12)),
						s.Background(tok.Surface),
						s.Disabled(s.Opacity(0.45)),
					)
				if !row.Disabled {
					btn.Style(
						s.Hover(s.Background(tok.GhostHover)),
						s.Pressed(s.Background(tok.GhostActive)),
					)
				}
				if row.Label != "" {
					btn.Label(row.Label)
				} else if row.Title != "" {
					btn.Label(row.Title)
				}
				if !row.Disabled && row.OnClick != nil {
					btn.OnClick(row.OnClick)
				}

				titleColor := tok.Text
				if row.Disabled {
					titleColor = tok.TextDisabled
				} else if row.Destructive {
					titleColor = tok.DangerText
				}

				btn.Children(func() {
					if row.Leading != nil {
						ui.Row().Style(s.NoShrink(true), s.Align(s.Center)).Children(row.Leading)
					}
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
						ui.Text(row.Title).Style(
							s.FontSize(float32(tok.TextBody)),
							s.TextColor(titleColor),
							s.SingleLine(true),
							s.Ellipsis("…"),
						)
						if row.Subtitle != "" {
							ui.Text(row.Subtitle).Style(
								s.FontSize(float32(tok.TextMeta)),
								s.TextColor(tok.TextMuted),
								s.SingleLine(true),
								s.Ellipsis("…"),
							)
						}
					})
					if row.TrailingValue != "" {
						ui.Text(row.TrailingValue).Style(
							s.FontSize(float32(tok.TextData)),
							s.TextColor(tok.TextMuted),
							s.FontFeatures("tnum"),
							s.SingleLine(true),
							s.NoShrink(true),
						)
					}
					if row.Trailing != nil {
						ui.Row().Style(s.NoShrink(true), s.Align(s.Center)).Children(row.Trailing)
					}
					if row.Disclosure {
						ui.Icon(lucide.ChevronRight()).Style(
							s.Width(float32(tok.IconSm)),
							s.Height(float32(tok.IconSm)),
							s.TextColor(tok.TextMuted),
							s.NoShrink(true),
						)
					}
				})
			}
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(tok.HairlineDivider))
		})
	})
}
