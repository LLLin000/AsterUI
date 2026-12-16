// Package craft provides AsterUI's signature high-craft surfaces, optical
// alignment primitives, motion-driven controls, safe-triangle context menus,
// and mobile-spec overlays built natively on MyGo v1.0.0-beta.4.
package craft

import (
	"strings"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/motion"
	"github.com/LLLin000/AsterUI/tokens"
)

// Elevation mirrors Zed GPUI's ElevationIndex for consistent surface hierarchy,
// ambient shadows, borders, and dark-mode specular top highlights.
type Elevation uint8

const (
	LevelCanvas Elevation = iota
	LevelSurface
	LevelCard
	LevelFloating
	LevelModal
)

// TopLitBorder returns a top-lit specular border attribute in dark mode and a
// crisp border in light mode.
func TopLitBorder(tok tokens.Tokens, width float32) s.Attr {
	return tokens.TopLitBorder(tok, width)
}

// ElevationStyle returns the composed surface style attribute for level,
// including dark-mode top-lit specular borders on LevelSurface and above.
func ElevationStyle(tok tokens.Tokens, level Elevation) s.Attr {
	var attrs []s.Attr
	switch level {
	case LevelCanvas:
		attrs = append(attrs, s.Background(tok.Canvas))
	case LevelSurface:
		attrs = append(attrs,
			s.Background(tok.Surface),
			s.Radius(float32(tok.PanelRadius)),
			s.BorderWidth(1),
			s.BorderColor(tok.BorderSubtle),
		)
		if tok.Dark {
			attrs = append(attrs, TopLitBorder(tok, 1))
		} else {
			attrs = append(attrs, s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: tok.ShadowAmbient}))
		}
	case LevelCard:
		attrs = append(attrs,
			s.Background(tok.Surface),
			s.Radius(float32(tok.PanelRadius)),
			s.BorderWidth(1),
			s.BorderColor(tok.BorderSubtle),
		)
		if tok.Dark {
			attrs = append(attrs,
				TopLitBorder(tok, 1),
				s.Shadow(s.BoxShadow{Y: 2, Blur: 10, Color: tok.ShadowAmbient}),
			)
		} else {
			attrs = append(attrs, s.Shadow(s.BoxShadow{Y: 2, Blur: 8, Color: tok.ShadowAmbient}))
		}
	case LevelFloating:
		attrs = append(attrs,
			s.Background(tok.Surface),
			s.Radius(float32(tok.DialogRadius)),
			s.BorderWidth(1),
			s.BorderColor(tok.Border),
		)
		if tok.Dark {
			attrs = append(attrs,
				TopLitBorder(tok, 1),
				s.Shadow(s.BoxShadow{Y: 10, Blur: 30, Color: tok.ShadowColor}),
			)
		} else {
			attrs = append(attrs, s.Shadow(
				s.BoxShadow{Y: 2, Blur: 6, Color: tok.ShadowAmbient},
				s.BoxShadow{Y: 8, Blur: 26, Color: tok.ShadowAmbient},
			))
		}
	case LevelModal:
		attrs = append(attrs,
			s.Background(tok.Surface),
			s.Radius(float32(tok.DialogRadius)),
			s.BorderWidth(1),
			s.BorderColor(tok.BorderStrong),
		)
		if tok.Dark {
			attrs = append(attrs,
				TopLitBorder(tok, 1),
				s.Shadow(s.BoxShadow{Y: 18, Blur: 48, Color: tok.ShadowColor}),
			)
		} else {
			attrs = append(attrs, s.Shadow(s.BoxShadow{Y: 16, Blur: 44, Color: tok.ShadowColor}))
		}
	}
	return s.Of(attrs...)
}

// ApplyElevation applies level's surface style (and desktop Liquid Glass for
// floating/modal surfaces when enabled) to el without overwriting its layout
// direction.
func ApplyElevation(el ui.Element, tok tokens.Tokens, level Elevation) ui.Element {
	el.Style(ElevationStyle(tok, level))
	if tok.LiquidGlass && !isMobileOS() {
		switch level {
		case LevelFloating:
			el.Material(glass.Glass{Tint: tok.Surface.Alpha(0.95)})
		case LevelModal:
			if !tok.Dark {
				el.Material(glass.Glass{Tint: tok.Surface.Alpha(0.96)})
			}
		}
	}
	return el
}

// ElevationCard returns a column surface styled at LevelCard with a 1px
// subtle border, ambient shadow, and dark-mode top-lit specular rim.
func ElevationCard(tok tokens.Tokens) ui.Element {
	return ApplyElevation(ui.Column(), tok, LevelCard)
}

// ElevationFloating returns a column surface styled at LevelFloating with
// elevated shadow, crisp border, optional Liquid Glass, and dark-mode top-lit rim.
func ElevationFloating(tok tokens.Tokens) ui.Element {
	return ApplyElevation(ui.Column(), tok, LevelFloating)
}

// ElevationModal returns a column surface styled at LevelModal for drawers,
// sheets, and modal dialogs.
func ElevationModal(tok tokens.Tokens) ui.Element {
	return ApplyElevation(ui.Column(), tok, LevelModal)
}

// RecessedWellStyle returns the borderless sunken inner depth style for
// segmented tracks, keycaps, and empty icon wells.
func RecessedWellStyle(tok tokens.Tokens) s.Attr {
	return s.Of(
		tokens.RecessedWellStyle(tok),
		s.Radius(float32(tok.ControlRadius)),
		s.BorderWidth(0),
	)
}

// RecessedWell returns a row container styled as a sunken inner well.
func RecessedWell(tok tokens.Tokens) ui.Element {
	return ui.Row().BaseStyle(s.Direction(s.Horizontal), RecessedWellStyle(tok))
}

// IconBox renders icon centered inside a fixed 24x24 optical alignment frame
// (scaled by tok.IconBoxSize) using tok.IconMd (18px) so varying SVG glyph
// aspect ratios stay optically aligned.
func IconBox(tok tokens.Tokens, icon *ui.SVG, color s.Color) ui.Element {
	return IconBoxSized(tok, icon, float32(tok.IconBoxSize), float32(tok.IconMd), color)
}

// IconBoxSized renders icon centered inside a fixed boxSize x boxSize transparent frame.
func IconBoxSized(tok tokens.Tokens, icon *ui.SVG, boxSize, iconSize float32, color s.Color) ui.Element {
	if boxSize <= 0 {
		boxSize = float32(tok.IconBoxSize)
	}
	if iconSize <= 0 {
		iconSize = float32(tok.IconMd)
	}
	box := ui.Box().BaseStyle(
		s.Width(boxSize),
		s.Height(boxSize),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
	)
	if icon != nil {
		box.Children(func() {
			ui.Icon(icon).Style(
				s.Width(iconSize),
				s.Height(iconSize),
				s.TextColor(color),
			)
		})
	}
	return box
}

// ShortcutKeycaps renders tactile recessed keyboard shortcut keycaps using
// RecessedWell styling, tabular numerals (tnum), and concentric inner radii.
func ShortcutKeycaps(tok tokens.Tokens, keys ...string) ui.Element {
	pad := tok.Spacing4 / 2
	capRad := tok.InnerControlRadius(pad)
	return ui.Row().BaseStyle(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(float32(tok.Spacing4)),
		s.NoShrink(true),
	).Children(func() {
		for _, raw := range keys {
			k := strings.TrimSpace(raw)
			if k == "" {
				continue
			}
			ui.Row().Style(
				RecessedWellStyle(tok),
				s.Padding(float32(pad), float32(tok.Spacing8)),
				s.Radius(capRad),
				s.Align(s.Center),
				s.Justify(s.Center),
			).Children(func() {
				ui.Text(k).Style(
					s.FontSize(float32(tok.TextMeta)),
					s.FontFeatures("tnum"),
					s.TextColor(tok.TextMuted),
					s.SingleLine(true),
				)
			})
		}
	})
}

// Keycap renders a single shortcut label or chord (e.g., "Ctrl+K" or "Ctrl+K / Ctrl+O")
// as tactile keyboard keycap pills.
func Keycap(tok tokens.Tokens, chord string) ui.Element {
	chord = strings.TrimSpace(chord)
	if chord == "" {
		return ui.Row()
	}
	alts := strings.Split(chord, "/")
	return ui.Row().BaseStyle(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(float32(tok.Spacing4)),
		s.NoShrink(true),
	).Children(func() {
		for ai, alt := range alts {
			alt = strings.TrimSpace(alt)
			if alt == "" {
				continue
			}
			if ai > 0 {
				ui.Text("/").Style(
					s.FontSize(float32(tok.TextMeta)),
					s.TextColor(tok.TextMuted),
					s.SingleLine(true),
				)
			}
			keys := strings.Split(alt, "+")
			ui.Row().Style(s.Align(s.Center), s.Gap(2)).Children(func() {
				for _, k := range keys {
					k = strings.TrimSpace(k)
					if k == "" {
						continue
					}
					keyPadY := float32(tok.Spacing4) * 0.5
					ui.Row().Style(
						RecessedWellStyle(tok),
						s.Padding(keyPadY, float32(tok.Spacing4)),
						s.Radius(float32(tok.ControlRadius)),
						s.Align(s.Center),
						s.Justify(s.Center),
					).Children(func() {
						ui.Text(k).Style(
							s.FontSize(float32(tok.TextMeta)),
							s.TextColor(tok.TextMuted),
							s.FontFeatures("tnum"),
							s.SingleLine(true),
						)
					})
				}
			})
		}
	})
}

// BannerTone classifies inline feedback banners.
type BannerTone uint8

const (
	BannerInfo BannerTone = iota
	BannerSuccess
	BannerWarning
	BannerDanger
)

// EmptyBannerOptions configures EmptyBanner.
type EmptyBannerOptions struct {
	Icon        *ui.SVG
	Title       string
	Subtitle    string
	ActionLabel string
	Shortcuts   []string
	OnAction    func()
}

// EmptyBanner renders a calm 90/10 empty state card with a recessed icon well,
// clear title/subtitle hierarchy, optional primary CTA button, and optional ShortcutKeycaps.
func EmptyBanner(tok tokens.Tokens, opts EmptyBannerOptions) ui.Element {
	wellSize := float32(tok.Spacing32) + float32(tok.Spacing8)
	return ElevationCard(tok).BaseStyle(
		ElevationStyle(tok, LevelCard),
		s.Width(s.Fill),
		s.Padding(float32(tok.Spacing24), float32(tok.Spacing16)),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(float32(tok.Spacing8)),
	).Children(func() {
		if opts.Icon != nil {
			ui.Box().Style(
				RecessedWellStyle(tok),
				s.Width(wellSize),
				s.Height(wellSize),
				s.Radius(float32(tok.PanelRadius)),
				s.Align(s.Center),
				s.Justify(s.Center),
			).Children(func() {
				ui.Icon(opts.Icon).Style(
					s.Width(float32(tok.IconLg)),
					s.Height(float32(tok.IconLg)),
					s.TextColor(tok.TextMuted),
				)
			})
		}
		if opts.Title != "" {
			ui.Text(opts.Title).Style(
				s.FontSize(float32(tok.TextBody)),
				s.FontWeight(s.Semibold),
				s.TextColor(tok.Text),
				s.TextAlign(s.Center),
			)
		}
		if opts.Subtitle != "" {
			ui.Text(opts.Subtitle).Style(
				s.FontSize(float32(tok.TextMeta)),
				s.TextColor(tok.TextMuted),
				s.TextAlign(s.Center),
			)
		}
		if opts.ActionLabel != "" && opts.OnAction != nil {
			ui.ButtonBase().Label(opts.ActionLabel).OnClick(opts.OnAction).Style(
				motion.TactilePress(),
				s.MinHeight(float32(tok.ButtonHeight)),
				s.Padding(0, float32(tok.Spacing16)),
				s.Radius(float32(tok.ControlRadius)),
				s.Background(tok.Accent),
				s.Hover(s.Background(tok.AccentHover)),
				s.Align(s.Center),
				s.Justify(s.Center),
			).Children(func() {
				ui.Text(opts.ActionLabel).Style(
					s.FontSize(float32(tok.TextData)),
					s.FontWeight(s.Semibold),
					s.TextColor(tok.AccentText),
					s.SingleLine(true),
				)
			})
		}
		if len(opts.Shortcuts) > 0 {
			ShortcutKeycaps(tok, opts.Shortcuts...)
		}
	})
}

// InlineBannerOptions configures InlineBanner.
type InlineBannerOptions struct {
	Icon        *ui.SVG
	Tone        BannerTone
	Message     string
	ActionLabel string
	OnAction    func()
}

// InlineBanner renders a token-backed inline status/feedback strip with optional action.
func InlineBanner(tok tokens.Tokens, opts InlineBannerOptions) ui.Element {
	bg, fg, bd := tok.InfoBg, tok.InfoText, tok.Border
	switch opts.Tone {
	case BannerSuccess:
		bg, fg, bd = tok.SuccessBg, tok.SuccessText, tok.Success
	case BannerWarning:
		bg, fg, bd = tok.WarningBg, tok.WarningText, tok.Warning
	case BannerDanger:
		bg, fg, bd = tok.DangerBg, tok.DangerText, tok.Danger
	}
	return ui.Row().BaseStyle(
		s.Direction(s.Horizontal),
		s.Width(s.Fill),
		s.Padding(float32(tok.Spacing8), float32(tok.Spacing12)),
		s.Radius(float32(tok.ControlRadius)),
		s.Background(bg),
		s.BorderWidth(1),
		s.BorderColor(bd),
		s.Align(s.Center),
		s.Gap(float32(tok.Spacing8)),
	).Children(func() {
		if opts.Icon != nil {
			ui.Icon(opts.Icon).Style(
				s.Width(float32(tok.IconSm)),
				s.Height(float32(tok.IconSm)),
				s.TextColor(fg),
				s.NoShrink(true),
			)
		}
		ui.Text(opts.Message).Style(
			s.FontSize(float32(tok.TextMeta)),
			s.TextColor(fg),
			s.Grow(1),
			s.MinWidth(0),
		)
		if opts.ActionLabel != "" && opts.OnAction != nil {
			ui.ButtonBase().Label(opts.ActionLabel).OnClick(opts.OnAction).Style(
				motion.TactilePress(),
				s.Padding(float32(tok.Spacing4), float32(tok.Spacing8)),
				s.Radius(float32(tok.ControlRadius)),
				s.Hover(s.Background(tok.GhostHover)),
				s.Pressed(s.Background(tok.GhostActive)),
				s.NoShrink(true),
			).Children(func() {
				ui.Text(opts.ActionLabel).Style(
					s.FontSize(float32(tok.TextMeta)),
					s.FontWeight(s.Semibold),
					s.TextColor(fg),
					s.SingleLine(true),
				)
			})
		}
	})
}

// MiddleTruncate shortens str to at most maxRunes Unicode runes while preserving
// both the leading prefix and trailing identifier/extension suffix around '…'.
func MiddleTruncate(str string, maxRunes int) string {
	if maxRunes <= 0 {
		return ""
	}
	runes := []rune(str)
	if len(runes) <= maxRunes {
		return str
	}
	if maxRunes == 1 {
		return "…"
	}
	if maxRunes == 2 {
		return string(runes[:1]) + "…"
	}
	avail := maxRunes - 1
	prefixLen := (avail + 1) / 2
	suffixLen := avail - prefixLen

	extLen := 0
	for i := len(runes) - 1; i >= 0 && len(runes)-i <= 10; i-- {
		if runes[i] == '.' {
			extLen = len(runes) - i
			break
		}
	}
	if extLen > 0 && suffixLen < extLen+4 && avail > extLen+8 {
		suffixLen = min(avail-4, extLen+5)
		prefixLen = avail - suffixLen
	}
	return string(runes[:prefixLen]) + "…" + string(runes[len(runes)-suffixLen:])
}
