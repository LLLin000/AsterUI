package agent

import (
	"strings"

	"github.com/LLLin000/asterui/components"
	"github.com/LLLin000/asterui/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MaskSecret redacts a raw API credential for safe display. It never returns
// the middle or prefix of a secret; at most the last 4 characters are shown
// when len(raw) >= 8.
func MaskSecret(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if len(trimmed) < 8 {
		return "••••"
	}
	return "••••" + trimmed[len(trimmed)-4:]
}

// WriteOnlySecretField renders a write-only credential input (DeepSeek Harness
// ui-settings-models pattern): once saved, the stored key is never echoed back
// into the input box; users see only a configured status badge and can replace
// or clear it.
func WriteOnlySecretField(
	tok tokens.Tokens,
	label string,
	configured *ui.Signal[bool],
	draft *ui.Signal[string],
	onSave func(string),
	onClear func(),
) ui.Element {
	return ui.Column().Style(
		s.Width(s.Fill),
		s.Gap(float32(tok.Spacing8)),
		s.NoShrink(true),
	).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.Gap(float32(tok.Spacing8)),
		).Children(func() {
			ui.Text(label).Style(
				s.FontSize(float32(tok.TextBody)),
				s.FontWeight(s.Medium),
				s.TextColor(tok.Text),
			)
			ui.Show(configured, func() {
				components.Badge("Configured (write-only)", components.BadgeSuccess)
			}, func() {
				components.Badge("Not set", components.BadgeNeutral)
			})
		})
		ui.Row().Style(
			s.Width(s.Fill),
			s.Align(s.Center),
			s.Gap(float32(tok.Spacing8)),
		).Children(func() {
			in := components.TextBox(draft, components.TextBoxOptions{
				Placeholder: "Paste key to set or rotate (never echoed)",
				Password:    true,
			})
			in.Style(s.Grow(1))
			components.Button("Save").OnClick(func() {
				val := strings.TrimSpace(draft.Peek())
				if val == "" {
					return
				}
				if onSave != nil {
					onSave(val)
				}
				draft.Set("")
				configured.Set(true)
			})
			ui.Show(configured, func() {
				components.ButtonWith("Clear", components.ButtonOptions{Variant: components.ButtonGhost}).OnClick(func() {
					draft.Set("")
					configured.Set(false)
					if onClear != nil {
						onClear()
					}
				})
			})
		})
	})
}
