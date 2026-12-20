package agent

import (
	"slices"
	"strings"

	"github.com/LLLin000/AsterUI/components"
	"github.com/LLLin000/AsterUI/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

// TurnOptions configures AssistantTurn rendering and callbacks.
type TurnOptions struct {
	TranscriptMode TranscriptViewMode
	Markdown       *markdown.Options
	StaticOrb      bool
	OnApprove      func(ApprovalSpec)
	OnDecline      func(ApprovalSpec)
	OnOpenCitation func(CitationItem)
}

// UserBubble renders a right-aligned borderless tinted user prompt pill.
func UserBubble(tok tokens.Tokens, text *ui.Signal[string]) ui.Element {
	bg := tok.AccentSoftBg
	if tok.Dark {
		bg = tok.Elevated
	}
	return ui.Row().Style(
		s.Width(s.Fill),
		s.Justify(s.End),
	).Children(func() {
		ui.Box().Style(
			s.Padding(float32(tok.Spacing8), float32(tok.Spacing16)),
			s.Radius(float32(tok.DialogRadius)),
			s.Background(bg),
			s.MaxWidth(520),
		).Children(func() {
			ui.Text(text).Selectable().Style(
				s.FontSize(float32(tok.TextBody)),
				s.TextColor(tok.Text),
			)
		})
	})
}

// AssistantTurn renders an editorial assistant response anchored by a live 24px
// 3D AsterOrb avatar on the left and Trajectory -> Markdown -> Embed -> Citations
// -> ApprovalCard on the right.
func AssistantTurn(tok tokens.Tokens, turn *TurnModel, opts TurnOptions) ui.Element {
	mode := opts.TranscriptMode
	if mode == "" {
		mode = TranscriptDetailed
	}
	mdOpts := opts.Markdown
	if mdOpts == nil {
		mdOpts = &markdown.Options{}
	}
	return ui.Row().Style(
		s.Width(s.Fill),
		s.MaxWidth(760),
		s.Align(s.Start),
		s.Gap(float32(tok.Spacing12)),
	).Children(func() {
		orbPadTop := float32(tok.Spacing4) * 0.5
		ui.Box().Style(s.Padding(orbPadTop, 0, 0, 0), s.NoShrink(true)).Children(func() {
			ui.DynamicOn(turn.OrbState, func(st OrbState) {
				AsterOrb(tok, OrbOptions{
					Size:   24,
					State:  st,
					Static: opts.StaticOrb,
				})
			})
		})

		ui.Column().Style(
			s.Grow(1),
			s.MinWidth(0),
			s.Gap(float32(tok.Spacing8)),
		).Children(func() {
			hasTrace := ui.NewMemo(func() bool {
				return strings.TrimSpace(turn.Thinking.Get()) != "" || len(turn.Activities.Get()) > 0
			})
			ui.Show(hasTrace, func() {
				Trajectory(tok, turn.Thinking, turn.Activities, turn.Expanded, mode)
			})

			hasText := ui.NewMemo(func() bool {
				return turn.Text.Get() != "" || !turn.Done.Get()
			})
			ui.Show(hasText, func() {
				markdown.Stream(turn.Text, turn.Done, mdOpts)
			})

			if turn.Parts != nil {
				hasParts := ui.NewMemo(func() bool {
					return len(turn.Parts.Get()) > 0
				})
				ui.Show(hasParts, func() {
					ui.Dynamic(func() {
						renderTurnParts(tok, turn.Parts.Get())
					})
				})
			}

			if turn.EmbedView != nil {
				turn.EmbedView()
			}

			hasCites := ui.NewMemo(func() bool {
				return len(turn.Citations.Get()) > 0
			})
			ui.Show(hasCites, func() {
				ui.Dynamic(func() {
					CitationBar(tok, turn.Citations.Get(), opts.OnOpenCitation)
				})
			})

			hasErr := ui.NewMemo(func() bool {
				return strings.TrimSpace(turn.Error.Get()) != ""
			})
			ui.Show(hasErr, func() {
				ui.Box().Style(
					s.Width(s.Fill),
					s.Background(tok.DangerBg),
					s.Radius(float32(tok.ControlRadius)),
					s.Padding(float32(tok.Spacing8), float32(tok.Spacing12)),
				).Children(func() {
					ui.Text(turn.Error).Selectable().Style(
						s.FontSize(float32(tok.TextMeta)),
						s.TextColor(tok.DangerText),
					)
				})
			})

			hasApproval := ui.NewMemo(func() bool {
				return turn.Approval.Get() != nil
			})
			ui.Show(hasApproval, func() {
				ui.Dynamic(func() {
					if spec := turn.Approval.Get(); spec != nil {
						sp := *spec
						ApprovalCard(tok, sp, func() {
							if opts.OnApprove != nil {
								opts.OnApprove(sp)
							}
						}, func() {
							if opts.OnDecline != nil {
								opts.OnDecline(sp)
							}
						})
					}
				})
			})
		})
	})
}

// renderTurnParts renders parts in order: consecutive "small" parts share a
// wrapping row so two small widgets sit side-by-side; every other size
// renders at full column width.
func renderTurnParts(tok tokens.Tokens, parts []TurnPart) {
	var small []TurnPart
	flushSmall := func() {
		if len(small) == 0 {
			return
		}
		group := slices.Clone(small)
		small = small[:0]
		ui.Row().Style(
			s.Width(s.Fill),
			s.Wrap(true),
			s.Gap(float32(tok.Spacing8)),
		).Children(func() {
			for _, p := range group {
				if p.Render != nil {
					p.Render()
				}
			}
		})
	}
	for _, p := range parts {
		if p.Size == "small" {
			small = append(small, p)
			continue
		}
		flushSmall()
		if p.Render != nil {
			p.Render()
		}
	}
	flushSmall()
}

// WelcomeHero renders the empty-state hero anchored by a 56px 3D AsterOrb
// and borderless clickable scientific starter chips.
func WelcomeHero(tok tokens.Tokens, starters []StarterPrompt, staticOrb bool, onSelect func(string)) ui.Element {
	return ui.Column().Style(
		s.Grow(1),
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(float32(tok.Spacing16)),
		s.Padding(float32(tok.Spacing24)),
	).Children(func() {
		AsterOrb(tok, OrbOptions{
			Size:   56,
			State:  OrbIdle,
			Static: staticOrb,
		})
		ui.Column().Style(
			s.Align(s.Center),
			s.Gap(float32(tok.Spacing4)),
		).Children(func() {
			ui.Text("AsterNous").Style(
				s.FontSize(float32(tok.TextPage)),
				s.FontWeight(s.Semibold),
				s.TextColor(tok.Text),
			)
			ui.Text("Experimental design, unit-safe dilutions, and verified literature.").Style(
				s.FontSize(float32(tok.TextBody)),
				s.TextColor(tok.TextMuted),
			)
		})
		if len(starters) > 0 {
			ui.Row().Style(
				s.MaxWidth(640),
				s.Wrap(true),
				s.Justify(s.Center),
				s.Gap(float32(tok.Spacing8)),
			).Children(func() {
				for _, st := range starters {
					item := st
					components.ButtonWith(item.Title, components.ButtonOptions{
						Variant: components.ButtonSecondary,
					}).Style(
						s.Radius(float32(tok.PillRadius)),
						s.Background(tok.Surface),
						s.BorderColor(tok.BorderSubtle),
						s.Hover(s.Background(tok.AccentSoftBg), s.BorderColor(tok.Accent)),
					).OnClick(func() {
						if onSelect != nil {
							onSelect(item.Prompt)
						}
					})
				}
			})
		}
	})
}
