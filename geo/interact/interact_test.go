package interact

import (
	"image"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/geo"
	"github.com/LLLin000/AsterUI/tokens"
)

func countNonUniformPixels(img *image.RGBA) int {
	if img == nil {
		return 0
	}
	b := img.Bounds()
	if b.Empty() {
		return 0
	}
	ref := img.RGBAAt(b.Min.X, b.Min.Y)
	diff := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.RGBAAt(x, y) != ref {
				diff++
			}
		}
	}
	return diff
}

func assertNoUntracked(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if untracked := tt.Untracked(); len(untracked) > 0 {
		t.Fatalf("unexpected untracked signal reads: %v", untracked)
	}
}

func almostEq(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps
}

func TestShiftFineScrubPrecision(t *testing.T) {
	c := Constraint{
		Min:        0,
		Max:        100,
		HardMin:    0,
		HardMax:    100,
		HasHardMin: true,
		HasHardMax: true,
		FineScale:  0.1,
	}

	normal := ApplyScrubDelta(50, 40, 2, false, c)
	fine := ApplyScrubDelta(50, 40, 2, true, c)

	if !almostEq(normal.ClampedValue, 70, 1e-6) {
		t.Fatalf("normal scrub = %v, want 70", normal.ClampedValue)
	}
	if normal.FineMode {
		t.Fatal("expected normal.FineMode == false")
	}
	if !almostEq(fine.ClampedValue, 52, 1e-6) {
		t.Fatalf("Shift fine scrub = %v, want 52 (exact 0.1x of +20)", fine.ClampedValue)
	}
	if !fine.FineMode {
		t.Fatal("expected fine.FineMode == true")
	}
	if !almostEq(fine.Delta, normal.Delta*0.1, 1e-6) {
		t.Fatalf("fine.Delta=%v, want 0.1 * normal.Delta=%v", fine.Delta, normal.Delta*0.1)
	}
}

func TestRubberBandOffsetMonotonicAndBounded(t *testing.T) {
	if got := RubberBandOffset(0, 6.0); got != 0 {
		t.Fatalf("zero overshoot = %v, want 0", got)
	}
	if got := RubberBandOffset(100, 0); got != 0 {
		t.Fatalf("zero maxPx = %v, want 0", got)
	}

	prev := 0.0
	for _, ov := range []float64{1, 5, 12, 24, 60, 200, 1000, 10000} {
		pos := RubberBandOffset(ov, 6.0)
		neg := RubberBandOffset(-ov, 6.0)
		if ov <= 200 {
			if pos <= prev {
				t.Fatalf("not strictly increasing at overshoot=%v: got %v <= prev %v", ov, pos, prev)
			}
		} else if pos < prev {
			t.Fatalf("decreased at overshoot=%v: got %v < prev %v", ov, pos, prev)
		}
		if pos > 6.0 {
			t.Fatalf("rubber-band exceeded +6.0px at overshoot=%v: %v", ov, pos)
		}
		if neg < -6.0 || !almostEq(neg, -pos, 1e-12) {
			t.Fatalf("negative rubber-band mismatch at overshoot=%v: neg=%v pos=%v", ov, neg, pos)
		}
		prev = pos
	}

	// Ensure passing maxPx > DefaultMaxRubberPx still caps at 6.0px.
	if got := RubberBandOffset(10000, 50.0); got > DefaultMaxRubberPx {
		t.Fatalf("rubber-band bypassed 6.0px hard cap: got %v", got)
	}

	// Also confirm ApplyScrubDelta strictly clamps value and bounds RubberOffsetPx.
	c := Constraint{HardMin: 0, HardMax: 100, HasHardMin: true, HasHardMax: true, MaxRubberPx: 6.0}
	hi := ApplyScrubDelta(95, 10000, 1, false, c)
	if !hi.HitWall || !hi.HitWallMax || hi.ClampedValue != 100 || hi.RubberOffsetPx > 6.0 || hi.RubberOffsetPx <= 0 {
		t.Fatalf("unexpected upper wall ScrubResult: %+v", hi)
	}
	lo := ApplyScrubDelta(5, -10000, 1, false, c)
	if !lo.HitWall || !lo.HitWallMin || lo.ClampedValue != 0 || lo.RubberOffsetPx < -6.0 || lo.RubberOffsetPx >= 0 {
		t.Fatalf("unexpected lower wall ScrubResult: %+v", lo)
	}
}

func TestDetentSnapAndHysteresis(t *testing.T) {
	detents := []float64{0, 10, 15, 20}

	if val, ok := SnapToDetent(10.8, detents, 1.0); !ok || val != 10 {
		t.Fatalf("SnapToDetent(10.8) = (%v,%v), want (10,true)", val, ok)
	}
	if val, ok := SnapToDetent(12.5, detents, 1.0); ok || val != 12.5 {
		t.Fatalf("SnapToDetent(12.5) = (%v,%v), want (12.5,false)", val, ok)
	}

	// Hysteresis keeps latch until exceeding 1.6 * tol.
	if val, ok := SnapToDetentWithHysteresis(11.4, detents, 1.0, true, 10); !ok || val != 10 {
		t.Fatalf("expected hysteresis latch at 11.4 (<= 1.6), got (%v,%v)", val, ok)
	}
	if val, ok := SnapToDetentWithHysteresis(11.8, detents, 1.0, true, 10); ok || val != 11.8 {
		t.Fatalf("expected hysteresis escape at 11.8 (> 1.6), got (%v,%v)", val, ok)
	}

	// ApplyScrubDelta detent snap.
	c := Constraint{Min: 0, Max: 30, HardMin: 0, HardMax: 30, HasHardMin: true, HasHardMax: true, Detents: detents, DetentSnapPx: 6}
	res := ApplyScrubDelta(8, 22, 10, false, c) // 8 + 2.2 = 10.2 within 0.6 of 10
	if !res.SnappedDetent || res.ClampedValue != 10 || res.DetentValue != 10 {
		t.Fatalf("expected snap to 10, got %+v", res)
	}
}

func TestParseScientificInput(t *testing.T) {
	cases := []struct {
		in      string
		defUnit string
		wantVal float64
		wantU   string
		wantErr bool
	}{
		{"50", "µL", 50, "µL", false},
		{"50 uM", "nM", 50, "uM", false},
		{"50µM", "nM", 50, "µM", false},
		{"2.5e-3", "M", 0.0025, "M", false},
		{"1.2E4 cells/mL", "", 12000, "cells/mL", false},
		{"1:200", "", 0.005, "ratio", false},
		{"1/4", "", 0.25, "ratio", false},
		{"15%", "%", 15, "%", false},
		{"−12.5 °C", "", -12.5, "°C", false},
		{"1,200 uL", "", 1200, "uL", false},
		{"", "µL", 0, "", true},
		{"abc", "µL", 0, "", true},
		{"1:0", "", 0, "", true},
	}

	for _, tc := range cases {
		val, unit, err := ParseScientificInput(tc.in, tc.defUnit)
		if tc.wantErr {
			if err == nil {
				t.Errorf("ParseScientificInput(%q): expected error, got (%v, %q)", tc.in, val, unit)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseScientificInput(%q): unexpected error: %v", tc.in, err)
			continue
		}
		if !almostEq(val, tc.wantVal, 1e-9) || unit != tc.wantU {
			t.Errorf("ParseScientificInput(%q) = (%v, %q), want (%v, %q)", tc.in, val, unit, tc.wantVal, tc.wantU)
		}
	}

	// ValidateExactInput hard bounds check.
	c := Constraint{HardMin: 5, HardMax: 100, HasHardMin: true, HasHardMax: true, Unit: "kDa", BlockedReason: "min 5 kDa margin"}
	stBad := ValidateExactInput("3.5 kDa", c, 20, "wb-cut")
	if stBad.Valid || stBad.ErrText != "min 5 kDa margin" {
		t.Fatalf("expected invalid bound state, got %+v", stBad)
	}
	stOK := ValidateExactInput("52 kDa", c, 20, "wb-cut")
	if !stOK.Valid || stOK.ParsedValue != 52 {
		t.Fatalf("expected valid bound state, got %+v", stOK)
	}
}

func TestMatrixGradientPathAndPreview(t *testing.T) {
	coord, ok := ParseWellID("C12")
	if !ok || coord.Row != 2 || coord.Col != 11 {
		t.Fatalf("ParseWellID(C12) = (%+v, %v)", coord, ok)
	}
	if id := FormatWellID(coord.Row, coord.Col); id != "C12" {
		t.Fatalf("FormatWellID = %q, want C12", id)
	}

	excluded := map[string]bool{"A3": true, "B2": true}

	// Horizontal row sweep A1 -> A6 skipping excluded A3.
	rowPath := ComputeWellPath(WellCoord{0, 0}, WellCoord{0, 5}, 8, 12, excluded)
	wantRow := []string{"A1", "A2", "A4", "A5", "A6"}
	if len(rowPath) != len(wantRow) {
		t.Fatalf("rowPath = %v, want %v", rowPath, wantRow)
	}
	for i := range wantRow {
		if rowPath[i] != wantRow[i] {
			t.Fatalf("rowPath[%d] = %q, want %q", i, rowPath[i], wantRow[i])
		}
	}

	// Vertical column sweep A1 -> D1.
	colPath := ComputeWellPath(WellCoord{0, 0}, WellCoord{3, 0}, 8, 12, nil)
	wantCol := []string{"A1", "B1", "C1", "D1"}
	if len(colPath) != len(wantCol) || colPath[3] != "D1" {
		t.Fatalf("colPath = %v, want %v", colPath, wantCol)
	}

	// Rectangular serpentine sweep A1 -> B3 skipping A3 & B2.
	rectSerp := ComputeWellPath(WellCoord{0, 0}, WellCoord{1, 2}, 8, 12, excluded)
	wantSerp := []string{"A1", "A2", "B3", "B1"}
	if len(rectSerp) != len(wantSerp) {
		t.Fatalf("serpentine path = %v, want %v", rectSerp, wantSerp)
	}
	for i := range wantSerp {
		if rectSerp[i] != wantSerp[i] {
			t.Fatalf("serpentine[%d] = %q, want %q", i, rectSerp[i], wantSerp[i])
		}
	}

	// Gradient preview with 2x serial dilution + includeZero.
	intent := MatrixGradientIntent{
		OriginWell:  "A1",
		EndWell:     "A5",
		Wells:       []string{"A1", "A2", "A3", "A4"},
		TopVal:      100,
		Factor:      2.0,
		IncludeZero: true,
	}
	prev := ComputeGradientPreview(intent)
	if !almostEq(prev["A1"], 100, 1e-6) || !almostEq(prev["A2"], 50, 1e-6) || !almostEq(prev["A3"], 25, 1e-6) || prev["A4"] != 0 {
		t.Fatalf("unexpected gradient preview: %+v", prev)
	}
}

func TestHoverGateAsymmetricTiming(t *testing.T) {
	g := NewHoverGate()
	t0 := time.Now()
	if g.SetHovered(true, t0) {
		t.Fatal("expected delayed reveal at t0")
	}
	if !g.IsVisible(t0.Add(DefaultHoverEnterDelay)) {
		t.Fatal("expected visible after EnterDelay")
	}
	if !g.SetHovered(false, t0.Add(100*time.Millisecond)) {
		t.Fatal("expected grace persistence immediately after leave")
	}
	if g.IsVisible(t0.Add(100*time.Millisecond + DefaultHoverLeaveGrace)) {
		t.Fatal("expected hidden after LeaveGrace")
	}
}

func TestSessionControllerLifecycleAndEscCancel(t *testing.T) {
	ctrl := NewSessionController()
	cancelled := false
	ctrl.BeginDrag("test-handle", 42.0, func() { cancelled = true })
	if ctrl.ActiveDragID() != "test-handle" || ctrl.GhostBaseline() != 42.0 {
		t.Fatalf("unexpected active drag state: id=%q base=%v", ctrl.ActiveDragID(), ctrl.GhostBaseline())
	}
	ctrl.UpdateDrag("test-handle", ScrubResult{ClampedValue: 100, HitWall: true, RubberOffsetPx: 5.5})
	if !ctrl.CancelActive() || !cancelled {
		t.Fatal("expected CancelActive to invoke cancel callback")
	}
	if ctrl.ActiveDragID() != "" {
		t.Fatalf("expected idle after cancel, got %q", ctrl.ActiveDragID())
	}
}

func TestDragHooksCoalescingCommitAndCancel(t *testing.T) {
	tok := tokens.TokensForConfig(tokens.PresetPaper, tokens.DensityDefault, false, true, 1.0)
	ctrl := NewSessionController()
	val := ui.NewSignal(20.0)

	var begins, previews, commits, cancels int
	var committedFrom, committedTo float64
	hooks := DragHooks[float64]{
		OnBegin:   func(float64) { begins++ },
		OnPreview: func(float64) { previews++ },
		OnCommit: func(from, to float64) {
			commits++
			committedFrom, committedTo = from, to
		},
		OnCancel: func(float64) { cancels++ },
	}

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(320), s.Background(tok.Surface), s.Padding(float32(tok.Spacing12))).Children(func() {
			ScrubTrack(tok, val,
				WithScrubTrackLabel("Overfill"),
				WithScrubTrackSize(240, 20),
				WithScrubTrackConstraint(Constraint{
					Min: 0, Max: 100, HardMin: 0, HardMax: 100,
					HasHardMin: true, HasHardMax: true, Unit: "%",
				}),
				WithScrubTrackHooks(hooks),
				WithScrubTrackController(ctrl),
				WithScrubTrackValueLabel(false),
			)
		})
	}, 360, 120)

	tt.Frame()
	r, ok := tt.Find("Overfill")
	if !ok {
		t.Fatal("expected ScrubTrack labeled 'Overfill'")
	}

	// Drag: Begin -> multiple Previews -> single Commit.
	start := ui.Point{X: r.X + 40, Y: r.Y + r.H/2}
	tt.PressButton(start, 0, 1)
	tt.MoveTo(ui.Point{X: start.X + 30, Y: start.Y})
	tt.MoveTo(ui.Point{X: start.X + 60, Y: start.Y})
	tt.MoveTo(ui.Point{X: start.X + 90, Y: start.Y})
	tt.ReleaseButton(ui.Point{X: start.X + 90, Y: start.Y}, 0)
	tt.Frame()

	if begins != 1 || previews < 2 || commits != 1 || cancels != 0 {
		t.Fatalf("coalescing mismatch: begins=%d previews=%d commits=%d cancels=%d", begins, previews, commits, cancels)
	}
	if committedTo <= committedFrom {
		t.Fatalf("expected committedTo (%v) > committedFrom (%v)", committedTo, committedFrom)
	}

	// Drag + Esc cancel reverts to baseline.
	beforeCancel := val.Peek()
	tt.PressButton(start, 0, 1)
	tt.MoveTo(ui.Point{X: start.X + 45, Y: start.Y})
	tt.Key(0, ui.KeyEscape)
	tt.ReleaseButton(ui.Point{X: start.X + 45, Y: start.Y}, 0)
	tt.Frame()

	if cancels != 1 {
		t.Fatalf("expected 1 cancel on Esc, got %d", cancels)
	}
	if !almostEq(val.Peek(), beforeCancel, 1e-6) {
		t.Fatalf("expected Esc revert to %v, got %v", beforeCancel, val.Peek())
	}
	assertNoUntracked(t, tt)
}

func TestCurveNodeClickToggleAndMatrixBrushGradient(t *testing.T) {
	tok := tokens.LightTokens()
	pt := ui.NewSignal(CurvePoint{X: 50, Y: 50})
	var gotIntent MatrixGradientIntent
	var gradCommits int

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(320), s.Background(tok.Surface), s.Padding(float32(tok.Spacing12)), s.Gap(float32(tok.Spacing12))).Children(func() {
			CurveNode(tok, pt, WithCurveNodeLabel("StdNode"), WithCurveNodeCanvas(160, 80))
			MatrixBrush(tok, 4, 6,
				WithMatrixLabel("AssayPlate"),
				WithMatrixMode(BrushModeGradient),
				WithMatrixGradient(100, 2.0, false, "µM"),
				WithMatrixExcludedWells(map[string]bool{"A3": true}),
				WithMatrixPinnedWells(map[string]bool{"A1": true}),
				WithMatrixGradientHooks(DragHooks[MatrixGradientIntent]{
					OnCommit: func(_, final MatrixGradientIntent) {
						gradCommits++
						gotIntent = final
					},
				}),
			)
		})
	}, 360, 320)

	tt.Frame()
	nodeR, ok := tt.Find("StdNode")
	if !ok {
		t.Fatal("expected CurveNode 'StdNode'")
	}
	tt.ClickAt(ui.Point{X: nodeR.X + nodeR.W/2, Y: nodeR.Y + nodeR.H/2})
	tt.Frame()
	if !pt.Peek().Excluded {
		t.Fatal("expected click on CurveNode to toggle Excluded=true")
	}

	plateR, ok := tt.Find("AssayPlate")
	if !ok {
		t.Fatal("expected MatrixBrush 'AssayPlate'")
	}
	// Drag across row A from A1 (col 0) to A5 (col 4).
	a1 := ui.Point{X: plateR.X + float32(tok.Spacing8) + 11, Y: plateR.Y + float32(tok.Spacing8) + 11}
	a5 := ui.Point{X: a1.X + 4*26, Y: a1.Y}
	tt.Drag(a1, a5)
	tt.Frame()

	if gradCommits != 1 {
		t.Fatalf("expected 1 gradient commit, got %d", gradCommits)
	}
	if gotIntent.OriginWell != "A1" || gotIntent.EndWell != "A5" {
		t.Fatalf("unexpected intent endpoints: %+v", gotIntent)
	}
	// A3 is excluded, so A1..A5 should yield 4 wells.
	if len(gotIntent.Wells) != 4 {
		t.Fatalf("expected 4 non-excluded wells, got %v", gotIntent.Wells)
	}
	assertNoUntracked(t, tt)
}

func TestAllEightVerbsRenderLightAndDark(t *testing.T) {
	for _, preset := range []tokens.Preset{tokens.PresetPaper, tokens.PresetWarm, tokens.PresetAmber, tokens.PresetZinc} {
		for _, dark := range []bool{false, true} {
			tok := tokens.TokensForConfig(preset, tokens.DensityDefault, dark, true, 1.0)
			tt := ui.NewTesterWith(func() {
				ctrl := NewSessionController()
				scrubVal := ui.NewSignal(15.0)
				axisVal := ui.NewSignal(52.0)
				exactVal := ui.NewSignal(25.0)
				clusterVal := ui.NewSignal(ClusterCount{Clusters: 3, PerCluster: 3})
				curvePt := ui.NewSignal(CurvePoint{X: 40, Y: 65})
				dialVal := ui.NewSignal(15.0)
				arcTarget := ui.NewSignal("t2")

				ui.Column().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Background(tok.Surface),
					s.Padding(float32(tok.Spacing12)),
					s.Gap(float32(tok.Spacing8)),
				).Children(func() {
					ScrubTrack(tok, scrubVal, WithScrubTrackMode(ScrubTrackOverfill), WithScrubTrackController(ctrl))
					AxisHandle(tok, axisVal,
						WithAxisSize(220, 72),
						WithAxisConstraint(Constraint{Min: 20, Max: 100, HardMin: 25, HardMax: 95, HasHardMin: true, HasHardMax: true, Unit: "kDa"}),
						WithAxisReferences(AxisReference{Value: 55, Label: "target", Color: tok.Accent}),
						WithAxisController(ctrl),
					)
					ui.Row().Style(s.Align(s.Center), s.Gap(float32(tok.Spacing8))).Children(func() {
						InlineExact(tok, exactVal, WithInlineUnit("µL"))
						ClusterHandle(tok, clusterVal, WithClusterRole(geo.DotTreatment))
						RadialDial(tok, dialVal, WithRadialSize(52))
					})
					ui.Row().Style(s.Align(s.Start), s.Gap(float32(tok.Spacing8))).Children(func() {
						CurveNode(tok, curvePt, WithCurveNodeCanvas(140, 80))
						ArcConnect(tok, arcTarget,
							WithArcCanvas(180, 80),
							WithArcSource("src", 18, 40),
							WithArcTargets([]ArcTarget{
								{ID: "t1", Label: "A", X: 160, Y: 20, Valid: true},
								{ID: "t2", Label: "B", X: 160, Y: 40, Valid: true},
								{ID: "t3", Label: "Locked", X: 160, Y: 62, Valid: false},
							}),
						)
					})
					MatrixBrush(tok, 3, 6,
						WithMatrixPinnedWells(map[string]bool{"A1": true}),
						WithMatrixExcludedWells(map[string]bool{"B4": true}),
					)
					DeltaCaliperPill(tok, "62.5°C", "+2.5°C", true, false, "")
				})
			}, 440, 560, ui.TesterOptions{Dark: dark})

			tt.Advance(80 * time.Millisecond)
			assertNoUntracked(t, tt)
			img := tt.Image()
			if img == nil {
				t.Fatalf("preset=%s dark=%t: nil rendered image", preset, dark)
			}
			if got := countNonUniformPixels(img); got < 800 {
				t.Fatalf("preset=%s dark=%t: expected rich rendered geometry, got only %d non-uniform pixels", preset, dark, got)
			}
		}
	}
}

func TestVernierScrubRailRender(t *testing.T) {
	tok := tokens.LightTokens()
	ctrl := NewSessionController()
	ctrl.OpenVernier(VernierConfig{
		ID:    "v1",
		Label: "Overfill",
		Unit:  "%",
		Value: 10,
		Constraint: Constraint{
			Min: 0, Max: 30, HardMin: 0, HardMax: 30,
			HasHardMin: true, HasHardMax: true,
			Detents: []float64{0, 5, 10, 15, 20},
			Unit:    "%",
		},
	})

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(402), s.Height(200), s.Background(tok.Surface), s.Justify(s.End)).Children(func() {
			VernierScrubRail(tok, ctrl, DragHooks[float64]{})
		})
	}, 402, 200)

	tt.Advance(80 * time.Millisecond)
	assertNoUntracked(t, tt)
	if got := countNonUniformPixels(tt.Image()); got < 500 {
		t.Fatalf("VernierScrubRail rendered too few pixels: %d", got)
	}
}
