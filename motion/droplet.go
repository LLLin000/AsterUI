package motion

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// DropletRect describes a rounded rectangle sampled along a Tern liquid-droplet
// asymmetric 3-edge spring trajectory.
type DropletRect struct {
	X, Y, W, H, R float64
}

// Droplet glide spring presets matching Tern's lib/kit/src/motion/glide.rs.
var (
	// GlideSmooth drives calm zero-overshoot glide transitions (500ms, bounce 0).
	GlideSmooth = ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 500 * time.Millisecond,
			Bounce:   0,
		},
		Oklab: true,
	}

	// GlideSnappy drives responsive slightly buoyant glide transitions (500ms, bounce 0.15).
	GlideSnappy = ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 500 * time.Millisecond,
			Bounce:   0.15,
		},
		Oklab: true,
	}

	// GlideHeavy drives weighted zero-overshoot settle transitions (420ms, bounce 0).
	GlideHeavy = ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 420 * time.Millisecond,
			Bounce:   0,
		},
		Oklab: true,
	}
)

type dropletSpring struct {
	x, v float64
	k, d float64
}

func (sp *dropletSpring) step(dt float64) {
	const substeps = 4
	h := dt / substeps
	for i := 0; i < substeps; i++ {
		acc := sp.k*(1.0-sp.x) - sp.d*sp.v
		sp.v += acc * h
		sp.x += sp.v * h
	}
}

func (sp *dropletSpring) settled() bool {
	return math.Abs(1.0-sp.x) < 0.001 && math.Abs(sp.v) < 0.01
}

func clamp01F64(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// SampleDroplet ports Tern's lib/kit/src/motion/droplet.rs 3-edge asymmetric
// spring physics into 120 Hz sampled keyframes and total duration in ms.
//
// When open is true, the top leading edge (240.0, 18.5) races ahead while the
// bottom trailing edge (105.0, 12.2) lags and the sides (88.0, 13.0) ease
// gently, creating a liquid droplet stretch with velocity-driven waist-pinch
// and corner-radius bulge. When open is false, stiffer critically-damped
// springs [(240, 27), (300, 30), (210, 26)] snap the surface shut swiftly.
func SampleDroplet(from, to DropletRect, open bool) (frames []DropletRect, durationMs float64) {
	const (
		dt      = 1.0 / 120.0
		maxTime = 2.0
		minDim  = 8.0
	)

	var st, sb, ss dropletSpring
	pinchScale := 0.018
	pinchCap := 80.0
	if open {
		st = dropletSpring{k: 240.0, d: 18.5}
		sb = dropletSpring{k: 105.0, d: 12.2}
		ss = dropletSpring{k: 88.0, d: 13.0}
	} else {
		st = dropletSpring{k: 240.0, d: 27.0}
		sb = dropletSpring{k: 300.0, d: 30.0}
		ss = dropletSpring{k: 210.0, d: 26.0}
		pinchScale = 0.008
		pinchCap = 34.0
	}

	fromLeft := from.X
	fromRight := from.X + from.W
	toLeft := to.X
	toRight := to.X + to.W
	fromBottom := from.Y + from.H
	toBottom := to.Y + to.H

	frames = make([]DropletRect, 0, 128)
	frames = append(frames, from)

	t := 0.0
	for t < maxTime {
		t += dt
		st.step(dt)
		sb.step(dt)
		ss.step(dt)

		if st.settled() && sb.settled() && ss.settled() {
			break
		}

		top := from.Y + (to.Y-from.Y)*st.x
		bottom := fromBottom + (toBottom-fromBottom)*sb.x
		left := fromLeft + (toLeft-fromLeft)*ss.x
		right := fromRight + (toRight-fromRight)*ss.x

		vy := math.Abs(st.v*(to.Y-from.Y)) + math.Abs(sb.v*(toBottom-fromBottom))
		pinch := math.Min(vy*pinchScale, pinchCap)
		left += pinch
		right -= pinch

		w := right - left
		if w < minDim {
			mid := (left + right) * 0.5
			left = mid - minDim*0.5
			w = minDim
		}
		h := bottom - top
		if h < minDim {
			mid := (top + bottom) * 0.5
			top = mid - minDim*0.5
			h = minDim
		}

		r := from.R + (to.R-from.R)*clamp01F64(ss.x) + pinch*0.7
		if r < 0 {
			r = 0
		}

		frames = append(frames, DropletRect{
			X: left,
			Y: top,
			W: w,
			H: h,
			R: r,
		})
	}

	frames = append(frames, to)
	return frames, t * 1000.0
}
