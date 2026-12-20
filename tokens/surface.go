package tokens

import (
	"runtime"
	"time"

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

// ScrollEdgeKind selects the position and frost mode of ApplyScrollEdgeGlass.
type ScrollEdgeKind uint8

const (
	ScrollEdgeTopSoft    ScrollEdgeKind = iota // Soft progressive fade under a floating top bar (default)
	ScrollEdgeBottomSoft                       // Soft progressive fade above a floating bottom bar
	ScrollEdgeTopHard                          // Uniform frosted blur + hairline under a top bar
	ScrollEdgeBottomHard                       // Uniform frosted blur + hairline above a bottom bar
)

// ApplyChromeGlass equips top bars with crisp Liquid Glass refraction on desktop
// (subtle specular rim, zero muddy shadows) and a clean opaque-leaning surface on
// mobile or when Liquid Glass is disabled.
func ApplyChromeGlass(el ui.Element, tok Tokens, interactive bool) ui.Element {
	if tok.LiquidGlass && !isMobileFastSurface() {
		if tok.Dark {
			el.Style(
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(tok.SpecularRimTop),
			)
			return el.Material(glass.Glass{
				Style:       glass.Regular,
				Clarity:     0.35,
				Tint:        tok.Surface.Alpha(0.28),
				Interactive: interactive,
			})
		}
		el.Style(
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(tok.BorderSubtle),
		)
		return el.Material(glass.Glass{
			Style:       glass.Regular,
			Clarity:     0.35,
			Tint:        tok.Surface.Alpha(0.24),
			Interactive: interactive,
		})
	}
	if tok.Dark {
		return el.Style(
			s.Background(tok.Surface.Alpha(0.95)),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(tok.BorderSubtle),
		)
	}
	return el.Style(
		s.Background(tok.Surface.Alpha(0.96)),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(tok.BorderSubtle),
	)
}

// ApplyCapsuleGlass equips floating pills/toolbars with crisp Liquid Glass
// refraction, whisper-subtle specular rim lighting, and zero muddy heavy shadows
// on desktop (graceful opaque-leaning translucent fill on mobile or when disabled).
func ApplyCapsuleGlass(el ui.Element, tok Tokens, interactive bool) ui.Element {
	if tok.LiquidGlass && !isMobileFastSurface() {
		if tok.Dark {
			el.Style(
				TopLitBorder(tok, 1),
				s.Shadow(s.BoxShadow{Y: 2, Blur: 10, Color: tok.ShadowAmbient}),
			)
			return el.Material(glass.Glass{
				Style:       glass.Regular,
				Tint:        tok.Surface.Alpha(0.26),
				Interactive: interactive,
			})
		}
		el.Style(
			s.BorderWidth(1),
			s.BorderColor(tok.SpecularRim),
			s.Shadow(s.BoxShadow{Y: 2, Blur: 10, Color: tok.ShadowAmbient}),
		)
		return el.Material(glass.Glass{
			Style:       glass.Regular,
			Tint:        tok.Surface.Alpha(0.22),
			Interactive: interactive,
		})
	}
	if tok.Dark {
		return el.Style(
			s.Background(tok.Elevated.Alpha(0.95)),
			TopLitBorder(tok, 1),
			s.Shadow(s.BoxShadow{Y: 4, Blur: 14, Color: tok.ShadowAmbient}),
		)
	}
	return el.Style(
		s.Background(tok.Surface.Alpha(0.96)),
		s.BorderWidth(1),
		s.BorderColor(tok.Border),
		s.Shadow(s.BoxShadow{Y: 4, Blur: 14, Color: tok.ShadowAmbient}),
	)
}

// NewLiquidGroup creates a macOS 26+ NSGlassEffectContainerView-style row whose
// child panes (registered via g.Pane(child)) optically merge into one continuous
// Liquid Glass surface when close together and separate cleanly when spaced apart.
func NewLiquidGroup(tok Tokens, radius ...float32) *glass.GroupElement {
	r := float32(tok.PillRadius)
	if len(radius) > 0 && radius[0] > 0 {
		r = radius[0]
	}
	tint := tok.Surface.Alpha(0.22)
	if tok.Dark {
		tint = tok.Surface.Alpha(0.26)
	}
	return glass.NewGroup(glass.Group{
		Style:  glass.Regular,
		Tint:   tint,
		Radius: r,
		Merge:  24,
	})
}

// ApplyLiquidGroup equips a container element with a unified Liquid Glass group
// surface (subtle specular rim + clean refraction on desktop, crisp translucent
// fallback when Liquid Glass is disabled or on mobile). For multi-capsule SDF
// merging of up to 8 adjacent panes, see NewLiquidGroup.
func ApplyLiquidGroup(el ui.Element, tok Tokens) ui.Element {
	if tok.LiquidGlass && !isMobileFastSurface() {
		tint := tok.Surface.Alpha(0.22)
		if tok.Dark {
			tint = tok.Surface.Alpha(0.26)
			el.Style(TopLitBorder(tok, 1))
		} else {
			el.Style(s.BorderWidth(1), s.BorderColor(tok.SpecularRim))
		}
		return el.Material(glass.Glass{
			Style:   glass.Regular,
			Clarity: 0.25,
			Tint:    tint,
		})
	}
	if tok.Dark {
		return el.Style(
			s.Background(tok.Elevated.Alpha(0.94)),
			TopLitBorder(tok, 1),
		)
	}
	return el.Style(
		s.Background(tok.Surface.Alpha(0.95)),
		s.BorderWidth(1),
		s.BorderColor(tok.Border),
	)
}

// ApplyScrollEdgeGlass equips an absolute-positioned overlay strip with macOS 26+
// progressive scroll edge fading or frosting under a floating top or bottom
// toolbar via glass.ScrollEdge. Defaults to ScrollEdgeTopSoft when edge is omitted.
func ApplyScrollEdgeGlass(el ui.Element, tok Tokens, edge ...ScrollEdgeKind) ui.Element {
	kind := ScrollEdgeTopSoft
	if len(edge) > 0 {
		kind = edge[0]
	}
	bottom := kind == ScrollEdgeBottomSoft || kind == ScrollEdgeBottomHard
	hard := kind == ScrollEdgeTopHard || kind == ScrollEdgeBottomHard
	if !tok.LiquidGlass || isMobileFastSurface() {
		if !hard {
			angle := float32(180)
			if bottom {
				angle = 0
			}
			return el.Style(ui.GradientFill(ui.LinearGradient{
				From:  tok.Canvas.Alpha(0.86),
				To:    tok.Canvas.Alpha(0),
				Angle: angle,
			}))
		}
		return el.Style(s.Background(tok.Canvas.Alpha(0.95)))
	}
	return el.Material(glass.ScrollEdge{
		Hard:       hard,
		Bottom:     bottom,
		Background: tok.Canvas,
	})
}

// ApplyLiquidCard equips an interactive card with a subtle top specular rim and
// fluid Oklab spring transitions across colors, border, pose, shadow, and size
// on hover and press.
func ApplyLiquidCard(el ui.Element, tok Tokens) ui.Element {
	cardSpring := ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 196 * time.Millisecond,
			Bounce:   0.105,
		},
		Oklab: true,
	}
	return el.Style(
		s.Background(tok.Surface),
		TopLitBorder(tok, 1),
		s.Radius(float32(tok.PanelRadius)),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: tok.ShadowAmbient}),
		s.Hover(
			s.Background(tok.Elevated),
			s.BorderColor(tok.BorderStrong),
			s.Y(-1),
			s.Shadow(s.BoxShadow{Y: 4, Blur: 12, Color: tok.ShadowAmbient}),
		),
		s.Pressed(
			s.Background(tok.SelectedRow),
			s.Scale(0.992),
			s.Y(0),
		),
		ui.Animate(&ui.Transition{
			Colors:    true,
			Pose:      true,
			Shadow:    true,
			Size:      true,
			Animation: cardSpring,
		}),
	)
}

// ApplyPanelGlass applies clean sheet/drawer frosted surfaces.
func ApplyPanelGlass(el ui.Element, tok Tokens, clarity float32) ui.Element {
	if tok.LiquidGlass && !isMobileFastSurface() {
		if tok.Dark {
			return el.Material(glass.Glass{
				Style:   glass.Regular,
				Clarity: clarity,
				Tint:    tok.Surface.Alpha(0.32),
			})
		}
		return el.Material(glass.Glass{
			Style:   glass.Regular,
			Clarity: clarity,
			Tint:    tok.Surface.Alpha(0.28),
		})
	}
	if tok.Dark {
		return el.Style(s.Background(tok.Surface.Alpha(0.96)))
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
