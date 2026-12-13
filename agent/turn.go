package agent

import (
	"strings"

	"github.com/LLLin000/AsterUI/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

// TurnOptions configures AssistantTurn rendering and callbacks.
type TurnOptions struct {
	TranscriptMode TranscriptViewMode
	Markdown       *markdown.Options
	OnApprove      func(ApprovalSpec)
	OnDecline      func(ApprovalSpec)
	OnOpenCitation func(CitationItem)
}

// UserBubble renders a right-aligned user prompt bubble on Surface paper.
func UserBubble(tok tokens.Tokens, text *ui.Signal[string]) ui.Element {
	return ui.Row().Style(
		s.Width(s.Fill),
		s.Justify(s.End),
	).Children(func() {
		ui.Box().Style(
			s.Padding(float32(tok.Spacing8), float32(tok.Spacing12)),
			s.Radius(float32(tok.DialogRadius)),
			s.Background(tok.Surface),
			s.BorderWidth(1),
			s.BorderColor(tok.BorderSubtle),
			s.MaxWidth(560),
		).Children(func() {
			ui.Text(text).Selectable().Style(
				s.FontSize(float32(tok.TextBody)),
				s.TextColor(tok.Text),
			)
		})
	})
}

// AssistantTurn renders an assistant response turn: collapsible Trajectory,
// streaming Markdown body, optional AsterViz/custom EmbedView, CitationBar,
// error banner, and inline ApprovalCard.
func AssistantTurn(tok tokens.Tokens, turn *TurnModel, opts TurnOptions) ui.Element {
	mode := opts.TranscriptMode
	if mode == "" {
		mode = TranscriptDetailed
	}
	mdOpts := opts.Markdown
	if mdOpts == nil {
		mdOpts = &markdown.Options{}
	}
	return ui.Column().Style(
		s.Width(s.Fill),
		s.MaxWidth(760),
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

		if turn.EmbedView != nil {
			turn.EmbedView()
		}

		hasCites := ui.NewMemo(func() bool {
			return len(turn.Citations.Get()) > 0
		})
		ui.Show(hasCites, func() {
			CitationBar(tok, turn.Citations.Get(), opts.OnOpenCitation)
		})

		hasErr := ui.NewMemo(func() bool {
			return strings.TrimSpace(turn.Error.Get()) != ""
		})
		ui.Show(hasErr, func() {
			ui.Box().Style(
				s.Width(s.Fill),
				s.Background(tok.DangerBg),
				s.BorderWidth(1),
				s.BorderColor(tok.BorderSubtle),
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
}
