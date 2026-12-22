package interact

import (
	"fmt"
	"math"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/tokens"
)

// BrushMode selects MatrixBrush's active direct-manipulation gesture.
type BrushMode uint8

const (
	BrushModeSelect   BrushMode = iota // Rectangular selection sweep across wells.
	BrushModeGradient                  // Gradient-drag arrow (e.g. A1 -> A6) emitting MatrixGradientIntent.
)

// WellCoord identifies a zero-indexed (Row, Col) position inside a plate/matrix.
type WellCoord struct {
	Row int
	Col int
}

// MatrixGradientIntent maps directly to asterdoc.FillOp for declarative dilution series.
type MatrixGradientIntent struct {
	OriginWell  string
	EndWell     string
	Wells       []string
	TopVal      float64
	Factor      float64
	IncludeZero bool
}

// FormatWellID converts zero-indexed (row, col) to standard plate notation (e.g., 0,0 -> "A1").
func FormatWellID(row, col int) string {
	if row < 0 || col < 0 {
		return ""
	}
	return fmt.Sprintf("%c%d", rune('A'+row%26), col+1)
}

// ParseWellID parses standard plate notation (e.g. "A1", "H12") to zero-indexed WellCoord.
func ParseWellID(id string) (WellCoord, bool) {
	s := strings.TrimSpace(strings.ToUpper(id))
	if len(s) < 2 || s[0] < 'A' || s[0] > 'Z' {
		return WellCoord{}, false
	}
	row := int(s[0] - 'A')
	col := 0
	for i := 1; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return WellCoord{}, false
		}
		col = col*10 + int(s[i]-'0')
	}
	if col <= 0 {
		return WellCoord{}, false
	}
	return WellCoord{Row: row, Col: col - 1}, true
}

// ComputeWellPath computes the ordered well path from origin to end:
//   - Same row: linear horizontal sweep (e.g. A1 -> A6 or A6 -> A1)
//   - Same col: linear vertical sweep (e.g. A1 -> H1)
//   - Diagonal/rectangular: serpentine sweep across bounding box (row-major alternating direction)
//
// Any well present in excluded is omitted cleanly.
func ComputeWellPath(origin, end WellCoord, rows, cols int, excluded map[string]bool) []string {
	if rows <= 0 || cols <= 0 {
		return nil
	}
	r0 := int(clampF64(float64(origin.Row), 0, float64(rows-1)))
	c0 := int(clampF64(float64(origin.Col), 0, float64(cols-1)))
	r1 := int(clampF64(float64(end.Row), 0, float64(rows-1)))
	c1 := int(clampF64(float64(end.Col), 0, float64(cols-1)))

	var path []string
	push := func(r, c int) {
		id := FormatWellID(r, c)
		if excluded != nil && excluded[id] {
			return
		}
		path = append(path, id)
	}

	switch {
	case r0 == r1:
		step := 1
		if c1 < c0 {
			step = -1
		}
		for c := c0; c != c1+step; c += step {
			push(r0, c)
		}
	case c0 == c1:
		step := 1
		if r1 < r0 {
			step = -1
		}
		for r := r0; r != r1+step; r += step {
			push(r, c0)
		}
	default:
		rStep := 1
		if r1 < r0 {
			rStep = -1
		}
		forward := c1 >= c0
		cLo, cHi := c0, c1
		if cHi < cLo {
			cLo, cHi = cHi, cLo
		}
		for r := r0; r != r1+rStep; r += rStep {
			if forward {
				for c := cLo; c <= cHi; c++ {
					push(r, c)
				}
			} else {
				for c := cHi; c >= cLo; c-- {
					push(r, c)
				}
			}
			forward = !forward
		}
	}
	return path
}

// ComputeRectSelection returns all non-excluded wells inside the bounding box [origin, end].
func ComputeRectSelection(origin, end WellCoord, rows, cols int, excluded map[string]bool) []string {
	if rows <= 0 || cols <= 0 {
		return nil
	}
	rLo, rHi := int(clampF64(float64(origin.Row), 0, float64(rows-1))), int(clampF64(float64(end.Row), 0, float64(rows-1)))
	cLo, cHi := int(clampF64(float64(origin.Col), 0, float64(cols-1))), int(clampF64(float64(end.Col), 0, float64(cols-1)))
	if rHi < rLo {
		rLo, rHi = rHi, rLo
	}
	if cHi < cLo {
		cLo, cHi = cHi, cLo
	}
	var out []string
	for r := rLo; r <= rHi; r++ {
		for c := cLo; c <= cHi; c++ {
			id := FormatWellID(r, c)
			if excluded != nil && excluded[id] {
				continue
			}
			out = append(out, id)
		}
	}
	return out
}

// ComputeGradientPreview calculates serial dilution concentrations for each well in intent.Wells.
func ComputeGradientPreview(intent MatrixGradientIntent) map[string]float64 {
	res := make(map[string]float64, len(intent.Wells))
	n := len(intent.Wells)
	if n == 0 {
		return res
	}
	factor := intent.Factor
	if factor <= 0 {
		factor = 2.0
	}
	for i, well := range intent.Wells {
		if intent.IncludeZero && i == n-1 && n > 1 {
			res[well] = 0
			continue
		}
		res[well] = intent.TopVal / math.Pow(factor, float64(i))
	}
	return res
}

type matrixBrushConfig struct {
	id            string
	label         string
	rows          int
	cols          int
	mode          BrushMode
	topVal        float64
	factor        float64
	includeZero   bool
	unit          string
	cellSize      float32
	cellGap       float32
	pinnedWells   map[string]bool
	excludedWells map[string]bool
	locked        bool
	selectHooks   DragHooks[[]string]
	gradientHooks DragHooks[MatrixGradientIntent]
	ctrl          *SessionController
}

// MatrixBrushOption configures MatrixBrush.
type MatrixBrushOption func(*matrixBrushConfig)

// WithMatrixLabel sets an accessible label.
func WithMatrixLabel(label string) MatrixBrushOption {
	return func(c *matrixBrushConfig) { c.label = label }
}

// WithMatrixMode switches between rectangular selection sweep and gradient-drag arrow mode.
func WithMatrixMode(mode BrushMode) MatrixBrushOption {
	return func(c *matrixBrushConfig) { c.mode = mode }
}

// WithMatrixGradient sets the serial dilution defaults used in BrushModeGradient.
func WithMatrixGradient(topVal, factor float64, includeZero bool, unit string) MatrixBrushOption {
	return func(c *matrixBrushConfig) {
		c.topVal = topVal
		if factor > 0 {
			c.factor = factor
		}
		c.includeZero = includeZero
		c.unit = unit
	}
}

// WithMatrixCellMetrics configures well diameter and spacing in DIPs.
func WithMatrixCellMetrics(cellSize, gap float32) MatrixBrushOption {
	return func(c *matrixBrushConfig) {
		if cellSize >= 10 {
			c.cellSize = cellSize
		}
		if gap >= 2 {
			c.cellGap = gap
		}
	}
}

// WithMatrixPinnedWells marks wells that carry pinned provenance dots.
func WithMatrixPinnedWells(wells map[string]bool) MatrixBrushOption {
	return func(c *matrixBrushConfig) { c.pinnedWells = wells }
}

// WithMatrixExcludedWells marks excluded/blank wells rendered with hatched skip overlays.
func WithMatrixExcludedWells(wells map[string]bool) MatrixBrushOption {
	return func(c *matrixBrushConfig) { c.excludedWells = wells }
}

// WithMatrixLocked puts the matrix into read-only inspect mode.
func WithMatrixLocked(locked bool) MatrixBrushOption {
	return func(c *matrixBrushConfig) { c.locked = locked }
}

// WithMatrixSelectHooks attaches coalesced selection-sweep callbacks.
func WithMatrixSelectHooks(hooks DragHooks[[]string]) MatrixBrushOption {
	return func(c *matrixBrushConfig) { c.selectHooks = hooks }
}

// WithMatrixGradientHooks attaches coalesced gradient-drag callbacks emitting MatrixGradientIntent.
func WithMatrixGradientHooks(hooks DragHooks[MatrixGradientIntent]) MatrixBrushOption {
	return func(c *matrixBrushConfig) { c.gradientHooks = hooks }
}

// WithMatrixController attaches a SessionController for Ghost/Esc coordination.
func WithMatrixController(ctrl *SessionController) MatrixBrushOption {
	return func(c *matrixBrushConfig) { c.ctrl = ctrl }
}

// MatrixBrush is Verb 4: an interactive 2D plate/matrix gesture surface supporting
// rectangular selection sweeps, gradient-drag arrows (A1 -> A6) emitting MatrixGradientIntent,
// hatched skip overlays for ExcludedWells, and quiet provenance dots for PinnedWells.
func MatrixBrush(tok tokens.Tokens, rows, cols int, opts ...MatrixBrushOption) ui.Element {
	if rows <= 0 {
		rows = 4
	}
	if cols <= 0 {
		cols = 6
	}
	cfg := matrixBrushConfig{
		id:       autoHandleID("matrix"),
		label:    "Plate Matrix",
		rows:     rows,
		cols:     cols,
		mode:     BrushModeGradient,
		topVal:   100,
		factor:   2.0,
		unit:     "µM",
		cellSize: 22,
		cellGap:  4,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	pad := float32(tok.Spacing8)
	totalW := pad*2 + float32(cols)*cfg.cellSize + float32(cols-1)*cfg.cellGap
	totalH := pad*2 + float32(rows)*cfg.cellSize + float32(rows-1)*cfg.cellGap

	dragging := ui.NewSignal(false)
	originSig := ui.NewSignal(WellCoord{Row: -1, Col: -1})
	endSig := ui.NewSignal(WellCoord{Row: -1, Col: -1})
	hoverSig := ui.NewSignal(WellCoord{Row: -1, Col: -1})

	var activeStartIntent MatrixGradientIntent
	var activeStartSel []string

	hitCell := func(x, y float32) (WellCoord, bool) {
		step := cfg.cellSize + cfg.cellGap
		col := int((x - pad) / step)
		row := int((y - pad) / step)
		if row < 0 || row >= rows || col < 0 || col >= cols {
			return WellCoord{}, false
		}
		return WellCoord{Row: row, Col: col}, true
	}

	cellCenter := func(r ui.Rect, wc WellCoord) (float32, float32) {
		step := cfg.cellSize + cfg.cellGap
		return r.X + pad + float32(wc.Col)*step + cfg.cellSize/2,
			r.Y + pad + float32(wc.Row)*step + cfg.cellSize/2
	}

	buildIntent := func(orig, end WellCoord) MatrixGradientIntent {
		wells := ComputeWellPath(orig, end, rows, cols, cfg.excludedWells)
		return MatrixGradientIntent{
			OriginWell:  FormatWellID(orig.Row, orig.Col),
			EndWell:     FormatWellID(end.Row, end.Col),
			Wells:       wells,
			TopVal:      cfg.topVal,
			Factor:      cfg.factor,
			IncludeZero: cfg.includeZero,
		}
	}

	cancelDrag := func() {
		dragging.Set(false)
		originSig.Set(WellCoord{Row: -1, Col: -1})
		endSig.Set(WellCoord{Row: -1, Col: -1})
		if cfg.mode == BrushModeGradient {
			cfg.gradientHooks.emitCancel(activeStartIntent)
		} else {
			cfg.selectHooks.emitCancel(activeStartSel)
		}
		if cfg.ctrl != nil {
			cfg.ctrl.EndDrag(cfg.id, false, false)
		}
	}

	return ui.Column().Style(s.Gap(float32(tok.Spacing4)), s.NoShrink(true)).Children(func() {
		ui.Show(dragging.Get, func() {
			ui.Dynamic(func() {
				orig := originSig.Get()
				end := endSig.Get()
				if orig.Row < 0 || end.Row < 0 {
					return
				}
				if cfg.mode == BrushModeGradient {
					intent := buildIntent(orig, end)
					lbl := fmt.Sprintf("%s → %s", intent.OriginWell, intent.EndWell)
					dTxt := fmt.Sprintf("%d wells · ÷%s", len(intent.Wells), formatCompactNumber(intent.Factor))
					DeltaCaliperPill(tok, lbl, dTxt, false, false, "")
				} else {
					sel := ComputeRectSelection(orig, end, rows, cols, cfg.excludedWells)
					lbl := fmt.Sprintf("%s:%s", FormatWellID(orig.Row, orig.Col), FormatWellID(end.Row, end.Col))
					DeltaCaliperPill(tok, lbl, fmt.Sprintf("%d wells", len(sel)), false, false, "")
				}
			})
		})

		ui.Box().
			Label(cfg.label).
			Focusable().
			Style(
				s.Width(totalW),
				s.Height(totalH),
				s.Background(tok.Fill1),
				s.Radius(float32(tok.PanelRadius)),
				s.BorderWidth(1),
				s.BorderColor(tok.Line1),
				s.Cursor(func() s.CursorShape {
					if cfg.locked {
						return s.CursorNotAllowed
					}
					if cfg.mode == BrushModeGradient {
						return s.CursorCrosshair
					}
					return s.CursorCell
				}),
			).
			OnHover(func(in bool) {
				if !in {
					hoverSig.Set(WellCoord{Row: -1, Col: -1})
				}
			}).
			OnKey(func(k ui.KeyEvent) bool {
				if k.Key == ui.KeyEscape && dragging.Peek() {
					cancelDrag()
					return true
				}
				return false
			}).
			OnPointer(func(ev ui.PointerEvent) {
				wc, ok := hitCell(ev.X, ev.Y)
				switch ev.Kind {
				case ui.PointerPress:
					if cfg.locked || !ok {
						if cfg.locked {
							EmitHaptic(HapticError)
						}
						return
					}
					originSig.Set(wc)
					endSig.Set(wc)
					dragging.Set(true)
					if cfg.mode == BrushModeGradient {
						activeStartIntent = buildIntent(wc, wc)
						cfg.gradientHooks.emitBegin(activeStartIntent)
					} else {
						activeStartSel = ComputeRectSelection(wc, wc, rows, cols, cfg.excludedWells)
						cfg.selectHooks.emitBegin(activeStartSel)
					}
					if cfg.ctrl != nil {
						cfg.ctrl.BeginDrag(cfg.id, 0, cancelDrag)
					}
				case ui.PointerMove:
					if ok {
						hoverSig.Set(wc)
					}
					if !dragging.Peek() || !ok {
						return
					}
					prev := endSig.Peek()
					if wc == prev {
						return
					}
					endSig.Set(wc)
					EmitHaptic(HapticSelection)
					if cfg.mode == BrushModeGradient {
						intent := buildIntent(originSig.Peek(), wc)
						cfg.gradientHooks.emitPreview(intent)
					} else {
						sel := ComputeRectSelection(originSig.Peek(), wc, rows, cols, cfg.excludedWells)
						cfg.selectHooks.emitPreview(sel)
					}
				case ui.PointerRelease:
					if !dragging.Peek() {
						return
					}
					orig := originSig.Peek()
					end := endSig.Peek()
					dragging.Set(false)
					if cfg.mode == BrushModeGradient {
						finalIntent := buildIntent(orig, end)
						cfg.gradientHooks.emitCommit(activeStartIntent, finalIntent)
					} else {
						finalSel := ComputeRectSelection(orig, end, rows, cols, cfg.excludedWells)
						cfg.selectHooks.emitCommit(activeStartSel, finalSel)
					}
					if cfg.ctrl != nil {
						cfg.ctrl.EndDrag(cfg.id, true, true)
					}
				case ui.PointerCancel:
					if dragging.Peek() {
						cancelDrag()
					}
				}
			}).
			Draw(func(p *ui.Painter, r ui.Rect) {
				isDrag := dragging.Get()
				orig := originSig.Get()
				end := endSig.Get()
				hov := hoverSig.Get()

				previewVals := map[string]float64{}
				selectedSet := map[string]bool{}
				if isDrag && orig.Row >= 0 && end.Row >= 0 {
					if cfg.mode == BrushModeGradient {
						intent := buildIntent(orig, end)
						previewVals = ComputeGradientPreview(intent)
					} else {
						for _, id := range ComputeRectSelection(orig, end, rows, cols, cfg.excludedWells) {
							selectedSet[id] = true
						}
					}
				}

				for row := 0; row < rows; row++ {
					for col := 0; col < cols; col++ {
						wc := WellCoord{Row: row, Col: col}
						id := FormatWellID(row, col)
						cx, cy := cellCenter(r, wc)
						rad := cfg.cellSize * 0.42
						excluded := cfg.excludedWells != nil && cfg.excludedWells[id]
						pinned := cfg.pinnedWells != nil && cfg.pinnedWells[id]

						// Base well circle.
						fillCol := tok.Surface
						borderCol := tok.Line2
						if excluded {
							fillCol = tok.Fill2
							borderCol = tok.Line1
						} else if val, inGrad := previewVals[id]; inGrad {
							alpha := float32(0.18)
							if cfg.topVal > 0 {
								alpha = clampF32(float32(val/cfg.topVal)*0.72+0.14, 0.14, 0.86)
							}
							fillCol = tok.Accent.Alpha(alpha)
							borderCol = tok.Accent
						} else if selectedSet[id] {
							fillCol = tok.AccentSoftBg
							borderCol = tok.Accent
						}

						paintCircleFill(p, cx, cy, rad, fillCol)
						paintCircleStroke(p, cx, cy, rad, 1.0, borderCol)

						// Hatched skip overlay for excluded/blank wells.
						if excluded {
							d := rad * 0.62
							p.Line(cx-d, cy+d, cx+d, cy-d, 1.0, tok.TextMuted.Alpha(0.55))
							p.Line(cx-d*0.45, cy+d*0.85, cx+d*0.85, cy-d*0.45, 0.8, tok.TextMuted.Alpha(0.35))
						}

						// Quiet provenance dot for pinned wells.
						if pinned {
							paintCircleFill(p, cx+rad*0.65, cy-rad*0.65, 2.0, tok.Accent)
						}

						// Soft hover ring.
						if !isDrag && hov == wc && !excluded {
							paintCircleStroke(p, cx, cy, rad+1.5, 1.2, tok.Accent.Alpha(0.65))
						}
					}
				}

				// Live directional gradient arrow vector during gradient drag.
				if isDrag && cfg.mode == BrushModeGradient && orig.Row >= 0 && end.Row >= 0 && orig != end {
					x0, y0 := cellCenter(r, orig)
					x1, y1 := cellCenter(r, end)
					p.Line(x0, y0, x1, y1, 1.75, tok.Accent)
					// Arrowhead pointing to end well.
					ang := math.Atan2(float64(y1-y0), float64(x1-x0))
					const headLen float64 = 7.0
					for _, side := range []float64{-0.5, 0.5} {
						hx := x1 - float32(headLen*math.Cos(ang+side))
						hy := y1 - float32(headLen*math.Sin(ang+side))
						p.Line(x1, y1, hx, hy, 1.75, tok.Accent)
					}
					DrawGhostCircle(p, tok, x0, y0, cfg.cellSize*0.48)
				}
			})
	})
}
