package geo

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/tokens"
)

// ProgressStyle chooses the visual geometry for ProgressRing.
type ProgressStyle uint8

const (
	StylePie  ProgressStyle = iota // True Things 3 2px inset-gap pie ring (default)
	StyleRing                      // Clean radial arc stroke (e.g. timers)
)

type progressConfig struct {
	style ProgressStyle
	size  float32
	warn  bool
	color s.Color
	label string
}

// ProgressOption configures ProgressRing.
type ProgressOption func(*progressConfig)

// WithProgressStyle switches between StylePie (default) and StyleRing.
func WithProgressStyle(style ProgressStyle) ProgressOption {
	return func(c *progressConfig) {
		c.style = style
	}
}

// WithCountdownWarn tints the ring with tok.Warning when warn is true.
func WithCountdownWarn(warn bool) ProgressOption {
	return func(c *progressConfig) {
		c.warn = warn
	}
}

// WithProgressColor sets an explicit ring/pie color.
func WithProgressColor(col s.Color) ProgressOption {
	return func(c *progressConfig) {
		c.color = col
	}
}

// WithProgressSize sets the diameter in DIPs (default 16).
func WithProgressSize(px float32) ProgressOption {
	return func(c *progressConfig) {
		if px > 0 {
			c.size = px
		}
	}
}

// WithProgressLabel sets an accessible element label.
func WithProgressLabel(label string) ProgressOption {
	return func(c *progressConfig) {
		c.label = label
	}
}

// ProgressRing renders either a Things 3 inset-gap pie ring (StylePie, default)
// or a clean radial arc built on ui.Path.Circle + Trim (StyleRing).
func ProgressRing(tok tokens.Tokens, frac float32, opts ...ProgressOption) ui.Element {
	cfg := progressConfig{
		style: StylePie,
		size:  16,
		label: "Progress",
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	f := clamp01(frac)
	tone := tok.Accent
	if cfg.warn {
		tone = tok.Warning
	}
	if cfg.color.IsSet() {
		tone = cfg.color
	}

	return ui.Box().
		Label(cfg.label).
		Style(s.Width(cfg.size), s.Height(cfg.size), s.NoShrink(true)).
		Draw(func(p *ui.Painter, r ui.Rect) {
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			if cfg.style == StyleRing {
				rad := cfg.size * 0.42
				trackW := float32(1.8)
				arcW := float32(2.6)
				if cfg.size <= 16 {
					trackW = 1.3
					arcW = 1.75
				}
				strokeCircle(p, cx, cy, rad, trackW, tok.Line2)
				if f > 0 {
					arc := &ui.Path{}
					arc.Circle(cx, cy, rad).Trim(0, f).Cap(ui.RoundCap)
					p.Transform(ui.Rotation(-90).Around(cx, cy), func() {
						p.StrokePath(arc, arcW, tone)
					})
				}
				if cfg.size >= 32 {
					p.Line(cx, cy-rad-3.5, cx, cy-rad-1.8, 1, tok.TextMuted.Alpha(0.55))
				}
				return
			}
			drawPieRing(p, cx, cy, cfg.size, f, tone)
		})
}
