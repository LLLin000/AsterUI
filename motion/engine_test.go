package motion

import (
	"math"
	"testing"
	"time"
)

func almostEq(a, b, tol float32) bool {
	return float32(math.Abs(float64(a-b))) <= tol
}

func TestRubberBandPhysics(t *testing.T) {
	if RubberBand(0, 300, 0.55) != 0 {
		t.Fatalf("expected 0 at origin")
	}
	if RubberBand(50, 0, 0.55) != 0 {
		t.Fatalf("expected 0 when limit <= 0")
	}
	small := RubberBand(20, 300, 0.55)
	large := RubberBand(300, 300, 0.55)
	huge := RubberBand(3000, 300, 0.55)
	if !(small > 0 && small < 20 && large > small && large < 300 && huge > large && huge < 300) {
		t.Fatalf("rubber band not asymptotic & damped: small=%v large=%v huge=%v", small, large, huge)
	}
	if !almostEq(RubberBand(-80, 300, 0.55), -RubberBand(80, 300, 0.55), 1e-5) {
		t.Fatalf("rubber band must preserve symmetry across sign")
	}
}

func TestProjectScrollAndSnapDetent(t *testing.T) {
	if !almostEq(ProjectScroll(100, 0, DecelFast), 100, 1e-4) {
		t.Fatalf("zero velocity must stay at position")
	}
	projPos := ProjectScroll(0, 500, DecelFast)
	// (500/1000) * 0.99 / 0.01 = 49.5
	if !almostEq(projPos, 49.5, 0.01) {
		t.Fatalf("unexpected DecelFast projection: got %v want ~49.5", projPos)
	}
	// Drawer detents [0, 300]: even small drag at x=75 with strong flick velocity=2800 snaps to 300!
	if got := SnapDetent(75, 2800, []float32{0, 300}, DecelFast); got != 300 {
		t.Fatalf("fast flick should project to open detent 300, got %v", got)
	}
	// Slow drag at x=75 with gentle negative velocity snaps back to 0.
	if got := SnapDetent(75, -100, []float32{0, 300}, DecelFast); got != 0 {
		t.Fatalf("gentle release should snap to 0, got %v", got)
	}
	// Empty detents returns current position safely.
	if got := SnapDetent(42, 100, nil, DecelFast); got != 42 {
		t.Fatalf("empty detents should return current, got %v", got)
	}
}

func TestPopSpringMapping(t *testing.T) {
	crisp := PopSpring(0, 18)
	if !crisp.Oklab || crisp.Spring.Bounce != 0 || crisp.Spring.Duration < 120*time.Millisecond || crisp.Spring.Duration > 220*time.Millisecond {
		t.Fatalf("unexpected crisp PopSpring: %+v", crisp)
	}
	bouncy := PopSpring(12, 10)
	if bouncy.Spring.Bounce <= 0.2 || bouncy.Spring.Duration <= crisp.Spring.Duration {
		t.Fatalf("unexpected bouncy PopSpring: %+v", bouncy)
	}
	clamped := PopSpring(99, -5)
	if clamped.Spring.Bounce > 0.421 || clamped.Spring.Duration != 460*time.Millisecond {
		t.Fatalf("clamping failed: %+v", clamped)
	}
}

func TestUnifiedProgressAndScrollCollapse(t *testing.T) {
	SetReduceMotion(false)
	p0 := NewUnifiedProgress(-0.5)
	pHalf := NewUnifiedProgress(0.5)
	p1 := NewUnifiedProgress(1.5)
	if p0.T != 0 || pHalf.T != 0.5 || p1.T != 1 {
		t.Fatalf("clamping failed: %v %v %v", p0.T, pHalf.T, p1.T)
	}
	if !almostEq(p0.SheetBackdropScale(), 1.0, 1e-4) || !almostEq(p1.SheetBackdropScale(), SheetBackdropScale, 1e-4) {
		t.Fatalf("backdrop scale mismatch: p0=%v p1=%v", p0.SheetBackdropScale(), p1.SheetBackdropScale())
	}
	if !almostEq(pHalf.ScrimAlpha(0.6), 0.3, 1e-4) {
		t.Fatalf("scrim alpha mismatch: %v", pHalf.ScrimAlpha(0.6))
	}
	if !almostEq(pHalf.CornerRadius(0, 14), 7, 1e-4) {
		t.Fatalf("corner radius mismatch: %v", pHalf.CornerRadius(0, 14))
	}
	if !almostEq(pHalf.ParallaxOffset(24), -12, 1e-4) {
		t.Fatalf("parallax mismatch: %v", pHalf.ParallaxOffset(24))
	}
	if !almostEq(ScrollCollapseProgress(28, 56), 0.5, 1e-4) || ScrollCollapseProgress(120, 56) != 1 {
		t.Fatalf("scroll collapse mismatch")
	}
	// ReduceMotion suppresses spatial scale/parallax/magnetic pull
	SetReduceMotion(true)
	defer SetReduceMotion(false)
	if p1.SheetBackdropScale() != 1.0 || p0.ParallaxOffset(24) != 0 || MagneticPull(10, 0, 50, 8) != 0 {
		t.Fatalf("ReduceMotion did not suppress spatial transforms")
	}
}

func TestMagneticPull(t *testing.T) {
	SetReduceMotion(false)
	if MagneticPull(0, 0, 40, 6) != 0 {
		t.Fatalf("expected 0 pull at exact center")
	}
	if MagneticPull(45, 0, 40, 6) != 0 {
		t.Fatalf("expected 0 pull outside radius")
	}
	pullR := MagneticPull(14, 0, 40, 6)
	pullL := MagneticPull(-14, 0, 40, 6)
	if !(pullR > 0 && pullR <= 6 && almostEq(pullR, -pullL, 1e-5)) {
		t.Fatalf("unexpected magnetic pull: right=%v left=%v", pullR, pullL)
	}
}
