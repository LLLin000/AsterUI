package geo

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/tokens"
)

// StatusState identifies the semantic glyph rendered by StatusGlyph.
type StatusState uint8

const (
	StatusDraft    StatusState = iota // Dashed ring (◌)
	StatusPlanned                     // Open hairline ring (○)
	StatusActive                      // Inset-gap pie ring (◐)
	StatusDone                        // Solid quiet monochrome check by default
	StatusExcluded                    // Slashed ring (⊘)
	StatusBlocked                     // Warning diamond alert (◈)
	StatusOverdue                     // Warning diamond alert (◈)
	StatusDanger                      // Danger diamond alert (◈)
	StatusLocked                      // Compact vector padlock
)

type statusConfig struct {
	size       float32
	boxSize    float32
	progress   float32
	signalDone bool
	color      s.Color
	label      string
}

// StatusOption configures StatusGlyph.
type StatusOption func(*statusConfig)

// WithStatusSize sets the glyph diameter in DIPs (default 14).
func WithStatusSize(px float32) StatusOption {
	return func(c *statusConfig) {
		if px > 0 {
			c.size = px
		}
	}
}

// WithStatusBoxSize wraps the glyph centered inside a square optical box (e.g. tok.IconBoxSize).
func WithStatusBoxSize(px float32) StatusOption {
	return func(c *statusConfig) {
		if px > 0 {
			c.boxSize = px
		}
	}
}

// WithStatusProgress sets the fill fraction for StatusActive (default 0.50).
func WithStatusProgress(frac float32) StatusOption {
	return func(c *statusConfig) {
		c.progress = clamp01(frac)
	}
}

// WithSignalDone opts StatusDone into tok.Success (reserved strictly for active QC pass).
// By default StatusDone uses quiet monochrome tok.TextMuted.Alpha(0.55) (Decision 2.A).
func WithSignalDone() StatusOption {
	return func(c *statusConfig) {
		c.signalDone = true
	}
}

// WithStatusColor overrides the primary glyph ink color.
func WithStatusColor(col s.Color) StatusOption {
	return func(c *statusConfig) {
		c.color = col
	}
}

// WithStatusLabel sets an accessible element label.
func WithStatusLabel(label string) StatusOption {
	return func(c *statusConfig) {
		c.label = label
	}
}

func defaultStatusLabel(state StatusState) string {
	switch state {
	case StatusDraft:
		return "Draft"
	case StatusPlanned:
		return "Planned"
	case StatusActive:
		return "Active"
	case StatusDone:
		return "Done"
	case StatusExcluded:
		return "Excluded"
	case StatusBlocked:
		return "Blocked"
	case StatusOverdue:
		return "Overdue"
	case StatusDanger:
		return "Danger"
	case StatusLocked:
		return "Locked"
	default:
		return "Status"
	}
}

func drawStatusGlyph(p *ui.Painter, tok tokens.Tokens, state StatusState, cx, cy, size float32, cfg statusConfig) {
	rad := size * 0.415
	strokeW := max32(1.2, min32(1.5, size*0.095))
	cutout := tok.Surface

	switch state {
	case StatusDraft:
		col := tok.TextMuted.Alpha(0.58)
		if cfg.color.IsSet() {
			col = cfg.color
		}
		cp := &ui.Path{}
		cp.Circle(cx, cy, rad)
		cp.Dash(0, 2.0, 2.0)
		p.StrokePath(cp, strokeW, col)

	case StatusPlanned:
		col := tok.TextMuted.Alpha(0.68)
		if cfg.color.IsSet() {
			col = cfg.color
		}
		strokeCircle(p, cx, cy, rad, strokeW, col)

	case StatusActive:
		col := tok.Accent
		if cfg.color.IsSet() {
			col = cfg.color
		}
		drawPieRing(p, cx, cy, size, cfg.progress, col)

	case StatusDone:
		col := tok.TextMuted.Alpha(0.55)
		if cfg.signalDone {
			col = tok.Success
		}
		if cfg.color.IsSet() {
			col = cfg.color
		}
		fillCircle(p, cx, cy, rad, col)
		p.StrokePath(checkPath(cx, cy, size*0.58), max32(1.25, strokeW), cutout)

	case StatusExcluded:
		col := tok.TextMuted.Alpha(0.58)
		if cfg.color.IsSet() {
			col = cfg.color
		}
		strokeCircle(p, cx, cy, rad, strokeW, col)
		p.Line(cx-rad*0.56, cy+rad*0.56, cx+rad*0.56, cy-rad*0.56, strokeW, col)

	case StatusBlocked, StatusOverdue:
		col := tok.Warning
		if cfg.color.IsSet() {
			col = cfg.color
		}
		p.FillPath(diamondPath(cx, cy, rad*0.96), col)
		fillCircle(p, cx, cy, max32(1.1, size*0.088), cutout)

	case StatusDanger:
		col := tok.Danger
		if cfg.color.IsSet() {
			col = cfg.color
		}
		p.FillPath(diamondPath(cx, cy, rad*0.96), col)
		fillCircle(p, cx, cy, max32(1.1, size*0.088), cutout)

	case StatusLocked:
		col := tok.TextMuted.Alpha(0.78)
		if cfg.color.IsSet() {
			col = cfg.color
		}
		bodyR := ui.Rect{
			X: cx - rad*0.68,
			Y: cy - rad*0.10,
			W: rad * 1.36,
			H: rad * 0.98,
		}
		p.Fill(bodyR, col, 1.6)
		p.StrokePath(arcPath(cx, cy-rad*0.10, rad*0.42, 180, 360), strokeW, col)
	}
}

// StatusGlyph renders a crisp GPU-vector status indicator honoring tokens.Tokens.
func StatusGlyph(tok tokens.Tokens, state StatusState, opts ...StatusOption) ui.Element {
	cfg := statusConfig{
		size:     14,
		progress: 0.50,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	boxW, boxH := cfg.size, cfg.size
	if cfg.boxSize > cfg.size {
		boxW, boxH = cfg.boxSize, cfg.boxSize
	}
	lbl := cfg.label
	if lbl == "" {
		lbl = defaultStatusLabel(state)
	}
	el := ui.Box().
		Label(lbl).
		Style(s.Width(boxW), s.Height(boxH), s.NoShrink(true)).
		Draw(func(p *ui.Painter, r ui.Rect) {
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			drawStatusGlyph(p, tok, state, cx, cy, cfg.size, cfg)
		})
	return el
}
