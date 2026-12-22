// Package interact provides Layer 2 Geometric Interaction primitives for AsterViz.
// It sits strictly above Layer 1 calm vector graphics (AsterUI/geo) and remains
// decoupled from business-domain types (no AsterCore imports).
//
// Core design contracts:
//   - 4-state progressive affordance (Rest -> Hover -> Drag -> InlineExact / Blocked).
//   - Coalesced DragHooks[T]: 60fps ephemeral OnPreview calls, single atomic OnCommit
//     on release, or clean OnCancel on Esc / PointerCancel.
//   - Fine-scrub modifier: Shift = 0.1x precision mode (Figma / FabFilter / scientific instruments).
//   - Physical hard-stop wall: asymptotic high-damping rubber-band capped at <= 6.0 DIPs.
//   - Strict tokens.Tokens hygiene: zero hardcoded colors, fonts, paddings, or radii.
package interact

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	// DefaultFineScale is the precision multiplier applied when Shift is held.
	DefaultFineScale = 0.1

	// DefaultMaxRubberPx is the hard ceiling (DIPs) on elastic wall overshoot.
	DefaultMaxRubberPx = 6.0

	// DefaultRubberTauPx controls the asymptotic damping stiffness of wall resistance.
	// Smaller tau feels stiffer; 24px hits ~63% of maxPx at 24px overshoot and stays <= maxPx.
	DefaultRubberTauPx = 24.0

	// DefaultDragThresholdPx distinguishes a click (InlineExact / toggle) from a drag.
	DefaultDragThresholdPx = 3.0

	// DefaultHoverEnterDelay is the fast reveal window for Tern asymmetric hover.
	DefaultHoverEnterDelay = 70 * time.Millisecond

	// DefaultHoverLeaveGrace prevents handle flicker while briefly leaving a hairline.
	DefaultHoverLeaveGrace = 160 * time.Millisecond

	// MobileVernierBreakpointDp triggers the bottom Vernier Scrub Rail on narrow touch viewports.
	MobileVernierBreakpointDp = 680.0

	// DefaultVernierHeightDp is the height of the mobile bottom Vernier Scrub Rail.
	DefaultVernierHeightDp = 48.0

	// DefaultDetentEscapeFactor provides magnetic hysteresis when pulling away from a detent.
	DefaultDetentEscapeFactor = 1.6
)

// Phase represents the lifecycle state of a geometric interaction handle.
type Phase uint8

const (
	PhaseRest       Phase = iota // 100% calm publication-grade graphic, zero chrome.
	PhaseHover                   // Asymmetric reveal: optical grip hairline + whisper pill.
	PhaseDragging                // Active direct manipulation: Ghost + Delta Caliper + Detents.
	PhaseInlineEdit              // Zero-layout-shift inline exact numeric popover.
	PhaseBlocked                 // Locked / read-only / frozen Run or blocking guardrail.
)

// String returns the readable name of a Phase.
func (p Phase) String() string {
	switch p {
	case PhaseRest:
		return "rest"
	case PhaseHover:
		return "hover"
	case PhaseDragging:
		return "dragging"
	case PhaseInlineEdit:
		return "inline_edit"
	case PhaseBlocked:
		return "blocked"
	default:
		return "unknown"
	}
}

// HapticKind classifies semantic tactile feedback cues triggered on edge transitions.
type HapticKind uint8

const (
	HapticNone HapticKind = iota
	HapticLight
	HapticSelection
	HapticSuccess
	HapticWarning
	HapticError
)

// EmitHaptic triggers the matching mygo.Haptics feedback when supported by the host.
func EmitHaptic(kind HapticKind) {
	switch kind {
	case HapticLight:
		mygo.Haptics.Light()
	case HapticSelection:
		mygo.Haptics.Selection()
	case HapticSuccess:
		mygo.Haptics.Success()
	case HapticWarning:
		mygo.Haptics.Warning()
	case HapticError:
		mygo.Haptics.Error()
	}
}

// DragHooks coalesces continuous direct-manipulation gestures into a single atomic commit.
// During 60fps pointer drags, only OnPreview fires; releasing commits once via OnCommit,
// and Esc / PointerCancel reverts via OnCancel.
type DragHooks[T any] struct {
	OnBegin   func(start T)
	OnPreview func(current T)
	OnCommit  func(start, final T)
	OnCancel  func(start T)
}

func (h DragHooks[T]) emitBegin(start T) {
	if h.OnBegin != nil {
		h.OnBegin(start)
	}
}

func (h DragHooks[T]) emitPreview(current T) {
	if h.OnPreview != nil {
		h.OnPreview(current)
	}
}

func (h DragHooks[T]) emitCommit(start, final T) {
	if h.OnCommit != nil {
		h.OnCommit(start, final)
	}
}

func (h DragHooks[T]) emitCancel(start T) {
	if h.OnCancel != nil {
		h.OnCancel(start)
	}
}

// Constraint describes the physical mechanics, magnetic detents, and scientific bounds
// governing a geometric handle.
type Constraint struct {
	Min           float64
	Max           float64
	HardMin       float64
	HardMax       float64
	HasHardMin    bool
	HasHardMax    bool
	Step          float64
	FineScale     float64
	Detents       []float64
	DetentSnapPx  float64
	MaxRubberPx   float64
	WarnMin       float64
	WarnMax       float64
	HasWarnMin    bool
	HasWarnMax    bool
	WarnReason    string
	BlockedReason string
	Locked        bool
	Unit          string
}

func (c Constraint) fineScale() float64 {
	if c.FineScale > 0 {
		return c.FineScale
	}
	return DefaultFineScale
}

func (c Constraint) maxRubberPx() float64 {
	if c.MaxRubberPx <= 0 {
		return DefaultMaxRubberPx
	}
	if c.MaxRubberPx > DefaultMaxRubberPx {
		return DefaultMaxRubberPx
	}
	return c.MaxRubberPx
}

func (c Constraint) effectiveHardBounds() (minV float64, hasMin bool, maxV float64, hasMax bool) {
	if c.HasHardMin {
		minV, hasMin = c.HardMin, true
	} else if c.HardMin != 0 || c.HardMax != 0 {
		if c.HardMax > c.HardMin {
			minV, hasMin = c.HardMin, true
		}
	}
	if c.HasHardMax {
		maxV, hasMax = c.HardMax, true
	} else if c.HardMin != 0 || c.HardMax != 0 {
		if c.HardMax > c.HardMin {
			maxV, hasMax = c.HardMax, true
		}
	}
	if !hasMin && !hasMax && c.Max > c.Min {
		minV, maxV = c.Min, c.Max
		hasMin, hasMax = true, true
	}
	return minV, hasMin, maxV, hasMax
}

func (c Constraint) isInWarnZone(v float64) bool {
	if c.HasWarnMin && v < c.WarnMin {
		return true
	}
	if c.HasWarnMax && v > c.WarnMax {
		return true
	}
	return false
}

// ScrubResult captures both authoritative clamped value and ephemeral visual resistance.
type ScrubResult struct {
	Value          float64 // Raw unclamped value after Shift scaling.
	ClampedValue   float64 // Authoritative value clamped to hard bounds & snapped to detent/step.
	RubberOffsetPx float64 // Visual-only elastic displacement, strictly bounded to |offset| <= 6.0 DIPs.
	HitWall        bool    // True when clamped against either hard boundary.
	HitWallMin     bool
	HitWallMax     bool
	SnappedDetent  bool
	DetentValue    float64
	InWarnZone     bool
	Delta          float64 // ClampedValue - base.
	FineMode       bool    // True when Shift 0.1x scaling was active.
}

// RubberBandOffset computes a smooth asymptotic elastic displacement bounded strictly
// within [-maxPx, +maxPx] using maxPx * (1 - exp(-|overshoot| / tau)).
func RubberBandOffset(overshootPx, maxPx float64) float64 {
	if overshootPx == 0 || maxPx <= 0 || math.IsNaN(overshootPx) || math.IsNaN(maxPx) {
		return 0
	}
	if maxPx > DefaultMaxRubberPx {
		maxPx = DefaultMaxRubberPx
	}
	absOver := math.Abs(overshootPx)
	mag := maxPx * (1.0 - math.Exp(-absOver/DefaultRubberTauPx))
	if mag > maxPx {
		mag = maxPx
	}
	if overshootPx < 0 {
		return -mag
	}
	return mag
}

// SnapToDetent snaps val to the closest detent within tol (in value units).
// Returns (snappedValue, true) on capture, or (val, false) otherwise.
func SnapToDetent(val float64, detents []float64, tol float64) (float64, bool) {
	if len(detents) == 0 || tol <= 0 || math.IsNaN(val) {
		return val, false
	}
	best := val
	bestDist := tol + 1e-12
	snapped := false
	for _, d := range detents {
		if math.IsNaN(d) || math.IsInf(d, 0) {
			continue
		}
		dist := math.Abs(val - d)
		if dist <= tol && dist < bestDist {
			best = d
			bestDist = dist
			snapped = true
		}
	}
	return best, snapped
}

// SnapToDetentWithHysteresis extends SnapToDetent so leaving an already-latched detent
// requires pulling past DefaultDetentEscapeFactor * tol (creating tactile resistance).
func SnapToDetentWithHysteresis(val float64, detents []float64, tol float64, latched bool, latchedVal float64) (float64, bool) {
	if tol <= 0 || len(detents) == 0 {
		return val, false
	}
	if latched && math.Abs(val-latchedVal) <= tol*DefaultDetentEscapeFactor {
		return latchedVal, true
	}
	return SnapToDetent(val, detents, tol)
}

// ApplyScrubDelta maps a pointer pixel displacement into a physical, constrained scrub result.
//
// Modifier contract:
//   - shiftHeld == true applies Constraint.FineScale (default 0.1x precision mode).
//
// Physical wall contract:
//   - ClampedValue never violates hard bounds.
//   - RubberOffsetPx stays strictly within [-maxRubberPx, +maxRubberPx] (<= 6.0 DIPs).
func ApplyScrubDelta(base, deltaPx, pxPerUnit float64, shiftHeld bool, c Constraint) ScrubResult {
	if pxPerUnit <= 0 || math.IsNaN(pxPerUnit) || math.IsInf(pxPerUnit, 0) {
		pxPerUnit = 1.0
	}
	scale := 1.0
	if shiftHeld {
		scale = c.fineScale()
	}
	raw := base + (deltaPx*scale)/pxPerUnit
	res := ScrubResult{
		Value:    raw,
		FineMode: shiftHeld,
	}

	clamped := raw
	hardMin, hasHardMin, hardMax, hasHardMax := c.effectiveHardBounds()
	maxRubber := c.maxRubberPx()

	if hasHardMin && clamped < hardMin {
		overshootPx := (clamped - hardMin) * pxPerUnit
		res.RubberOffsetPx = RubberBandOffset(overshootPx, maxRubber)
		clamped = hardMin
		res.HitWall = true
		res.HitWallMin = true
	} else if hasHardMax && clamped > hardMax {
		overshootPx := (clamped - hardMax) * pxPerUnit
		res.RubberOffsetPx = RubberBandOffset(overshootPx, maxRubber)
		clamped = hardMax
		res.HitWall = true
		res.HitWallMax = true
	}

	if !res.HitWall && len(c.Detents) > 0 {
		snapPx := c.DetentSnapPx
		if snapPx <= 0 {
			snapPx = 6.0
		}
		// Keep value tolerance crisp when in fine mode so Shift always feels granular.
		tol := (snapPx * scale) / pxPerUnit
		if snappedVal, ok := SnapToDetent(clamped, c.Detents, tol); ok {
			clamped = snappedVal
			res.SnappedDetent = true
			res.DetentValue = snappedVal
		}
	}

	if !res.SnappedDetent && !res.HitWall && c.Step > 0 {
		step := c.Step
		if shiftHeld {
			step = c.Step * c.fineScale()
		}
		if step > 0 {
			clamped = math.Round(clamped/step) * step
		}
	}

	// Re-enforce hard bounds after stepping to avoid float rounding drift past wall.
	if hasHardMin && clamped < hardMin {
		clamped = hardMin
	}
	if hasHardMax && clamped > hardMax {
		clamped = hardMax
	}

	res.ClampedValue = clamped
	res.InWarnZone = c.isInWarnZone(clamped)
	res.Delta = clamped - base
	return res
}

// InlineExactState tracks an active click-to-type exact numeric editing session.
type InlineExactState struct {
	Active      bool
	AnchorID    string
	RawText     string
	DefaultUnit string
	StartValue  float64
	ParsedValue float64
	ParsedUnit  string
	Valid       bool
	ErrText     string
}

// ParseScientificInput parses user-entered numeric expressions for InlineExact:
//   - Plain decimals: "50", "-12.5", "+3.25"
//   - Thousands separators: "1,200 uL"
//   - Scientific notation: "2.5e-3", "1.2E6 cells/mL"
//   - With units: "50 uM", "50µM", "62.5 °C", "15%"
//   - Dilution ratios: "1:200" (-> 0.005, "ratio"), "1/4" (-> 0.25, "ratio")
func ParseScientificInput(text, defaultUnit string) (float64, string, error) {
	s := strings.TrimSpace(text)
	if s == "" {
		return 0, "", errors.New("empty value")
	}

	// Normalize common unicode minus sign.
	s = strings.ReplaceAll(s, "−", "-")
	s = strings.ReplaceAll(s, "：", ":")

	// Check dilution ratio forms like "1:200" or "1/4".
	for _, sep := range []string{":", "/"} {
		if idx := strings.Index(s, sep); idx > 0 {
			left := strings.TrimSpace(s[:idx])
			right := strings.TrimSpace(s[idx+1:])
			// Only parse as ratio if left is numeric and right begins with numeric characters.
			numL, errL := strconv.ParseFloat(strings.ReplaceAll(left, ",", ""), 64)
			if errL == nil {
				numPartR, tailR := splitLeadingNumber(right)
				if numPartR != "" {
					numR, errR := strconv.ParseFloat(strings.ReplaceAll(numPartR, ",", ""), 64)
					if errR == nil && !math.IsNaN(numL) && !math.IsNaN(numR) {
						if numR == 0 {
							return 0, "", errors.New("division by zero in ratio")
						}
						val := numL / numR
						if math.IsInf(val, 0) || math.IsNaN(val) {
							return 0, "", errors.New("invalid ratio")
						}
						unit := strings.TrimSpace(tailR)
						if unit == "" {
							unit = "ratio"
						}
						return val, unit, nil
					}
				}
			}
		}
	}

	numStr, unitTail := splitLeadingNumber(s)
	if numStr == "" {
		return 0, "", fmt.Errorf("cannot parse number from %q", text)
	}
	cleanNum := strings.ReplaceAll(numStr, ",", "")
	val, err := strconv.ParseFloat(cleanNum, 64)
	if err != nil || math.IsNaN(val) || math.IsInf(val, 0) {
		return 0, "", fmt.Errorf("invalid number %q", numStr)
	}

	unit := strings.TrimSpace(unitTail)
	if unit == "" {
		unit = strings.TrimSpace(defaultUnit)
	}
	return val, unit, nil
}

func splitLeadingNumber(s string) (num string, rest string) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", ""
	}
	i := 0
	if s[i] == '+' || s[i] == '-' {
		i++
	}
	sawDigit := false
	sawDot := false
	for i < len(s) {
		ch := s[i]
		switch {
		case ch >= '0' && ch <= '9':
			sawDigit = true
			i++
		case ch == ',':
			if !sawDigit || sawDot {
				return s[:i], s[i:]
			}
			i++
		case ch == '.' && !sawDot:
			sawDot = true
			i++
		default:
			goto exp
		}
	}
exp:
	if !sawDigit {
		return "", s
	}
	// Optional scientific exponent e/E[+-]digits.
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		expDigits := 0
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			expDigits++
			j++
		}
		if expDigits > 0 {
			i = j
		}
	}
	return s[:i], s[i:]
}

// ValidateExactInput parses text and checks hard bounds, returning an InlineExactState snapshot.
func ValidateExactInput(text string, c Constraint, startVal float64, anchorID string) InlineExactState {
	st := InlineExactState{
		Active:      true,
		AnchorID:    anchorID,
		RawText:     text,
		DefaultUnit: c.Unit,
		StartValue:  startVal,
	}
	val, unit, err := ParseScientificInput(text, c.Unit)
	if err != nil {
		st.ErrText = err.Error()
		return st
	}
	hardMin, hasHardMin, hardMax, hasHardMax := c.effectiveHardBounds()
	if hasHardMin && val < hardMin {
		st.ParsedValue = val
		st.ParsedUnit = unit
		if c.BlockedReason != "" {
			st.ErrText = c.BlockedReason
		} else {
			st.ErrText = fmt.Sprintf("min %s", formatCompactNumber(hardMin))
		}
		return st
	}
	if hasHardMax && val > hardMax {
		st.ParsedValue = val
		st.ParsedUnit = unit
		if c.BlockedReason != "" {
			st.ErrText = c.BlockedReason
		} else {
			st.ErrText = fmt.Sprintf("max %s", formatCompactNumber(hardMax))
		}
		return st
	}
	st.ParsedValue = val
	st.ParsedUnit = unit
	st.Valid = true
	return st
}

// VernierConfig binds a geometric handle to the mobile (<680dp) bottom Vernier Scrub Rail.
type VernierConfig struct {
	ID         string
	Label      string
	Unit       string
	Value      float64
	Constraint Constraint
	PxPerUnit  float64
	Hooks      DragHooks[float64]
}

// SessionController coordinates active drag state, ghost baseline, Esc revert state,
// edge-triggered haptics, and mobile (<680dp) Vernier Scrub Rail presentation.
type SessionController struct {
	mu sync.Mutex

	// Reactive signals for UI overlays (safe to read via .Get() inside Show/Dynamic).
	Phase          *ui.Signal[Phase]
	ActiveID       *ui.Signal[string]
	VernierOpen    *ui.Signal[bool]
	VernierVersion *ui.Signal[int]

	activeID       string
	phase          Phase
	ghostBaseline  float64
	currentValue   float64
	rubberOffsetPx float64
	hitWall        bool
	snappedDetent  bool
	detentValue    float64
	inWarnZone     bool
	shiftHeld      bool
	lastWallHaptic bool
	lastDetentVal  float64
	lastDetentOn   bool
	lastWarnHaptic bool
	cancelFn       func()

	vernierCfg VernierConfig
}

var nextInteractID atomic.Uint64

func autoHandleID(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, nextInteractID.Add(1))
}

// NewSessionController constructs an initialized SessionController.
func NewSessionController() *SessionController {
	return &SessionController{
		Phase:          ui.NewSignal(PhaseRest),
		ActiveID:       ui.NewSignal(""),
		VernierOpen:    ui.NewSignal(false),
		VernierVersion: ui.NewSignal(0),
	}
}

// BeginDrag activates a drag session, records the ghost baseline, and registers an Esc cancel hook.
func (sc *SessionController) BeginDrag(id string, startVal float64, onCancel func()) {
	if sc == nil {
		return
	}
	sc.mu.Lock()
	sc.activeID = id
	sc.phase = PhaseDragging
	sc.ghostBaseline = startVal
	sc.currentValue = startVal
	sc.rubberOffsetPx = 0
	sc.hitWall = false
	sc.snappedDetent = false
	sc.inWarnZone = false
	sc.lastWallHaptic = false
	sc.lastDetentOn = false
	sc.lastWarnHaptic = false
	sc.cancelFn = onCancel
	sc.mu.Unlock()

	sc.ActiveID.Set(id)
	sc.Phase.Set(PhaseDragging)
}

// UpdateDrag records the latest ScrubResult and fires edge-triggered haptics once per transition.
func (sc *SessionController) UpdateDrag(id string, res ScrubResult) {
	if sc == nil {
		return
	}
	var haptic HapticKind
	sc.mu.Lock()
	if sc.activeID == id && sc.phase == PhaseDragging {
		sc.currentValue = res.ClampedValue
		sc.rubberOffsetPx = res.RubberOffsetPx
		sc.hitWall = res.HitWall
		sc.snappedDetent = res.SnappedDetent
		sc.detentValue = res.DetentValue
		sc.inWarnZone = res.InWarnZone
		sc.shiftHeld = res.FineMode

		if res.HitWall && !sc.lastWallHaptic {
			haptic = HapticError
		} else if res.InWarnZone && !sc.lastWarnHaptic {
			haptic = HapticWarning
		} else if res.SnappedDetent && (!sc.lastDetentOn || res.DetentValue != sc.lastDetentVal) {
			haptic = HapticSelection
		}
		sc.lastWallHaptic = res.HitWall
		sc.lastWarnHaptic = res.InWarnZone
		sc.lastDetentOn = res.SnappedDetent
		sc.lastDetentVal = res.DetentValue
	}
	sc.mu.Unlock()

	if haptic != HapticNone {
		EmitHaptic(haptic)
	}
}

// EndDrag clears the active drag session back to rest (or hover if stillHovered is true).
func (sc *SessionController) EndDrag(id string, committed bool, stillHovered bool) {
	if sc == nil {
		return
	}
	nextPhase := PhaseRest
	if stillHovered {
		nextPhase = PhaseHover
	}
	sc.mu.Lock()
	if sc.activeID == id {
		sc.phase = nextPhase
		sc.rubberOffsetPx = 0
		sc.hitWall = false
		sc.snappedDetent = false
		sc.shiftHeld = false
		sc.cancelFn = nil
		if !stillHovered {
			sc.activeID = ""
		}
	}
	activeID := sc.activeID
	sc.mu.Unlock()

	if committed {
		EmitHaptic(HapticSuccess)
	}
	sc.ActiveID.Set(activeID)
	sc.Phase.Set(nextPhase)
}

// CancelActive invokes the registered Esc revert callback for the active drag, if any.
// Returns true if an active drag was cancelled.
func (sc *SessionController) CancelActive() bool {
	if sc == nil {
		return false
	}
	sc.mu.Lock()
	if sc.phase != PhaseDragging {
		sc.mu.Unlock()
		return false
	}
	fn := sc.cancelFn
	sc.cancelFn = nil
	sc.phase = PhaseRest
	sc.activeID = ""
	sc.rubberOffsetPx = 0
	sc.hitWall = false
	sc.snappedDetent = false
	sc.shiftHeld = false
	sc.mu.Unlock()

	if fn != nil {
		fn()
	}
	sc.ActiveID.Set("")
	sc.Phase.Set(PhaseRest)
	return true
}

// ActiveDragID returns the currently dragging handle ID (empty if idle).
func (sc *SessionController) ActiveDragID() string {
	if sc == nil {
		return ""
	}
	sc.mu.Lock()
	defer sc.mu.Unlock()
	if sc.phase != PhaseDragging {
		return ""
	}
	return sc.activeID
}

// GhostBaseline returns the baseline value captured at drag start.
func (sc *SessionController) GhostBaseline() float64 {
	if sc == nil {
		return 0
	}
	sc.mu.Lock()
	defer sc.mu.Unlock()
	return sc.ghostBaseline
}

// OpenVernier opens the mobile bottom Vernier Scrub Rail for the given handle.
func (sc *SessionController) OpenVernier(cfg VernierConfig) {
	if sc == nil {
		return
	}
	sc.mu.Lock()
	sc.vernierCfg = cfg
	sc.ghostBaseline = cfg.Value
	sc.currentValue = cfg.Value
	sc.mu.Unlock()

	EmitHaptic(HapticLight)
	sc.VernierOpen.Set(true)
	sc.VernierVersion.Set(sc.VernierVersion.Peek() + 1)
}

// CloseVernier closes the mobile bottom Vernier Scrub Rail.
func (sc *SessionController) CloseVernier() {
	if sc == nil {
		return
	}
	sc.VernierOpen.Set(false)
}

// VernierSnapshot returns a copy of the active VernierConfig.
func (sc *SessionController) VernierSnapshot() VernierConfig {
	if sc == nil {
		return VernierConfig{}
	}
	sc.mu.Lock()
	defer sc.mu.Unlock()
	return sc.vernierCfg
}

// HoverGate implements Tern asymmetric hover timing (fast reveal, graceful hide).
type HoverGate struct {
	EnterDelay time.Duration
	LeaveGrace time.Duration

	mu        sync.Mutex
	hovered   bool
	visible   bool
	enteredAt time.Time
	leftAt    time.Time
}

// NewHoverGate creates a HoverGate with AsterViz default asymmetric delays.
func NewHoverGate() *HoverGate {
	return &HoverGate{
		EnterDelay: DefaultHoverEnterDelay,
		LeaveGrace: DefaultHoverLeaveGrace,
	}
}

// SetHovered updates raw pointer presence and returns whether the affordance should be visible at now.
func (g *HoverGate) SetHovered(in bool, now time.Time) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if in {
		if !g.hovered {
			g.enteredAt = now
		}
		g.hovered = true
		if g.EnterDelay <= 0 || now.Sub(g.enteredAt) >= g.EnterDelay {
			g.visible = true
		}
		return g.visible
	}
	if g.hovered {
		g.leftAt = now
	}
	g.hovered = false
	if g.LeaveGrace <= 0 || now.Sub(g.leftAt) >= g.LeaveGrace {
		g.visible = false
	}
	return g.visible
}

// IsVisible evaluates visibility at now without changing pointer presence.
func (g *HoverGate) IsVisible(now time.Time) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.hovered && now.Sub(g.enteredAt) >= g.EnterDelay {
		g.visible = true
	} else if !g.hovered && g.visible && now.Sub(g.leftAt) >= g.LeaveGrace {
		g.visible = false
	}
	return g.visible
}

func formatCompactNumber(v float64) string {
	if math.Abs(v) < 1e-9 {
		return "0"
	}
	if math.Abs(v-math.Round(v)) < 1e-6 && math.Abs(v) < 1e7 {
		return strconv.FormatInt(int64(math.Round(v)), 10)
	}
	if math.Abs(v) >= 1000 || math.Abs(v) < 0.01 {
		return strconv.FormatFloat(v, 'g', 4, 64)
	}
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", v), "0"), ".")
}

func formatDelta(delta float64, unit string) string {
	sign := "+"
	if delta < 0 {
		sign = "−"
	}
	if math.Abs(delta) < 1e-9 {
		sign = "±"
	}
	num := formatCompactNumber(math.Abs(delta))
	if unit == "" {
		return sign + num
	}
	return sign + num + " " + unit
}

func formatValueWithUnit(val float64, unit string) string {
	num := formatCompactNumber(val)
	if unit == "" {
		return num
	}
	if unit == "%" || unit == "°C" || unit == "°" {
		return num + unit
	}
	return num + " " + unit
}

func clampF32(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampF64(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
