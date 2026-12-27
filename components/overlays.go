package components

import (
	"github.com/LLLin000/AsterUI/icons/lucide"
	"github.com/LLLin000/AsterUI/motion"
	"github.com/LLLin000/AsterUI/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DialogOptions configures DialogWith.
type DialogOptions struct {
	Title     string
	Subtitle  string
	MaxWidth  float32
	ShowClose bool
	Footer    func()
}

// Dialog displays a modal dialog backed by ui.DialogBase while open is true.
func Dialog(open *ui.Signal[bool], fn func(panel ui.Element)) {
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(
			motion.MobileOverlayFadeTransition(),
			themeStyle(func(tok tokens.Tokens) s.Attr {
				return s.Of(
					s.Background(tok.Scrim),
					s.Padding(float32(tok.Spacing24)),
				)
			}),
		)
		panel.Style(
			motion.ModalDialogTransition(),
			themeStyle(func(tok tokens.Tokens) s.Attr {
				borderAttr := s.Of(s.BorderWidth(1), s.BorderColor(tok.BorderStrong))
				shadow := s.Shadow(s.BoxShadow{Y: 16, Blur: 44, Color: tok.ShadowColor})
				if tok.Dark {
					borderAttr = tokens.TopLitBorder(tok, 1)
					shadow = s.Shadow(s.BoxShadow{Y: 18, Blur: 48, Color: tok.ShadowColor})
				}
				return s.Of(
					s.Background(tok.Surface),
					borderAttr,
					s.Radius(float32(tok.DialogRadius)),
					s.Padding(float32(tok.Spacing20)),
					s.Gap(float32(tok.Spacing16)),
					s.MinWidth(320),
					s.MaxWidth(s.Percent(92)),
					shadow,
				)
			}),
		)
		if fn != nil {
			fn(panel)
		}
	})
}

// DialogWith displays a structured modal dialog with optional header, close button, and footer.
func DialogWith(open *ui.Signal[bool], opts DialogOptions, content func()) {
	Dialog(open, func(panel ui.Element) {
		maxW := opts.MaxWidth
		if maxW <= 0 {
			maxW = 520
		}
		panel.Style(s.MaxWidth(maxW))
		if opts.Title != "" {
			panel.Label(opts.Title)
			ui.Row().Style(
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				themeStyle(func(tok tokens.Tokens) s.Attr {
					return s.Gap(float32(tok.Spacing12))
				}),
			).Children(func() {
				ui.Column().Style(s.Gap(2), s.Grow(1)).Children(func() {
					ui.Text(opts.Title).Style(themeStyle(func(tok tokens.Tokens) s.Attr {
						return s.Of(
							s.FontSize(float32(tok.TextSection)),
							s.FontWeight(s.Semibold),
							s.TextColor(tok.Text),
						)
					}))
					if opts.Subtitle != "" {
						ui.Text(opts.Subtitle).Style(themeStyle(func(tok tokens.Tokens) s.Attr {
							return s.Of(
								s.FontSize(float32(tok.TextData)),
								s.TextColor(tok.TextMuted),
							)
						}))
					}
				})
				if opts.ShowClose {
					IconButton(lucide.X(), "关闭", ButtonGhost).OnClick(func() { open.Set(false) })
				}
			})
		}
		if content != nil {
			content()
		}
		if opts.Footer != nil {
			ui.Row().Style(
				s.Justify(s.End),
				s.Align(s.Center),
				themeStyle(func(tok tokens.Tokens) s.Attr {
					return s.Gap(float32(tok.Spacing8))
				}),
			).Children(opts.Footer)
		}
	})
}

// AlertButton re-exports ui.AlertButton for AlertDialog.
type AlertButton = ui.AlertButton

// AlertDialog displays a modal confirmation alert using MyGo's native AlertDialog.
func AlertDialog[T, M ui.StringValue](open *ui.Signal[bool], title T, message M, buttons ...AlertButton) {
	ui.AlertDialog(open, title, message, buttons...)
}

// Popover shows an anchored popover panel while open is true, backed by ui.PopoverBase.
func Popover(anchor ui.Element, open *ui.Signal[bool], fn func(panel ui.Element), place ...ui.Placement) {
	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		panel.Style(
			motion.AnchoredPopoverTransition(),
			themeStyle(func(tok tokens.Tokens) s.Attr {
				borderAttr := s.Of(s.BorderWidth(1), s.BorderColor(tok.Border))
				shadow := s.Shadow(
					s.BoxShadow{Y: 2, Blur: 6, Color: tok.ShadowAmbient},
					s.BoxShadow{Y: 8, Blur: 26, Color: tok.ShadowAmbient},
				)
				if tok.Dark {
					borderAttr = tokens.TopLitBorder(tok, 1)
					shadow = s.Shadow(s.BoxShadow{Y: 10, Blur: 30, Color: tok.ShadowColor})
				}
				return s.Of(
					s.Background(tok.Surface),
					borderAttr,
					s.Radius(float32(tok.DialogRadius)),
					s.Padding(float32(tok.Spacing12)),
					s.Gap(float32(tok.Spacing8)),
					shadow,
				)
			}),
		)
		if fn != nil {
			fn(panel)
		}
	}, place...)
}

// Tooltip attaches an AsterUI-styled tooltip to anchor and returns anchor for chaining.
func Tooltip[V ui.StringValue](anchor ui.Element, text V, shortcut ...string) ui.Element {
	sc := ""
	if len(shortcut) > 0 {
		sc = shortcut[0]
	}
	ui.TooltipBase(anchor, text, func(tip ui.Element) {
		tip.Style(
			motion.TooltipTransition(),
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			themeStyle(func(tok tokens.Tokens) s.Attr {
				return s.Of(
					s.Gap(float32(tok.Spacing8)),
					s.Padding(float32(tok.Spacing4), float32(tok.Spacing8)),
					s.Radius(float32(tok.ControlRadius)),
					s.Background(tok.Text),
					s.TextColor(tok.Canvas),
					s.Shadow(s.BoxShadow{Y: 4, Blur: 12, Color: tok.ShadowAmbient}),
				)
			}),
		)
		ui.Text(text).Style(themeStyle(func(tok tokens.Tokens) s.Attr {
			return s.Of(
				s.FontSize(float32(tok.TextMeta)),
				s.TextColor(tok.Canvas),
			)
		}))
		if sc != "" {
			ui.Text(sc).Style(themeStyle(func(tok tokens.Tokens) s.Attr {
				return s.Of(
					s.FontSize(float32(tok.TextMeta)),
					s.TextColor(tok.Canvas.Alpha(0.72)),
				)
			}))
		}
	})
	return anchor
}

// Toasts installs AsterUI's unified top-right Obsidian-style floating notice viewport.
// Notices adapt across light, dark, and OLED darkroom themes using tokens only;
// clicking anywhere on a notice dismisses it.
// Trigger non-blocking toasts via PushToast, ToastMessage, or ui.Current().AddToast.
func Toasts() {
	ToastsWithRightInset(0)
}

// ToastsWithRightInset installs AsterUI's floating notice viewport shifted left
// by extraRight pixels on desktop (e.g. when a right-side inspector or chat drawer is open).
func ToastsWithRightInset(extraRight float32) {
	c := ui.Current()
	ui.ToastViewportBase(func(v ui.Element) {
		v.Style(
			s.Position(s.Absolute),
			themeStyle(func(tok tokens.Tokens) s.Attr {
				right := float32(tok.Spacing16)
				if c != nil && c.Size().Get().Width >= 680 {
					right = float32(tok.Spacing48) + float32(tok.Spacing8)
					if extraRight > 0 {
						right += extraRight
					}
				}
				return s.Of(
					s.Top(float32(tok.Spacing48)+float32(tok.Spacing8)),
					s.Right(right),
					s.Gap(float32(tok.Spacing8)),
					s.Align(s.End),
					ui.Animate(&ui.Transition{
						Position:  true,
						Opacity:   true,
						Animation: motion.Effective(motion.PopSpring(3, 14)),
					}),
				)
			}),
		)
	}, func(t ui.ToastParts) {
		t.Root.OnClick(t.Dismiss).Style(
			motion.FloatingBarTransition(),
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.Cursor(s.CursorPointer),
			themeStyle(func(tok tokens.Tokens) s.Attr {
				bg := tok.Surface.Alpha(0.96)
				borderCol := tok.Line1
				hoverBorder := tok.Line2
				shadowAttr := s.Shadow(s.BoxShadow{Y: 4, Blur: 16, Color: tok.ShadowColor})
				if tok.Dark {
					bg = tok.Elevated
					borderCol = tok.Line2
					hoverBorder = tok.Line3
					shadowAttr = s.Shadow(
						s.BoxShadow{Y: 1, Color: tok.SpecularRimTop, Inset: true},
						s.BoxShadow{Y: 4, Blur: 16, Color: tok.ShadowColor},
					)
				}
				return s.Of(
					s.Gap(float32(tok.Spacing8)),
					s.Padding(float32(tok.Spacing8), float32(tok.Spacing12)),
					s.Radius(float32(tok.ControlRadius)),
					s.Background(bg),
					s.BorderWidth(1),
					s.BorderColor(borderCol),
					s.Hover(s.BorderColor(hoverBorder)),
					s.MinWidth(160),
					s.MaxWidth(340),
					shadowAttr,
				)
			}),
		)

		// Minimal 5px semantic status dot (Obsidian Notice style — no heavy SVG icons).
		ui.Box().Style(
			s.Width(5),
			s.Height(5),
			s.NoShrink(true),
			themeStyle(func(tok tokens.Tokens) s.Attr {
				var dotCol s.Color
				switch t.Type {
				case "error":
					dotCol = tok.Danger.Alpha(0.85)
				case "warning":
					dotCol = tok.Warning.Alpha(0.85)
				case "success":
					dotCol = tok.Success.Alpha(0.85)
				default:
					dotCol = tok.TextPlaceholder
				}
				return s.Of(
					s.Radius(float32(tok.PillRadius)),
					s.Background(dotCol),
				)
			}),
		)

		ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(t.Title).Style(themeStyle(func(tok tokens.Tokens) s.Attr {
				return s.Of(
					s.FontSize(float32(tok.TextData)),
					s.FontWeight(s.Medium),
					s.TextColor(tok.Text),
				)
			}))
			if t.Description != "" {
				ui.Text(t.Description).Style(themeStyle(func(tok tokens.Tokens) s.Attr {
					return s.Of(
						s.FontSize(float32(tok.TextMeta)),
						s.TextColor(tok.TextMuted),
					)
				}))
			}
		})

		if t.Action != "" {
			t.ActionButton().Label(t.Action).Style(
				motion.TactilePress(),
				themeStyle(func(tok tokens.Tokens) s.Attr {
					return s.Of(
						s.Padding(float32(tok.Spacing4), float32(tok.Spacing8)),
						s.Radius(float32(tok.ControlRadius)),
						s.FontSize(float32(tok.TextMeta)),
						s.FontWeight(s.Semibold),
						s.TextColor(tok.Text),
						s.Cursor(s.CursorPointer),
						s.Hover(s.Background(tok.GhostHover)),
					)
				}),
			).Children(func() {
				ui.Text(t.Action)
			})
		}
	})
}

// PushToast posts a structured Toast to the current window context.
func PushToast(t ui.Toast) string {
	if c := ui.Current(); c != nil {
		return c.AddToast(t)
	}
	return ""
}

// ToastMessage posts a short informational toast message to the current window context.
func ToastMessage(message string) {
	if c := ui.Current(); c != nil {
		c.Toast(message)
	}
}
