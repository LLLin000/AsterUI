package tokens

import (
	"runtime"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func isMobileFastSurface() bool {
	return runtime.GOOS == "ios" || runtime.GOOS == "android"
}

// CanvasStyle returns the neutral editorial canvas background attribute.
func CanvasStyle(tok Tokens) s.Attr {
	return s.Background(tok.Canvas)
}

// SurfaceStyle returns a flat 1px bordered surface panel style.
func SurfaceStyle(tok Tokens) s.Attr {
	return s.Of(
		s.Background(tok.Surface),
		s.BorderWidth(1),
		s.BorderColor(tok.Border),
		s.Radius(float32(tok.PanelRadius)),
	)
}

// ElevatedStyle returns an elevated card/surface style with subtle hairline border.
func ElevatedStyle(tok Tokens) s.Attr {
	return s.Of(
		s.Background(tok.Elevated),
		s.BorderWidth(1),
		s.BorderColor(tok.BorderSubtle),
		s.Radius(float32(tok.PanelRadius)),
	)
}

// RecessedWellStyle returns the recessed inner depth style for segmented tracks,
// keycaps, empty wells, and sunken inputs.
func RecessedWellStyle(tok Tokens) s.Attr {
	if tok.Dark {
		return s.Of(
			s.Background(tok.RecessedWell),
			s.BorderWidth(0),
			s.Shadow(
				s.BoxShadow{Y: 1, Blur: 2, Color: tok.InsetShadow, Inset: true},
				s.BoxShadow{Y: -1, Color: tok.SpecularRimBottom, Inset: true},
			),
		)
	}
	return s.Of(
		s.Background(tok.RecessedWell),
		s.BorderWidth(0),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: tok.InsetShadow, Inset: true}),
	)
}

// TopLitBorder returns a top-lit specular border attribute in dark mode and a
// crisp 1px Border in light mode.
func TopLitBorder(tok Tokens, width float32) s.Attr {
	if width <= 0 {
		return s.Of()
	}
	if !tok.Dark {
		return s.Of(s.BorderWidth(width), s.BorderColor(tok.Border))
	}
	return s.Of(
		s.BorderWidth(width),
		s.BorderColor(tok.Border),
		ui.BorderGradient(ui.LinearGradient{
			Angle: 180,
			Stops: []ui.GradientStop{
				{Color: tok.SpecularRimTop, At: 0},
				{Color: tok.Border, At: 0.35},
				{Color: tok.SpecularRimBottom, At: 1},
			},
		}),
	)
}

// ApplyChromeGlass equips top bars with a crisp frosted surface on desktop
// and an opaque-leaning fast surface on mobile.
func ApplyChromeGlass(el ui.Element, tok Tokens, interactive bool) ui.Element {
	if tok.LiquidGlass && !isMobileFastSurface() {
		if tok.Dark {
			return el.Material(glass.Glass{
				Style:       glass.Clear,
				Tint:        s.RGBA(20, 22, 28, 0.86),
				Interactive: interactive,
			})
		}
		return el.Material(glass.Glass{
			Style:       glass.Regular,
			Tint:        tok.Surface.Alpha(0.76),
			Interactive: interactive,
		})
	}
	if tok.Dark {
		return el.Style(s.Background(s.RGBA(20, 22, 28, 0.94)))
	}
	return el.Style(s.Background(tok.Surface.Alpha(0.95)))
}

// ApplyCapsuleGlass equips floating pills/toolbars with shadow, border, and
// Liquid Glass on desktop (single-pass translucent fill on mobile).
func ApplyCapsuleGlass(el ui.Element, tok Tokens, interactive bool) ui.Element {
	if tok.Dark {
		el.Style(
			s.Shadow(s.BoxShadow{Y: 10, Blur: 30, Color: s.RGBA(0, 0, 0, 0.56)}),
			s.BorderWidth(1),
			s.BorderColor(s.RGBA(255, 255, 255, 0.14)),
		)
		if tok.LiquidGlass && !isMobileFastSurface() {
			return el.Material(glass.Glass{
				Style:       glass.Clear,
				Tint:        s.RGBA(24, 26, 33, 0.90),
				Interactive: interactive,
			})
		}
		return el.Style(s.Background(s.RGBA(24, 26, 34, 0.94)))
	}
	el.Style(
		s.Shadow(s.BoxShadow{Y: 8, Blur: 28, Color: s.RGBA(0, 0, 0, 0.11)}),
		s.BorderWidth(1),
		s.BorderColor(tok.Border),
	)
	if tok.LiquidGlass && !isMobileFastSurface() {
		return el.Material(glass.Glass{
			Style:       glass.Regular,
			Tint:        tok.Surface.Alpha(0.88),
			Interactive: interactive,
		})
	}
	return el.Style(s.Background(tok.Surface.Alpha(0.96)))
}

// ApplyPanelGlass applies clean sheet/drawer frosted surfaces.
func ApplyPanelGlass(el ui.Element, tok Tokens, clarity float32) ui.Element {
	if tok.LiquidGlass && !isMobileFastSurface() {
		if tok.Dark {
			return el.Material(glass.Glass{
				Style:   glass.Clear,
				Clarity: clarity,
				Tint:    s.RGBA(20, 22, 28, 0.92),
			})
		}
		return el.Material(glass.Glass{
			Style:   glass.Regular,
			Clarity: clarity,
			Tint:    tok.Surface.Alpha(0.86),
		})
	}
	if tok.Dark {
		return el.Style(s.Background(s.RGBA(20, 22, 28, 0.96)))
	}
	return el.Style(s.Background(tok.Surface.Alpha(0.97)))
}

// ApplyAccentGlass gives primary CTA buttons a clean tinted glass or solid accent fill.
func ApplyAccentGlass(el ui.Element, tok Tokens, interactive bool) ui.Element {
	if tok.LiquidGlass && !isMobileFastSurface() {
		return el.Material(glass.Glass{
			Style:       glass.Regular,
			Tint:        tok.Accent.Alpha(0.88),
			Interactive: interactive,
		})
	}
	return el.Style(s.Background(tok.Accent))
}
