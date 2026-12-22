package interact

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/tokens"
)

// ArcTarget describes one valid scientific target anchor that an ArcConnect endpoint can rebind to.
type ArcTarget struct {
	ID    string
	Label string
	X     float32
	Y     float32
	Valid bool
}

// ArcRebind represents the committed topological link change from dragging an arc endpoint.
type ArcRebind struct {
	SourceRef string
	TargetRef string
	Label     string
}

type arcConnectConfig struct {
	id         string
	label      string
	sourceRef  string
	sourcePos  [2]float32
	width      float32
	height     float32
	targets    []ArcTarget
	snapRadius float32
	locked     bool
	hooks      DragHooks[ArcRebind]
	ctrl       *SessionController
}

// ArcConnectOption configures ArcConnect.
type ArcConnectOption func(*arcConnectConfig)

// WithArcLabel sets an accessible label.
func WithArcLabel(label string) ArcConnectOption {
	return func(c *arcConnectConfig) { c.label = label }
}

// WithArcSource sets the fixed upstream source node reference and anchor point.
func WithArcSource(ref string, x, y float32) ArcConnectOption {
	return func(c *arcConnectConfig) {
		c.sourceRef = ref
		c.sourcePos = [2]float32{x, y}
	}
}

// WithArcCanvas sets the canvas size in DIPs.
func WithArcCanvas(width, height float32) ArcConnectOption {
	return func(c *arcConnectConfig) {
		if width > 0 {
			c.width = width
		}
		if height > 0 {
			c.height = height
		}
	}
}

// WithArcTargets registers candidate downstream target anchors for magnetic rebinding.
func WithArcTargets(targets []ArcTarget) ArcConnectOption {
	return func(c *arcConnectConfig) {
		c.targets = make([]ArcTarget, len(targets))
		copy(c.targets, targets)
	}
}

// WithArcSnapRadius sets the magnetic capture radius in DIPs around target anchors.
func WithArcSnapRadius(px float32) ArcConnectOption {
	return func(c *arcConnectConfig) {
		if px > 0 {
			c.snapRadius = px
		}
	}
}

// WithArcLocked disables endpoint rebinding (lineage still illuminates on hover).
func WithArcLocked(locked bool) ArcConnectOption {
	return func(c *arcConnectConfig) { c.locked = locked }
}

// WithArcHooks attaches coalesced Begin/Preview/Commit/Cancel callbacks for rebinding.
func WithArcHooks(hooks DragHooks[ArcRebind]) ArcConnectOption {
	return func(c *arcConnectConfig) { c.hooks = hooks }
}

// WithArcController attaches a SessionController for Esc revert coordination.
func WithArcController(ctrl *SessionController) ArcConnectOption {
	return func(c *arcConnectConfig) { c.ctrl = ctrl }
}

// ArcConnect is Verb 6: a quiet bezier dependency arc connecting scientific nodes.
// Whisper-hairline at rest; illuminates upstream/downstream provenance lineage on hover
// or drag preview; supports dragging the downstream endpoint to rebind target_ref with
// magnetic snapping to valid targets and tok.Danger dashed rejection over invalid targets.
func ArcConnect(tok tokens.Tokens, targetRef *ui.Signal[string], opts ...ArcConnectOption) ui.Element {
	cfg := arcConnectConfig{
		id:         autoHandleID("arc"),
		label:      "Dependency Arc",
		sourceRef:  "source",
		sourcePos:  [2]float32{24, 56},
		width:      260,
		height:     112,
		snapRadius: 22,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	hovered := ui.NewSignal(false)
	dragging := ui.NewSignal(false)
	dragX := ui.NewSignal(float32(0))
	dragY := ui.NewSignal(float32(0))
	snappedID := ui.NewSignal("")
	invalidTarget := ui.NewSignal(false)
	startTarget := ui.NewSignal("")

	findTarget := func(id string) (ArcTarget, bool) {
		for _, t := range cfg.targets {
			if t.ID == id {
				return t, true
			}
		}
		return ArcTarget{}, false
	}

	nearestTarget := func(x, y float32) (ArcTarget, bool) {
		var best ArcTarget
		found := false
		bestD := float64(cfg.snapRadius)
		for _, t := range cfg.targets {
			d := math.Hypot(float64(x-t.X), float64(y-t.Y))
			if d <= bestD {
				bestD = d
				best = t
				found = true
			}
		}
		return best, found
	}

	getTargetID := func() string {
		if targetRef == nil {
			return ""
		}
		return targetRef.Peek()
	}

	cancelDrag := func() {
		st := startTarget.Peek()
		if targetRef != nil {
			targetRef.Set(st)
		}
		dragging.Set(false)
		snappedID.Set("")
		invalidTarget.Set(false)
		cfg.hooks.emitCancel(ArcRebind{SourceRef: cfg.sourceRef, TargetRef: st})
		if cfg.ctrl != nil {
			cfg.ctrl.EndDrag(cfg.id, false, hovered.Peek())
		}
	}

	return ui.Box().
		Label(cfg.label).
		Focusable().
		Style(
			s.Width(cfg.width),
			s.Height(cfg.height),
			s.Cursor(func() s.CursorShape {
				if cfg.locked {
					return s.CursorDefault
				}
				if dragging.Get() {
					if invalidTarget.Get() {
						return s.CursorNotAllowed
					}
					return s.CursorGrabbing
				}
				if hovered.Get() {
					return s.CursorCrosshair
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
			return false
		}).
		OnPointer(func(ev ui.PointerEvent) {
			if cfg.locked {
				return
			}
			switch ev.Kind {
			case ui.PointerPress:
				st := getTargetID()
				startTarget.Set(st)
				dragX.Set(ev.X)
				dragY.Set(ev.Y)
				snappedID.Set(st)
				invalidTarget.Set(false)
				dragging.Set(true)
				cfg.hooks.emitBegin(ArcRebind{SourceRef: cfg.sourceRef, TargetRef: st})
				if cfg.ctrl != nil {
					cfg.ctrl.BeginDrag(cfg.id, 0, cancelDrag)
				}
			case ui.PointerMove:
				if !dragging.Peek() {
					return
				}
				tx, ty := ev.X, ev.Y
				if cand, ok := nearestTarget(ev.X, ev.Y); ok {
					tx, ty = cand.X, cand.Y
					prevSnap := snappedID.Peek()
					snappedID.Set(cand.ID)
					invalidTarget.Set(!cand.Valid)
					if prevSnap != cand.ID {
						if cand.Valid {
							EmitHaptic(HapticSelection)
						} else {
							EmitHaptic(HapticError)
						}
					}
					cfg.hooks.emitPreview(ArcRebind{SourceRef: cfg.sourceRef, TargetRef: cand.ID, Label: cand.Label})
				} else {
					snappedID.Set("")
					invalidTarget.Set(false)
				}
				dragX.Set(tx)
				dragY.Set(ty)
			case ui.PointerRelease:
				if !dragging.Peek() {
					return
				}
				st := startTarget.Peek()
				sid := snappedID.Peek()
				inv := invalidTarget.Peek()
				dragging.Set(false)
				invalidTarget.Set(false)
				if sid != "" && !inv {
					if targetRef != nil {
						targetRef.Set(sid)
					}
					if sid != st {
						t, _ := findTarget(sid)
						cfg.hooks.emitCommit(
							ArcRebind{SourceRef: cfg.sourceRef, TargetRef: st},
							ArcRebind{SourceRef: cfg.sourceRef, TargetRef: sid, Label: t.Label},
						)
						if cfg.ctrl != nil {
							cfg.ctrl.EndDrag(cfg.id, true, hovered.Peek())
						}
					} else {
						cfg.hooks.emitCancel(ArcRebind{SourceRef: cfg.sourceRef, TargetRef: st})
						if cfg.ctrl != nil {
							cfg.ctrl.EndDrag(cfg.id, false, hovered.Peek())
						}
					}
				} else {
					cancelDrag()
				}
			case ui.PointerCancel:
				if dragging.Peek() {
					cancelDrag()
				}
			}
		}).
		Draw(func(p *ui.Painter, r ui.Rect) {
			sx, sy := r.X+cfg.sourcePos[0], r.Y+cfg.sourcePos[1]
			curID := getTargetID()
			if targetRef != nil {
				curID = targetRef.Get()
			}
			curTarget, hasCur := findTarget(curID)
			ex, ey := sx+140, sy
			if hasCur {
				ex, ey = r.X+curTarget.X, r.Y+curTarget.Y
			}

			isDrag := dragging.Get()
			isHov := hovered.Get()

			// Quiet ghost baseline arc while rebinding.
			if isDrag && hasCur {
				gp := cubicArcPath(sx, sy, ex, ey)
				gp.Dash(0, 3, 2.5)
				p.StrokePath(gp, 1.0, tok.TextMuted.Alpha(0.42))
			}

			// Active curve destination.
			ax, ay := ex, ey
			if isDrag {
				ax, ay = r.X+dragX.Get(), r.Y+dragY.Get()
			}

			// Rest = whisper hairline; Hover/Drag = illuminated provenance lineage.
			arcCol := tok.Line2
			arcW := float32(1.1)
			dashed := false
			if isDrag && invalidTarget.Get() {
				arcCol = tok.Danger
				arcW = 1.8
				dashed = true
			} else if isDrag || isHov {
				arcCol = tok.Accent
				arcW = 1.8
			}

			path := cubicArcPath(sx, sy, ax, ay)
			if dashed {
				path.Dash(0, 4, 3)
			}
			p.StrokePath(path, arcW, arcCol)

			// Source anchor node.
			paintCircleFill(p, sx, sy, 3.5, arcCol)

			// Draw candidate target anchors (whisper at rest, magnified capture ring on drag).
			for _, t := range cfg.targets {
				tx, ty := r.X+t.X, r.Y+t.Y
				isSnapped := isDrag && snappedID.Get() == t.ID
				isCurrent := !isDrag && t.ID == curID
				switch {
				case isSnapped && !t.Valid:
					paintCircleFill(p, tx, ty, 6.5, tok.Danger.Alpha(0.18))
					paintCircleStroke(p, tx, ty, 4.0, 1.4, tok.Danger)
				case isSnapped:
					paintCircleFill(p, tx, ty, 7.0, tok.Accent.Alpha(0.20))
					paintCircleFill(p, tx, ty, 3.8, tok.Accent)
				case isCurrent:
					paintCircleFill(p, tx, ty, 3.8, arcCol)
				case isHov || isDrag:
					col := tok.TextMuted.Alpha(0.55)
					if !t.Valid {
						col = tok.Danger.Alpha(0.45)
					}
					paintCircleStroke(p, tx, ty, 3.5, 1.0, col)
				default:
					paintCircleFill(p, tx, ty, 2.2, tok.Line2)
				}
			}
		})
}

func cubicArcPath(x0, y0, x1, y1 float32) *ui.Path {
	dx := float32(math.Max(28, math.Abs(float64(x1-x0))*0.45))
	p := &ui.Path{}
	p.MoveTo(x0, y0)
	p.CubeTo(x0+dx, y0, x1-dx, y1, x1, y1)
	return p
}
