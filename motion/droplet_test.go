package motion

import (
	"math"
	"testing"
	"time"
)

func TestSampleDropletEndpointsAndDimensions(t *testing.T) {
	from := DropletRect{X: 20, Y: 400, W: 44, H: 44, R: 22}
	to := DropletRect{X: 20, Y: 40, W: 360, H: 420, R: 16}

	openFrames, openMs := SampleDroplet(from, to, true)
	if len(openFrames) < 15 {
		t.Fatalf("expected >= 15 open frames, got %d", len(openFrames))
	}
	if openFrames[0] != from {
		t.Fatalf("open first sample = %+v, want %+v", openFrames[0], from)
	}
	if openFrames[len(openFrames)-1] != to {
		t.Fatalf("open last sample = %+v, want %+v", openFrames[len(openFrames)-1], to)
	}
	if openMs <= 0 || openMs > 2005 {
		t.Fatalf("unexpected open durationMs = %g", openMs)
	}

	for i, f := range openFrames {
		if f.W < 8 || f.H < 8 {
			t.Fatalf("open frame %d violated min dimension 8: W=%g H=%g", i, f.W, f.H)
		}
		if f.R < 0 {
			t.Fatalf("open frame %d had negative radius: R=%g", i, f.R)
		}
	}

	// At sample 12 (~100ms), opening top edge should advance proportionally faster than bottom edge.
	s12 := openFrames[12]
	topProgress := math.Abs(s12.Y-from.Y) / math.Abs(to.Y-from.Y)
	fromBottom := from.Y + from.H
	toBottom := to.Y + to.H
	bottomProgress := math.Abs((s12.Y+s12.H)-fromBottom) / math.Abs(toBottom-fromBottom)
	if topProgress <= bottomProgress {
		t.Fatalf("at sample 12 (100ms), expected topProgress (%.3f) > bottomProgress (%.3f)", topProgress, bottomProgress)
	}

	// Closing should settle faster than opening and also respect min dimension 8.
	closeFrames, closeMs := SampleDroplet(to, from, false)
	if closeFrames[0] != to {
		t.Fatalf("close first sample = %+v, want %+v", closeFrames[0], to)
	}
	if closeFrames[len(closeFrames)-1] != from {
		t.Fatalf("close last sample = %+v, want %+v", closeFrames[len(closeFrames)-1], from)
	}
	for i, f := range closeFrames {
		if f.W < 8 || f.H < 8 {
			t.Fatalf("close frame %d violated min dimension 8: W=%g H=%g", i, f.W, f.H)
		}
	}
	if closeMs >= openMs {
		t.Fatalf("expected closing (%.1fms) to settle faster than opening (%.1fms)", closeMs, openMs)
	}
}

func TestDropletGlidePresets(t *testing.T) {
	if GlideSmooth.Spring.Duration != 500*time.Millisecond || GlideSmooth.Spring.Bounce != 0 || !GlideSmooth.Oklab {
		t.Fatalf("unexpected GlideSmooth: %+v", GlideSmooth)
	}
	if GlideSnappy.Spring.Duration != 500*time.Millisecond || GlideSnappy.Spring.Bounce != 0.15 || !GlideSnappy.Oklab {
		t.Fatalf("unexpected GlideSnappy: %+v", GlideSnappy)
	}
	if GlideHeavy.Spring.Duration != 420*time.Millisecond || GlideHeavy.Spring.Bounce != 0 || !GlideHeavy.Oklab {
		t.Fatalf("unexpected GlideHeavy: %+v", GlideHeavy)
	}
}
