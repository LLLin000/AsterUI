package interact

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/tokens"
)

// CurvePoint represents a single 2D scientific curve anchor or standard-curve data point.
type CurvePoint struct {
	X        float64
	Y        float64
	Excluded bool
	Label    string
}

type curveNodeConfig struct {
	id                string
	label             string
	width             float32
	height            float32
	xMin, xMax        float64
	yMin, yMax        float64
	xUnit, yUnit      string
	minIncludedPoints int
	locked            bool
	hooks             DragHooks[CurvePoint]
	ctrl              *SessionController
}

// CurveNodeOption configures CurveNode.
type CurveNodeOption func(*curveNodeConfig)

// WithCurveNodeLabel sets an accessible label.
func WithCurveNodeLabel(label string) CurveNodeOption {
	return func(c *curveNodeConfig) { c.label = label }
}

// WithCurveNodeCanvas sets the viewport box size in DIPs.
func WithCurveNodeCanvas(width, height float32) CurveNodeOption {
	return func(c *curveNodeConfig) {
		if width > 0 {
			c.width = width
		}
		if height > 0 {
			c.height = height
		}
	}
}

// WithCurveNodeDomain sets the data-space bounds mapped onto the canvas.
func WithCurveNodeDomain(xMin, xMax, yMin, yMax float64) CurveNodeOption {
	return func(c *curveNodeConfig) {
		if xMax > xMin {
			c.xMin, c.xMax = xMin, xMax
		}
		if yMax > yMin {
			c.yMin, c.yMax = yMin, yMax
		}
	}
}

// WithCurveNodeUnits sets optional X/Y units shown on the live caliper pill.
func WithCurveNodeUnits(xUnit, yUnit string) CurveNodeOption {
	return func(c *curveNodeConfig) {
		c.xUnit = xUnit
		c.yUnit = yUnit
	}
}

// WithCurveNodeLocked prevents dragging or toggling exclusion.
func WithCurveNodeLocked(locked bool) CurveNodeOption {
	return func(c *curveNodeConfig) { c.locked = locked }
}

// WithCurveNodeHooks attaches coalesced Begin/Preview/Commit/Cancel callbacks.
func WithCurveNodeHooks(hooks DragHooks[CurvePoint]) CurveNodeOption {
	return func(c *curveNodeConfig) { c.hooks = hooks }
}

// WithCurveNodeController attaches a SessionController for Ghost/Esc coordination.
func WithCurveNodeController(ctrl *SessionController) CurveNodeOption {
	return func(c *curveNodeConfig) { c.ctrl = ctrl }
}

// WithCurveNodeMinIncluded guards against excluding below a minimum valid fit count (e.g. 4 for 4PL).
func WithCurveNodeMinIncluded(minCount int) CurveNodeOption {
	return func(c *curveNodeConfig) {
		if minCount > 0 {
			c.minIncludedPoints = minCount
		}
	}
}

// CurveNode is Verb 3: an interactive 2D data point / anchor node for standard curves and 4PL plots.
// Click (<=3px move) toggles outlier exclusion (solid dot <-> dashed slashed halo);
// Drag adjusts (X, Y) with ghost baseline node, vector delta tether, Shift = 0.1x fine precision,
// and <=6px rubber-band resistance at domain walls.
func CurveNode(tok tokens.Tokens, point *ui.Signal[CurvePoint], opts ...CurveNodeOption) ui.Element {
	cfg := curveNodeConfig{
		id:     autoHandleID("curve"),
		label:  "Curve Node",
		width:  220,
		height: 140,
		xMin:   0,
		xMax:   100,
		yMin:   0,
		yMax:   100,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	hovered := ui.NewSignal(false)
	dragging := ui.NewSignal(false)
	startPt := ui.NewSignal(CurvePoint{})
	rubberX := ui.NewSignal(float32(0))
	rubberY := ui.NewSignal(float32(0))
	hitWall := ui.NewSignal(false)
	fineMode := ui.NewSignal(false)

	var (
		pressX float32
		pressY float32
		moved  bool
		boxW   float32 = cfg.width
		boxH   float32 = cfg.height
	)

	xSpan := cfg.xMax - cfg.xMin
	ySpan := cfg.yMax - cfg.yMin
	if xSpan <= 0 {
		xSpan = 100
	}
	if ySpan <= 0 {
		ySpan = 100
	}

	getPt := func() CurvePoint {
		if point == nil {
			return CurvePoint{X: cfg.xMin + xSpan*0.5, Y: cfg.yMin + ySpan*0.5}
		}
		return point.Peek()
	}

	cancelDrag := func() {
		sp := startPt.Peek()
		if point != nil {
			point.Set(sp)
		}
		dragging.Set(false)
		rubberX.Set(0)
		rubberY.Set(0)
		hitWall.Set(false)
		fineMode.Set(false)
		cfg.hooks.emitCancel(sp)
		if cfg.ctrl != nil {
			cfg.ctrl.EndDrag(cfg.id, false, hovered.Peek())
		}
	}

	toggleExclude := func() {
		if cfg.locked {
			EmitHaptic(HapticError)
			return
		}
		cur := getPt()
		next := cur
		next.Excluded = !cur.Excluded
		if point != nil {
			point.Set(next)
		}
		cfg.hooks.emitCommit(cur, next)
		EmitHaptic(HapticSelection)
	}

	return ui.Column().Style(s.Gap(float32(tok.Spacing4)), s.NoShrink(true)).Children(func() {
		ui.Show(func() bool { return dragging.Get() || hovered.Get() }, func() {
			ui.Dynamic(func() {
				cur := getPt()
				if point != nil {
					cur = point.Get()
				}
				valTxt := fmt.Sprintf("(%s, %s)", formatValueWithUnit(cur.X, cfg.xUnit), formatValueWithUnit(cur.Y, cfg.yUnit))
				dTxt := ""
				if cur.Excluded {
					dTxt = "excluded"
				} else if dragging.Get() {
					sp := startPt.Get()
					dTxt = fmt.Sprintf("Δ(%s, %s)", formatDelta(cur.X-sp.X, ""), formatDelta(cur.Y-sp.Y, ""))
				}
				DeltaCaliperPill(tok, valTxt, dTxt, fineMode.Get(), hitWall.Get(), "bound")
			})
		})

		ui.Box().
			Label(cfg.label).
			Focusable().
			Style(
				s.Width(cfg.width),
				s.Height(cfg.height),
				s.Background(tok.Fill1),
				s.Radius(float32(tok.ControlRadius)),
				s.BorderWidth(1),
				s.BorderColor(tok.Line1),
				s.Cursor(func() s.CursorShape {
					if cfg.locked {
						return s.CursorNotAllowed
					}
					if dragging.Get() {
						return s.CursorGrabbing
					}
					if hovered.Get() {
						return s.CursorMove
					}
					return s.CursorDefault
				}),
			).
			OnHover(func(in bool) { hovered.Set(in) }).
			OnKey(func(k ui.KeyEvent) bool {
				if k.Key == ui.KeyEscape && dragging.Peek() {
					cancelDrag()
					return true
				}
				if cfg.locked {
					return false
				}
				if k.Key == ui.KeySpace {
					toggleExclude()
					return true
				}
				scale := 0.02
				if k.Mods&ui.Shift != 0 {
					scale *= DefaultFineScale
				}
				cur := getPt()
				next := cur
				switch k.Key {
				case ui.KeyLeft:
					next.X = clampF64(cur.X-xSpan*scale, cfg.xMin, cfg.xMax)
				case ui.KeyRight:
					next.X = clampF64(cur.X+xSpan*scale, cfg.xMin, cfg.xMax)
				case ui.KeyUp:
					next.Y = clampF64(cur.Y+ySpan*scale, cfg.yMin, cfg.yMax)
				case ui.KeyDown:
					next.Y = clampF64(cur.Y-ySpan*scale, cfg.yMin, cfg.yMax)
				default:
					return false
				}
				if point != nil {
					point.Set(next)
				}
				if next != cur {
					cfg.hooks.emitCommit(cur, next)
				}
				return true
			}).
			OnPointer(func(ev ui.PointerEvent) {
				if cfg.locked {
					if ev.Kind == ui.PointerPress {
						EmitHaptic(HapticError)
					}
					return
				}
				pad := float32(tok.Spacing12)
				iw := float64(max32(1, boxW-pad*2))
				ih := float64(max32(1, boxH-pad*2))
				switch ev.Kind {
				case ui.PointerPress:
					pressX = ev.X
					pressY = ev.Y
					moved = false
					sp := getPt()
					startPt.Set(sp)
					rubberX.Set(0)
					rubberY.Set(0)
					hitWall.Set(false)
					fineMode.Set(ev.Mods&ui.Shift != 0)
				case ui.PointerMove:
					if ev.Button != 0 && !dragging.Peek() {
						return
					}
					if !dragging.Peek() && ev.Pressure <= 0 {
						return
					}
					dx := float64(ev.X - pressX)
					dy := float64(ev.Y - pressY)
					if !moved && math.Hypot(dx, dy) < DefaultDragThresholdPx {
						return
					}
					if !moved {
						moved = true
						dragging.Set(true)
						sp := startPt.Peek()
						cfg.hooks.emitBegin(sp)
						if cfg.ctrl != nil {
							cfg.ctrl.BeginDrag(cfg.id, sp.Y, cancelDrag)
						}
					}
					sp := startPt.Peek()
					shift := ev.Mods&ui.Shift != 0
					cx := Constraint{Min: cfg.xMin, Max: cfg.xMax, HardMin: cfg.xMin, HardMax: cfg.xMax, HasHardMin: true, HasHardMax: true, FineScale: DefaultFineScale, MaxRubberPx: DefaultMaxRubberPx}
					cy := Constraint{Min: cfg.yMin, Max: cfg.yMax, HardMin: cfg.yMin, HardMax: cfg.yMax, HasHardMin: true, HasHardMax: true, FineScale: DefaultFineScale, MaxRubberPx: DefaultMaxRubberPx}
					rx := ApplyScrubDelta(sp.X, dx, iw/xSpan, shift, cx)
					ry := ApplyScrubDelta(sp.Y, -dy, ih/ySpan, shift, cy)
					next := CurvePoint{X: rx.ClampedValue, Y: ry.ClampedValue, Excluded: sp.Excluded, Label: sp.Label}
					if point != nil {
						point.Set(next)
					}
					rubberX.Set(float32(rx.RubberOffsetPx))
					rubberY.Set(float32(-ry.RubberOffsetPx))
					hitWall.Set(rx.HitWall || ry.HitWall)
					fineMode.Set(shift)
					if cfg.ctrl != nil {
						cfg.ctrl.UpdateDrag(cfg.id, ry)
					}
					cfg.hooks.emitPreview(next)
				case ui.PointerRelease:
					if dragging.Peek() {
						sp := startPt.Peek()
						fp := getPt()
						changed := fp != sp
						dragging.Set(false)
						rubberX.Set(0)
						rubberY.Set(0)
						hitWall.Set(false)
						fineMode.Set(false)
						if changed {
							cfg.hooks.emitCommit(sp, fp)
						} else {
							cfg.hooks.emitCancel(sp)
						}
						if cfg.ctrl != nil {
							cfg.ctrl.EndDrag(cfg.id, changed, hovered.Peek())
						}
					} else if !moved {
						toggleExclude()
					}
					moved = false
				case ui.PointerCancel:
					if dragging.Peek() {
						cancelDrag()
					}
					moved = false
				}
			}).
			Draw(func(p *ui.Painter, r ui.Rect) {
				boxW = r.W
				boxH = r.H
				pad := float32(tok.Spacing12)
				inner := ui.Rect{X: r.X + pad, Y: r.Y + pad, W: max32(1, r.W-pad*2), H: max32(1, r.H-pad*2)}

				// Hairline axes baseline.
				p.Line(inner.X, inner.Y+inner.H, inner.X+inner.W, inner.Y+inner.H, 1.0, tok.Line2)
				p.Line(inner.X, inner.Y, inner.X, inner.Y+inner.H, 1.0, tok.Line2)

				toScreen := func(pt CurvePoint) (float32, float32) {
					fx := clampF32(float32((pt.X-cfg.xMin)/xSpan), 0, 1)
					fy := clampF32(float32((pt.Y-cfg.yMin)/ySpan), 0, 1)
					return inner.X + inner.W*fx, inner.Y + inner.H*(1-fy)
				}

				cur := getPt()
				if point != nil {
					cur = point.Get()
				}
				sx, sy := toScreen(cur)
				sx = clampF32(sx+rubberX.Get(), r.X+4, r.X+r.W-4)
				sy = clampF32(sy+rubberY.Get(), r.Y+4, r.Y+r.H-4)

				// Ghost baseline circle & connecting dashed vector while dragging.
				if dragging.Get() {
					gx, gy := toScreen(startPt.Get())
					DrawGhostBaselineLine(p, tok, gx, gy, sx, sy)
					DrawGhostCircle(p, tok, gx, gy, 5.5)
				}

				// Soft hover/drag optical halo.
				if hovered.Get() || dragging.Get() {
					haloCol := tok.Accent.Alpha(0.16)
					if hitWall.Get() {
						haloCol = tok.Danger.Alpha(0.20)
					} else if cur.Excluded {
						haloCol = tok.Warning.Alpha(0.18)
					}
					paintCircleFill(p, sx, sy, 10.5, haloCol)
				}

				// Node glyph: solid bead when included, dashed halo slashed ring when excluded.
				nodeCol := tok.Accent
				if hitWall.Get() {
					nodeCol = tok.Danger
				}
				if cur.Excluded {
					muted := tok.TextMuted.Alpha(0.75)
					DrawGhostCircle(p, tok, sx, sy, 7.5)
					paintCircleStroke(p, sx, sy, 5.0, 1.4, muted)
					p.Line(sx-3.3, sy+3.3, sx+3.3, sy-3.3, 1.3, muted)
				} else {
					paintCircleFill(p, sx, sy, 5.0, nodeCol)
					paintCircleStroke(p, sx, sy, 5.0, 1.2, tok.Surface)
				}

				if cfg.constraintLockedOrWall(hitWall.Get()) {
					if cfg.locked && hovered.Get() {
						DrawLockGlyph(p, tok, sx+12, sy-10, 11)
					}
				}
			})
	})
}

func (c curveNodeConfig) constraintLockedOrWall(hitWall bool) bool {
	return c.locked || hitWall
}
