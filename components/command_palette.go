package components

import (
	"github.com/LLLin000/AsterUI/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

// CommandPaletteStyle returns the 90/10 monochrome paper surface style for a
// command palette dialog container (LevelModal).
func CommandPaletteStyle(tok tokens.Tokens) s.Attr {
	borderAttr := s.Of(s.BorderWidth(1), s.BorderColor(tok.BorderStrong))
	shadow := s.Shadow(s.BoxShadow{Y: 16, Blur: 44, Color: tok.ShadowColor})
	if tok.Dark {
		borderAttr = tokens.TopLitBorder(tok, 1)
		shadow = s.Shadow(s.BoxShadow{Y: 18, Blur: 48, Color: tok.ShadowColor})
	}
	return s.Of(
		s.Background(tok.Surface),
		borderAttr,
		s.Radius(float32(tok.DialogRadius)),
		s.Padding(float32(tok.Spacing8)),
		s.Gap(float32(tok.Spacing8)),
		shadow,
	)
}

// NewCommandPaletteState creates a closed command palette state backed by
// MyGo's native command.NewState.
func NewCommandPaletteState() *command.State {
	return command.NewState()
}

// CommandPalette renders MyGo's native searchable command.Palette, which
// inherits AsterUI's 90/10 monochrome paper theme from the window's ui.Theme.
func CommandPalette[V ui.ListValue[command.Item]](state *command.State, items V, choose func(id string)) {
	if state == nil {
		return
	}
	command.Palette(state, items, choose)
}
