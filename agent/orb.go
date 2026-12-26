package agent

import (
	"math"
	"sort"

	"github.com/LLLin000/AsterUI/motion"
	"github.com/LLLin000/AsterUI/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OrbState drives the monochrome kinetic 3-ribbon orb's morphing and energy.
type OrbState uint8

const (
	OrbIdle     OrbState = iota // Softened 3-ribbon AsterLab mark + companion spark
	OrbThinking                 // Full 3D monochrome hollow ribbon sphere in motion
	OrbApproval                 // Monochrome high-contrast approval indicator
	OrbOpen                     // Spherical bloom active pose
	OrbUnread                   // Calm finished/unread attention indicator on idle orb
)

// OrbOptions configures AsterOrb rendering.
type OrbOptions struct {
	Size     float32
	State    OrbState
	Static   bool             // Locks deterministic hero pose for snapshots and reduced motion
	UseMorph bool             // Overrides state morph factor with explicit Morph [0..1]
	Morph    float32          // Explicit morph progress (0 = 3-ribbon mark, 1 = 3D sphere)
	Hovered  *ui.Signal[bool] // Optional live hover signal driving spherical bloom
}

// AsterOrb renders AsterLab's pure-monochrome kinetic 3-ribbon emblem that smoothly
// morphs from a softened 3-line assistant mark into a hollow 3D floating sphere.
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

// FloatingOrbButton wraps the transparent monochrome morphing orb inside a
// zero-chrome tactile button (no opaque circle or pill background).
func FloatingOrbButton(tok tokens.Tokens, opts OrbOptions, onClick func()) ui.Element {
	if opts.Size <= 0 {
		opts.Size = 60
	}
	btn := ui.ButtonBase().
		Label("Toggle AsterNous AI Assistant").
		Style(
			s.Width(opts.Size),
			s.Height(opts.Size),
			s.Background(s.Transparent),
			s.BorderWidth(0),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Cursor(s.CursorPointer),
			s.NoShrink(true),
			s.Hover(s.Scale(1.06)),
			motion.TactilePress(),
		).
		Children(func() {
			AsterOrb(tok, opts)
		})
	if opts.Hovered != nil {
		hov := opts.Hovered
		btn.OnHover(func(in bool) {
			hov.Set(in)
		})
	}
	if onClick != nil {
		btn.OnClick(onClick)
	}
	return btn
}

type ribbonSeg struct {
	x0, y0, x1, y1 float32
	zAvg           float64
	zNorm          float32
	width          float32
	ribbonIdx      int
}

type monoTone struct {
	frontCol s.Color
	backCol  s.Color
	specCol  s.Color
	weight   float32
}

func cubicBezier(p0, c1, c2, p1 [2]float64, t float64) (float64, float64) {
	u := 1 - t
	tt := t * t
	uu := u * u
	uuu := uu * u
	ttt := tt * t
	x := uuu*p0[0] + 3*uu*t*c1[0] + 3*u*tt*c2[0] + ttt*p1[0]
	y := uuu*p0[1] + 3*uu*t*c1[1] + 3*u*tt*c2[1] + ttt*p1[1]
	return x, y
}

// logoPoint samples the 3 softened, concentric AsterLab S-wave curves in [-1, +1] space.
func logoPoint(ri int, u, phase float64, live bool) (float64, float64, float64) {
	type twoSegCurve struct {
		p0, c1, c2, p1, c3, c4, p2 [2]float64
		zBase                      float64
	}
	curves := [3]twoSegCurve{
		{ // Outer primary ribbon
			p0: [2]float64{-0.64, 0.22}, c1: [2]float64{-0.26, 0.22}, c2: [2]float64{-0.18, -0.54}, p1: [2]float64{0.16, -0.54},
			c3: [2]float64{0.54, -0.54}, c4: [2]float64{0.58, -0.08}, p2: [2]float64{0.56, 0.44},
			zBase: -0.14,
		},
		{ // Middle ribbon
			p0: [2]float64{-0.60, 0.40}, c1: [2]float64{-0.20, 0.40}, c2: [2]float64{-0.06, -0.32}, p1: [2]float64{0.16, -0.32},
			c3: [2]float64{0.39, -0.32}, c4: [2]float64{0.40, 0.02}, p2: [2]float64{0.39, 0.48},
			zBase: 0.0,
		},
		{ // Inner core ribbon
			p0: [2]float64{-0.52, 0.56}, c1: [2]float64{-0.14, 0.56}, c2: [2]float64{0.02, -0.10}, p1: [2]float64{0.16, -0.10},
			c3: [2]float64{0.24, -0.10}, c4: [2]float64{0.23, 0.16}, p2: [2]float64{0.22, 0.50},
			zBase: 0.14,
		},
	}
	cv := curves[ri]
	var x, y float64
	if u <= 0.5 {
		x, y = cubicBezier(cv.p0, cv.c1, cv.c2, cv.p1, u*2)
	} else {
		x, y = cubicBezier(cv.p1, cv.c3, cv.c4, cv.p2, (u-0.5)*2)
	}
	z := cv.zBase
	if live {
		z += 0.05 * math.Sin(phase*0.9-float64(ri)*0.85+u*2.2)
		y += 0.015 * math.Sin(phase*0.8-float64(ri)*0.65)
	}
	return x, y, z
}

// spherePoint maps u in [0,1] onto 3 mutually inclined 3D orbital ribbons forming a hollow sphere.
func spherePoint(ri int, u, phase float64) (float64, float64, float64) {
	type orbitSpec struct {
		tiltX, tiltY, spinOff float64
	}
	orbits := [3]orbitSpec{
		{tiltX: 0.72, tiltY: 0.28, spinOff: 0.0},
		{tiltX: -0.66, tiltY: 0.98, spinOff: 2.094},
		{tiltX: 0.24, tiltY: -1.08, spinOff: 4.188},
	}
	ob := orbits[ri]
	ang := phase + ob.spinOff
	theta := (u-0.5)*1.78*math.Pi + ang
	rad := 0.78 * (1.0 + 0.05*math.Sin(3*theta+phase*0.7))

	lx := rad * math.Cos(theta)
	ly := rad * 0.92 * math.Sin(theta)
	lz := 0.0

	cosX, sinX := math.Cos(ob.tiltX), math.Sin(ob.tiltX)
	cosY, sinY := math.Cos(ob.tiltY), math.Sin(ob.tiltY)

	y1 := ly*cosX - lz*sinX
	z1 := ly*sinX + lz*cosX
	x2 := lx*cosY + z1*sinY
	z2 := -lx*sinY + z1*cosY
	return x2, y1, z2
}

func paintAsterOrb(p *ui.Painter, r ui.Rect, tok tokens.Tokens, opts OrbOptions) {
	dim := min(r.W, r.H)
	if dim <= 2 {
		return
	}
	cx := r.X + r.W/2
	cy := r.Y + r.H/2
	rad := dim * 0.44
	isDark := int(tok.Canvas.R)+int(tok.Canvas.G)+int(tok.Canvas.B) < 380

	staticMode := opts.Static || p.ReduceMotion()
	phase := 0.42
	if !staticMode {
		if opts.State == OrbIdle || opts.State == OrbUnread {
			p.AnimationFrameRate(30)
		} else {
			p.AnimationFrame()
		}
		sec := float64(p.Now().UnixNano()) / 1e9
		speed := 0.85
		switch opts.State {
		case OrbThinking:
			speed = 2.15
		case OrbOpen:
			speed = 1.25
		}
		phase = math.Mod(sec*speed, math.Pi*2)
	}

	var rawMorph float64
	if opts.UseMorph {
		rawMorph = float64(opts.Morph)
	} else {
		switch opts.State {
		case OrbThinking:
			rawMorph = 1.0
		case OrbOpen:
			rawMorph = 0.62
		case OrbApproval:
			rawMorph = 0.10
		default:
			if opts.Hovered != nil && opts.Hovered.Peek() {
				rawMorph = 0.72
			} else if !staticMode {
				rawMorph = 0.05 + 0.08*(0.5+0.5*math.Sin(phase*0.7))
			} else {
				rawMorph = 0.04
			}
		}
	}
	if rawMorph < 0 {
		rawMorph = 0
	} else if rawMorph > 1 {
		rawMorph = 1
	}
	m := rawMorph * rawMorph * (3 - 2*rawMorph) // smoothstep

	var bobY float32
	if !staticMode {
		bobY = float32(-float64(dim) * 0.022 * math.Sin(phase*0.9))
	}
	if opts.State == OrbOpen {
		bobY -= dim * 0.015
	}

	// 1. Soft monochrome hovering floor shadow (only >=32px so tiny 22-24px avatars stay clean).
	if dim >= 32 {
		shadowW := dim * (0.64 - 0.06*float32(m))
		shadowH := dim * 0.11
		shadowAlpha := float32(0.14)
		shadowBase := tok.Text
		if isDark {
			shadowAlpha = 0.44
			shadowBase = tok.MaskSolid
		}
		shadowRect := ui.Rect{
			X: cx - shadowW/2,
			Y: cy + dim*0.41 - shadowH/2,
			W: shadowW,
			H: shadowH,
		}
		p.FillRadialGradient(shadowRect, ui.RadialGradient{
			Center: ui.Point{X: 0.5, Y: 0.5},
			Radius: shadowW * 0.5,
			Oklab:  true,
			Stops: []ui.GradientStop{
				{Color: shadowBase.Alpha(shadowAlpha), At: 0.0},
				{Color: shadowBase.Alpha(shadowAlpha * 0.35), At: 0.55},
				{Color: s.Transparent, At: 1.0},
			},
		}, shadowH/2)
	}

	// 2. Whisper-thin optical aperture ring framing the transparent orb.
	if dim >= 32 {
		ringR := rad * 0.94
		ringPath := (&ui.Path{}).Circle(cx, cy+bobY, ringR)
		ringAlphaTop := float32(0.13 + 0.14*m)
		ringAlphaBot := float32(0.03 + 0.05*m)
		if isDark {
			ringAlphaTop += 0.05
		}
		ringBase := tok.Text
		p.StrokePathGradient(ringPath, max(float32(0.75), dim*0.013), ui.LinearGradient{
			From:  ringBase.Alpha(ringAlphaTop),
			To:    ringBase.Alpha(ringAlphaBot),
			Angle: float32(135 + phase*25),
			Oklab: true,
		})
	}

	// 3. Pure monochrome grayscale palette (Light & Dark calibrated).
	var tones [3]monoTone
	if isDark {
		tones = [3]monoTone{
			{frontCol: tok.Text, backCol: tok.TextMuted, specCol: tok.Text, weight: 1.18},
			{frontCol: tok.Text.Mix(tok.TextMuted, 0.28), backCol: tok.TextMuted.Mix(tok.Canvas, 0.35), specCol: tok.Text, weight: 0.96},
			{frontCol: tok.TextMuted, backCol: tok.BorderStrong, specCol: tok.Text, weight: 0.78},
		}
	} else {
		tones = [3]monoTone{
			{frontCol: tok.Text, backCol: tok.TextMuted, specCol: tok.Surface, weight: 1.18},
			{frontCol: tok.Text.Mix(tok.TextMuted, 0.35), backCol: tok.TextMuted.Mix(tok.Surface, 0.30), specCol: tok.Surface, weight: 0.96},
			{frontCol: tok.TextMuted, backCol: tok.BorderStrong, specCol: tok.Surface, weight: 0.78},
		}
	}

	const steps = 40
	const focal = 3.2
	baseStroke := max(float32(1.4), dim*0.072)
	if dim <= 28 {
		baseStroke = max(float32(1.35), dim*0.088)
	}

	var backSegs, frontSegs []ribbonSeg
	for ri := 0; ri < 3; ri++ {
		pts := make([][3]float64, steps+1)
		for i := 0; i <= steps; i++ {
			u := float64(i) / steps
			lx, ly, lz := logoPoint(ri, u, phase, !staticMode)
			sx, sy, sz := spherePoint(ri, u, phase)

			px := lx*(1-m) + sx*m
			py := ly*(1-m) + sy*m
			pz := lz*(1-m) + sz*m

			persp := focal / (focal - pz)
			pts[i] = [3]float64{
				float64(cx) + px*persp*float64(rad),
				float64(cy+bobY) + py*persp*float64(rad),
				pz,
			}
		}

		for i := 0; i < steps; i++ {
			p0, p1 := pts[i], pts[i+1]
			zAvg := (p0[2] + p1[2]) * 0.5
			zNorm := float32((zAvg/0.85 + 1) * 0.5)
			if zNorm < 0 {
				zNorm = 0
			} else if zNorm > 1 {
				zNorm = 1
			}
			uMid := (float64(i) + 0.5) / steps
			taper := float32(0.58 + 0.42*math.Sin(uMid*math.Pi))
			depthScale := float32(0.62 + 0.52*zNorm)
			seg := ribbonSeg{
				x0:        float32(p0[0]),
				y0:        float32(p0[1]),
				x1:        float32(p1[0]),
				y1:        float32(p1[1]),
				zAvg:      zAvg,
				zNorm:     zNorm,
				width:     baseStroke * tones[ri].weight * taper * depthScale,
				ribbonIdx: ri,
			}
			if zAvg < 0 {
				backSegs = append(backSegs, seg)
			} else {
				frontSegs = append(frontSegs, seg)
			}
		}
	}

	sort.Slice(backSegs, func(i, j int) bool { return backSegs[i].zAvg < backSegs[j].zAvg })
	sort.Slice(frontSegs, func(i, j int) bool { return frontSegs[i].zAvg < frontSegs[j].zAvg })

	drawSeg := func(seg ribbonSeg) {
		tn := tones[seg.ribbonIdx]
		alpha := float32(0.22) + seg.zNorm*0.74
		col := tn.backCol.Mix(tn.frontCol, seg.zNorm).Alpha(alpha)
		path := (&ui.Path{}).MoveTo(seg.x0, seg.y0).LineTo(seg.x1, seg.y1).Cap(ui.RoundCap)
		p.StrokePath(path, seg.width, col)
		if dim >= 32 && seg.zNorm > 0.68 {
			specAlpha := (seg.zNorm - 0.68) * 0.75
			p.StrokePath(path, max(float32(0.6), seg.width*0.26), tn.specCol.Alpha(specAlpha))
		}
	}

	// 4. Back hemisphere ribbons first.
	for _, seg := range backSegs {
		drawSeg(seg)
	}

	// 5. Monochrome 4-point companion spark (glides from upper-left balance point into sphere core).
	sparkX := cx + rad*float32(-0.46*(1-m))
	sparkY := cy + bobY + rad*float32(-0.42*(1-m))
	sparkR := max(float32(2.6), dim*0.105*float32(1.0+0.18*m))
	paintCompanionSpark(p, tok, sparkX, sparkY, sparkR, isDark, float32(m))

	// 6. Front hemisphere ribbons over the spark/nucleus for genuine 3D depth occlusion.
	for _, seg := range frontSegs {
		drawSeg(seg)
	}

	// 7. Monochrome architectural approval indicator dot at upper-right, or
	// calm warm attention indicator + subtle ring for finished/unread state.
	switch opts.State {
	case OrbApproval:
		dotR := max(float32(3.2), dim*0.09)
		dx := cx + rad*0.72 - dotR
		dy := cy + bobY - rad*0.72 - dotR
		dotRect := ui.Rect{X: dx, Y: dy, W: dotR * 2, H: dotR * 2}
		p.Fill(dotRect, tok.Accent, dotR)
		p.Border(dotRect, tok.Canvas, 1.5, dotR)
	case OrbUnread:
		dotR := max(float32(2.8), dim*0.085)
		dotCX := cx + rad*0.72
		dotCY := cy + bobY - rad*0.72
		haloAlpha := float32(0.28)
		if !staticMode {
			haloAlpha = float32(0.22 + 0.14*(0.5+0.5*math.Sin(phase*1.1)))
		}
		haloPath := (&ui.Path{}).Circle(dotCX, dotCY, dotR*1.65)
		p.StrokePath(haloPath, max(float32(1.0), dim*0.022), tok.Warning.Alpha(haloAlpha))
		dotRect := ui.Rect{X: dotCX - dotR, Y: dotCY - dotR, W: dotR * 2, H: dotR * 2}
		p.Fill(dotRect, tok.Warning, dotR)
		p.Border(dotRect, tok.Canvas, 1.25, dotR)
	}
}

func paintCompanionSpark(p *ui.Painter, tok tokens.Tokens, sx, sy, sr float32, isDark bool, morph float32) {
	glowR := sr * (1.75 + 0.55*morph)
	glowRect := ui.Rect{X: sx - glowR, Y: sy - glowR, W: glowR * 2, H: glowR * 2}
	glowAlpha := float32(0.14 + 0.14*morph)
	sparkBase := tok.Text
	sparkCol := sparkBase.Alpha(0.94)
	if isDark {
		glowAlpha = 0.24 + 0.22*morph
		sparkCol = sparkBase.Alpha(0.96)
	}
	p.FillRadialGradient(glowRect, ui.RadialGradient{
		Center: ui.Point{X: 0.5, Y: 0.5},
		Radius: glowR,
		Oklab:  true,
		Stops: []ui.GradientStop{
			{Color: sparkBase.Alpha(glowAlpha), At: 0.0},
			{Color: s.Transparent, At: 1.0},
		},
	}, glowR)

	// Crisp 4-point astroid star spark.
	star := (&ui.Path{}).
		MoveTo(sx, sy-sr).
		QuadTo(sx, sy, sx+sr, sy).
		QuadTo(sx, sy, sx, sy+sr).
		QuadTo(sx, sy, sx-sr, sy).
		QuadTo(sx, sy, sx, sy-sr).
		Close()
	p.FillPath(star, sparkCol)
}
