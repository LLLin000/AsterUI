package motion

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// Physics constants grounded in Apple WWDC 2018 "Designing Fluid Interfaces"
// and Origami Studio / Meta Pop spring interaction design.
const (
	// RubberBandCoeff is the default iOS asymptotic overscroll resistance coefficient.
	RubberBandCoeff = float32(0.55)

	// DecelNormal matches UIScrollView.DecelerationRate.normal (0.998).
	DecelNormal = float32(0.998)

	// DecelFast matches UIScrollView.DecelerationRate.fast (0.990), suited for
	// paged cards, bottom sheets, and side drawers.
	DecelFast = float32(0.990)
)

// Clamp01 restricts v cleanly into [0, 1].
func Clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// Lerp linearly interpolates between a and b at parameter t (unclamped).
func Lerp(a, b, t float32) float32 {
	return a + (b-a)*t
}

// MapRange maps v from [inMin, inMax] into [outMin, outMax] with [0, 1] clamping.
func MapRange(v, inMin, inMax, outMin, outMax float32) float32 {
	if inMax == inMin {
		return outMin
	}
	return Lerp(outMin, outMax, Clamp01((v-inMin)/(inMax-inMin)))
}

// RubberBand applies Apple/Origami asymptotic resistance when dragging past an edge.
// offset is the raw overscroll distance past the boundary (positive or negative),
// limit is the characteristic dimension/maximum virtual pull (must be > 0), and
// coeff controls stiffness (pass <= 0 to use RubberBandCoeff = 0.55).
func RubberBand(offset, limit, coeff float32) float32 {
	if limit <= 0 || offset == 0 {
		return 0
	}
	if coeff <= 0 {
		coeff = RubberBandCoeff
	}
	absOff := float32(math.Abs(float64(offset)))
	sign := float32(1)
	if offset < 0 {
		sign = -1
	}
	res := (limit * absOff * coeff) / (limit + coeff*absOff)
	return sign * res
}

// ProjectScroll projects a gesture's natural resting coordinate from its release
// velocity (pt/s) under exponential decay (WWDC 2018 Fluid Interfaces formula).
// Pass decelRate <= 0 or >= 1 to use DecelNormal.
func ProjectScroll(position, velocity, decelRate float32) float32 {
	if decelRate <= 0 || decelRate >= 1 {
		decelRate = DecelNormal
	}
	dist := (velocity / 1000.0) * decelRate / (1.0 - decelRate)
	return position + dist
}

// SnapDetent returns the nearest detent value to the momentum-projected endpoint
// given a release position and velocity (pt/s). Returns current if detents is empty.
func SnapDetent(current, velocity float32, detents []float32, decelRate float32) float32 {
	if len(detents) == 0 {
		return current
	}
	projected := ProjectScroll(current, velocity, decelRate)
	best := detents[0]
	bestDist := float32(math.Abs(float64(projected - best)))
	for _, d := range detents[1:] {
		dist := float32(math.Abs(float64(projected - d)))
		if dist < bestDist {
			best = d
			bestDist = dist
		}
	}
	return best
}

// PopSpring maps Origami Studio / Meta Pop intuitive parameters (bounciness in [0, 20],
// speed in [0, 20]) onto a MyGo Oklab velocity-preserving spring animation.
// Low bounciness (0–4) with speed (12–18) produces crisp iOS 18 utility transitions;
// higher bounciness (6–12) yields livelier tactile pop for badges and checkmarks.
func PopSpring(bounciness, speed float32) ui.Animation {
	if bounciness < 0 {
		bounciness = 0
	} else if bounciness > 20 {
		bounciness = 20
	}
	if speed < 0 {
		speed = 0
	} else if speed > 20 {
		speed = 20
	}
	// Map speed [0..20] -> perceptual duration [460ms..130ms]
	durMs := 460.0 - (float64(speed)/20.0)*330.0
	// Map bounciness [0..20] -> MyGo Bounce [0..0.42]
	bounce := (bounciness / 20.0) * 0.42
	return ui.Animation{
		Spring: ui.SpringOptions{
			Duration: time.Duration(math.Round(durMs)) * time.Millisecond,
			Bounce:   float64(bounce),
		},
		Oklab: true,
	}
}

// UnifiedProgress represents a single normalized progress t in [0, 1] used to drive
// coordinated backdrop scale, scrim alpha, corner radius, shadow intensity, and
// parallax offset as one physically coherent glass layer (Origami-style transition).
type UnifiedProgress struct {
	T float32
}

// NewUnifiedProgress clamps t into [0, 1].
func NewUnifiedProgress(t float32) UnifiedProgress {
	return UnifiedProgress{T: Clamp01(t)}
}

// SheetBackdropScale returns the coupled underlying canvas scale (1.0 -> SheetBackdropScale).
func (p UnifiedProgress) SheetBackdropScale() float32 {
	if ReducedMotionEnabled() {
		return 1.0
	}
	return Lerp(1.0, SheetBackdropScale, Clamp01(p.T))
}

// ScrimAlpha returns the coordinated backdrop dimmer opacity (0 -> maxAlpha).
func (p UnifiedProgress) ScrimAlpha(maxAlpha float32) float32 {
	return Lerp(0, maxAlpha, Clamp01(p.T))
}

// CornerRadius interpolates surface rounding as a sheet/stage transitions (e.g. 0 -> 14).
func (p UnifiedProgress) CornerRadius(fromR, toR float32) float32 {
	return Lerp(fromR, toR, Clamp01(p.T))
}

// ParallaxOffset shifts a background or drawer header softly into place (-maxShift -> 0).
func (p UnifiedProgress) ParallaxOffset(maxShift float32) float32 {
	if ReducedMotionEnabled() {
		return 0
	}
	return Lerp(-maxShift, 0, Clamp01(p.T))
}

// ScrollCollapseProgress computes normalized [0, 1] progress for iOS large-title
// collapse and compact navigation bar hairline fade-in over threshold pixels.
func ScrollCollapseProgress(scrollY, threshold float32) float32 {
	if threshold <= 0 {
		return 0
	}
	return Clamp01(scrollY / threshold)
}

// MagneticPull computes a gentle radial pull offset toward pointer within radius,
// capped smoothly at maxPull (inspired by iOS pointer magnetism / subtle icon nudge).
func MagneticPull(pointer, center, radius, maxPull float32) float32 {
	if ReducedMotionEnabled() || radius <= 0 || maxPull <= 0 {
		return 0
	}
	delta := pointer - center
	absD := float32(math.Abs(float64(delta)))
	if absD >= radius {
		return 0
	}
	// Smooth cubic falloff peaking at mid-radius and tapering cleanly at boundary
	u := absD / radius
	strength := (1 - u) * (1 - u)
	sign := float32(1)
	if delta < 0 {
		sign = -1
	}
	return sign * maxPull * u * strength * 2.7
}
