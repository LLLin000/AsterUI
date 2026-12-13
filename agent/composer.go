package agent

import (
	"strings"

	"github.com/LLLin000/AsterUI/components"
	"github.com/LLLin000/AsterUI/icons/lucide"
	"github.com/LLLin000/AsterUI/motion"
	"github.com/LLLin000/AsterUI/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ComposerOptions configures the floating elevated prompt capsule and footer telemetry.
type ComposerOptions struct {
	Input       *ui.Signal[string]
	Streaming   *ui.Signal[bool]
	Effort      *ui.Signal[EffortLevel]
	Usage       *ui.Signal[UsageSnapshot]
	UsageMode   PerformanceUsageMode
	ModelLabel  string
	Placeholder string
	OnSend      func(string)
	OnSteer     func(string)
	OnStop      func()
}

// EffortPicker renders a compact clickable pill that cycles reasoning effort
// (Off -> Low -> Medium -> High) cleanly on both desktop and 402x874 mobile.
func EffortPicker(tok tokens.Tokens, effort *ui.Signal[EffortLevel]) ui.Element {
	if effort == nil {
		return ui.Box()
	}
	levels := EffortLevels()
	return ui.ButtonBase().
		Label("Cycle reasoning effort").
		Style(
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.Gap(float32(tok.Spacing4)),
			s.Padding(float32(tok.Spacing4), float32(tok.Spacing12)),
			s.Radius(float32(tok.PillRadius)),
			s.Background(tok.ElementBg),
			s.Hover(s.Background(tok.ElementHover)),
			s.Cursor(s.CursorPointer),
			s.NoShrink(true),
			motion.TactilePress(),
		).
		Children(func() {
			col := tok.Accent
			if effort.Get() == EffortOff {
				col = tok.TextMuted
			}
			components.IconBoxSized(lucide.Sparkles(), tok.IconSm, col)
			ui.Text(func() string {
				return effort.Get().Label()
			}).Style(
				s.FontSize(float32(tok.TextMeta)),
				s.FontWeight(s.Medium),
				s.TextColor(tok.Text),
				s.SingleLine(true),
			)
		}).
		OnClick(func() {
			cur := effort.Peek()
			next := (effortIndex(cur) + 1) % len(levels)
			effort.Set(levels[next])
		})
}

func effortIndex(lv EffortLevel) int {
	for i, cand := range EffortLevels() {
		if cand == lv {
			return i
		}
	}
	return 2 // default Medium
}

// UsageBar renders token count, KV prompt-cache hit ratio, and budget warning badge.
func UsageBar(tok tokens.Tokens, usage *ui.Signal[UsageSnapshot], mode PerformanceUsageMode) ui.Element {
	return ui.Row().Style(
		s.Align(s.Center),
		s.Gap(float32(tok.Spacing8)),
	).Children(func() {
		ui.Text(func() string {
			return usage.Get().SummaryLine(mode)
		}).Style(
			s.FontSize(float32(tok.TextMeta)),
			s.TextColor(tok.TextMuted),
			s.SingleLine(true),
		)
		warn := ui.NewMemo(func() bool { return usage.Get().BudgetWarning })
		ui.Show(warn, func() {
			components.Badge("Budget ≥80%", components.BadgeWarning)
		})
	})
}

// Composer renders a floating elevated capsule (borderless transparent input,
// compact Effort pill + Model badge on left, Usage + circular Send/Stop on right).
func Composer(tok tokens.Tokens, opts ComposerOptions) ui.Element {
	ph := opts.Placeholder
	if ph == "" {
		ph = "Ask about experimental design, protocols, or dilutions..."
	}
	send := func() {
		txt := strings.TrimSpace(opts.Input.Peek())
		if txt == "" {
			return
		}
		if opts.Streaming != nil && opts.Streaming.Peek() {
			if opts.OnSteer != nil {
				opts.OnSteer(txt)
				opts.Input.Set("")
			}
			return
		}
		if opts.OnSend != nil {
			opts.OnSend(txt)
		}
		opts.Input.Set("")
	}

	return ui.Column().Style(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Background(tok.Surface),
		s.BorderWidth(1),
		s.BorderColor(tok.BorderSubtle),
		s.Radius(20),
		s.Padding(float32(tok.Spacing8), float32(tok.Spacing12)),
		s.Gap(float32(tok.Spacing8)),
		s.Shadow(
			s.BoxShadow{Y: 2, Blur: 8, Color: s.RGBA(15, 23, 42, 0.04)},
			s.BoxShadow{Y: 8, Blur: 24, Color: s.RGBA(15, 23, 42, 0.06)},
		),
	).Children(func() {
		in := ui.TextInput(opts.Input).
			Placeholder(ph).
			OnSubmit(send)
		in.Style(
			s.Width(s.Fill),
			s.MinHeight(36),
			s.Padding(float32(tok.Spacing4), float32(tok.Spacing4)),
			s.Background(s.Transparent),
			s.BorderWidth(0),
			s.FontSize(float32(tok.TextBody)),
			s.TextColor(tok.Text),
			s.PlaceholderColor(tok.TextPlaceholder),
		)

		ui.Row().Style(
			s.Width(s.Fill),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.Gap(float32(tok.Spacing8)),
		).Children(func() {
			ui.Row().Style(
				s.Align(s.Center),
				s.Gap(float32(tok.Spacing8)),
			).Children(func() {
				if opts.Effort != nil {
					EffortPicker(tok, opts.Effort)
				}
				if strings.TrimSpace(opts.ModelLabel) != "" {
					ui.Text(opts.ModelLabel).Style(
						s.FontSize(float32(tok.TextMeta)),
						s.TextColor(tok.TextPlaceholder),
						s.SingleLine(true),
					)
				}
			})

			ui.Row().Style(
				s.Align(s.Center),
				s.Gap(float32(tok.Spacing8)),
			).Children(func() {
				if opts.Usage != nil {
					UsageBar(tok, opts.Usage, opts.UsageMode)
				}
				ui.Show(opts.Streaming, func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(float32(tok.Spacing8))).Children(func() {
						if opts.OnSteer != nil {
							components.ButtonWith("Steer", components.ButtonOptions{
								Variant: components.ButtonOutline,
							}).OnClick(send).Disabled(func() bool {
								return strings.TrimSpace(opts.Input.Get()) == ""
							})
						}
						circleActionBtn(tok, lucide.Square(), "Stop generation", tok.Danger, s.Hex("#ffffff"), func() bool { return false }, func() {
							if opts.OnStop != nil {
								opts.OnStop()
							}
						})
					})
				}, func() {
					circleActionBtn(tok, lucide.ArrowUp(), "Send message", tok.Accent, tok.AccentText, func() bool {
						return strings.TrimSpace(opts.Input.Get()) == ""
					}, send)
				})
			})
		})
	})
}

func circleActionBtn(tok tokens.Tokens, icon *ui.SVG, label string, bg, fg s.Color, disabled func() bool, onClick func()) {
	btn := ui.ButtonBase().
		Label(label).
		Disabled(disabled).
		Style(
			s.Width(32),
			s.Height(32),
			s.Radius(float32(tok.PillRadius)),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Background(bg),
			s.Disabled(s.Background(tok.ElementDisabled)),
			s.Cursor(s.CursorPointer),
			s.NoShrink(true),
			motion.TactilePress(),
		).
		Children(func() {
			col := fg
			if disabled() {
				col = tok.TextDisabled
			}
			components.IconBoxSized(icon, tok.IconSm, col)
		})
	if onClick != nil {
		btn.OnClick(onClick)
	}
}
