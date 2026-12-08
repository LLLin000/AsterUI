package components

import (
	"github.com/LLLin000/asterui/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PreviewCardStyle returns the 90/10 monochrome paper surface style for a
// hover preview card panel.
func PreviewCardStyle(tok tokens.Tokens) s.Attr {
	return s.Of(
		s.Background(tok.Surface),
		s.BorderWidth(1),
		s.BorderColor(tok.Border),
		s.Radius(float32(tok.PanelRadius)),
		s.Padding(float32(tok.Spacing12)),
		s.Gap(float32(tok.Spacing8)),
		s.MaxWidth(320),
		s.Shadow(s.BoxShadow{Y: 6, Blur: 18, Color: tok.ShadowColor}),
	)
}

// PreviewCard attaches a hover/focus-triggered preview card to trigger using
// MyGo's native ui.PreviewCard (0.6s open delay, 0.3s close delay, and pointer
// safe-triangle bridge) styled with AsterUI's 90/10 monochrome paper tokens.
func PreviewCard(trigger ui.Element, fn func(panel ui.Element), opts ...ui.PreviewCardOptions) {
	ui.PreviewCard(trigger, func(panel ui.Element) {
		panel.Style(themeStyle(PreviewCardStyle))
		if fn != nil {
			fn(panel)
		}
	}, opts...)
}

// PreviewCardBase attaches an unstyled hover/focus-triggered preview card to
// trigger using MyGo's native ui.PreviewCardBase (0.6s/0.3s delay + safe triangle).
func PreviewCardBase(trigger ui.Element, fn func(panel ui.Element), opts ...ui.PreviewCardOptions) {
	ui.PreviewCardBase(trigger, fn, opts...)
}
