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
	Input              *ui.Signal[string]
	Streaming          *ui.Signal[bool]
	Effort             *ui.Signal[EffortLevel]
	Usage              *ui.Signal[UsageSnapshot]
	UsageMode          PerformanceUsageMode
	ModelLabel         string
	Models             []ModelOption
	SelectedModel      *ui.Signal[string]
	ModelPickerOpen    *ui.Signal[bool]
	OnSelectModel      func(modelID string)
	Attachments        *ui.Signal[[]AttachmentChip]
	OnAttach           func()
	OnRemoveAttachment func(id string)
	Placeholder        string
	OnSend             func(string)
	OnSteer            func(string)
	OnStop             func()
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
			ui.DynamicOn(func() bool {
				return effort.Get() == EffortOff
			}, func(isOff bool) {
				col := tok.Accent
				if isOff {
					col = tok.TextMuted
				}
				components.IconBoxSized(lucide.Sparkles(), tok.IconSm, col)
			})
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
		s.Shrink(1),
		s.MinWidth(0),
	).Children(func() {
		ui.Text(func() string {
			return usage.Get().SummaryLine(mode)
		}).Style(
			s.FontSize(float32(tok.TextMeta)),
			s.TextColor(tok.TextMuted),
			s.SingleLine(true),
			s.Ellipsis("…"),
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
	hasPayload := func() bool {
		if strings.TrimSpace(opts.Input.Get()) != "" {
			return true
		}
		return opts.Attachments != nil && len(opts.Attachments.Get()) > 0
	}
	send := func() {
		txt := strings.TrimSpace(opts.Input.Peek())
		hasAtts := opts.Attachments != nil && len(opts.Attachments.Peek()) > 0
		if txt == "" && !hasAtts {
			return
		}
		if opts.Streaming != nil && opts.Streaming.Peek() {
			if opts.OnSteer != nil && txt != "" {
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
		tokens.TopLitBorder(tok, 1),
		s.Radius(float32(tok.DialogRadius)),
		s.Padding(float32(tok.Spacing8), float32(tok.Spacing12)),
		s.Gap(float32(tok.Spacing8)),
		s.Shadow(
			s.BoxShadow{Y: 2, Blur: 8, Color: tok.ShadowAmbient},
			s.BoxShadow{Y: 8, Blur: 24, Color: tok.ShadowColor},
		),
	).Children(func() {
		if opts.ModelPickerOpen != nil && len(opts.Models) > 0 {
			ui.Show(opts.ModelPickerOpen, func() {
				renderModelPickerStrip(tok, opts)
			})
		}
		if opts.Attachments != nil {
			ui.Show(func() bool { return len(opts.Attachments.Get()) > 0 }, func() {
				renderAttachmentStrip(tok, opts)
			})
		}

		in := ui.TextArea(opts.Input).
			Lines(1, 6).
			Placeholder(ph).
			OnSubmit(send).
			OnTextKey(func(k ui.TextKey) bool {
				if k.Key == ui.KeyEnter && k.Mods == 0 {
					send()
					return true
				}
				return false
			})
		in.Style(
			s.Width(s.Fill),
			s.MinHeight(float32(tok.InputHeight)),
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
				s.Gap(float32(tok.Spacing4)),
				s.Shrink(0),
			).Children(func() {
				if opts.OnAttach != nil {
					components.IconButton(lucide.Paperclip(), "Attach file or image", components.ButtonGhost).OnClick(opts.OnAttach)
				}
				if opts.Effort != nil {
					EffortPicker(tok, opts.Effort)
				}
				renderModelSwitcher(tok, opts)
			})

			ui.Row().Style(
				s.Align(s.Center),
				s.Justify(s.End),
				s.Gap(float32(tok.Spacing8)),
				s.Grow(1),
				s.MinWidth(0),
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
						circleActionBtn(tok, lucide.Square(), "Stop generation", tok.Danger, tok.AccentText, func() bool { return false }, func() {
							if opts.OnStop != nil {
								opts.OnStop()
							}
						})
					})
				}, func() {
					circleActionBtn(tok, lucide.ArrowUp(), "Send message", tok.Accent, tok.AccentText, func() bool {
						return !hasPayload()
					}, send)
				})
			})
		})
	})
}

func renderAttachmentStrip(tok tokens.Tokens, opts ComposerOptions) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Wrap(true),
		s.Gap(float32(tok.Spacing4)),
	).Children(func() {
		ui.Dynamic(func() {
			for _, ch := range opts.Attachments.Get() {
				chip := ch
				ui.Row().Style(
					s.Align(s.Center),
					s.Gap(float32(tok.Spacing4)),
					s.Padding(float32(tok.Spacing4), float32(tok.Spacing8)),
					s.Radius(float32(tok.PillRadius)),
					s.Background(tok.ElementBg),
				).Children(func() {
					icon := lucide.FileText()
					if chip.Kind == "image" {
						icon = lucide.Image()
					}
					components.IconBoxSized(icon, tok.IconSm, tok.TextMuted)
					ui.Text(chip.Name).Style(
						s.FontSize(float32(tok.TextMeta)),
						s.FontWeight(s.Medium),
						s.TextColor(tok.Text),
						s.SingleLine(true),
					)
					if opts.OnRemoveAttachment != nil {
						btn := ui.ButtonBase().
							Label("Remove " + chip.Name).
							Style(
								s.Padding(0, float32(tok.Spacing4)),
								s.Background(s.Transparent),
								s.Cursor(s.CursorPointer),
							).
							Children(func() {
								components.IconBoxSized(lucide.X(), tok.IconSm, tok.TextMuted)
							})
						btn.OnClick(func() { opts.OnRemoveAttachment(chip.ID) })
					}
				})
			}
		})
	})
}

func renderModelSwitcher(tok tokens.Tokens, opts ComposerOptions) {
	if len(opts.Models) == 0 || opts.SelectedModel == nil {
		if strings.TrimSpace(opts.ModelLabel) != "" {
			ui.Text(opts.ModelLabel).Style(
				s.FontSize(float32(tok.TextMeta)),
				s.TextColor(tok.TextPlaceholder),
				s.SingleLine(true),
			)
		}
		return
	}
	activeLabel := func() string {
		lbl := opts.SelectedModel.Get()
		for _, m := range opts.Models {
			if m.ID == lbl && m.Label != "" {
				return m.Label
			}
		}
		if lbl == "" {
			return opts.Models[0].Label
		}
		return lbl
	}
	btn := ui.ButtonBase().
		Label("Switch model").
		Style(
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.Gap(float32(tok.Spacing4)),
			s.Padding(float32(tok.Spacing4), float32(tok.Spacing8)),
			s.Radius(float32(tok.PillRadius)),
			s.Background(tok.ElementBg),
			s.Hover(s.Background(tok.ElementHover)),
			s.Cursor(s.CursorPointer),
			s.NoShrink(true),
		).
		Children(func() {
			ui.Text(activeLabel).Style(
				s.FontSize(float32(tok.TextMeta)),
				s.FontWeight(s.Medium),
				s.TextColor(tok.TextMuted),
				s.SingleLine(true),
			)
			components.IconBoxSized(lucide.ChevronDown(), tok.IconSm, tok.TextPlaceholder)
		})
	btn.OnClick(func() {
		if opts.ModelPickerOpen != nil {
			opts.ModelPickerOpen.Set(!opts.ModelPickerOpen.Peek())
			return
		}
		// Fallback cycle when no picker popover signal is supplied.
		cur := opts.SelectedModel.Peek()
		next := opts.Models[0].ID
		for i, m := range opts.Models {
			if m.ID == cur {
				next = opts.Models[(i+1)%len(opts.Models)].ID
				break
			}
		}
		opts.SelectedModel.Set(next)
		if opts.OnSelectModel != nil {
			opts.OnSelectModel(next)
		}
	})
}

func renderModelPickerStrip(tok tokens.Tokens, opts ComposerOptions) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Wrap(true),
		s.Gap(float32(tok.Spacing4)),
		s.Padding(float32(tok.Spacing4), 0),
	).Children(func() {
		for _, m := range opts.Models {
			mod := m
			isActive := func() bool {
				return opts.SelectedModel.Get() == mod.ID
			}
			label := mod.Label
			if label == "" {
				label = mod.ID
			}
			btn := ui.ButtonBase().
				Label("Select model " + label).
				Style(
					s.Direction(s.Horizontal),
					s.Align(s.Center),
					s.Gap(float32(tok.Spacing4)),
					s.Padding(float32(tok.Spacing4), float32(tok.Spacing8)),
					s.Radius(float32(tok.PillRadius)),
					s.Background(func() s.Color {
						if isActive() {
							return tok.AccentSoftBg
						}
						return tok.ElementBg
					}),
					s.Hover(s.Background(tok.ElementHover)),
					s.Cursor(s.CursorPointer),
				).
				Children(func() {
					ui.Text(label).Style(
						s.FontSize(float32(tok.TextMeta)),
						s.FontWeight(s.Medium),
						s.TextColor(func() s.Color {
							if isActive() {
								return tok.Accent
							}
							return tok.TextMuted
						}),
						s.SingleLine(true),
					)
					if mod.SupportsVision {
						components.Badge("V", components.BadgeNeutral)
					}
					if mod.SupportsThinking {
						components.Badge("T", components.BadgeNeutral)
					}
				})
			btn.OnClick(func() {
				opts.SelectedModel.Set(mod.ID)
				if opts.OnSelectModel != nil {
					opts.OnSelectModel(mod.ID)
				}
				if opts.ModelPickerOpen != nil {
					opts.ModelPickerOpen.Set(false)
				}
			})
		}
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
