package agent

import (
	"fmt"

	"github.com/LLLin000/AsterUI/components"
	"github.com/LLLin000/AsterUI/icons/lucide"
	"github.com/LLLin000/AsterUI/motion"
	"github.com/LLLin000/AsterUI/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CitationBar renders compact borderless evidence source pills (doi://, pmid://, source://).
func CitationBar(tok tokens.Tokens, items []CitationItem, onOpen func(CitationItem)) ui.Element {
	return ui.Row().Style(
		s.Width(s.Fill),
		s.Wrap(true),
		s.Gap(float32(tok.Spacing8)),
	).Children(func() {
		for _, item := range items {
			it := item
			lbl := it.Label
			if lbl == "" {
				lbl = it.URI
			}
			ui.ButtonBase().
				Label(lbl).
				Style(
					s.Direction(s.Horizontal),
					s.Align(s.Center),
					s.Gap(float32(tok.Spacing4)),
					s.Padding(float32(tok.Spacing4), float32(tok.Spacing12)),
					s.Radius(float32(tok.PillRadius)),
					s.Background(tok.ElementBg),
					s.Hover(s.Background(tok.AccentSoftBg)),
					s.Cursor(s.CursorPointer),
					motion.TactilePress(),
				).
				Children(func() {
					components.IconBoxSized(lucide.BookOpen(), tok.IconSm, tok.Accent)
					ui.Text(lbl).Style(
						s.FontSize(float32(tok.TextMeta)),
						s.FontWeight(s.Medium),
						s.TextColor(tok.Text),
						s.SingleLine(true),
					)
				}).
				OnClick(func() {
					if onOpen != nil {
						onOpen(it)
					}
				})
		}
	})
}

// SummaryItem represents a deliverable or artifact produced during a turn.
type SummaryItem struct {
	ID     string
	Label  string
	Detail string
}

// SummaryOptions configures SummaryCard (shows up to 3 items collapsed, up to 100 expanded).
type SummaryOptions struct {
	Title       string
	Items       []SummaryItem
	Expanded    *ui.Signal[bool]
	ActionLabel string
	OnAction    func()
	OnSelect    func(SummaryItem)
}

// SummaryCard renders a bounded deliverable/artifact summary (adapted from Onevra Summary).
func SummaryCard(tok tokens.Tokens, opts SummaryOptions) ui.Element {
	exp := opts.Expanded
	if exp == nil {
		exp = ui.NewSignal(false)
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
			s.Justify(s.SpaceBetween),
			s.Gap(float32(tok.Spacing8)),
		).Children(func() {
			title := opts.Title
			if title == "" {
				title = "Deliverables"
			}
			ui.Text(title).Style(
				s.FontSize(float32(tok.TextBody)),
				s.FontWeight(s.Semibold),
				s.TextColor(tok.Text),
			)
			if opts.ActionLabel != "" && opts.OnAction != nil {
				components.ButtonWith(opts.ActionLabel, components.ButtonOptions{
					Variant: components.ButtonGhost,
				}).OnClick(opts.OnAction)
			}
		})

		ui.DynamicOn(exp.Get, func(isExpanded bool) {
			limit := 3
			if isExpanded {
				limit = 100
			}
			if len(opts.Items) < limit {
				limit = len(opts.Items)
			}
			for i := 0; i < limit; i++ {
				if i > 0 {
					components.HairlineDivider()
				}
				it := opts.Items[i]
				ui.Row().Style(
					s.Width(s.Fill),
					s.Align(s.Center),
					s.Justify(s.SpaceBetween),
					s.Padding(float32(tok.Spacing4), 0),
					s.Gap(float32(tok.Spacing8)),
				).Children(func() {
					ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
						ui.Text(it.Label).Style(
							s.FontSize(float32(tok.TextBody)),
							s.TextColor(tok.Text),
						)
						if it.Detail != "" {
							ui.Text(it.Detail).Style(
								s.FontSize(float32(tok.TextMeta)),
								s.TextColor(tok.TextMuted),
							)
						}
					})
					if opts.OnSelect != nil {
						components.ButtonWith("Open", components.ButtonOptions{
							Variant: components.ButtonGhost,
						}).OnClick(func() { opts.OnSelect(it) })
					}
				})
			}
		})

		if len(opts.Items) > 3 {
			components.ButtonWith(func() string {
				if exp.Get() {
					return "Show less"
				}
				return fmt.Sprintf("Show all (%d)", len(opts.Items))
			}, components.ButtonOptions{
				Variant: components.ButtonGhost,
			}).OnClick(func() { exp.Set(!exp.Peek()) })
		}
	})
}
