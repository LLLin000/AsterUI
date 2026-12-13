package agent

import (
	"strings"

	"github.com/LLLin000/AsterUI/components"
	"github.com/LLLin000/AsterUI/icons/lucide"
	"github.com/LLLin000/AsterUI/tokens"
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
		s.Radius(float32(tok.ControlRadius)),
	).Children(func() {
		components.IconBoxSized(lucide.ShieldAlert(), tok.IconSm, tok.WarningText)
		ui.Text("ModeLab active: document mutations are locked during Run execution.").Style(
			s.FontSize(float32(tok.TextMeta)),
			s.TextColor(tok.WarningText),
		)
	})
}

// ApprovalCard renders an elevated human-in-the-loop edit proposal card with
// semantic +/- diff lines and compact right-aligned Decline / Approve CTAs.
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
		s.BorderColor(tok.BorderSubtle),
		s.Radius(float32(tok.DialogRadius)),
		s.Padding(float32(tok.Spacing12)),
		s.Gap(float32(tok.Spacing8)),
		s.Shadow(s.BoxShadow{Y: 4, Blur: 14, Color: s.RGBA(15, 23, 42, 0.06)}),
	).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.Gap(float32(tok.Spacing8)),
		).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(float32(tok.Spacing8)), s.Grow(1)).Children(func() {
				components.IconBoxSized(lucide.FileDiff(), tok.IconSm, tok.Accent)
				ui.Text("Proposed Edit").Style(
					s.FontSize(float32(tok.TextBody)),
					s.FontWeight(s.Semibold),
					s.TextColor(tok.Text),
				)
				if spec.URI != "" {
					ui.Text(spec.URI).Style(
						s.FontSize(float32(tok.TextMeta)),
						s.TextColor(tok.TextMuted),
						s.SingleLine(true),
					)
				}
			})
			if shortHash != "" {
				components.Badge(shortHash, components.BadgeNeutral)
			}
		})

		if spec.ModeLab {
			ModeLabBanner(tok)
		}

		if strings.TrimSpace(spec.DiffPreview) != "" {
			renderSemanticDiff(tok, spec.DiffPreview)
		}

		ui.Row().Style(
			s.Width(s.Fill),
			s.Justify(s.End),
			s.Gap(float32(tok.Spacing8)),
		).Children(func() {
			components.ButtonWith("Decline", components.ButtonOptions{
				Variant: components.ButtonGhost,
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

func renderSemanticDiff(tok tokens.Tokens, diff string) {
	lines := strings.Split(strings.TrimRight(diff, "\r\n"), "\n")
	ui.Column().Style(
		s.Width(s.Fill),
		s.Background(tok.CodeBg),
		s.Radius(float32(tok.ControlRadius)),
		s.Padding(float32(tok.Spacing8)),
		s.Gap(2),
	).Children(func() {
		for _, ln := range lines {
			bg := s.Transparent
			fg := tok.TextMuted
			switch {
			case strings.HasPrefix(ln, "+") && !strings.HasPrefix(ln, "+++"):
				bg = tok.SuccessBg
				fg = tok.SuccessText
			case strings.HasPrefix(ln, "-") && !strings.HasPrefix(ln, "---"):
				bg = tok.DangerBg
				fg = tok.DangerText
			case strings.HasPrefix(ln, "@@"):
				fg = tok.Accent
			}
			ui.Box().Style(
				s.Width(s.Fill),
				s.Background(bg),
				s.Radius(4),
				s.Padding(1, float32(tok.Spacing8)),
			).Children(func() {
				ui.Text(ln).Selectable().Style(
					s.FontSize(float32(tok.TextMeta)),
					s.TextColor(fg),
				)
			})
		}
	})
}
