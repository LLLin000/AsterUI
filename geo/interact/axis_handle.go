package interact

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/tokens"
)

// AxisOrientation selects whether an AxisHandle slides horizontally or vertically.
type AxisOrientation uint8

const (
	AxisHorizontal AxisOrientation = iota // Horizontal line dragged vertically (e.g. WB cut kDa, PCR temp °C).
	AxisVertical                          // Vertical line dragged horizontally (e.g. QC gate threshold, LLOQ/ULOQ).
)

// AxisReference marks an adjacent scientific target band/line for Micro-Caliper distance readout.
type AxisReference struct {
	Value float64
	Label string
	Color s.Color
}

type axisHandleConfig struct {
	id          string
	label       string
	orientation AxisOrientation
	width       float32
	height      float32
	constraint  Constraint
	references  []AxisReference
	hooks       DragHooks[float64]
	ctrl        *SessionController
	showValue   bool
}

// AxisHandleOption configures AxisHandle.
type AxisHandleOption func(*axisHandleConfig)

// WithAxisLabel sets an accessible label for AxisHandle.
func WithAxisLabel(label string) AxisHandleOption {
	return func(c *axisHandleConfig) { c.label = label }
}

// WithAxisOrientation sets AxisHorizontal or AxisVertical.
func WithAxisOrientation(o AxisOrientation) AxisHandleOption {
	return func(c *axisHandleConfig) { c.orientation = o }
}

// WithAxisSize sets explicit width/height in DIPs.
func WithAxisSize(width, height float32) AxisHandleOption {
	return func(c *axisHandleConfig) {
		if width > 0 {
			c.width = width
		}
		if height > 0 {
			c.height = height
		}
	}
}

// WithAxisConstraint sets physical bounds, hard walls (e.g. <5 kDa WB margin), detents, and lock state.
func WithAxisConstraint(constraint Constraint) AxisHandleOption {
	return func(c *axisHandleConfig) { c.constraint = constraint }
}

// WithAxisReferences adds passive target bands/markers for live Micro-Caliper distance readouts.
func WithAxisReferences(refs ...AxisReference) AxisHandleOption {
	return func(c *axisHandleConfig) {
		c.references = append(c.references[:0], refs...)
	}
}

// WithAxisHooks attaches coalesced Begin/Preview/Commit/Cancel callbacks.
func WithAxisHooks(hooks DragHooks[float64]) AxisHandleOption {
	return func(c *axisHandleConfig) { c.hooks = hooks }
}

// WithAxisController attaches a SessionController for Ghost/Esc/Vernier coordination.
func WithAxisController(ctrl *SessionController) AxisHandleOption {
	return func(c *axisHandleConfig) { c.ctrl = ctrl }
}

// WithAxisValueLabel toggles the clickable InlineExact readout pill.
func WithAxisValueLabel(show bool) AxisHandleOption {
	return func(c *axisHandleConfig) { c.showValue = show }
}

// AxisHandle is Verb 2: an interactive horizontal or vertical scientific axis line/band handle.
// Ideal for WB membrane cut-lines (with <5 kDa high-damping wall), thermocycler annealing plateau
// temperature/duration lines, and QC gate thresholds.
func AxisHandle(tok tokens.Tokens, value *ui.Signal[float64], opts ...AxisHandleOption) ui.Element {
	cfg := axisHandleConfig{
		id:          autoHandleID("axis"),
		label:       "Axis Threshold",
		orientation: AxisHorizontal,
		width:       220,
		height:      120,
		showValue:   true,
		constraint: Constraint{
			Min:          0,
			Max:          100,
			HardMin:      0,
			HardMax:      100,
			HasHardMin:   true,
			HasHardMax:   true,
			Step:         0.5,
			FineScale:    DefaultFineScale,
			DetentSnapPx: 6,
			MaxRubberPx:  DefaultMaxRubberPx,
		},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	minV, hasMin, maxV, hasMax := cfg.constraint.effectiveHardBounds()
	if !hasMin {
		minV = cfg.constraint.Min
	}
	if !hasMax || maxV <= minV {
		maxV = cfg.constraint.Max
		if maxV <= minV {
			maxV = minV + 100
		}
	}
	span := maxV - minV

	hovered := ui.NewSignal(false)
	dragging := ui.NewSignal(false)
	dragStartVal := ui.NewSignal(0.0)
	deltaVal := ui.NewSignal(0.0)
	rubberPx := ui.NewSignal(float32(0))
	hitWall := ui.NewSignal(false)
	fineMode := ui.NewSignal(false)
	snapped := ui.NewSignal(false)
	detentVal := ui.NewSignal(0.0)

	var (
		pressX float32
		pressY float32
		moved  bool
		axisW  float32 = cfg.width
		axisH  float32 = cfg.height
	)

	getVal := func() float64 {
		if value == nil {
			return minV
		}
		return value.Peek()
	}

	cancelDrag := func() {
		sv := dragStartVal.Peek()
		if value != nil {
			value.Set(sv)
		}
		dragging.Set(false)
		rubberPx.Set(0)
		hitWall.Set(false)
		fineMode.Set(false)
		snapped.Set(false)
		deltaVal.Set(0)
		cfg.hooks.emitCancel(sv)
		if cfg.ctrl != nil {
			cfg.ctrl.EndDrag(cfg.id, false, hovered.Peek())
		}
	}

	cursor := func() s.CursorShape {
		if cfg.constraint.Locked {
			return s.CursorNotAllowed
		}
		if dragging.Get() {
			return s.CursorGrabbing
		}
		if hovered.Get() {
			if cfg.orientation == AxisHorizontal {
				return s.CursorResizeNS
			}
			return s.CursorResizeEW
		}
		return s.CursorDefault
	}

	refs := make([]AxisReference, len(cfg.references))
	copy(refs, cfg.references)

	nearestRefText := func(v float64) string {
		if len(refs) == 0 {
			return ""
		}
		bestDist := math.Inf(1)
		for _, rf := range refs {
			d := math.Abs(v - rf.Value)
			if d < bestDist {
				bestDist = d
			}
		}
		if math.IsInf(bestDist, 0) {
			return ""
		}
		return "Δ " + formatValueWithUnit(bestDist, cfg.constraint.Unit)
	}

	return ui.Column().
		Style(s.Gap(float32(tok.Spacing4)), s.NoShrink(true)).
		Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(float32(tok.Spacing8))).Children(func() {
				ui.Show(dragging.Get, func() {
					ui.Dynamic(func() {
						cur := getVal()
						if value != nil {
							cur = value.Get()
						}
						dTxt := formatDelta(deltaVal.Get(), cfg.constraint.Unit)
						if refTxt := nearestRefText(cur); refTxt != "" {
							dTxt = refTxt
						}
						DeltaCaliperPill(tok, formatValueWithUnit(cur, cfg.constraint.Unit), dTxt, fineMode.Get(), hitWall.Get(), cfg.constraint.BlockedReason)
					})
				})
				if cfg.showValue {
					InlineExact(
						tok,
						value,
						WithInlineLabel(cfg.label),
						WithInlineUnit(cfg.constraint.Unit),
						WithInlineConstraint(cfg.constraint),
						WithInlineHooks(cfg.hooks),
					)
				}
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
					s.Cursor(cursor),
				).
				OnHover(func(in bool) { hovered.Set(in) }).
				OnKey(func(k ui.KeyEvent) bool {
					if k.Key == ui.KeyEscape && dragging.Peek() {
						cancelDrag()
						return true
					}
					if cfg.constraint.Locked {
						return false
					}
					step := cfg.constraint.Step
					if step <= 0 {
						step = span / 100.0
					}
					if k.Mods&ui.Shift != 0 {
						step *= cfg.constraint.fineScale()
					}
					var dir float64
					switch k.Key {
					case ui.KeyUp, ui.KeyRight:
						dir = 1
					case ui.KeyDown, ui.KeyLeft:
						dir = -1
					default:
						return false
					}
					start := getVal()
					next := clampF64(start+dir*step, minV, maxV)
					if value != nil {
						value.Set(next)
					}
					if next != start {
						cfg.hooks.emitCommit(start, next)
						EmitHaptic(HapticSelection)
					}
					return true
				}).
				OnPointer(func(ev ui.PointerEvent) {
					if cfg.constraint.Locked {
						if ev.Kind == ui.PointerPress {
							EmitHaptic(HapticError)
						}
						return
					}
					switch ev.Kind {
					case ui.PointerPress:
						pressX = ev.X
						pressY = ev.Y
						moved = false
						sv := getVal()
						dragStartVal.Set(sv)
						deltaVal.Set(0)
						rubberPx.Set(0)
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
							sv := dragStartVal.Peek()
							cfg.hooks.emitBegin(sv)
							if cfg.ctrl != nil {
								cfg.ctrl.BeginDrag(cfg.id, sv, cancelDrag)
							}
						}
						var primaryDelta, pxPerUnit float64
						if cfg.orientation == AxisHorizontal {
							// Dragging upward increases scientific axis value.
							primaryDelta = -dy
							pxPerUnit = float64(max32(1, axisH-float32(tok.Spacing16))) / span
						} else {
							primaryDelta = dx
							pxPerUnit = float64(max32(1, axisW-float32(tok.Spacing16))) / span
						}
						res := ApplyScrubDelta(dragStartVal.Peek(), primaryDelta, pxPerUnit, ev.Mods&ui.Shift != 0, cfg.constraint)
						if value != nil {
							value.Set(res.ClampedValue)
						}
						deltaVal.Set(res.Delta)
						rubberPx.Set(float32(res.RubberOffsetPx))
						hitWall.Set(res.HitWall)
						fineMode.Set(res.FineMode)
						snapped.Set(res.SnappedDetent)
						detentVal.Set(res.DetentValue)
						if cfg.ctrl != nil {
							cfg.ctrl.UpdateDrag(cfg.id, res)
						}
						cfg.hooks.emitPreview(res.ClampedValue)
					case ui.PointerRelease:
						if dragging.Peek() {
							start := dragStartVal.Peek()
							final := getVal()
							changed := final != start
							dragging.Set(false)
							rubberPx.Set(0)
							hitWall.Set(false)
							fineMode.Set(false)
							snapped.Set(false)
							if changed {
								cfg.hooks.emitCommit(start, final)
							} else {
								cfg.hooks.emitCancel(start)
							}
							if cfg.ctrl != nil {
								cfg.ctrl.EndDrag(cfg.id, changed, hovered.Peek())
							}
						} else if cfg.ctrl != nil && ev.Pointer == ui.PointerTouch {
							pxPerUnit := float64(max32(1, axisW)) / span
							cfg.ctrl.OpenVernier(VernierConfig{
								ID:         cfg.id,
								Label:      cfg.label,
								Unit:       cfg.constraint.Unit,
								Value:      getVal(),
								Constraint: cfg.constraint,
								PxPerUnit:  pxPerUnit,
								Hooks:      cfg.hooks,
							})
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
					axisW = r.W
					axisH = r.H
					pad := float32(tok.Spacing8)
					inner := ui.Rect{X: r.X + pad, Y: r.Y + pad, W: max32(1, r.W-pad*2), H: max32(1, r.H-pad*2)}
					cur := getVal()
					if value != nil {
						cur = value.Get()
					}
					valToPos := func(v float64) float32 {
						f := clampF32(float32((v-minV)/span), 0, 1)
						if cfg.orientation == AxisHorizontal {
							return inner.Y + inner.H*(1-f)
						}
						return inner.X + inner.W*f
					}

					// Draw quiet passive scientific reference bands (e.g., target protein / off-target band).
					for _, rf := range refs {
						col := rf.Color
						if !col.IsSet() {
							col = tok.TextMuted.Alpha(0.35)
						}
						pos := valToPos(rf.Value)
						if cfg.orientation == AxisHorizontal {
							p.Fill(ui.Rect{X: inner.X, Y: pos - 3, W: inner.W, H: 6}, col.Alpha(0.22), float32(tok.PillRadius))
							p.Line(inner.X, pos, inner.X+inner.W, pos, 1.0, col)
						} else {
							p.Fill(ui.Rect{X: pos - 3, Y: inner.Y, W: 6, H: inner.H}, col.Alpha(0.22), float32(tok.PillRadius))
							p.Line(pos, inner.Y, pos, inner.Y+inner.H, 1.0, col)
						}
					}

					linePos := valToPos(cur)
					rub := rubberPx.Get()
					if cfg.orientation == AxisHorizontal {
						// Upward positive rubber-band subtracts from Y.
						linePos = clampF32(linePos-rub, r.Y+2, r.Y+r.H-2)
					} else {
						linePos = clampF32(linePos+rub, r.X+2, r.X+r.W-2)
					}

					// Ghost baseline line & caliper bracket while dragging.
					if dragging.Get() {
						gp := valToPos(dragStartVal.Get())
						if cfg.orientation == AxisHorizontal {
							DrawGhostBaselineLine(p, tok, inner.X, gp, inner.X+inner.W, gp)
							DrawDetentTicks(p, tok, ui.Rect{X: r.X + 4, Y: inner.Y, W: 6, H: inner.H}, minV, maxV, cfg.constraint.Detents, detentVal.Get(), snapped.Get(), true)
						} else {
							DrawGhostBaselineLine(p, tok, gp, inner.Y, gp, inner.Y+inner.H)
							DrawDetentTicks(p, tok, ui.Rect{X: inner.X, Y: r.Y + r.H - 10, W: inner.W, H: 6}, minV, maxV, cfg.constraint.Detents, detentVal.Get(), snapped.Get(), false)
						}

						// Micro-caliper bracket to nearest reference marker.
						if len(refs) > 0 {
							bestIdx := 0
							bestDist := math.Abs(cur - refs[0].Value)
							for i := 1; i < len(refs); i++ {
								if d := math.Abs(cur - refs[i].Value); d < bestDist {
									bestDist = d
									bestIdx = i
								}
							}
							rp := valToPos(refs[bestIdx].Value)
							calCol := tok.Accent
							if hitWall.Get() {
								calCol = tok.Danger
							}
							if cfg.orientation == AxisHorizontal {
								cx := inner.X + inner.W - 14
								DrawCaliperBracket(p, calCol, cx, linePos, cx, rp, true)
							} else {
								cy := inner.Y + 14
								DrawCaliperBracket(p, calCol, linePos, cy, rp, cy, false)
							}
						}
					}

					// Wall collision tick at hard boundary.
					if hitWall.Get() {
						if cfg.orientation == AxisHorizontal {
							wy := valToPos(cur)
							DrawWallTick(p, tok, r.X+r.W/2, wy, inner.W, false)
						} else {
							wx := valToPos(cur)
							DrawWallTick(p, tok, wx, r.Y+r.H/2, inner.H, true)
						}
					}

					// Active axis hairline (calm muted at rest, accent/danger on hover/drag).
					lineCol := tok.TextMuted.Alpha(0.75)
					lineW := float32(1.0)
					if hitWall.Get() {
						lineCol = tok.Danger
						lineW = 1.75
					} else if dragging.Get() {
						lineCol = tok.Accent
						lineW = 1.75
					} else if hovered.Get() {
						lineCol = tok.Accent
						lineW = 1.5
					}

					if cfg.orientation == AxisHorizontal {
						p.Line(inner.X, linePos, inner.X+inner.W, linePos, lineW, lineCol)
						if cfg.constraint.Locked {
							if hovered.Get() {
								DrawLockGlyph(p, tok, inner.X+inner.W-8, linePos-8, 12)
							}
						} else if hovered.Get() || dragging.Get() {
							DrawOpticalGrip(p, tok, inner.X+inner.W/2, linePos, 28, false, dragging.Get(), lineCol)
						}
					} else {
						p.Line(linePos, inner.Y, linePos, inner.Y+inner.H, lineW, lineCol)
						if cfg.constraint.Locked {
							if hovered.Get() {
								DrawLockGlyph(p, tok, linePos+8, inner.Y+8, 12)
							}
						} else if hovered.Get() || dragging.Get() {
							DrawOpticalGrip(p, tok, linePos, inner.Y+inner.H/2, 28, true, dragging.Get(), lineCol)
						}
					}
				})
		})
}
