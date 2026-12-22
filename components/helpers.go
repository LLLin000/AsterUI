// Package components provides AsterUI's native MyGo v1.0.0-beta.14 UI controls,
// overlays, and data views styled with asterui/tokens, asterui/motion, and
// asterui/icons/lucide.
package components

import (
	"math"
	"strconv"
	"strings"

	"github.com/LLLin000/AsterUI/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Package-level LightDark pairs for MyGo APIs that accept a static style.Color
// rather than a reactive color binding (List/Table selection, Dividers Rules).
var (
	ldSelectedRow = s.LightDark(
		tokens.TokensForConfig(tokens.PresetPaper, tokens.DensityDefault, false, false, 1).SelectedRow,
		tokens.TokensForConfig(tokens.PresetPaper, tokens.DensityDefault, true, false, 1).SelectedRow,
	)
	ldText = s.LightDark(
		tokens.TokensForConfig(tokens.PresetPaper, tokens.DensityDefault, false, false, 1).Text,
		tokens.TokensForConfig(tokens.PresetPaper, tokens.DensityDefault, true, false, 1).Text,
	)
	ldBorderSubtle = s.LightDark(
		tokens.TokensForConfig(tokens.PresetPaper, tokens.DensityDefault, false, false, 1).BorderSubtle,
		tokens.TokensForConfig(tokens.PresetPaper, tokens.DensityDefault, true, false, 1).BorderSubtle,
	)
	ldTableStripe = s.LightDark(
		tokens.TokensForConfig(tokens.PresetPaper, tokens.DensityDefault, false, false, 1).TableStripe,
		tokens.TokensForConfig(tokens.PresetPaper, tokens.DensityDefault, true, false, 1).TableStripe,
	)
)

// Tokens returns the AsterUI Tokens matching the current window's theme
// without subscribing to theme signal updates, so calling it during view
// construction or Draw never triggers an untracked-read warning.
// Reactive style bindings inside this package use trackedTokens() instead.
func Tokens() tokens.Tokens {
	return peekTokens()
}

// trackedTokens returns the AsterUI Tokens while subscribing to the current
// window's theme signal. Call ONLY inside reactive bindings (e.g. s.Dynamic,
// ui.Memo, ui.Effect, ui.DynamicOn keys).
func trackedTokens() tokens.Tokens {
	if c := ui.Current(); c != nil {
		return tokens.GetTokens(c.Theme())
	}
	return tokens.LightTokens()
}

// peekTokens reads the current window's Tokens without subscribing to theme
// signal updates, for one-shot layout metrics during view construction.
func peekTokens() tokens.Tokens {
	if c := ui.Current(); c != nil {
		return tokens.GetTokens(ui.Untrack(c.Theme))
	}
	return tokens.LightTokens()
}

// themeStyle binds a style builder to the current window theme so components
// automatically re-style on light/dark switches while keeping state layers
// (Hover, Pressed, Checked, Disabled) constant inside each evaluated bundle.
func themeStyle(fn func(tok tokens.Tokens) s.Attr) s.Attr {
	return s.Dynamic(func() s.Attr {
		return fn(trackedTokens())
	})
}

// IconBox renders an SVG icon centered inside a fixed IconBoxSize optical
// alignment box at IconMd size, optionally tinted with color.
func IconBox(icon *ui.SVG, color ...s.Color) ui.Element {
	return IconBoxSized(icon, peekTokens().IconMd, color...)
}

// IconBoxSized renders an SVG icon at size px centered inside the IconBoxSize
// optical alignment box, optionally tinted with color.
func IconBoxSized(icon *ui.SVG, size int, color ...s.Color) ui.Element {
	tok := peekTokens()
	box := ui.Box().BaseStyle(
		s.Width(float32(tok.IconBoxSize)),
		s.Height(float32(tok.IconBoxSize)),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
	)
	if icon == nil {
		return box
	}
	box.Children(func() {
		attrs := []s.Attr{
			s.Width(float32(size)),
			s.Height(float32(size)),
			s.NoShrink(true),
		}
		if len(color) > 0 && color[0].IsSet() {
			attrs = append(attrs, s.TextColor(color[0]))
		}
		ui.Icon(icon).Style(attrs...)
	})
	return box
}

// HairlineDivider renders a 1px horizontal hairline separator using BorderSubtle.
func HairlineDivider() ui.Element {
	return ui.Divider().Style(
		s.Height(1),
		s.NoShrink(true),
		themeStyle(func(tok tokens.Tokens) s.Attr {
			return s.Background(tok.BorderSubtle)
		}),
	)
}

func firstOr[T any](vals []T, fallback T) T {
	if len(vals) > 0 {
		return vals[0]
	}
	return fallback
}

func stepDecimals(step float64) int {
	if step <= 0 {
		return 0
	}
	raw := strconv.FormatFloat(step, 'f', -1, 64)
	if idx := strings.IndexByte(raw, '.'); idx >= 0 {
		return len(raw) - idx - 1
	}
	return 0
}

func clampStep(v, lo, hi, step float64) float64 {
	if hi < lo {
		hi = lo
	}
	if v < lo {
		v = lo
	}
	if v > hi {
		v = hi
	}
	if step > 0 {
		dec := stepDecimals(step)
		pow := math.Pow(10, float64(dec))
		snapped := lo + math.Round((v-lo)/step)*step
		snapped = math.Round(snapped*pow) / pow
		if snapped < lo {
			snapped = lo
		}
		if snapped > hi {
			snapped = hi
		}
		return snapped
	}
	return v
}
