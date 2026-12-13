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

// Trajectory renders a single hairline-grouped collapsible reasoning & tool
// execution timeline (zero nested card-in-card borders).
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
	return ui.Box().Style(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Background(tok.Surface),
		s.BorderWidth(1),
		s.BorderColor(tok.BorderSubtle),
		s.Radius(float32(tok.PanelRadius)),
		s.Padding(float32(tok.Spacing4)),
	).Children(func() {
		headerLabel := func() string {
			acts := activities.Get()
			if len(acts) == 0 {
				if strings.TrimSpace(thinking.Get()) != "" {
					return "Reasoning"
				}
				return "Trajectory"
			}
			running := 0
			failed := 0
			for _, a := range acts {
				if a.Status == StatusRunning {
					running++
				} else if a.Status == StatusFailed {
					failed++
				}
			}
			if running > 0 {
				return fmt.Sprintf("Working · %d step(s)", len(acts))
			}
			if failed > 0 {
				return fmt.Sprintf("Completed with %d error(s) · %d step(s)", failed, len(acts))
			}
			return fmt.Sprintf("Completed · %d step(s)", len(acts))
		}()

		components.Collapsible(headerLabel, expanded, func() {
			ui.Column().Style(
				s.Width(s.Fill),
				s.Gap(float32(tok.Spacing4)),
				s.Padding(float32(tok.Spacing4), float32(tok.Spacing8)),
			).Children(func() {
				th := strings.TrimSpace(thinking.Get())
				if th != "" && (mode == TranscriptDetailed || mode == TranscriptVerbose) {
					ui.Text(th).Selectable().Style(
						s.FontSize(float32(tok.TextMeta)),
						s.TextColor(tok.TextMuted),
					)
				}
				acts := activities.Get()
				for i, act := range acts {
					if i > 0 {
						components.HairlineDivider()
					}
					renderActivityRow(tok, act, mode == TranscriptVerbose)
				}
			})
		})
	})
}

func renderActivityRow(tok tokens.Tokens, act ActivityItem, showOutput bool) {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(float32(tok.Spacing4), 0),
		s.Gap(float32(tok.Spacing4)),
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
					s.FontWeight(s.Medium),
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
					s.TextColor(tok.TextMuted),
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
