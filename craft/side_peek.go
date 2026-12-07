package craft

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/asterui/icons/lucide"
	"github.com/LLLin000/asterui/motion"
	"github.com/LLLin000/asterui/tokens"
)

// SidePeekOptions configures a Linear/Twenty-style right slide-over inspector drawer
// on desktop that adapts into an Obsidian-style full-screen SafeArea page on mobile (< 680dp).
type SidePeekOptions struct {
	Title            string
	Subtitle         string
	Icon             *ui.SVG
	Width            float32
	BackLabel        string
	MobileBreakpoint float32
	HeaderActions    func()
	Footer           func()
}

// SidePeek renders a right-hand detail drawer keeping the left workspace visible on desktop,
// and an Obsidian-style SafeArea-aware full-screen page on mobile viewports (< 680dp).
// Clicking the scrim or pressing Escape sets open to false.
func SidePeek(tok tokens.Tokens, open *ui.Signal[bool], opts SidePeekOptions, body func()) {
	if open == nil {
		return
	}
	c := ui.Current()
	bp := opts.MobileBreakpoint
	if bp <= 0 {
		bp = defaultMobileBreakpoint
	}
	backLbl := opts.BackLabel
	if backLbl == "" {
		backLbl = "返回"
	}

	ui.Show(open, func() {
		ui.Overlay(func() {
			ui.Shortcut(0, ui.KeyEscape, func() {
				open.Set(false)
			})

			ui.Show(func() bool { return isMobileViewport(c, bp) }, func() {
				renderMobileSidePeek(c, tok, open, backLbl, opts, body)
			}, func() {
				renderDesktopSidePeek(c, tok, open, opts, body)
			})
		})
	})
}

func renderDesktopSidePeek(c *ui.Context, tok tokens.Tokens, open *ui.Signal[bool], opts SidePeekOptions, body func()) {
	ui.Row().Style(
		s.Position(s.Absolute),
		s.Top(0), s.Right(0), s.Bottom(0), s.Left(0),
	).Children(func() {
		ui.ButtonBase().
			Label("关闭侧滑详情").
			OnClick(func() { open.Set(false) }).
			Style(
				motion.MobileOverlayFadeTransition(),
				s.Grow(1),
				s.Height(s.Fill),
				s.Background(tok.Scrim),
			)

		panel := ElevationModal(tok).Role(ui.RoleDialog).Label(opts.Title).Style(
			motion.ModalDialogTransition(),
			s.Dynamic(func() s.Attr {
				w := c.Size().Get().Width
				panelW := opts.Width
				if panelW <= 0 {
					panelW = float32(tok.Spacing48) * 10.8
				}
				if w > 0 && panelW > w*0.56 {
					panelW = max(320, w*0.56)
				}
				return s.Width(panelW)
			}),
			s.Height(s.Fill),
			s.Radius(float32(tok.DialogRadius), 0, 0, float32(tok.DialogRadius)),
			s.Overflow(s.Clip),
		)

		panel.Children(func() {
			// Header
			ui.Row().Style(
				s.Width(s.Fill),
				s.Padding(float32(tok.Spacing12), float32(tok.Spacing16)),
				s.Align(s.Center),
				s.Gap(float32(tok.Spacing8)),
			).Children(func() {
				if opts.Icon != nil {
					IconBox(tok, opts.Icon, tok.Accent)
				}
				ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Text(opts.Title).Style(
						s.FontSize(float32(tok.TextSection)),
						s.FontWeight(s.Bold),
						s.TextColor(tok.Text),
						s.SingleLine(true),
						s.Ellipsis("…"),
					)
					if opts.Subtitle != "" {
						ui.Text(opts.Subtitle).Style(
							s.FontSize(float32(tok.TextMeta)),
							s.TextColor(tok.TextMuted),
							s.SingleLine(true),
							s.Ellipsis("…"),
						)
					}
				})
				if opts.HeaderActions != nil {
					ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(float32(tok.Spacing4))).Children(opts.HeaderActions)
				}
				ui.ButtonBase().Label("关闭侧滑面板").OnClick(func() { open.Set(false) }).Style(
					motion.TactilePress(),
					s.Width(float32(tok.ButtonHeight)),
					s.Height(float32(tok.ButtonHeight)),
					s.Radius(float32(tok.ControlRadius)),
					s.Hover(s.Background(tok.GhostHover)),
					s.Pressed(s.Background(tok.GhostActive)),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.NoShrink(true),
				).Children(func() {
					ui.Icon(lucide.X()).Style(
						s.Width(float32(tok.IconMd)),
						s.Height(float32(tok.IconMd)),
						s.TextColor(tok.TextMuted),
					)
				})
			})

			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(tok.HairlineDivider))

			ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Column().Style(
					s.Width(s.Fill),
					s.Padding(float32(tok.Spacing16)),
					s.Gap(float32(tok.Spacing12)),
				).Children(func() {
					if body != nil {
						body()
					}
				})
			})

			if opts.Footer != nil {
				ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(tok.HairlineDivider))
				ui.Row().Style(
					s.Width(s.Fill),
					s.Padding(float32(tok.Spacing12), float32(tok.Spacing16)),
					s.Align(s.Center),
					s.Gap(float32(tok.Spacing8)),
				).Children(opts.Footer)
			}
		})
	})
}

func renderMobileSidePeek(c *ui.Context, tok tokens.Tokens, open *ui.Signal[bool], backLbl string, opts SidePeekOptions, body func()) {
	safe := c.SafeArea()
	ui.Column().Modal().Role(ui.RoleDialog).Label(opts.Title).Style(
		motion.MobilePagePushTransition(),
		s.Position(s.Absolute),
		s.Top(0), s.Right(0), s.Bottom(0), s.Left(0),
		s.Background(tok.Canvas),
	).Children(func() {
		// SafeArea-aware Top Bar
		ui.Row().Style(
			s.Width(s.Fill),
			s.Dynamic(func() s.Attr {
				sa := safe.Get()
				return s.Of(
					s.Padding(float32(tok.Spacing8)+sa.Top, float32(tok.Spacing16)+sa.Right, float32(tok.Spacing8), float32(tok.Spacing16)+sa.Left),
					s.MinHeight(float32(tok.Spacing48)+sa.Top),
				)
			}),
			s.Align(s.Center),
			s.Gap(float32(tok.Spacing8)),
			s.Background(tok.Surface),
		).Children(func() {
			ui.ButtonBase().Label(backLbl).OnClick(func() { open.Set(false) }).Style(
				motion.TactilePress(),
				s.MinHeight(44),
				s.Padding(0, float32(tok.Spacing8)),
				s.Radius(float32(tok.ControlRadius)),
				s.Hover(s.Background(tok.GhostHover)),
				s.Pressed(s.Background(tok.GhostActive)),
				s.Align(s.Center),
				s.Gap(float32(tok.Spacing4)),
				s.NoShrink(true),
			).Children(func() {
				ui.Icon(lucide.ChevronLeft()).Style(
					s.Width(float32(tok.IconMd)),
					s.Height(float32(tok.IconMd)),
					s.TextColor(tok.Accent),
				)
				ui.Text(backLbl).Style(
					s.FontSize(float32(tok.TextBody)),
					s.TextColor(tok.Accent),
					s.SingleLine(true),
				)
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text(opts.Title).Style(
					s.FontSize(float32(tok.TextSection)),
					s.FontWeight(s.Bold),
					s.TextColor(tok.Text),
					s.SingleLine(true),
					s.Ellipsis("…"),
				)
				if opts.Subtitle != "" {
					ui.Text(opts.Subtitle).Style(
						s.FontSize(float32(tok.TextMeta)),
						s.TextColor(tok.TextMuted),
						s.SingleLine(true),
						s.Ellipsis("…"),
					)
				}
			})
			if opts.HeaderActions != nil {
				ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(float32(tok.Spacing4))).Children(opts.HeaderActions)
			}
		})

		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(tok.HairlineDivider))

		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.Basis(0), s.MinHeight(0), s.Overflow(s.Clip)).Children(func() {
			ui.Column().Style(
				s.Width(s.Fill),
				s.Dynamic(func() s.Attr {
					sa := safe.Get()
					return s.Padding(float32(tok.Spacing16), float32(tok.Spacing16)+sa.Right, float32(tok.Spacing24)+sa.Bottom, float32(tok.Spacing16)+sa.Left)
				}),
				s.Gap(float32(tok.Spacing12)),
			).Children(func() {
				if body != nil {
					body()
				}
			})
		})

		if opts.Footer != nil {
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(tok.HairlineDivider))
			ui.Row().Style(
				s.Width(s.Fill),
				s.Wrap(true),
				s.Dynamic(func() s.Attr {
					sa := safe.Get()
					return s.Padding(float32(tok.Spacing12), float32(tok.Spacing16)+sa.Right, float32(tok.Spacing12)+sa.Bottom, float32(tok.Spacing16)+sa.Left)
				}),
				s.Align(s.Center),
				s.Gap(float32(tok.Spacing8)),
				s.Background(tok.Surface),
			).Children(opts.Footer)
		}
	})
}
