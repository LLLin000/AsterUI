package agent

import (
	"fmt"
	"strings"

	"github.com/LLLin000/AsterUI/components"
	"github.com/LLLin000/AsterUI/icons/lucide"
	"github.com/LLLin000/AsterUI/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Trajectory renders a whisper-quiet collapsible reasoning & tool execution
// timeline with a left vertical rail (zero nested bordered boxes).
func Trajectory(
	tok tokens.Tokens,
	thinking *ui.Signal[string],
	activities *ui.Signal[[]ActivityItem],
	expanded *ui.Signal[bool],
	mode TranscriptViewMode,
) ui.Element {
	if mode == TranscriptCompact {
		return ui.Box()
	}
	return ui.Column().Style(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Gap(float32(tok.Spacing4)),
	).Children(func() {
		type trajectorySummary struct {
			label   string
			running int
			failed  int
		}
		summary := ui.NewMemo(func() trajectorySummary {
			acts := activities.Get()
			var totalMs int64
			running := 0
			failed := 0
			for _, a := range acts {
				totalMs += a.DurationMs
				if a.Status == StatusRunning {
					running++
				} else if a.Status == StatusFailed {
					failed++
				}
			}

			headerLabel := "Reasoning"
			if len(acts) > 0 {
				switch {
				case running > 0:
					headerLabel = fmt.Sprintf("Working · %d step(s)", len(acts))
				case failed > 0:
					headerLabel = fmt.Sprintf("Completed with %d error(s) · %d step(s)", failed, len(acts))
				case totalMs > 0:
					headerLabel = fmt.Sprintf("Completed · %d steps (%d ms)", len(acts), totalMs)
				default:
					headerLabel = fmt.Sprintf("Completed · %d step(s)", len(acts))
				}
			}
			return trajectorySummary{label: headerLabel, running: running, failed: failed}
		})
		headerLabel := func() string { return summary.Get().label }

		co := ui.CollapsibleBase(expanded)
		co.Trigger.Label(headerLabel).Style(
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.AlignSelf(s.Start),
			s.Gap(float32(tok.Spacing8)),
			s.Padding(float32(tok.Spacing4), float32(tok.Spacing12)),
			s.Radius(float32(tok.PillRadius)),
			s.Background(tok.ElementBg),
			s.Hover(s.Background(tok.ElementHover)),
			s.Cursor(s.CursorPointer),
		).Children(func() {
			ui.DynamicOn(func() uint8 {
				sum := summary.Get()
				if sum.running > 0 {
					return 1
				}
				if sum.failed > 0 {
					return 2
				}
				return 0
			}, func(kind uint8) {
				icon := lucide.Sparkles()
				iconCol := tok.Accent
				switch kind {
				case 1:
					icon = lucide.Loader()
				case 2:
					icon = lucide.CircleAlert()
					iconCol = tok.Danger
				}
				components.IconBoxSized(icon, tok.IconSm, iconCol)
			})
			ui.Text(headerLabel).Style(
				s.FontSize(float32(tok.TextMeta)),
				s.FontWeight(s.Medium),
				s.TextColor(tok.TextMuted),
				s.SingleLine(true),
			)
			ui.DynamicOn(expanded.Get, func(isExpanded bool) {
				chev := lucide.ChevronRight()
				if isExpanded {
					chev = lucide.ChevronDown()
				}
				components.IconBoxSized(chev, tok.IconSm, tok.TextMuted)
			})
		})

		ui.Show(expanded, func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Padding(float32(tok.Spacing4), 0, float32(tok.Spacing4), float32(tok.Spacing8)),
				s.Gap(float32(tok.Spacing12)),
			).Children(func() {
				// Left vertical timeline rail
				ui.Box().Style(
					s.Width(2),
					s.Background(tok.BorderSubtle),
					s.Radius(float32(tok.PillRadius)),
				)
				ui.Column().Style(
					s.Grow(1),
					s.Gap(float32(tok.Spacing4)),
				).Children(func() {
					if mode == TranscriptDetailed || mode == TranscriptVerbose {
						hasThinking := ui.NewMemo(func() bool {
							return strings.TrimSpace(thinking.Get()) != ""
						})
						ui.Show(hasThinking, func() {
							ui.Text(func() string {
								return strings.TrimSpace(thinking.Get())
							}).Selectable().Style(
								s.FontSize(float32(tok.TextMeta)),
								s.TextColor(tok.TextMuted),
							)
						})
					}
					ui.Dynamic(func() {
						for _, act := range activities.Get() {
							renderTimelineRow(tok, act, mode == TranscriptVerbose)
						}
					})
				})
			})
		})
	})
}

func renderTimelineRow(tok tokens.Tokens, act ActivityItem, showOutput bool) {
	rowPadY := float32(tok.Spacing4) * 0.5
	ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(rowPadY, 0),
		s.Gap(2),
	).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.Gap(float32(tok.Spacing8)),
		).Children(func() {
			ui.Row().Style(
				s.Align(s.Center),
				s.Gap(float32(tok.Spacing8)),
				s.Grow(1),
			).Children(func() {
				icon, col := activityIcon(tok, act.Status)
				components.IconBoxSized(icon, tok.IconSm, col)
				label := act.ToolName
				if act.Action != "" {
					label = act.Action
				}
				ui.Text(label).Style(
					s.FontSize(float32(tok.TextMeta)),
					s.FontWeight(s.Semibold),
					s.TextColor(tok.Text),
					s.SingleLine(true),
				)
				if act.Detail != "" {
					ui.Text(act.Detail).Style(
						s.FontSize(float32(tok.TextMeta)),
						s.TextColor(tok.TextMuted),
						s.SingleLine(true),
					)
				}
			})
			if act.DurationMs > 0 {
				ui.Text(fmt.Sprintf("%d ms", act.DurationMs)).Style(
					s.FontSize(float32(tok.TextMeta)),
					s.TextColor(tok.TextPlaceholder),
					s.SingleLine(true),
				)
			}
		})
		if act.Error != "" {
			ui.Text(act.Error).Selectable().Style(
				s.FontSize(float32(tok.TextMeta)),
				s.TextColor(tok.DangerText),
			)
		} else if showOutput && strings.TrimSpace(act.Output) != "" {
			ui.Box().Style(
				s.Width(s.Fill),
				s.Background(tok.CodeBg),
				s.Radius(float32(tok.ControlRadius)),
				s.Padding(float32(tok.Spacing8)),
			).Children(func() {
				ui.Text(act.Output).Selectable().Style(
					s.FontSize(float32(tok.TextMeta)),
					s.TextColor(tok.TextMuted),
				)
			})
		}
	})
}

func activityIcon(tok tokens.Tokens, st ActivityStatus) (*ui.SVG, s.Color) {
	switch st {
	case StatusRunning:
		return lucide.Loader(), tok.Accent
	case StatusCompleted:
		return lucide.Check(), tok.Success
	case StatusFailed:
		return lucide.CircleAlert(), tok.Danger
	case StatusWaiting:
		return lucide.Clock(), tok.Warning
	default:
		return lucide.Circle(), tok.TextMuted
	}
}
