package interact

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/tokens"
)

// ScrubTrackMode selects which edge of a proportional track is being scrubbed.
type ScrubTrackMode uint8

const (
	ScrubTrackValue    ScrubTrackMode = iota // Scrubs the primary fill/split edge (RatioBar partition).
	ScrubTrackOverfill                       // Scrubs the dashed +overfill dead-volume extension cap.
)

type scrubTrackConfig struct {
	id         string
	label      string
	mode       ScrubTrackMode
	width      float32
	height     float32
	constraint Constraint
	fillColor  s.Color
	restColor  s.Color
	hooks      DragHooks[float64]
	ctrl       *SessionController
	showValue  bool
}

// ScrubTrackOption configures ScrubTrack.
type ScrubTrackOption func(*scrubTrackConfig)

// WithScrubTrackLabel sets an accessible label for ScrubTrack.
func WithScrubTrackLabel(label string) ScrubTrackOption {
	return func(c *scrubTrackConfig) { c.label = label }
}

// WithScrubTrackMode switches between primary split scrub and +overfill cap scrub.
func WithScrubTrackMode(mode ScrubTrackMode) ScrubTrackOption {
	return func(c *scrubTrackConfig) { c.mode = mode }
}

// WithScrubTrackSize sets explicit width/height in DIPs (width=0 fills container).
func WithScrubTrackSize(width, height float32) ScrubTrackOption {
	return func(c *scrubTrackConfig) {
		c.width = width
		if height > 0 {
			c.height = height
		}
	}
}

// WithScrubTrackConstraint configures bounds, detents, step, and lock state.
func WithScrubTrackConstraint(constraint Constraint) ScrubTrackOption {
	return func(c *scrubTrackConfig) { c.constraint = constraint }
}

// WithScrubTrackColors customizes primary and secondary fill colors.
func WithScrubTrackColors(fill, rest s.Color) ScrubTrackOption {
	return func(c *scrubTrackConfig) {
		c.fillColor = fill
		c.restColor = rest
	}
}

// WithScrubTrackHooks attaches coalesced Begin/Preview/Commit/Cancel callbacks.
func WithScrubTrackHooks(hooks DragHooks[float64]) ScrubTrackOption {
	return func(c *scrubTrackConfig) { c.hooks = hooks }
}

// WithScrubTrackController links a SessionController for Ghost/Esc/Vernier coordination.
func WithScrubTrackController(ctrl *SessionController) ScrubTrackOption {
	return func(c *scrubTrackConfig) { c.ctrl = ctrl }
}

// WithScrubTrackValueLabel toggles the clickable InlineExact readout beside the track.
func WithScrubTrackValueLabel(show bool) ScrubTrackOption {
	return func(c *scrubTrackConfig) { c.showValue = show }
}

// ScrubTrack is Verb 1: an interactive horizontal scrubbable track wrapping RatioBar geometry.
// At rest it renders as a pure monochrome-first capsule bar with zero permanent handles.
// On hover it reveals an optical 2px grip hairline; during drag it renders Ghost Baseline,
// magnetic detent ticks (default 0%, 10%, 15%, 20% for overfill mode), floating Delta Caliper,
// Shift = 0.1x precision, and <=6px rubber-band wall resistance. Clicking the value opens InlineExact.
func ScrubTrack(tok tokens.Tokens, value *ui.Signal[float64], opts ...ScrubTrackOption) ui.Element {
	cfg := scrubTrackConfig{
		id:        autoHandleID("scrub"),
		label:     "Scrub Track",
		height:    16,
		showValue: true,
		constraint: Constraint{
			Min:          0,
			Max:          100,
			HardMin:      0,
			HardMax:      100,
			HasHardMin:   true,
			HasHardMax:   true,
			Step:         1,
			FineScale:    DefaultFineScale,
			DetentSnapPx: 6,
			MaxRubberPx:  DefaultMaxRubberPx,
			Unit:         "%",
		},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if len(cfg.constraint.Detents) == 0 && cfg.mode == ScrubTrackOverfill {
		cfg.constraint.Detents = []float64{0, 10, 15, 20}
	} else if len(cfg.constraint.Detents) == 0 {
		cfg.constraint.Detents = []float64{0, 10, 15, 20, 50, 100}
	}
	if cfg.constraint.Max <= cfg.constraint.Min {
		cfg.constraint.Max = cfg.constraint.Min + 100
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
		pressX    float32
		pressY    float32
		moved     bool
		trackW    float32 = 180
		lastValid float64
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

	fillCol := cfg.fillColor
	if !fillCol.IsSet() {
		fillCol = tok.Accent
	}
	restCol := cfg.restColor
	if !restCol.IsSet() {
		restCol = tok.Fill2
	}

	containerStyle := []s.Attr{s.Align(s.Center), s.Gap(float32(tok.Spacing8))}
	if cfg.width > 0 {
		containerStyle = append(containerStyle, s.Width(cfg.width), s.NoShrink(true))
	} else {
		containerStyle = append(containerStyle, s.Width(s.Fill), s.MinWidth(0))
	}

	return ui.Row().
		Style(containerStyle...).
		Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(float32(tok.Spacing4)*0.5)).Children(func() {
				// Live Delta Caliper pill visible ONLY while dragging (keeps Rest 100% pure).
				ui.Show(dragging.Get, func() {
					ui.Dynamic(func() {
						DeltaCaliperPill(
							tok,
							formatValueWithUnit(value.Get(), cfg.constraint.Unit),
							formatDelta(deltaVal.Get(), cfg.constraint.Unit),
							fineMode.Get(),
							hitWall.Get(),
							cfg.constraint.BlockedReason,
						)
					})
				})

				ui.Box().
					Label(cfg.label).
					Focusable().
					Style(
						s.Width(s.Fill),
						s.Height(cfg.height),
						s.Cursor(func() s.CursorShape {
							if cfg.constraint.Locked {
								return s.CursorNotAllowed
							}
							if dragging.Get() {
								return s.CursorGrabbing
							}
							if hovered.Get() {
								return s.CursorResizeEW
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
							step = (maxV - minV) / 100.0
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
							lastValid = getVal()
							dragStartVal.Set(lastValid)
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
							pxPerUnit := float64(trackW) / (maxV - minV)
							if pxPerUnit <= 0 {
								pxPerUnit = 1
							}
							res := ApplyScrubDelta(dragStartVal.Peek(), dx, pxPerUnit, ev.Mods&ui.Shift != 0, cfg.constraint)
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
								pxPerUnit := float64(trackW) / (maxV - minV)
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
						if r.W <= 8 || r.H <= 0 {
							return
						}
						trackW = r.W
						cy := r.Y + r.H/2
						barH := float32(6)
						barY := cy - barH/2
						cur := getVal()
						if value != nil {
							cur = value.Get()
						}
						frac := clampF32(float32((cur-minV)/(maxV-minV)), 0, 1)
						edgeX := r.X + r.W*frac + rubberPx.Get()
						edgeX = clampF32(edgeX, r.X-DefaultMaxRubberPx, r.X+r.W+DefaultMaxRubberPx)

						// Base soft recessed track.
						p.Fill(ui.Rect{X: r.X, Y: barY, W: r.W, H: barH}, restCol, float32(tok.PillRadius))

						// Ghost Baseline edge while dragging.
						if dragging.Get() {
							gf := clampF32(float32((dragStartVal.Get()-minV)/(maxV-minV)), 0, 1)
							gx := r.X + r.W*gf
							if cfg.mode == ScrubTrackOverfill {
								DrawGhostRect(p, tok, ui.Rect{X: r.X, Y: barY, W: gx - r.X, H: barH}, float32(tok.PillRadius))
							} else {
								DrawGhostBaselineLine(p, tok, gx, barY-4, gx, barY+barH+4)
							}
						}

						// Active segment fill or dashed +overfill cap.
						if cfg.mode == ScrubTrackOverfill {
							capW := max32(0, edgeX-r.X)
							if capW > 0 {
								capR := ui.Rect{X: r.X, Y: barY, W: min32(r.W, capW), H: barH}
								p.Fill(capR, tok.Fill1, float32(tok.PillRadius))
								strokeCol := tok.TextMuted.Alpha(0.60)
								if dragging.Get() {
									strokeCol = tok.Accent
								}
								if hitWall.Get() {
									strokeCol = tok.Danger
								}
								p.StrokeDashed(capR, strokeCol, float32(tok.PillRadius), 1.0)
							}
						} else {
							fw := clampF32(edgeX-r.X, 0, r.W)
							if fw > 0 {
								col := fillCol
								if hitWall.Get() {
									col = tok.Danger
								}
								p.Fill(ui.Rect{X: r.X, Y: barY, W: max32(2, fw), H: barH}, col, float32(tok.PillRadius))
							}
						}

						// Magnetic detents during active drag.
						if dragging.Get() {
							DrawDetentTicks(p, tok, ui.Rect{X: r.X, Y: barY, W: r.W, H: barH}, minV, maxV, cfg.constraint.Detents, detentVal.Get(), snapped.Get(), false)
						}

						// Constraint wall tick on hit.
						if hitWall.Get() {
							wx := r.X
							if frac > 0.5 {
								wx = r.X + r.W
							}
							DrawWallTick(p, tok, wx, cy, barH+8, true)
						}

						// Progressive affordance: invisible at Rest, glides out on Hover/Drag.
						if cfg.constraint.Locked {
							if hovered.Get() {
								DrawLockGlyph(p, tok, r.X+r.W-6, cy, 12)
							}
						} else if hovered.Get() || dragging.Get() {
							gripCol := s.Color{}
							if hitWall.Get() {
								gripCol = tok.Danger
							}
							DrawOpticalGrip(p, tok, edgeX, cy, barH+6, true, dragging.Get(), gripCol)
						}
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
}

func max32(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

func min32(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}
