package agent

import (
	"math"

	"github.com/LLLin000/AsterUI/motion"
	"github.com/LLLin000/AsterUI/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OrbState drives the 3D AsterOrb's visual energy and halo behavior.
type OrbState uint8

const (
	OrbIdle     OrbState = iota // Calm slow orbital rotation
	OrbThinking                 // Energetic spin + sweeping Fresnel halo
	OrbApproval                 // Warm amber notification badge on rim
	OrbOpen                     // Elevated active glow while panel is open
)

// OrbOptions configures AsterOrb rendering.
type OrbOptions struct {
	Size   float32
	State  OrbState
	Static bool // Locks deterministic hero angle (0.65 rad) for snapshots/reduced motion
}

// AsterOrb renders a GPU-drawn 3D optical glass sphere with perspective-projected,
// Z-depth-sorted Tri-Stream orbital ribbons (Violet / Amber / Emerald),
// luminous core nucleus, off-center radial shading, and top-left glass specular dome.
func AsterOrb(tok tokens.Tokens, opts OrbOptions) ui.Element {
	size := opts.Size
	if size <= 0 {
		size = 48
	}
	return ui.Box().Style(
		s.Width(size),
		s.Height(size),
		s.NoShrink(true),
	).Draw(func(p *ui.Painter, r ui.Rect) {
		paintAsterOrb(p, r, tok, opts)
	})
}

// FloatingOrbButton wraps a 3D AsterOrb inside a tactile floating pill button.
func FloatingOrbButton(tok tokens.Tokens, opts OrbOptions, onClick func()) ui.Element {
	if opts.Size <= 0 {
		opts.Size = 56
	}
	btn := ui.ButtonBase().
		Label("Toggle AsterNous AI Assistant").
		Style(
			s.Width(opts.Size),
			s.Height(opts.Size),
			s.Radius(float32(tok.PillRadius)),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Cursor(s.CursorPointer),
			s.NoShrink(true),
			motion.TactilePress(),
		).
		Children(func() {
			AsterOrb(tok, opts)
		})
	if onClick != nil {
		btn.OnClick(onClick)
	}
	return btn
}

func paintAsterOrb(p *ui.Painter, r ui.Rect, tok tokens.Tokens, opts OrbOptions) {
	dim := min(r.W, r.H)
	if dim <= 2 {
		return
	}
	cx := r.X + r.W/2
	cy := r.Y + r.H/2
	rad := dim / 2
	sphereRect := ui.Rect{X: cx - rad, Y: cy - rad, W: dim, H: dim}

	phase := float64(0.68)
	if !opts.Static && !p.ReduceMotion() {
		p.AnimationFrame()
		sec := float64(p.Now().UnixNano()) / 1e9
		speed := 0.55
		if opts.State == OrbThinking {
			speed = 1.9
		} else if opts.State == OrbOpen {
			speed = 0.85
		}
		phase = math.Mod(sec*speed, math.Pi*2)
	}

	// 1. Multi-layer soft ambient drop shadow (deep obsidian + violet bounce).
	p.Shadow(sphereRect, rad, 0, dim*0.14, dim*0.32, 0, s.RGBA(18, 16, 36, 0.24))
	p.Shadow(sphereRect, rad, 0, dim*0.04, dim*0.12, 0, s.RGBA(108, 92, 231, 0.22))

	// 2. Active sweeping Fresnel halo when thinking or open.
	if opts.State == OrbThinking || opts.State == OrbOpen {
		haloPad := dim * 0.08
		haloRect := ui.Rect{
			X: sphereRect.X - haloPad,
			Y: sphereRect.Y - haloPad,
			W: sphereRect.W + haloPad*2,
			H: sphereRect.H + haloPad*2,
		}
		angleDeg := float32(phase * 180 / math.Pi)
		haloAlpha := float32(0.45)
		if opts.State == OrbThinking {
			haloAlpha = 0.78
		}
		p.FillConicGradient(haloRect, ui.ConicGradient{
			Angle: angleDeg,
			Oklab: true,
			Stops: []ui.GradientStop{
				{Color: s.RGBA(108, 92, 231, haloAlpha), At: 0.0},
				{Color: s.RGBA(165, 150, 255, haloAlpha*0.6), At: 0.25},
				{Color: s.RGBA(52, 211, 153, haloAlpha*0.35), At: 0.55},
				{Color: s.RGBA(108, 92, 231, 0.0), At: 0.8},
				{Color: s.RGBA(108, 92, 231, haloAlpha), At: 1.0},
			},
		}, rad+haloPad)
	}

	// 3. Off-center 3D radial sphere body (Oklab luminous pearl-violet -> deep indigo-obsidian).
	p.FillRadialGradient(sphereRect, ui.RadialGradient{
		Center: ui.Point{X: 0.34, Y: 0.28},
		Radius: rad * 1.18,
		Oklab:  true,
		Stops: []ui.GradientStop{
			{Color: s.Hex("#b8adff"), At: 0.0},
			{Color: s.Hex("#6c5ce7"), At: 0.36},
			{Color: s.Hex("#2b235a"), At: 0.78},
			{Color: s.Hex("#16132d"), At: 1.0},
		},
	}, rad)

	// 4. Clipped internal 3D orbital ribbons + luminous nucleus + specular glass dome.
	p.Clip(sphereRect, rad, func() {
		// Subtle warm/emerald subsurface bounce at bottom-right.
		p.FillRadialGradient(sphereRect, ui.RadialGradient{
			Center: ui.Point{X: 0.78, Y: 0.82},
			Radius: rad * 0.72,
			Oklab:  true,
			Stops: []ui.GradientStop{
				{Color: s.RGBA(165, 150, 255, 0.28), At: 0.0},
				{Color: s.RGBA(165, 150, 255, 0.0), At: 1.0},
			},
		}, rad)

		paintOrbitalRibbons3D(p, cx, cy, rad, phase, opts.State == OrbThinking)

		// Top-left glass dome specular highlight.
		domeR := ui.Rect{X: cx - rad*0.74, Y: cy - rad*0.86, W: rad * 1.15, H: rad * 0.76}
		p.FillRadialGradient(domeR, ui.RadialGradient{
			Center: ui.Point{X: 0.45, Y: 0.38},
			Radius: rad * 0.58,
			Oklab:  true,
			Stops: []ui.GradientStop{
				{Color: s.RGBA(255, 255, 255, 0.58), At: 0.0},
				{Color: s.RGBA(255, 255, 255, 0.14), At: 0.55},
				{Color: s.RGBA(255, 255, 255, 0.0), At: 1.0},
			},
		}, rad*0.58)
	})

	// 5. Crisp 1px glass Fresnel rim + inner depth shadow.
	p.InsetShadow(sphereRect, rad, 0, -dim*0.04, dim*0.14, 0, s.RGBA(10, 8, 24, 0.45))
	p.Border(sphereRect, s.RGBA(255, 255, 255, 0.34), 1, rad)

	// 6. Optional Approval badge dot on upper-right rim.
	if opts.State == OrbApproval {
		dotR := max(float32(4), dim*0.12)
		dx := cx + rad*0.66 - dotR
		dy := cy - rad*0.66 - dotR
		dotRect := ui.Rect{X: dx, Y: dy, W: dotR * 2, H: dotR * 2}
		p.Fill(dotRect, s.Hex("#f59e0b"), dotR)
		p.Border(dotRect, tok.Canvas, 1.5, dotR)
	}
}

type orbSeg struct {
	x0, y0, x1, y1 float32
	zAvg           float64
	col            s.Color
	width          float32
}

func paintOrbitalRibbons3D(p *ui.Painter, cx, cy, rad float32, phase float64, energetic bool) {
	type orbitSpec struct {
		tiltX, tiltY, spinOffset float64
		col                      s.Color
	}
	orbits := []orbitSpec{
		{tiltX: 0.92, tiltY: 0.35, spinOffset: 0.0, col: s.Hex("#c4b5fd")},          // Violet primary
		{tiltX: -0.78, tiltY: 1.05, spinOffset: 2.094, col: s.Hex("#fbbf24")},       // Amber execution
		{tiltX: 0.32, tiltY: -1.12, spinOffset: 4.188, col: s.Hex("#34d399")},       // Emerald core
	}

	const steps = 28
	orbitRadius := float64(rad) * 0.68
	focal := float64(rad) * 2.8
	strokeBase := max(float32(1.2), rad*0.075)
	if energetic {
		strokeBase *= 1.15
	}

	var backSegs, frontSegs []orbSeg
	for _, ob := range orbits {
		ang := phase + ob.spinOffset
		cosA, sinA := math.Cos(ang), math.Sin(ang)
		cosX, sinX := math.Cos(ob.tiltX), math.Sin(ob.tiltX)
		cosY, sinY := math.Cos(ob.tiltY), math.Sin(ob.tiltY)

		pts := make([][3]float64, steps+1)
		for i := 0; i <= steps; i++ {
			t := (float64(i) / steps) * math.Pi * 2
			lx := orbitRadius * math.Cos(t)
			ly := orbitRadius * 0.56 * math.Sin(t)
			lz := 0.0

			// Rotate around Z (spin)
			rx := lx*cosA - ly*sinA
			ry := lx*sinA + ly*cosA
			rz := lz

			// Tilt around X
			y1 := ry*cosX - rz*sinX
			z1 := ry*sinX + rz*cosX

			// Yaw around Y
			x2 := rx*cosY + z1*sinY
			z2 := -rx*sinY + z1*cosY

			persp := focal / (focal - z2)
			pts[i] = [3]float64{float64(cx) + x2*persp, float64(cy) + y1*persp, z2}
		}

		for i := 0; i < steps; i++ {
			p0, p1 := pts[i], pts[i+1]
			zAvg := (p0[2] + p1[2]) * 0.5
			depthNorm := float32((zAvg/orbitRadius + 1) * 0.5) // 0..1
			if depthNorm < 0 {
				depthNorm = 0
			} else if depthNorm > 1 {
				depthNorm = 1
			}
			alpha := float32(0.22) + depthNorm*0.74
			col := s.RGBA(ob.col.R, ob.col.G, ob.col.B, alpha)
			seg := orbSeg{
				x0:    float32(p0[0]),
				y0:    float32(p0[1]),
				x1:    float32(p1[0]),
				y1:    float32(p1[1]),
				zAvg:  zAvg,
				col:   col,
				width: strokeBase * (0.65 + 0.55*depthNorm),
			}
			if zAvg < 0 {
				backSegs = append(backSegs, seg)
			} else {
				frontSegs = append(frontSegs, seg)
			}
		}
	}

	// Draw back hemisphere ribbons first.
	for _, seg := range backSegs {
		path := (&ui.Path{}).MoveTo(seg.x0, seg.y0).LineTo(seg.x1, seg.y1).Cap(ui.RoundCap)
		p.StrokePath(path, seg.width, seg.col)
	}

	// Draw luminous 3D core nucleus at center.
	coreR := rad * 0.34
	coreRect := ui.Rect{X: cx - coreR, Y: cy - coreR, W: coreR * 2, H: coreR * 2}
	p.FillRadialGradient(coreRect, ui.RadialGradient{
		Center: ui.Point{X: 0.40, Y: 0.36},
		Radius: coreR,
		Oklab:  true,
		Stops: []ui.GradientStop{
			{Color: s.RGBA(255, 255, 255, 0.96), At: 0.0},
			{Color: s.RGBA(196, 181, 253, 0.85), At: 0.45},
			{Color: s.RGBA(108, 92, 231, 0.0), At: 1.0},
		},
	}, coreR)

	// Draw front hemisphere ribbons over nucleus for genuine 3D occlusion.
	for _, seg := range frontSegs {
		path := (&ui.Path{}).MoveTo(seg.x0, seg.y0).LineTo(seg.x1, seg.y1).Cap(ui.RoundCap)
		p.StrokePath(path, seg.width, seg.col)
	}
}
