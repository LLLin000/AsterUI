// Package geo provides AsterUI's GPU-vector geometric micro-primitives.
// Every primitive consumes tokens.Tokens strictly (zero hardcoded hex colors,
// zero business-domain imports) and renders via MyGo's ui.Painter vector paths.
package geo

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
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

func arcPath(cx, cy, r, startDeg, endDeg float32) *ui.Path {
	p := &ui.Path{}
	steps := int(math.Max(14, math.Abs(float64(endDeg-startDeg))/7.0))
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		ang := (float64(startDeg) + t*float64(endDeg-startDeg)) * math.Pi / 180.0
		x := cx + r*float32(math.Cos(ang))
		y := cy + r*float32(math.Sin(ang))
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	return p
}

func piePath(cx, cy, r, startDeg, endDeg float32) *ui.Path {
	if endDeg-startDeg >= 359.5 {
		p := &ui.Path{}
		p.Circle(cx, cy, r)
		return p
	}
	p := &ui.Path{}
	p.MoveTo(cx, cy)
	steps := int(math.Max(14, math.Abs(float64(endDeg-startDeg))/6.0))
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		ang := (float64(startDeg) + t*float64(endDeg-startDeg)) * math.Pi / 180.0
		p.LineTo(cx+r*float32(math.Cos(ang)), cy+r*float32(math.Sin(ang)))
	}
	p.Close()
	return p
}

func polyPath(pts ...[2]float32) *ui.Path {
	p := &ui.Path{}
	for i, pt := range pts {
		if i == 0 {
			p.MoveTo(pt[0], pt[1])
		} else {
			p.LineTo(pt[0], pt[1])
		}
	}
	p.Close()
	return p
}

func diamondPath(cx, cy, r float32) *ui.Path {
	return polyPath(
		[2]float32{cx, cy - r},
		[2]float32{cx + r, cy},
		[2]float32{cx, cy + r},
		[2]float32{cx - r, cy},
	)
}

func checkPath(cx, cy, sz float32) *ui.Path {
	p := &ui.Path{}
	p.MoveTo(cx-sz*0.40, cy+sz*0.03)
	p.LineTo(cx-sz*0.09, cy+sz*0.35)
	p.LineTo(cx+sz*0.43, cy-sz*0.30)
	p.Cap(ui.RoundCap).Join(ui.RoundJoin)
	return p
}

func strokeCircle(p *ui.Painter, cx, cy, r, w float32, c s.Color) {
	cp := &ui.Path{}
	cp.Circle(cx, cy, r)
	p.StrokePath(cp, w, c)
}

func fillCircle(p *ui.Painter, cx, cy, r float32, c s.Color) {
	cp := &ui.Path{}
	cp.Circle(cx, cy, r)
	p.FillPath(cp, c)
}

// drawPieRing draws a Things 3 inspired inset-gap pie ring:
// crisp outer hairline + optical gap + solid inner wedge.
func drawPieRing(p *ui.Painter, cx, cy, size, frac float32, tone s.Color) {
	frac = clamp01(frac)
	rad := size * 0.435
	ringW := float32(1.25)
	gap := float32(2.0)
	if size <= 13 {
		ringW = 1.15
		gap = 1.65
	}
	pieR := rad - ringW*0.5 - gap
	if pieR < 1.1 {
		pieR = 1.1
	}
	strokeCircle(p, cx, cy, rad, ringW, tone.Alpha(0.80))
	if frac > 0.01 {
		p.FillPath(piePath(cx, cy, pieR, -90, -90+360*frac), tone)
	}
}
