package agent

import (
	"strings"

	"github.com/LLLin000/asterui/components"
	"github.com/LLLin000/asterui/icons/lucide"
	"github.com/LLLin000/asterui/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ModeLabBanner renders a subtle read-only shield banner when wet-lab ModeLab
// locks document edits.
func ModeLabBanner(tok tokens.Tokens) ui.Element {
	return ui.Row().Style(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Gap(float32(tok.Spacing8)),
		s.Padding(float32(tok.Spacing8), float32(tok.Spacing12)),
		s.Background(tok.WarningBg),
		s.BorderWidth(1),
		s.BorderColor(tok.BorderSubtle),
		s.Radius(float32(tok.ControlRadius)),
	).Children(func() {
		components.IconBoxSized(lucide.ShieldAlert(), tok.IconSm, tok.WarningText)
		ui.Text("ModeLab active: document mutations are locked during Run execution.").Style(
			s.FontSize(float32(tok.TextMeta)),
			s.TextColor(tok.WarningText),
		)
	})
}

// ApprovalCard renders an inline human-in-the-loop document edit proposal card
// with URI, short hash pill, unified diff preview, and single primary CTA.
func ApprovalCard(tok tokens.Tokens, spec ApprovalSpec, onApprove func(), onDecline func()) ui.Element {
	shortHash := spec.ExpectedHash
	if len(shortHash) > 8 {
		shortHash = shortHash[:8]
	}
	return ui.Column().Style(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Background(tok.Elevated),
		s.BorderWidth(1),
		s.BorderColor(tok.BorderStrong),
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
			ui.Row().Style(s.Align(s.Center), s.Gap(float32(tok.Spacing8)), s.Grow(1)).Children(func() {
				components.IconBoxSized(lucide.FileDiff(), tok.IconSm, tok.Accent)
				ui.Text("Proposed Document Edit").Style(
					s.FontSize(float32(tok.TextBody)),
					s.FontWeight(s.Semibold),
					s.TextColor(tok.Text),
				)
			})
			if shortHash != "" {
				components.Badge("hash "+shortHash, components.BadgeNeutral)
			}
		})

		if spec.URI != "" {
			ui.Text(spec.URI).Selectable().Style(
				s.FontSize(float32(tok.TextMeta)),
				s.TextColor(tok.TextMuted),
			)
		}

		if spec.ModeLab {
			ModeLabBanner(tok)
		}

		if strings.TrimSpace(spec.DiffPreview) != "" {
			ui.Box().Style(
				s.Width(s.Fill),
				s.Background(tok.CodeBg),
				s.BorderWidth(1),
				s.BorderColor(tok.BorderSubtle),
				s.Radius(float32(tok.ControlRadius)),
				s.Padding(float32(tok.Spacing8)),
			).Children(func() {
				ui.Text(spec.DiffPreview).Selectable().Style(
					s.FontSize(float32(tok.TextMeta)),
					s.TextColor(tok.Text),
				)
			})
		}

		ui.Row().Style(
			s.Width(s.Fill),
			s.Justify(s.End),
			s.Gap(float32(tok.Spacing8)),
		).Children(func() {
			components.ButtonWith("Decline", components.ButtonOptions{
				Variant: components.ButtonOutline,
			}).OnClick(onDecline)
			btn := components.ButtonWith("Approve & Commit", components.ButtonOptions{
				Variant: components.ButtonPrimary,
			}).OnClick(onApprove)
			if spec.ModeLab {
				btn.Disabled(true)
			}
		})
	})
}
