package agent

import (
	"strings"

	"github.com/LLLin000/AsterUI/components"
	"github.com/LLLin000/AsterUI/icons/lucide"
	"github.com/LLLin000/AsterUI/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ComposerOptions configures the agent prompt composer and telemetry footer.
type ComposerOptions struct {
	Input       *ui.Signal[string]
	Streaming   *ui.Signal[bool]
	Effort      *ui.Signal[EffortLevel]
	Usage       *ui.Signal[UsageSnapshot]
	UsageMode   PerformanceUsageMode
	Placeholder string
	OnSend      func(string)
	OnSteer     func(string)
	OnStop      func()
}

// EffortPicker renders a stepped reasoning effort selector (Off / Low / Medium / High).
func EffortPicker(tok tokens.Tokens, effort *ui.Signal[EffortLevel]) ui.Element {
	levels := EffortLevels()
	labels := make([]string, len(levels))
	for i, lv := range levels {
		labels[i] = lv.Label()
	}
	idx := ui.NewSignal(effortIndex(effort.Peek()))
	ui.Effect(func() {
		i := idx.Get()
		if i >= 0 && i < len(levels) {
			effort.Set(levels[i])
		}
	})
	return ui.Row().Style(
		s.Align(s.Center),
		s.Gap(float32(tok.Spacing8)),
	).Children(func() {
		ui.Text("Reasoning").Style(
			s.FontSize(float32(tok.TextMeta)),
			s.TextColor(tok.TextMuted),
			s.SingleLine(true),
		)
		components.Segmented(idx, labels...)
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

// Composer renders the input box, reasoning effort control, Send/Steer/Stop
// actions, and footer UsageBar.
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
		s.Radius(float32(tok.PanelRadius)),
		s.Padding(float32(tok.Spacing12)),
		s.Gap(float32(tok.Spacing8)),
	).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Align(s.Center),
			s.Gap(float32(tok.Spacing8)),
		).Children(func() {
			in := components.TextBox(opts.Input, components.TextBoxOptions{
				Placeholder: ph,
			})
			in.OnSubmit(send)
			in.Style(s.Grow(1))

			ui.Show(opts.Streaming, func() {
				ui.Row().Style(s.Gap(float32(tok.Spacing8))).Children(func() {
					if opts.OnSteer != nil {
						components.ButtonWith("Steer", components.ButtonOptions{
							Variant: components.ButtonOutline,
						}).OnClick(send).Disabled(func() bool {
							return strings.TrimSpace(opts.Input.Get()) == ""
						})
					}
					components.ButtonWith("Stop", components.ButtonOptions{
						Variant:     components.ButtonDanger,
						LeadingIcon: lucide.Square(),
					}).OnClick(func() {
						if opts.OnStop != nil {
							opts.OnStop()
						}
					})
				})
			}, func() {
				components.ButtonWith("Send", components.ButtonOptions{
					Variant:     components.ButtonPrimary,
					LeadingIcon: lucide.Send(),
				}).OnClick(send).Disabled(func() bool {
					return strings.TrimSpace(opts.Input.Get()) == ""
				})
			})
		})

		ui.Row().Style(
			s.Width(s.Fill),
			s.Wrap(true),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.Gap(float32(tok.Spacing8)),
		).Children(func() {
			if opts.Effort != nil {
				EffortPicker(tok, opts.Effort)
			}
			if opts.Usage != nil {
				UsageBar(tok, opts.Usage, opts.UsageMode)
			}
		})
	})
}
