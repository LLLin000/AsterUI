package geo

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/tokens"
)

// RatioSegment defines one proportional segment inside RatioBar.
type RatioSegment struct {
	Fraction float32
	Color    s.Color
	Label    string
}

type ratioConfig struct {
	height   float32
	width    float32
	overfill float32
	label    string
}

// RatioOption configures RatioBar.
type RatioOption func(*ratioConfig)

// WithRatioHeight sets the bar thickness in DIPs (default 6).
func WithRatioHeight(px float32) RatioOption {
	return func(c *ratioConfig) {
		if px > 0 {
			c.height = px
		}
	}
}

// WithRatioWidth sets a fixed bar width in DIPs (0 = fluid s.Fill).
func WithRatioWidth(px float32) RatioOption {
	return func(c *ratioConfig) {
		if px >= 0 {
			c.width = px
		}
	}
}

// WithOverfill appends a dashed dead-volume extension cap cleanly separated by a 2px gap.
func WithOverfill(frac float32) RatioOption {
	return func(c *ratioConfig) {
		if frac > 0 {
			c.overfill = frac
		} else {
			c.overfill = 0
		}
	}
}

// WithRatioLabel sets an accessible element label.
func WithRatioLabel(label string) RatioOption {
	return func(c *ratioConfig) {
		c.label = label
	}
}

// RatioBar renders a fluid pill-capped proportional tube where trace segments (<2%)
// remain at least 2px wide, with optional dashed +overfill extension cap.
func RatioBar(tok tokens.Tokens, segments []RatioSegment, opts ...RatioOption) ui.Element {
	cfg := ratioConfig{
		height: 6,
		label:  "Ratio",
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	styleAttrs := []s.Attr{s.Height(cfg.height)}
	if cfg.width > 0 {
		overW := float32(0)
		if cfg.overfill > 0 {
			overW = max32(14, min32(32, cfg.width*clamp01(cfg.overfill))) + 2
		}
		styleAttrs = append(styleAttrs, s.Width(cfg.width+overW), s.NoShrink(true))
	} else {
		styleAttrs = append(styleAttrs, s.Width(s.Fill), s.MinWidth(0))
	}

	// Copy segments so Draw closure captures stable data.
	segs := make([]RatioSegment, len(segments))
	copy(segs, segments)

	return ui.Box().
		Label(cfg.label).
		Style(styleAttrs...).
		Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 0 {
				return
			}
			const gap float32 = 2.0
			mainW := r.W
			overW := float32(0)
			if cfg.overfill > 0 {
				overFrac := clamp01(cfg.overfill)
				if overFrac < 0.08 {
					overFrac = 0.08
				}
				overW = max32(14, min32(32, r.W*overFrac/(1+overFrac)))
				if overW+gap+12 < r.W {
					mainW = r.W - overW - gap
				} else {
					overW = 0
				}
			}

			// Recessed soft tube background.
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: mainW, H: r.H}, tok.Fill2, float32(tok.PillRadius))

			// Draw proportional segments with guaranteed >=2px trace visibility.
			curX := r.X
			rightEdge := r.X + mainW
			visibleCount := 0
			for _, seg := range segs {
				if seg.Fraction > 0 {
					visibleCount++
				}
			}
			drawn := 0
			for _, seg := range segs {
				if seg.Fraction <= 0 {
					continue
				}
				drawn++
				col := seg.Color
				if !col.IsSet() {
					col = tok.Accent
				}
				sw := mainW * seg.Fraction
				if seg.Fraction < 0.02 || sw < 2 {
					sw = 2
				}
				if curX >= rightEdge {
					break
				}
				if curX+sw > rightEdge {
					sw = rightEdge - curX
				}
				segGap := float32(0)
				if drawn < visibleCount && sw > 3.5 {
					segGap = 1.5
				}
				wd := max32(2, sw-segGap)
				if curX+wd > rightEdge {
					wd = rightEdge - curX
				}
				segR := ui.Rect{X: curX, Y: r.Y, W: wd, H: r.H}
				p.Fill(segR, col, float32(tok.PillRadius))
				if !tok.Dark && wd > 8 {
					p.Fill(ui.Rect{X: segR.X + 2, Y: segR.Y + 0.7, W: max32(0, wd-4), H: 1.0}, tok.SpecularRimTop.Alpha(0.24), float32(tok.PillRadius))
				}
				curX += wd + segGap
			}

			// Dashed +overfill dead-volume extension cap.
			if overW > 0 {
				or := ui.Rect{X: r.X + mainW + gap, Y: r.Y, W: overW, H: r.H}
				p.Fill(or, tok.Fill1, float32(tok.PillRadius))
				p.StrokeDashed(or, tok.TextMuted.Alpha(0.55), float32(tok.PillRadius), 1)
			}
		})
}
