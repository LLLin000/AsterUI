package agent

import (
	"math"
	"strconv"
	"strings"
	"sync"

	"github.com/LLLin000/AsterUI/motion"
	"github.com/LLLin000/AsterUI/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OrbState drives the 3D AsterLab emblem's visual energy and state cue.
type OrbState uint8

const (
	OrbIdle     OrbState = iota // Serene 3D sculptural levitation
	OrbThinking                 // Sequential tri-stream wave + traveling specular glint
	OrbApproval                 // Warm amber approval dot at upper-right
	OrbOpen                     // Poised elevated 3D active angle
)

// OrbOptions configures AsterOrb rendering.
type OrbOptions struct {
	Size   float32
	State  OrbState
	Static bool // Locks deterministic 3/4 hero pose for snapshots and reduced motion
}

const (
	// Optical small variant (<=32px): thinned strokes and widened channels.
	logoSmallPath1 = "M 0 528.588 L 127.468 528.588 C 170.4 528.588 209.641 504.316 228.814 465.904 L 359.678 203.722 C 412.544 97.807 513.118 23.776 629.959 4.774 C 746.8 -14.228 865.65 24.117 949.355 107.821 C 997.149 155.615 1024 220.439 1024 288.031 L 1024 896.711 L 939.048 896.711 L 939.048 288.031 C 939.048 242.969 921.148 199.754 889.285 167.891 C 824.897 103.503 733.474 74.007 643.596 88.624 C 553.719 103.241 476.354 160.187 435.688 241.661 L 304.823 503.843 C 271.271 571.064 202.598 613.539 127.468 613.539 L 0 613.539 L 0 528.588 Z"
	logoSmallPath2 = "M 0 670.174 L 127.468 670.174 C 224.064 670.174 312.357 615.563 355.496 529.136 L 486.36 266.953 C 518.893 201.775 580.785 156.217 652.687 144.524 C 724.589 132.83 797.728 156.427 849.238 207.937 C 870.48 229.179 882.414 257.99 882.414 288.031 L 882.414 896.711 L 797.462 896.711 L 797.462 288.031 C 797.462 280.52 794.479 273.318 789.168 268.007 C 756.974 235.813 711.263 221.065 666.324 228.374 C 621.385 235.682 582.703 264.156 562.37 304.892 L 431.506 567.074 C 373.987 682.311 256.262 755.125 127.468 755.125 L 0 755.125 L 0 670.174 Z"
	logoSmallPath3 = "M 0 811.76 L 127.468 811.76 C 277.728 811.76 415.073 726.81 482.179 592.367 L 559.389 437.678 C 586.62 383.121 652.154 359.912 707.652 385.168 C 727.858 394.364 740.828 414.516 740.828 436.716 L 740.828 896.711 L 655.876 896.711 L 655.876 434.59 L 558.188 630.306 C 476.703 793.558 309.926 896.711 127.468 896.711 L 0 896.711 L 0 811.76 Z"

	// Standard display variant (>32px): full sculptural ribbon weight.
	logoStdPath1 = "M 0 481.392 L 151.025 481.392 C 193.956 481.392 233.198 457.121 252.371 418.709 L 359.678 203.722 C 412.544 97.807 513.118 23.776 629.959 4.774 C 746.8 -14.228 865.65 24.117 949.355 107.821 C 997.149 155.615 1024 220.439 1024 288.031 L 1024 896.711 L 910.731 896.711 L 910.731 375.105 C 910.731 311.645 884.113 251.094 837.355 208.189 C 790.597 165.284 727.986 143.959 664.76 149.403 C 566.506 157.863 479.73 216.831 435.688 305.068 L 330.251 516.307 C 306.285 564.322 257.233 594.661 203.569 594.661 L 0 594.661 L 0 481.392 Z"
	logoStdPath2 = "M 0 632.418 L 226.921 632.418 C 280.586 632.418 329.638 602.078 353.604 554.063 L 461.024 338.85 C 493.871 273.043 553.546 224.634 624.713 206.067 C 684.12 190.567 747.356 203.47 795.94 241.006 C 844.525 278.541 872.975 336.471 872.975 397.866 L 872.975 896.711 L 759.706 896.711 L 759.706 474.637 C 759.706 422.09 723.568 376.444 672.423 364.389 C 621.278 352.334 568.558 377.037 545.091 424.052 L 431.484 651.661 C 402.725 709.279 343.862 745.686 279.465 745.686 L 0 745.686 L 0 632.418 Z"
	logoStdPath3 = "M 0 783.443 L 302.818 783.443 C 367.215 783.443 426.077 747.036 454.837 689.417 L 559.389 479.95 C 580.046 438.564 623.792 413.896 669.896 417.637 C 699.302 420.023 721.95 444.584 721.95 474.086 L 721.95 896.711 L 608.681 896.711 L 608.681 634.823 L 540.539 771.344 C 502.193 848.169 423.71 896.711 337.847 896.711 L 0 896.711 L 0 783.443 Z"
)

type logoCmd struct {
	op  byte
	pts [6]float64
}

var (
	logoStdOnce, logoSmallOnce sync.Once
	logoStdCmds                [3][]logoCmd
	logoSmallCmds              [3][]logoCmd
)

func getLogoBlades(small bool) [3][]logoCmd {
	if small {
		logoSmallOnce.Do(func() {
			logoSmallCmds[0] = parseSimplePath(logoSmallPath1)
			logoSmallCmds[1] = parseSimplePath(logoSmallPath2)
			logoSmallCmds[2] = parseSimplePath(logoSmallPath3)
		})
		return logoSmallCmds
	}
	logoStdOnce.Do(func() {
		logoStdCmds[0] = parseSimplePath(logoStdPath1)
		logoStdCmds[1] = parseSimplePath(logoStdPath2)
		logoStdCmds[2] = parseSimplePath(logoStdPath3)
	})
	return logoStdCmds
}

func parseSimplePath(d string) []logoCmd {
	fields := strings.Fields(d)
	var out []logoCmd
	for i := 0; i < len(fields); {
		tok := fields[i]
		if len(tok) != 1 {
			i++
			continue
		}
		op := tok[0]
		i++
		switch op {
		case 'M', 'L':
			if i+1 < len(fields) {
				x, _ := strconv.ParseFloat(fields[i], 64)
				y, _ := strconv.ParseFloat(fields[i+1], 64)
				out = append(out, logoCmd{op: op, pts: [6]float64{x, y}})
				i += 2
			}
		case 'C':
			if i+5 < len(fields) {
				var pts [6]float64
				for k := 0; k < 6; k++ {
					pts[k], _ = strconv.ParseFloat(fields[i+k], 64)
				}
				out = append(out, logoCmd{op: op, pts: pts})
				i += 6
			}
		case 'Z':
			out = append(out, logoCmd{op: 'Z'})
		}
	}
	return out
}

// AsterOrb renders AsterLab's transparent floating 3D sculptural 3-ribbon brand emblem
// with perspective tilt, extruded slab thickness, staggered living levitation,
// specular rim highlights, and a soft hovering floor shadow.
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

// FloatingOrbButton wraps the transparent floating 3D AsterLab emblem inside a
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
			s.Background(s.RGBA(0, 0, 0, 0)),
			s.BorderWidth(0),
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

type bladePalette struct {
	topFrom s.Color
	topTo   s.Color
	side    s.Color
	rim     s.Color
	glint   s.Color
}

func paintAsterOrb(p *ui.Painter, r ui.Rect, tok tokens.Tokens, opts OrbOptions) {
	dim := min(r.W, r.H)
	if dim <= 2 {
		return
	}
	cx := r.X + r.W/2
	cy := r.Y + r.H/2
	isDark := int(tok.Canvas.R)+int(tok.Canvas.G)+int(tok.Canvas.B) < 380

	staticMode := opts.Static || p.ReduceMotion()
	phase := 0.0
	if !staticMode {
		p.AnimationFrame()
		sec := float64(p.Now().UnixNano()) / 1e9
		speed := 0.75
		switch opts.State {
		case OrbThinking:
			speed = 2.2
		case OrbOpen:
			speed = 1.1
		}
		phase = math.Mod(sec*speed, math.Pi*2)
	}

	yawAmp := 0.16
	if opts.State == OrbThinking {
		yawAmp = 0.22
	}
	yaw := -0.22 + yawAmp*math.Sin(phase)
	pitch := 0.16 + 0.09*math.Cos(phase*0.85)
	if staticMode {
		yaw = -0.22
		pitch = 0.25
	}

	var bobY float32
	if !staticMode {
		bobY = float32(-float64(dim) * 0.025 * math.Sin(phase))
	}
	if opts.State == OrbOpen {
		bobY -= dim * 0.02
	}

	// 1. Soft hovering elliptical floor shadow (only >=32px so tiny inline avatars stay crisp).
	if dim >= 32 {
		shadowW := dim * 0.66
		shadowH := dim * 0.13
		liftNorm := -bobY / (dim * 0.04)
		shadowAlpha := float32(0.20)
		shadowRGB := [3]uint8{15, 23, 42}
		if isDark {
			shadowAlpha = 0.45
			shadowRGB = [3]uint8{0, 0, 0}
		}
		shadowAlpha *= 1.0 - 0.18*liftNorm
		if shadowAlpha < 0.08 {
			shadowAlpha = 0.08
		}
		shadowRect := ui.Rect{
			X: cx + dim*0.02 - shadowW/2,
			Y: cy + dim*0.39 - shadowH/2,
			W: shadowW,
			H: shadowH,
		}
		p.FillRadialGradient(shadowRect, ui.RadialGradient{
			Center: ui.Point{X: 0.5, Y: 0.5},
			Radius: shadowW * 0.5,
			Oklab:  true,
			Stops: []ui.GradientStop{
				{Color: s.RGBA(shadowRGB[0], shadowRGB[1], shadowRGB[2], shadowAlpha), At: 0.0},
				{Color: s.RGBA(shadowRGB[0], shadowRGB[1], shadowRGB[2], shadowAlpha*0.42), At: 0.52},
				{Color: s.RGBA(shadowRGB[0], shadowRGB[1], shadowRGB[2], 0), At: 1.0},
			},
		}, shadowH/2)
	}

	// 2. Prepare 3D projection for the authentic AsterLab 3-blade logo.
	cosY, sinY := math.Cos(yaw), math.Sin(yaw)
	cosX, sinX := math.Cos(pitch), math.Sin(pitch)
	scaleFactor := 0.68
	if dim <= 28 {
		scaleFactor = 0.78
	}
	baseScale := float64(dim) * scaleFactor / 1024.0
	const focal = 3400.0
	const lx0 = 512.0
	const ly0 = 448.3555

	project := func(x, y, z float64, ex, ey float32) (float32, float32) {
		dx := x - lx0
		dy := y - ly0
		x1 := dx*cosY + z*sinY
		z1 := -dx*sinY + z*cosY
		y2 := dy*cosX - z1*sinX
		z2 := dy*sinX + z1*cosX
		persp := focal / (focal - z2)
		sx := cx + ex + float32(x1*persp*baseScale)
		sy := cy - dim*0.03 + bobY + ey + float32(y2*persp*baseScale)
		return sx, sy
	}

	buildBladePath := func(cmds []logoCmd, z float64, ex, ey float32) *ui.Path {
		path := &ui.Path{}
		for _, c := range cmds {
			switch c.op {
			case 'M':
				px, py := project(c.pts[0], c.pts[1], z, ex, ey)
				path.MoveTo(px, py)
			case 'L':
				px, py := project(c.pts[0], c.pts[1], z, ex, ey)
				path.LineTo(px, py)
			case 'C':
				c1x, c1y := project(c.pts[0], c.pts[1], z, ex, ey)
				c2x, c2y := project(c.pts[2], c.pts[3], z, ex, ey)
				px, py := project(c.pts[4], c.pts[5], z, ex, ey)
				path.CubeTo(c1x, c1y, c2x, c2y, px, py)
			case 'Z':
				path.Close()
			}
		}
		return path
	}

	// 3. Light/Dark calibrated Tri-Stream optical palettes (Design / Execution / Core).
	var palettes [3]bladePalette
	if isDark {
		palettes = [3]bladePalette{
			{
				topFrom: s.Hex("#ffffff"), topTo: s.Hex("#a1a1aa"),
				side: s.Hex("#3f3f46"), rim: s.RGBA(255, 255, 255, 0.75),
				glint: s.RGBA(255, 255, 255, 0.90),
			},
			{
				topFrom: s.Hex("#fde68a"), topTo: s.Hex("#d97706"),
				side: s.Hex("#92400e"), rim: s.RGBA(254, 243, 199, 0.78),
				glint: s.RGBA(255, 251, 235, 0.92),
			},
			{
				topFrom: s.Hex("#6ee7b7"), topTo: s.Hex("#059669"),
				side: s.Hex("#065f46"), rim: s.RGBA(209, 250, 229, 0.78),
				glint: s.RGBA(236, 253, 245, 0.92),
			},
		}
	} else {
		palettes = [3]bladePalette{
			{
				topFrom: s.Hex("#45454e"), topTo: s.Hex("#18181b"),
				side: s.Hex("#09090b"), rim: s.RGBA(255, 255, 255, 0.50),
				glint: s.RGBA(255, 255, 255, 0.85),
			},
			{
				topFrom: s.Hex("#fbbf24"), topTo: s.Hex("#b45309"),
				side: s.Hex("#78350f"), rim: s.RGBA(255, 251, 235, 0.68),
				glint: s.RGBA(255, 251, 235, 0.90),
			},
			{
				topFrom: s.Hex("#34d399"), topTo: s.Hex("#047857"),
				side: s.Hex("#064e3b"), rim: s.RGBA(236, 253, 245, 0.65),
				glint: s.RGBA(236, 253, 245, 0.90),
			},
		}
	}

	blades := getLogoBlades(dim <= 32)
	zBases := [3]float64{-26, 14, 54}
	waveAmp := 0.0
	if !staticMode {
		switch opts.State {
		case OrbThinking:
			waveAmp = 38.0
		case OrbOpen:
			waveAmp = 22.0
		default:
			waveAmp = 18.0
		}
	}

	thickness := 58.0
	slices := 6
	if dim < 36 {
		thickness = 28.0
		slices = 3
	}

	rimWidth := max(float32(0.75), dim*0.014)

	// 4. Back-to-front tiered extrusion + top optical gradient + specular bevel + thinking wave.
	for bi := 0; bi < 3; bi++ {
		cmds := blades[bi]
		pal := palettes[bi]
		zWave := 0.0
		if waveAmp > 0 {
			zWave = waveAmp * math.Sin(phase-float64(bi)*0.85)
		}
		zTop := zBases[bi] + zWave

		for si := 0; si < slices; si++ {
			t := float64(si) / float64(slices)
			zSlice := zTop - thickness*(1.0-t)
			ex := float32((1.0 - t) * float64(dim) * 0.025)
			ey := float32((1.0 - t) * float64(dim) * 0.045)
			slicePath := buildBladePath(cmds, zSlice, ex, ey)
			alpha := float32(0.30 + 0.60*t)
			p.FillPath(slicePath, s.RGBA(pal.side.R, pal.side.G, pal.side.B, alpha))
		}

		topPath := buildBladePath(cmds, zTop, 0, 0)
		p.FillPathGradient(topPath, ui.LinearGradient{
			From:  pal.topFrom,
			To:    pal.topTo,
			Angle: 140,
			Oklab: true,
		})
		p.StrokePathGradient(topPath, rimWidth, ui.LinearGradient{
			From:  pal.rim,
			To:    s.RGBA(255, 255, 255, 0),
			Angle: 135,
			Oklab: true,
		})

		if opts.State == OrbThinking {
			u := math.Mod(phase/(2*math.Pi)+float64(bi)*0.33, 1.0)
			if staticMode {
				u = float64(bi) * 0.28
			}
			t0 := float32(u * 0.76)
			t1 := t0 + 0.22
			glintPath := buildBladePath(cmds, zTop, 0, 0).Trim(t0, t1).Cap(ui.RoundCap)
			p.StrokePath(glintPath, max(float32(1.1), dim*0.024), pal.glint)
		}
	}

	// 5. Crisp warm-amber approval indicator dot floating cleanly above Blade 1.
	if opts.State == OrbApproval {
		dotR := max(float32(3.5), dim*0.095)
		dx := cx + dim*0.33 - dotR
		dy := cy - dim*0.30 - dotR
		dotRect := ui.Rect{X: dx, Y: dy, W: dotR * 2, H: dotR * 2}
		p.Fill(dotRect, s.Hex("#f59e0b"), dotR)
		p.Border(dotRect, tok.Canvas, 1.5, dotR)
	}
}
