package interact

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/tokens"
)

type radialDialConfig struct {
	id         string
	label      string
	size       float32
	constraint Constraint
	hooks      DragHooks[float64]
	ctrl       *SessionController
	showValue  bool
}

// RadialDialOption configures RadialDial.
type RadialDialOption func(*radialDialConfig)

// WithRadialLabel sets an accessible label for RadialDial.
func WithRadialLabel(label string) RadialDialOption {
	return func(c *radialDialConfig) { c.label = label }
}

// WithRadialSize sets the dial diameter in DIPs (default 64).
func WithRadialSize(px float32) RadialDialOption {
	return func(c *radialDialConfig) {
		if px >= 24 {
			c.size = px
		}
	}
}

// WithRadialConstraint configures min/max, detents (default 5, 10, 15, 30, 60m), step, and lock state.
func WithRadialConstraint(constraint Constraint) RadialDialOption {
	return func(c *radialDialConfig) { c.constraint = constraint }
}

// WithRadialHooks attaches coalesced Begin/Preview/Commit/Cancel callbacks.
func WithRadialHooks(hooks DragHooks[float64]) RadialDialOption {
	return func(c *radialDialConfig) { c.hooks = hooks }
}

// WithRadialController attaches a SessionController for Ghost/Esc/Vernier coordination.
func WithRadialController(ctrl *SessionController) RadialDialOption {
	return func(c *radialDialConfig) { c.ctrl = ctrl }
}

// WithRadialValueLabel toggles the clickable InlineExact readout beside the dial.
func WithRadialValueLabel(show bool) RadialDialOption {
	return func(c *radialDialConfig) { c.showValue = show }
}

// RadialDial is Verb 7: rotational scrub around a calm ProgressRing (StyleRing geometry)
// for incubation timers and centrifugation settings.
// Supports angular magnetic detents (default 5, 10, 15, 30, 60 min), radius-gear sensitivity
// (dragging farther from center increases precision), Shift = 0.1x precision, and <=6px wall resistance.
func RadialDial(tok tokens.Tokens, value *ui.Signal[float64], opts ...RadialDialOption) ui.Element {
	cfg := radialDialConfig{
		id:        autoHandleID("dial"),
		label:     "Radial Dial",
		size:      64,
		showValue: true,
		constraint: Constraint{
			Min:          0,
			Max:          60,
			HardMin:      0,
			HardMax:      60,
			HasHardMin:   true,
			HasHardMax:   true,
			Step:         1,
			FineScale:    DefaultFineScale,
			Detents:      []float64{5, 10, 15, 30, 60},
			DetentSnapPx: 6,
			MaxRubberPx:  DefaultMaxRubberPx,
			Unit:         "m",
		},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if len(cfg.constraint.Detents) == 0 {
		cfg.constraint.Detents = []float64{5, 10, 15, 30, 60}
	}

	minV, hasMin, maxV, hasMax := cfg.constraint.effectiveHardBounds()
	if !hasMin {
		minV = cfg.constraint.Min
	}
	if !hasMax || maxV <= minV {
		maxV = cfg.constraint.Max
		if maxV <= minV {
			maxV = minV + 60
		}
	}
	span := maxV - minV

	hovered := ui.NewSignal(false)
	dragging := ui.NewSignal(false)
	startVal := ui.NewSignal(0.0)
	deltaVal := ui.NewSignal(0.0)
	rubberPx := ui.NewSignal(float32(0))
	hitWall := ui.NewSignal(false)
	fineMode := ui.NewSignal(false)
	snapped := ui.NewSignal(false)
	detentVal := ui.NewSignal(0.0)

	var (
		lastAngle float64
		accumPx   float64
		moved     bool
		pressX    float32
		pressY    float32
	)

	getVal := func() float64 {
		if value == nil {
			return minV
		}
		return value.Peek()
	}

	cancelDrag := func() {
		sv := startVal.Peek()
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

	dialRadius := cfg.size * 0.40
	circumference := 2 * math.Pi * float64(dialRadius)
	if circumference <= 0 {
		circumference = 160
	}

	return ui.Row().
		Style(s.Align(s.Center), s.Gap(float32(tok.Spacing8)), s.NoShrink(true)).
		Children(func() {
			ui.Box().
				Label(cfg.label).
				Focusable().
				Style(
					s.Width(cfg.size),
					s.Height(cfg.size),
					s.NoShrink(true),
					s.Cursor(func() s.CursorShape {
						if cfg.constraint.Locked {
							return s.CursorNotAllowed
						}
						if dragging.Get() {
							return s.CursorGrabbing
						}
						if hovered.Get() {
							return s.CursorGrab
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
					if cfg.constraint.Locked {
						return false
					}
					step := cfg.constraint.Step
					if step <= 0 {
						step = span / 60.0
					}
					if k.Mods&ui.Shift != 0 {
						step *= cfg.constraint.fineScale()
					}
					var dir float64
					switch k.Key {
					case ui.KeyRight, ui.KeyUp:
						dir = 1
					case ui.KeyLeft, ui.KeyDown:
						dir = -1
					default:
						return false
					}
					sv := getVal()
					next := clampF64(sv+dir*step, minV, maxV)
					if value != nil {
						value.Set(next)
					}
					if next != sv {
						cfg.hooks.emitCommit(sv, next)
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
					cx := float64(cfg.size / 2)
					cy := float64(cfg.size / 2)
					switch ev.Kind {
					case ui.PointerPress:
						pressX = ev.X
						pressY = ev.Y
						moved = false
						accumPx = 0
						lastAngle = math.Atan2(float64(ev.Y)-cy, float64(ev.X)-cx)
						sv := getVal()
						startVal.Set(sv)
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
						if !moved && math.Hypot(float64(ev.X-pressX), float64(ev.Y-pressY)) < DefaultDragThresholdPx {
							return
						}
						if !moved {
							moved = true
							dragging.Set(true)
							sv := startVal.Peek()
							cfg.hooks.emitBegin(sv)
							if cfg.ctrl != nil {
								cfg.ctrl.BeginDrag(cfg.id, sv, cancelDrag)
							}
						}
						dx := float64(ev.X) - cx
						dy := float64(ev.Y) - cy
						ang := math.Atan2(dy, dx)
						dAng := ang - lastAngle
						// Wrap across -pi/+pi smoothly.
						if dAng > math.Pi {
							dAng -= 2 * math.Pi
						} else if dAng < -math.Pi {
							dAng += 2 * math.Pi
						}
						lastAngle = ang

						// Natural radius-gear: dragging outside the ring slows sensitivity for precision.
						dist := math.Hypot(dx, dy)
						gear := 1.0
						if dist > float64(dialRadius)*1.25 {
							gear = float64(dialRadius) * 1.25 / dist
						}
						accumPx += (dAng / (2 * math.Pi)) * circumference * gear
						pxPerUnit := circumference / span
						res := ApplyScrubDelta(startVal.Peek(), accumPx, pxPerUnit, ev.Mods&ui.Shift != 0, cfg.constraint)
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
							sv := startVal.Peek()
							fv := getVal()
							changed := fv != sv
							dragging.Set(false)
							rubberPx.Set(0)
							hitWall.Set(false)
							fineMode.Set(false)
							snapped.Set(false)
							if changed {
								cfg.hooks.emitCommit(sv, fv)
							} else {
								cfg.hooks.emitCancel(sv)
							}
							if cfg.ctrl != nil {
								cfg.ctrl.EndDrag(cfg.id, changed, hovered.Peek())
							}
						} else if cfg.ctrl != nil && ev.Pointer == ui.PointerTouch {
							cfg.ctrl.OpenVernier(VernierConfig{
								ID:         cfg.id,
								Label:      cfg.label,
								Unit:       cfg.constraint.Unit,
								Value:      getVal(),
								Constraint: cfg.constraint,
								PxPerUnit:  circumference / span,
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
					cx, cy := r.X+r.W/2, r.Y+r.H/2
					rad := min32(r.W, r.H) * 0.40
					cur := getVal()
					if value != nil {
						cur = value.Get()
					}
					frac := clampF32(float32((cur-minV)/span), 0, 1)

					// Base circular track matching geo.ProgressRing StyleRing.
					paintCircleStroke(p, cx, cy, rad, 2.0, tok.Line2)
					// 12 o'clock reference tick.
					p.Line(cx, cy-rad-4, cx, cy-rad-1.5, 1.0, tok.TextMuted.Alpha(0.55))

					// Ghost baseline marker while dragging.
					if dragging.Get() {
						gf := clampF32(float32((startVal.Get()-minV)/span), 0, 1)
						ga := (-90.0 + float64(gf)*360.0) * math.Pi / 180.0
						gx := cx + rad*float32(math.Cos(ga))
						gy := cy + rad*float32(math.Sin(ga))
						DrawGhostCircle(p, tok, gx, gy, 4.0)

						// Angular detent ticks along circumference.
						for _, d := range cfg.constraint.Detents {
							if d < minV || d > maxV {
								continue
							}
							df := float32((d - minV) / span)
							da := (-90.0 + float64(df)*360.0) * math.Pi / 180.0
							isAct := snapped.Get() && math.Abs(d-detentVal.Get()) < 1e-9
							tCol := tok.TextMuted.Alpha(0.40)
							tr := float32(1.2)
							if isAct {
								tCol = tok.Accent
								tr = 2.2
							}
							paintCircleFill(p, cx+(rad+5)*float32(math.Cos(da)), cy+(rad+5)*float32(math.Sin(da)), tr, tCol)
						}
					}

					// Active progress arc.
					arcCol := tok.Accent
					if hitWall.Get() {
						arcCol = tok.Danger
					}
					if frac > 0.001 {
						arc := &ui.Path{}
						arc.Circle(cx, cy, rad).Trim(0, frac).Cap(ui.RoundCap)
						p.Transform(ui.Rotation(-90).Around(cx, cy), func() {
							p.StrokePath(arc, 2.6, arcCol)
						})
					}

					// Thumb orb with bounded rubber-band angle offset on wall hit.
					rubDeg := (float64(rubberPx.Get()) / circumference) * 360.0
					ang := (-90.0 + float64(frac)*360.0 + rubDeg) * math.Pi / 180.0
					tx := cx + rad*float32(math.Cos(ang))
					ty := cy + rad*float32(math.Sin(ang))

					if hitWall.Get() {
						wa := (-90.0 + float64(frac)*360.0) * math.Pi / 180.0
						DrawWallTick(p, tok, cx+rad*float32(math.Cos(wa)), cy+rad*float32(math.Sin(wa)), 10, false)
					}

					if cfg.constraint.Locked {
						if hovered.Get() {
							DrawLockGlyph(p, tok, cx, cy, 12)
						}
					} else if hovered.Get() || dragging.Get() {
						paintCircleFill(p, tx, ty, 4.2, tok.Surface)
						paintCircleStroke(p, tx, ty, 4.2, 1.3, arcCol)
					}
				})

			ui.Column().Style(s.Gap(float32(tok.Spacing4) * 0.5)).Children(func() {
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
				ui.Show(dragging.Get, func() {
					ui.Dynamic(func() {
						DeltaCaliperPill(tok, "", formatDelta(deltaVal.Get(), cfg.constraint.Unit), fineMode.Get(), hitWall.Get(), cfg.constraint.BlockedReason)
					})
				})
			})
		})
}
