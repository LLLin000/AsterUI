package craft

import (
	"time"

	"github.com/LLLin000/AsterUI/icons/lucide"
	"github.com/LLLin000/AsterUI/motion"
	"github.com/LLLin000/AsterUI/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CopyMorphButton renders a calm tactile copy button whose icon and label morph
// smoothly into a spring-animated success checkmark ("已复制") upon click, then
// reverts automatically after 1.6s. Pass a caller-pooled bool signal so state
// survives parent re-renders cleanly.
func CopyMorphButton(
	tok tokens.Tokens,
	key string,
	copied *ui.Signal[bool],
	label string,
	copiedLabel string,
	onCopy func(),
) ui.Element {
	if label == "" {
		label = "复制"
	}
	if copiedLabel == "" {
		copiedLabel = "已复制"
	}
	if copied == nil {
		copied = ui.NewSignal(false)
	}
	c := ui.Current()
	var cancelReset func()
	ui.OnCleanup(func() {
		if cancelReset != nil {
			cancelReset()
			cancelReset = nil
		}
	})
	btn := ui.ButtonBase().Key(key).Label(func() string {
		if copied.Get() {
			return copiedLabel
		}
		return label
	}).Style(
		s.Padding(float32(tok.Spacing4), float32(tok.Spacing12)),
		s.Radius(float32(tok.ControlRadius)),
		s.Dynamic(func() s.Attr {
			if copied.Get() {
				return s.Of(
					s.Background(tok.Success.Alpha(0.12)),
					s.Hover(s.Background(tok.Success.Alpha(0.16))),
				)
			}
			return s.Of(
				s.Background(tok.Elevated),
				s.Hover(s.Background(tok.SelectedRow)),
			)
		}),
		s.BorderWidth(0),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Cursor(s.CursorPointer),
		ui.Animate(&ui.Transition{
			Animation: motion.Effective(motion.Micro),
			Colors:    true,
			Pose:      true,
		}),
		motion.TactilePress(),
	)
	btn.Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(float32(tok.Spacing4))).Children(func() {
			ui.Show(copied.Get, func() {
				ui.Icon(lucide.Check()).Style(
					s.Width(float32(tok.IconSm)),
					s.Height(float32(tok.IconSm)),
					s.TextColor(tok.SuccessText),
					s.Enter(s.Scale(0.45), s.Opacity(0)),
					ui.Animate(&ui.Transition{Animation: motion.Effective(motion.CheckmarkSpring), Pose: true, Opacity: true}),
				)
				ui.Text(copiedLabel).Style(
					s.FontSize(float32(tok.TextMeta)),
					s.FontWeight(s.Semibold),
					s.TextColor(tok.SuccessText),
					s.SingleLine(true),
				)
			})
			ui.Show(func() bool { return !copied.Get() }, func() {
				ui.Icon(lucide.Copy()).Style(
					s.Width(float32(tok.IconSm)),
					s.Height(float32(tok.IconSm)),
					s.TextColor(tok.TextMuted),
				)
				ui.Text(label).Style(
					s.FontSize(float32(tok.TextMeta)),
					s.FontWeight(s.Medium),
					s.TextColor(tok.TextMuted),
					s.SingleLine(true),
				)
			})
		})
	})
	btn.OnClick(func() {
		if onCopy != nil {
			onCopy()
		}
		copied.Set(true)
		if cancelReset != nil {
			cancelReset()
			cancelReset = nil
		}
		if c != nil {
			cancelReset = c.After(1600*time.Millisecond, func() {
				cancelReset = nil
				copied.Set(false)
			})
		}
	})
	return btn
}

// CheckableChecklistRow renders an iOS Things 3 / Reminders-inspired check row
// designed to sit inside a single inset-grouped card (separated by HairlineDivider,
// zero per-row borders). Clicking toggles or confirms with a spring-animated check
// ring and calm title dimming.
func CheckableChecklistRow(
	tok tokens.Tokens,
	key string,
	title string,
	subtitle string,
	meta string,
	done bool,
	disabled bool,
	onToggle func(),
) ui.Element {
	titleColor := tok.Text
	if done {
		titleColor = tok.TextMuted
	}
	ringSize := float32(tok.Spacing20)
	row := ui.ButtonBase().Key(key).Label(title).Disabled(disabled).Style(
		s.Width(s.Fill),
		s.MinHeight(float32(tok.RowHeight)+float32(tok.Spacing8)),
		s.Padding(float32(tok.Spacing8), float32(tok.Spacing12)),
		s.Background(s.Transparent),
		s.BorderWidth(0),
		s.Justify(s.Start),
		s.Align(s.Center),
		s.Cursor(s.CursorPointer),
		s.When(!disabled, s.Hover(s.Background(tok.GhostHover))),
		motion.TactileRowPress(),
	)
	row.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(float32(tok.Spacing12))).Children(func() {
			// Animated check circle (Cobalt/Success filled when done, crisp hairline ring when pending)
			ringAttrs := []s.Attr{
				s.Width(ringSize),
				s.Height(ringSize),
				s.Radius(float32(tok.PillRadius)),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.NoShrink(true),
				ui.Animate(&ui.Transition{
					Animation: motion.Effective(motion.CheckmarkSpring),
					Colors:    true,
					Pose:      true,
				}),
			}
			if done {
				ringAttrs = append(ringAttrs,
					s.Background(tok.Success),
					s.BorderWidth(0),
				)
			} else {
				ringAttrs = append(ringAttrs,
					s.Background(s.Transparent),
					s.BorderWidth(1.5),
					s.BorderColor(tok.BorderStrong),
				)
			}
			ui.Box().Style(ringAttrs...).Children(func() {
				ui.Show(func() bool { return done }, func() {
					ui.Icon(lucide.Check()).Style(
						s.Width(float32(tok.IconSm)-4),
						s.Height(float32(tok.IconSm)-4),
						s.TextColor(tok.Surface),
						s.Enter(s.Scale(0.35), s.Opacity(0)),
						ui.Animate(&ui.Transition{
							Animation: motion.Effective(motion.CheckmarkSpring),
							Pose:      true,
							Opacity:   true,
						}),
					)
				})
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(float32(tok.Spacing4))).Children(func() {
				ui.Text(title).Style(
					s.FontSize(float32(tok.TextData)),
					s.FontWeight(s.Medium),
					s.TextColor(titleColor),
					s.SingleLine(true),
					s.Ellipsis("…"),
				)
				if subtitle != "" {
					ui.Text(subtitle).Style(
						s.FontSize(float32(tok.TextMeta)),
						s.TextColor(tok.TextMuted),
						s.SingleLine(true),
						s.Ellipsis("…"),
					)
				}
			})
			if meta != "" {
				metaFg := tok.TextMuted
				metaBg := tok.Elevated
				if done {
					metaFg = tok.SuccessText
					metaBg = tok.Success.Alpha(0.12)
				}
				ui.Row().Style(
					s.Padding(float32(tok.Spacing4), float32(tok.Spacing8)),
					s.Radius(float32(tok.PillRadius)),
					s.Background(metaBg),
					s.NoShrink(true),
				).Children(func() {
					ui.Text(meta).Style(
						s.FontSize(float32(tok.TextMeta)),
						s.FontWeight(s.Medium),
						s.FontFeatures("tnum"),
						s.TextColor(metaFg),
						s.SingleLine(true),
					)
				})
			}
		})
	})
	if onToggle != nil && !disabled {
		row.OnClick(onToggle)
	}
	return row
}
