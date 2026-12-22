package interact

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/geo"
	"github.com/LLLin000/AsterUI/tokens"
)

// ClusterCount represents the biological (Clusters = n) × technical (PerCluster = k)
// replicate structure of a DotMatrix cohort.
type ClusterCount struct {
	Clusters   int // Independent biological replicates (n)
	PerCluster int // Technical replicates per biological unit (k)
}

type clusterHandleConfig struct {
	id          string
	label       string
	role        geo.DotRole
	minN        int
	maxN        int
	minK        int
	maxK        int
	locked      bool
	hooks       DragHooks[ClusterCount]
	ctrl        *SessionController
	showReadout bool
}

// ClusterHandleOption configures ClusterHandle.
type ClusterHandleOption func(*clusterHandleConfig)

// WithClusterLabel sets an accessible label.
func WithClusterLabel(label string) ClusterHandleOption {
	return func(c *clusterHandleConfig) { c.label = label }
}

// WithClusterRole sets the underlying DotMatrix role encoding.
func WithClusterRole(role geo.DotRole) ClusterHandleOption {
	return func(c *clusterHandleConfig) { c.role = role }
}

// WithClusterBounds configures min/max for biological replicates (n) and technical replicates (k).
func WithClusterBounds(minN, maxN, minK, maxK int) ClusterHandleOption {
	return func(c *clusterHandleConfig) {
		if minN > 0 {
			c.minN = minN
		}
		if maxN >= c.minN {
			c.maxN = maxN
		}
		if minK > 0 {
			c.minK = minK
		}
		if maxK >= c.minK {
			c.maxK = maxK
		}
	}
}

// WithClusterLocked freezes replicate editing.
func WithClusterLocked(locked bool) ClusterHandleOption {
	return func(c *clusterHandleConfig) { c.locked = locked }
}

// WithClusterHooks attaches coalesced Begin/Preview/Commit/Cancel callbacks.
func WithClusterHooks(hooks DragHooks[ClusterCount]) ClusterHandleOption {
	return func(c *clusterHandleConfig) { c.hooks = hooks }
}

// WithClusterController attaches a SessionController for Ghost/Esc coordination.
func WithClusterController(ctrl *SessionController) ClusterHandleOption {
	return func(c *clusterHandleConfig) { c.ctrl = ctrl }
}

// WithClusterReadout toggles the compact "n=3 × k=2" tabular readout shown on hover/drag.
func WithClusterReadout(show bool) ClusterHandleOption {
	return func(c *clusterHandleConfig) { c.showReadout = show }
}

// ClusterHandle is Verb 5: an interactive edge handle wrapping geo.DotMatrix.
// Drag horizontally to add/remove technical replicates (k) or vertically to add/remove
// biological replicates (n) with integer magnetic detents and ghost preview dots/pods.
// Automatically triggers the pseudoreplication warning detent (n==1 && k>=4) with Haptics.Warning().
func ClusterHandle(tok tokens.Tokens, count *ui.Signal[ClusterCount], opts ...ClusterHandleOption) ui.Element {
	cfg := clusterHandleConfig{
		id:          autoHandleID("cluster"),
		label:       "Replicate Cohort",
		role:        geo.DotTreatment,
		minN:        1,
		maxN:        6,
		minK:        1,
		maxK:        9,
		showReadout: true,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	hovered := ui.NewSignal(false)
	dragging := ui.NewSignal(false)
	startCount := ui.NewSignal(ClusterCount{Clusters: 3, PerCluster: 3})
	hitWall := ui.NewSignal(false)
	rubberX := ui.NewSignal(float32(0))
	pseudoWarn := ui.NewSignal(false)
	lastPseudoWarn := false

	var (
		pressX float32
		pressY float32
		moved  bool
		lastN  int
		lastK  int
	)

	getCount := func() ClusterCount {
		if count == nil {
			return ClusterCount{Clusters: 3, PerCluster: 3}
		}
		return count.Peek()
	}

	clampCount := func(c ClusterCount) (ClusterCount, bool) {
		wall := false
		if c.Clusters < cfg.minN {
			c.Clusters = cfg.minN
			wall = true
		} else if c.Clusters > cfg.maxN {
			c.Clusters = cfg.maxN
			wall = true
		}
		if c.PerCluster < cfg.minK {
			c.PerCluster = cfg.minK
			wall = true
		} else if c.PerCluster > cfg.maxK {
			c.PerCluster = cfg.maxK
			wall = true
		}
		return c, wall
	}

	cancelDrag := func() {
		sc := startCount.Peek()
		if count != nil {
			count.Set(sc)
		}
		dragging.Set(false)
		hitWall.Set(false)
		rubberX.Set(0)
		pseudoWarn.Set(sc.Clusters == 1 && sc.PerCluster >= 4)
		cfg.hooks.emitCancel(sc)
		if cfg.ctrl != nil {
			cfg.ctrl.EndDrag(cfg.id, false, hovered.Peek())
		}
	}

	return ui.Column().
		Style(s.Gap(float32(tok.Spacing4)), s.NoShrink(true)).
		Children(func() {
			ui.Row().
				Label(cfg.label).
				Focusable().
				Style(
					s.Align(s.Center),
					s.Gap(float32(tok.Spacing8)),
					s.Padding(float32(tok.Spacing4)*0.5, float32(tok.Spacing4)),
					s.Radius(float32(tok.PillRadius)),
					s.Cursor(func() s.CursorShape {
						if cfg.locked {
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
					s.Background(func() s.Color {
						if hovered.Get() || dragging.Get() {
							return tok.GhostHover
						}
						return s.Transparent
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
					cur := getCount()
					next := cur
					switch k.Key {
					case ui.KeyRight:
						if k.Mods&ui.Shift != 0 {
							next.Clusters++
						} else {
							next.PerCluster++
						}
					case ui.KeyLeft:
						if k.Mods&ui.Shift != 0 {
							next.Clusters--
						} else {
							next.PerCluster--
						}
					case ui.KeyUp:
						next.Clusters++
					case ui.KeyDown:
						next.Clusters--
					default:
						return false
					}
					clamped, wall := clampCount(next)
					if wall {
						EmitHaptic(HapticError)
					} else if clamped.Clusters == 1 && clamped.PerCluster >= 4 {
						EmitHaptic(HapticWarning)
					} else if clamped != cur {
						EmitHaptic(HapticSelection)
					}
					if count != nil {
						count.Set(clamped)
					}
					if clamped != cur {
						cfg.hooks.emitCommit(cur, clamped)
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
					switch ev.Kind {
					case ui.PointerPress:
						pressX = ev.X
						pressY = ev.Y
						moved = false
						sc := getCount()
						startCount.Set(sc)
						lastN = sc.Clusters
						lastK = sc.PerCluster
						lastPseudoWarn = sc.Clusters == 1 && sc.PerCluster >= 4
						pseudoWarn.Set(lastPseudoWarn)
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
							sc := startCount.Peek()
							cfg.hooks.emitBegin(sc)
							if cfg.ctrl != nil {
								cfg.ctrl.BeginDrag(cfg.id, float64(sc.PerCluster), cancelDrag)
							}
						}

						// Integer magnetic detents: 10px per replicate dot (x) / 14px per biological pod (y).
						// Shift = 0.1x precision (Wait: still requires 10x farther drag for integer steps, natural fine control).
						scale := 1.0
						if ev.Mods&ui.Shift != 0 {
							scale = DefaultFineScale
						}
						rawK := float64(startCount.Peek().PerCluster) + (dx*scale)/10.0
						rawN := float64(startCount.Peek().Clusters) + (-dy*scale)/14.0
						desired := ClusterCount{
							Clusters:   int(math.Round(rawN)),
							PerCluster: int(math.Round(rawK)),
						}
						clamped, wall := clampCount(desired)
						hitWall.Set(wall)
						if wall {
							var over float64
							if desired.PerCluster < cfg.minK {
								over = float64(rawK-float64(cfg.minK)) * 10.0
							} else if desired.PerCluster > cfg.maxK {
								over = float64(rawK-float64(cfg.maxK)) * 10.0
							}
							rubberX.Set(float32(RubberBandOffset(over, DefaultMaxRubberPx)))
						} else {
							rubberX.Set(0)
						}

						isPseudo := clamped.Clusters == 1 && clamped.PerCluster >= 4
						pseudoWarn.Set(isPseudo)

						if clamped.Clusters != lastN || clamped.PerCluster != lastK {
							if isPseudo && !lastPseudoWarn {
								EmitHaptic(HapticWarning)
							} else if wall {
								EmitHaptic(HapticError)
							} else {
								EmitHaptic(HapticSelection)
							}
							lastN = clamped.Clusters
							lastK = clamped.PerCluster
							lastPseudoWarn = isPseudo
							if count != nil {
								count.Set(clamped)
							}
							cfg.hooks.emitPreview(clamped)
						}
					case ui.PointerRelease:
						if dragging.Peek() {
							sc := startCount.Peek()
							fc := getCount()
							changed := fc != sc
							dragging.Set(false)
							hitWall.Set(false)
							rubberX.Set(0)
							if changed {
								cfg.hooks.emitCommit(sc, fc)
							} else {
								cfg.hooks.emitCancel(sc)
							}
							if cfg.ctrl != nil {
								cfg.ctrl.EndDrag(cfg.id, changed, hovered.Peek())
							}
						}
						moved = false
					case ui.PointerCancel:
						if dragging.Peek() {
							cancelDrag()
						}
						moved = false
					}
				}).
				Children(func() {
					ui.Dynamic(func() {
						cur := getCount()
						if count != nil {
							cur = count.Get()
						}
						role := cfg.role
						if cur.Clusters == 1 && cur.PerCluster >= 4 {
							role = geo.DotWarn
						}
						geo.DotMatrix(tok, cur.Clusters, cur.PerCluster, geo.WithRole(role), geo.WithMaxClusters(cfg.maxN), geo.WithMaxPerCluster(cfg.maxK))
					})

					// Trailing ghost pod hint revealed only on hover/drag.
					ui.Box().IgnoreInput(true).Style(s.Width(16), s.Height(14), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
						if !hovered.Get() && !dragging.Get() {
							return
						}
						cy := r.Y + r.H/2
						if cfg.locked {
							DrawLockGlyph(p, tok, r.X+r.W/2, cy, 11)
							return
						}
						gx := r.X + 3 + rubberX.Get()
						gx = clampF32(gx, r.X, r.X+r.W-3)
						DrawOpticalGrip(p, tok, gx, cy, 12, true, dragging.Get(), s.Color{})
						if dragging.Get() {
							DrawGhostCircle(p, tok, r.X+11, cy, 2.3)
						}
					})
				})

			// Floating delta readout only during active drag or hover when enabled.
			if cfg.showReadout {
				ui.Show(func() bool { return dragging.Get() || hovered.Get() }, func() {
					ui.Dynamic(func() {
						cur := getCount()
						if count != nil {
							cur = count.Get()
						}
						sc := startCount.Get()
						valTxt := fmt.Sprintf("n=%d × k=%d", cur.Clusters, cur.PerCluster)
						deltaTxt := ""
						if dragging.Get() {
							dn := cur.Clusters - sc.Clusters
							dk := cur.PerCluster - sc.PerCluster
							if dn != 0 || dk != 0 {
								deltaTxt = fmt.Sprintf("Δn=%+d Δk=%+d", dn, dk)
							}
						}
						warnTxt := ""
						isWarn := pseudoWarn.Get() || (cur.Clusters == 1 && cur.PerCluster >= 4)
						if isWarn {
							warnTxt = "pseudoreplication"
						}
						DeltaCaliperPill(tok, valTxt, deltaTxt, false, hitWall.Get() || isWarn, warnTxt)
					})
				})
			}
		})
}
