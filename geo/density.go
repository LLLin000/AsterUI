package geo

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/tokens"
)

// DensityStyle selects the geometry of DensityMeter.
type DensityStyle uint8

const (
	DensityFluid    DensityStyle = iota // Smooth rounded capsule meter (Style 2 default)
	DensityDiscrete                     // Discrete N-bar meter
)

type densityConfig struct {
	style  DensityStyle
	bars   int
	width  float32
	height float32
	color  s.Color
	label  string
}

// DensityOption configures DensityMeter.
type DensityOption func(*densityConfig)

// WithDensityStyle switches between DensityFluid (default) and DensityDiscrete.
func WithDensityStyle(style DensityStyle) DensityOption {
	return func(c *densityConfig) {
		c.style = style
	}
}

// WithDensityBars sets the bar count for DensityDiscrete (default 5).
func WithDensityBars(n int) DensityOption {
	return func(c *densityConfig) {
		if n > 0 {
			c.bars = n
		}
	}
}

// WithDensityWidth sets the meter width in DIPs (default 36).
func WithDensityWidth(px float32) DensityOption {
	return func(c *densityConfig) {
		if px > 0 {
			c.width = px
		}
	}
}

// WithDensityHeight sets the meter height in DIPs (default 6).
func WithDensityHeight(px float32) DensityOption {
	return func(c *densityConfig) {
		if px > 0 {
			c.height = px
		}
	}
}

// WithDensityColor overrides the active fill color.
func WithDensityColor(col s.Color) DensityOption {
	return func(c *densityConfig) {
		c.color = col
	}
}

// WithDensityLabel sets an accessible element label.
func WithDensityLabel(label string) DensityOption {
	return func(c *densityConfig) {
		c.label = label
	}
}

// DensityMeter renders a compact level meter as either a smooth capsule
// (DensityFluid, default) or discrete N-bar meter (DensityDiscrete).
// Automatically tints tok.Warning when frac <= 0.25 unless WithDensityColor is set.
func DensityMeter(tok tokens.Tokens, frac float32, opts ...DensityOption) ui.Element {
	cfg := densityConfig{
		style:  DensityFluid,
		bars:   5,
		width:  36,
		height: 6,
		label:  "Density Meter",
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	f := clamp01(frac)
	tone := tok.TextMuted.Alpha(0.75)
	if f <= 0.25 {
		tone = tok.Warning
	}
	if cfg.color.IsSet() {
		tone = cfg.color
	}

	return ui.Box().
		Label(cfg.label).
		Style(s.Width(cfg.width), s.Height(cfg.height), s.NoShrink(true)).
		Draw(func(p *ui.Painter, r ui.Rect) {
			if cfg.style == DensityDiscrete {
				n := cfg.bars
				const gap float32 = 2.0
				barW := (r.W - float32(n-1)*gap) / float32(n)
				if barW < 2 {
					barW = 2
				}
				lit := int(math.Ceil(float64(f * float32(n))))
				if f == 0 {
					lit = 0
				}
				for i := 0; i < n; i++ {
					bx := r.X + float32(i)*(barW+gap)
					col := tok.Fill2
					if i < lit {
						col = tone
					}
					p.Fill(ui.Rect{X: bx, Y: r.Y, W: barW, H: r.H}, col, 2)
				}
				return
			}

			// Fluid rounded capsule meter.
			p.Fill(r, tok.Fill2, float32(tok.PillRadius))
			if f > 0 {
				w := max32(r.H, r.W*f)
				if w > r.W {
					w = r.W
				}
				p.Fill(ui.Rect{X: r.X, Y: r.Y, W: w, H: r.H}, tone, float32(tok.PillRadius))
				if !tok.Dark && w > 8 {
					p.Fill(ui.Rect{X: r.X + 2, Y: r.Y + 0.8, W: w - 4, H: 1.0}, tok.SpecularRimTop.Alpha(0.24), float32(tok.PillRadius))
				}
			}
		})
}
