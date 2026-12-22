package interact

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/tokens"
)

// paintCircleFill fills a vector circle on p.
func paintCircleFill(p *ui.Painter, cx, cy, r float32, c s.Color) {
	if r <= 0 || !c.IsSet() {
		return
	}
	cp := &ui.Path{}
	cp.Circle(cx, cy, r)
	p.FillPath(cp, c)
}

// paintCircleStroke strokes a vector circle on p.
func paintCircleStroke(p *ui.Painter, cx, cy, r, w float32, c s.Color) {
	if r <= 0 || w <= 0 || !c.IsSet() {
		return
	}
	cp := &ui.Path{}
	cp.Circle(cx, cy, r)
	p.StrokePath(cp, w, c)
}

// DrawGhostBaselineLine renders a calm dashed hairline marking the drag origin (startValue).
func DrawGhostBaselineLine(p *ui.Painter, tok tokens.Tokens, x0, y0, x1, y1 float32) {
	path := &ui.Path{}
	path.MoveTo(x0, y0)
	path.LineTo(x1, y1)
	path.Dash(0, 3, 2.5)
	p.StrokePath(path, 1.0, tok.TextMuted.Alpha(0.45))
}

// DrawGhostRect renders a dashed ghost outline for a baseline bar, cap, or cluster pod.
func DrawGhostRect(p *ui.Painter, tok tokens.Tokens, r ui.Rect, radius float32) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	p.StrokeDashed(r, tok.TextMuted.Alpha(0.42), radius, 1.0)
}

// DrawGhostCircle renders a dashed ghost ring marking a node's baseline position.
func DrawGhostCircle(p *ui.Painter, tok tokens.Tokens, cx, cy, r float32) {
	if r <= 0 {
		return
	}
	cp := &ui.Path{}
	cp.Circle(cx, cy, r)
	cp.Dash(0, 2.5, 2.0)
	p.StrokePath(cp, 1.0, tok.TextMuted.Alpha(0.45))
}

// DrawWallTick renders the high-damping physical constraint wall indicator (tok.Danger micro-tick).
func DrawWallTick(p *ui.Painter, tok tokens.Tokens, x, y, length float32, vertical bool) {
	if length <= 0 {
		return
	}
	if vertical {
		p.Line(x, y-length/2, x, y+length/2, 2.0, tok.Danger)
		return
	}
	p.Line(x-length/2, y, x+length/2, y, 2.0, tok.Danger)
}

// DrawOpticalGrip renders the minimal 1.5–2px Tern optical hairline grip revealed on hover/drag.
func DrawOpticalGrip(p *ui.Painter, tok tokens.Tokens, x, y, length float32, vertical bool, active bool, color s.Color) {
	col := color
	if !col.IsSet() {
		col = tok.TextMuted.Alpha(0.85)
		if active {
			col = tok.Accent
		}
	}
	w := float32(1.5)
	if active {
		w = 2.0
	}
	if vertical {
		p.Fill(ui.Rect{X: x - w/2, Y: y - length/2, W: w, H: length}, col, float32(tok.PillRadius))
		return
	}
	p.Fill(ui.Rect{X: x - length/2, Y: y - w/2, W: length, H: w}, col, float32(tok.PillRadius))
}

// DrawDetentTicks draws magnetic detent micro-ticks along a 1D track during active drag.
func DrawDetentTicks(p *ui.Painter, tok tokens.Tokens, track ui.Rect, minV, maxV float64, detents []float64, activeDetent float64, snapped bool, vertical bool) {
	if maxV <= minV || len(detents) == 0 {
		return
	}
	span := maxV - minV
	for _, d := range detents {
		if d < minV || d > maxV {
			continue
		}
		frac := float32((d - minV) / span)
		isActive := snapped && math.Abs(d-activeDetent) < 1e-9
		col := tok.TextMuted.Alpha(0.35)
		r := float32(1.25)
		if isActive {
			col = tok.Accent
			r = 2.2
		}
		if vertical {
			cy := track.Y + track.H*(1-frac)
			paintCircleFill(p, track.X+track.W/2, cy, r, col)
		} else {
			cx := track.X + track.W*frac
			paintCircleFill(p, cx, track.Y+track.H/2, r, col)
		}
	}
}

// DrawLockGlyph paints a crisp vector padlock indicating a frozen/locked scientific field.
func DrawLockGlyph(p *ui.Painter, tok tokens.Tokens, cx, cy, size float32) {
	rad := size * 0.40
	col := tok.TextMuted.Alpha(0.75)
	body := ui.Rect{
		X: cx - rad*0.72,
		Y: cy - rad*0.08,
		W: rad * 1.44,
		H: rad * 1.0,
	}
	p.Fill(body, col, 1.5)
	arc := &ui.Path{}
	steps := 10
	for i := 0; i <= steps; i++ {
		ang := (180.0 + float64(i)*180.0/float64(steps)) * math.Pi / 180.0
		ax := cx + rad*0.44*float32(math.Cos(ang))
		ay := (cy - rad*0.08) + rad*0.44*float32(math.Sin(ang))
		if i == 0 {
			arc.MoveTo(ax, ay)
		} else {
			arc.LineTo(ax, ay)
		}
	}
	p.StrokePath(arc, 1.15, col)
}

// DrawCaliperBracket renders a thin measurement caliper line with end caps between two coordinates.
func DrawCaliperBracket(p *ui.Painter, col s.Color, x0, y0, x1, y1 float32, vertical bool) {
	if !col.IsSet() {
		return
	}
	p.Line(x0, y0, x1, y1, 1.0, col)
	const capHalf float32 = 3.5
	if vertical {
		p.Line(x0-capHalf, y0, x0+capHalf, y0, 1.0, col)
		p.Line(x1-capHalf, y1, x1+capHalf, y1, 1.0, col)
		return
	}
	p.Line(x0, y0-capHalf, x0, y0+capHalf, 1.0, col)
	p.Line(x1, y1-capHalf, x1, y1+capHalf, 1.0, col)
}

// DeltaCaliperPill renders a floating monochrome tabular-numeral readout pill showing
// live value, optional delta caliper (e.g. "+12.5 µL"), optional "0.1×" Shift precision
// badge, and tok.Danger boundary cue when hitting a hard physical wall.
func DeltaCaliperPill(tok tokens.Tokens, valueText, deltaText string, shiftHeld, hitWall bool, blockedReason string) ui.Element {
	borderCol := tok.Line2
	bgCol := tok.Surface
	if tok.Dark {
		bgCol = tok.Elevated
	}
	if hitWall {
		borderCol = tok.Danger
	} else if shiftHeld {
		borderCol = tok.Accent
	}

	return ui.Row().
		IgnoreInput(true).
		Style(
			s.Align(s.Center),
			s.Gap(float32(tok.Spacing4)),
			s.Padding(float32(tok.Spacing4)*0.5, float32(tok.Spacing8)),
			s.Radius(float32(tok.PillRadius)),
			s.Background(bgCol),
			s.BorderWidth(1),
			s.BorderColor(borderCol),
			s.Shadow(s.BoxShadow{Y: 2, Blur: 6, Color: tok.ShadowColor.Alpha(0.32)}),
			s.NoShrink(true),
		).
		Children(func() {
			if valueText != "" {
				txtCol := tok.Text
				if hitWall {
					txtCol = tok.Danger
				}
				ui.Text(valueText).Style(
					s.FontSize(float32(tok.TextMeta)),
					s.FontWeight(s.Semibold),
					s.FontFeatures("tnum"),
					s.TextColor(txtCol),
					s.SingleLine(true),
				)
			}
			if deltaText != "" {
				ui.Text(deltaText).Style(
					s.FontSize(float32(tok.TextMeta)),
					s.FontFeatures("tnum"),
					s.TextColor(tok.TextMuted),
					s.SingleLine(true),
				)
			}
			if shiftHeld {
				ui.Text("0.1×").Style(
					s.FontSize(float32(tok.TextMeta)),
					s.FontWeight(s.Semibold),
					s.FontFeatures("tnum"),
					s.TextColor(tok.Accent),
					s.Padding(0, float32(tok.Spacing4)),
					s.Radius(float32(tok.PillRadius)),
					s.Background(tok.AccentSoftBg),
					s.SingleLine(true),
				)
			}
			if hitWall && blockedReason != "" {
				ui.Text(blockedReason).Style(
					s.FontSize(float32(tok.TextMeta)),
					s.FontFeatures("tnum"),
					s.TextColor(tok.Danger),
					s.SingleLine(true),
				)
			}
		})
}

// VernierScrubRail renders the mobile (<680dp) bottom 48dp precision tick rail.
// Fingers scrub below the graphic so the scientific diagram and tabular readout
// stay completely unobstructed. Pulling upward while scrubbing smoothly increases
// precision (0.5x / 0.1x vernier gear).
func VernierScrubRail(tok tokens.Tokens, ctrl *SessionController, fallbackHooks DragHooks[float64]) ui.Element {
	if ctrl == nil {
		return ui.Box()
	}
	host := ui.Box().Style(s.Width(s.Fill))
	host.Children(func() {
		ui.Show(ctrl.VernierOpen.Get, func() {
			ui.Dynamic(func() {
				// Re-render whenever a new target opens the rail.
				_ = ctrl.VernierVersion.Get()
				cfg := ctrl.VernierSnapshot()
				hooks := cfg.Hooks
				if hooks.OnPreview == nil && hooks.OnCommit == nil {
					hooks = fallbackHooks
				}

				c := cfg.Constraint
				minV, hasMin, maxV, hasMax := c.effectiveHardBounds()
				if !hasMin {
					minV = 0
				}
				if !hasMax || maxV <= minV {
					maxV = minV + 100
				}

				valSig := ui.NewSignal(cfg.Value)
				dragStart := ui.NewSignal(cfg.Value)
				dragStartX := float32(0)
				dragStartY := float32(0)
				dragging := ui.NewSignal(false)
				fineSig := ui.NewSignal(false)
				hitWallSig := ui.NewSignal(false)
				rubberSig := ui.NewSignal(float32(0))
				snappedSig := ui.NewSignal(false)
				detentSig := ui.NewSignal(0.0)

				railBg := tok.Elevated
				if !tok.Dark {
					railBg = tok.Surface
				}

				finishCommit := func() {
					start := dragStart.Peek()
					cur := valSig.Peek()
					if cur != start {
						hooks.emitCommit(start, cur)
					}
					ctrl.EndDrag(cfg.ID, cur != start, false)
					ctrl.CloseVernier()
				}

				finishCancel := func() {
					start := dragStart.Peek()
					valSig.Set(start)
					hooks.emitCancel(start)
					ctrl.EndDrag(cfg.ID, false, false)
					ctrl.CloseVernier()
				}

				ui.Column().
					Label("Precision Vernier Rail").
					Style(
						s.Width(s.Fill),
						s.Background(railBg),
						s.BorderWidth(1, 0, 0, 0),
						s.BorderColor(tok.Line2),
						s.Padding(float32(tok.Spacing8), float32(tok.Spacing12)),
						s.Gap(float32(tok.Spacing8)),
						s.Shadow(s.BoxShadow{Y: -4, Blur: 14, Color: tok.ShadowColor.Alpha(0.22)}),
					).
					Children(func() {
						// Top header: label + live readout + cancel/done buttons.
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(float32(tok.Spacing8))).Children(func() {
							ui.ButtonBase().Label("Cancel").OnClick(finishCancel).Style(
								s.Padding(float32(tok.Spacing4), float32(tok.Spacing8)),
								s.Radius(float32(tok.ControlRadius)),
								s.Hover(s.Background(tok.GhostHover)),
							).Children(func() {
								ui.Text("Cancel").Style(
									s.FontSize(float32(tok.TextMeta)),
									s.TextColor(tok.TextMuted),
								)
							})

							ui.Row().Style(s.Align(s.Center), s.Gap(float32(tok.Spacing4))).Children(func() {
								if cfg.Label != "" {
									ui.Text(cfg.Label).Style(
										s.FontSize(float32(tok.TextMeta)),
										s.TextColor(tok.TextMuted),
										s.SingleLine(true),
									)
								}
								ui.Text(func() string {
									return formatValueWithUnit(valSig.Get(), cfg.Unit)
								}).Style(
									s.FontSize(float32(tok.TextData)),
									s.FontWeight(s.Semibold),
									s.FontFeatures("tnum"),
									s.TextColor(func() s.Color {
										if hitWallSig.Get() {
											return tok.Danger
										}
										return tok.Text
									}),
									s.SingleLine(true),
								)
								ui.Show(fineSig.Get, func() {
									ui.Text("0.1×").Style(
										s.FontSize(float32(tok.TextMeta)),
										s.FontWeight(s.Semibold),
										s.FontFeatures("tnum"),
										s.TextColor(tok.Accent),
										s.Padding(0, float32(tok.Spacing4)),
										s.Radius(float32(tok.PillRadius)),
										s.Background(tok.AccentSoftBg),
									)
								})
							})

							ui.ButtonBase().Label("Done").OnClick(finishCommit).Style(
								s.Padding(float32(tok.Spacing4), float32(tok.Spacing8)),
								s.Radius(float32(tok.ControlRadius)),
								s.Background(tok.AccentSoftBg),
							).Children(func() {
								ui.Text("Done").Style(
									s.FontSize(float32(tok.TextMeta)),
									s.FontWeight(s.Semibold),
									s.TextColor(tok.Accent),
								)
							})
						})

						// Bottom 48dp tick rail surface.
						ui.Box().
							Label("Vernier Tick Track").
							Style(
								s.Width(s.Fill),
								s.Height(DefaultVernierHeightDp),
								s.Radius(float32(tok.ControlRadius)),
								s.Background(tok.Fill1),
								s.BorderWidth(1),
								s.BorderColor(tok.Line1),
								s.Cursor(s.CursorResizeEW),
							).
							OnPointer(func(ev ui.PointerEvent) {
								pxPerUnit := cfg.PxPerUnit
								if pxPerUnit <= 0 {
									pxPerUnit = 240.0 / (maxV - minV)
								}
								switch ev.Kind {
								case ui.PointerPress:
									dragStartX = ev.X
									dragStartY = ev.Y
									cur := valSig.Peek()
									dragStart.Set(cur)
									dragging.Set(true)
									ctrl.BeginDrag(cfg.ID, cur, finishCancel)
									hooks.emitBegin(cur)
								case ui.PointerMove:
									if !dragging.Peek() {
										return
									}
									dx := float64(ev.X - dragStartX)
									// Pulling upward above the rail smoothly shifts to 0.1x precision (one-handed mobile vernier).
									lift := float64(dragStartY - ev.Y)
									fine := (ev.Mods&ui.Shift != 0) || lift >= 28
									res := ApplyScrubDelta(dragStart.Peek(), dx, pxPerUnit, fine, c)
									valSig.Set(res.ClampedValue)
									fineSig.Set(res.FineMode)
									hitWallSig.Set(res.HitWall)
									rubberSig.Set(float32(res.RubberOffsetPx))
									snappedSig.Set(res.SnappedDetent)
									detentSig.Set(res.DetentValue)
									ctrl.UpdateDrag(cfg.ID, res)
									hooks.emitPreview(res.ClampedValue)
								case ui.PointerRelease:
									if !dragging.Peek() {
										return
									}
									dragging.Set(false)
									rubberSig.Set(0)
									fineSig.Set(false)
									hitWallSig.Set(false)
								case ui.PointerCancel:
									if dragging.Peek() {
										dragging.Set(false)
										finishCancel()
									}
								}
							}).
							Draw(func(p *ui.Painter, r ui.Rect) {
								if r.W <= 16 || r.H <= 8 {
									return
								}
								padX := float32(tok.Spacing12)
								x0, x1 := r.X+padX, r.X+r.W-padX
								tw := x1 - x0
								cy := r.Y + r.H/2

								// Fine ruler ticks across the 48dp rail.
								const tickCount = 24
								for i := 0; i <= tickCount; i++ {
									tx := x0 + tw*(float32(i)/tickCount)
									halfH := float32(5)
									col := tok.Line2
									if i%6 == 0 {
										halfH = 10
										col = tok.Line3
									}
									p.Line(tx, cy-halfH, tx, cy+halfH, 1.0, col)
								}

								// Ghost baseline tick while actively scrubbing.
								if dragging.Get() {
									bf := clampF32(float32((dragStart.Get()-minV)/(maxV-minV)), 0, 1)
									bx := x0 + tw*bf
									DrawGhostBaselineLine(p, tok, bx, r.Y+6, bx, r.Y+r.H-6)
								}

								// Magnetic detent ticks.
								track := ui.Rect{X: x0, Y: cy - 8, W: tw, H: 16}
								DrawDetentTicks(p, tok, track, minV, maxV, c.Detents, detentSig.Get(), snappedSig.Get(), false)

								// Indicator needle with <= 6px rubber-band wall offset.
								vf := clampF32(float32((valSig.Get()-minV)/(maxV-minV)), 0, 1)
								nx := clampF32(x0+tw*vf+rubberSig.Get(), r.X+4, r.X+r.W-4)
								if hitWallSig.Get() {
									wx := x0
									if vf > 0.5 {
										wx = x1
									}
									DrawWallTick(p, tok, wx, cy, r.H-10, true)
								}
								DrawOpticalGrip(p, tok, nx, cy, r.H-14, true, dragging.Get(), s.Color{})
							})
					})
			})
		})
	})
	return host
}
