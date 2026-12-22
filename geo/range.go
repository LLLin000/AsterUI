package geo

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/tokens"
)

// RangeFlag communicates an authoritative in-range or out-of-range status.
// Callers may pass Core RangeFlag directly via WithOutOfRangeState so UI
// never recomputes thresholds.
type RangeFlag uint8

const (
	RangeAuto  RangeFlag = iota // Derive visual tint from value vs [low, high]
	RangeIn                     // Authoritative in-range (tok.Accent)
	RangeBelow                  // Authoritative <LLOQ (tok.Danger)
	RangeAbove                  // Authoritative >ULOQ (tok.Warning)
)

type rangeConfig struct {
	flag      RangeFlag
	hasBounds bool
	minVal    float32
	maxVal    float32
	width     float32
	height    float32
	label     string
}

// RangeOption configures RangeGauge.
type RangeOption func(*rangeConfig)

// WithOutOfRangeState supplies an authoritative Core RangeFlag instead of
// deriving the visual state from value vs [low, high].
func WithOutOfRangeState(flag RangeFlag) RangeOption {
	return func(c *rangeConfig) {
		c.flag = flag
	}
}

// WithRangeBounds sets explicit visual domain bounds [minVal, maxVal].
func WithRangeBounds(minVal, maxVal float32) RangeOption {
	return func(c *rangeConfig) {
		if maxVal > minVal {
			c.hasBounds = true
			c.minVal = minVal
			c.maxVal = maxVal
		}
	}
}

// WithRangeWidth sets a fixed gauge width in DIPs (0 = fluid s.Fill).
func WithRangeWidth(px float32) RangeOption {
	return func(c *rangeConfig) {
		if px >= 0 {
			c.width = px
		}
	}
}

// WithRangeHeight sets the gauge height in DIPs (default 16).
func WithRangeHeight(px float32) RangeOption {
	return func(c *rangeConfig) {
		if px >= 12 {
			c.height = px
		}
	}
}

// WithRangeLabel sets an accessible element label.
func WithRangeLabel(label string) RangeOption {
	return func(c *rangeConfig) {
		c.label = label
	}
}

// RangeGauge renders a fluid 5px soft capsule track with an inner [low, high]
// calm band, crisp 1px [LLOQ / ULOQ] hairline ticks, and an elevated ring-bordered
// orb marker that auto-clamps visually past the ticks.
func RangeGauge(tok tokens.Tokens, value, low, high float32, opts ...RangeOption) ui.Element {
	cfg := rangeConfig{
		height: 16,
		label:  "Range Gauge",
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if high < low {
		low, high = high, low
	}

	effFlag := cfg.flag
	if effFlag == RangeAuto {
		switch {
		case value < low:
			effFlag = RangeBelow
		case value > high:
			effFlag = RangeAbove
		default:
			effFlag = RangeIn
		}
	}

	dotCol := tok.Accent
	switch effFlag {
	case RangeAbove:
		dotCol = tok.Warning
	case RangeBelow:
		dotCol = tok.Danger
	}

	// Visual domain maps [low, high] inside the track with breathing margin past ticks.
	span := high - low
	if span <= 0 {
		span = 1
	}
	var loTickFrac, hiTickFrac, valFrac float32
	if cfg.hasBounds {
		domSpan := cfg.maxVal - cfg.minVal
		loTickFrac = clamp01((low - cfg.minVal) / domSpan)
		hiTickFrac = clamp01((high - cfg.minVal) / domSpan)
		valFrac = clamp01((value - cfg.minVal) / domSpan)
	} else {
		loTickFrac = 0.20
		hiTickFrac = 0.80
		switch {
		case value < low:
			// Visually place past the left tick (proportional, clamped inside track ends).
			over := (low - value) / span
			valFrac = max32(0.02, loTickFrac-min32(0.18, 0.08+over*0.10))
		case value > high:
			// Visually place past the right tick (proportional, clamped inside track ends).
			over := (value - high) / span
			valFrac = min32(0.98, hiTickFrac+min32(0.18, 0.08+over*0.10))
		default:
			valFrac = loTickFrac + ((value-low)/span)*(hiTickFrac-loTickFrac)
		}
	}

	// Respect explicit flag visually if caller flagged out-of-range inside ticks.
	if cfg.flag == RangeBelow && valFrac >= loTickFrac {
		valFrac = max32(0.02, loTickFrac-0.08)
	} else if cfg.flag == RangeAbove && valFrac <= hiTickFrac {
		valFrac = min32(0.98, hiTickFrac+0.08)
	}

	styleAttrs := []s.Attr{s.Height(cfg.height)}
	if cfg.width > 0 {
		styleAttrs = append(styleAttrs, s.Width(cfg.width), s.NoShrink(true))
	} else {
		styleAttrs = append(styleAttrs, s.Width(s.Fill), s.MinWidth(0))
	}

	return ui.Box().
		Label(cfg.label).
		Style(styleAttrs...).
		Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 12 || r.H <= 0 {
				return
			}
			const padX float32 = 6
			cy := r.Y + r.H/2
			x0, x1 := r.X+padX, r.X+r.W-padX
			rw := x1 - x0
			xl := x0 + rw*loTickFrac
			xu := x0 + rw*hiTickFrac
			xp := x0 + rw*valFrac

			// Fluid 5px soft capsule track.
			p.Fill(ui.Rect{X: x0, Y: cy - 2.5, W: rw, H: 5}, tok.Fill2, float32(tok.PillRadius))
			// Calibrated [low, high] inner band.
			if xu > xl {
				p.Fill(ui.Rect{X: xl, Y: cy - 2.5, W: xu - xl, H: 5}, tok.Fill3, float32(tok.PillRadius))
			}
			// Crisp 1px [LLOQ and ULOQ] hairline end ticks.
			tickCol := tok.TextMuted.Alpha(0.50)
			p.Line(xl, cy-5.5, xl, cy+5.5, 1, tickCol)
			p.Line(xu, cy-5.5, xu, cy+5.5, 1, tickCol)

			// Elevated ring-bordered orb marker.
			orbR := float32(5.0)
			orbBg := tok.Surface
			orbRim := tok.BorderStrong.Alpha(0.65)
			if tok.Dark {
				orbBg = tok.Elevated
				orbRim = tok.SpecularRimTop
			}
			p.Shadow(
				ui.Rect{X: xp - orbR, Y: cy - orbR, W: orbR * 2, H: orbR * 2},
				float32(tok.PillRadius), 0, 1, 3, 0, tok.ShadowColor.Alpha(0.75),
			)
			fillCircle(p, xp, cy, orbR, orbBg)
			strokeCircle(p, xp, cy, orbR, 1.0, orbRim)
			fillCircle(p, xp, cy, 2.5, dotCol)
		})
}
