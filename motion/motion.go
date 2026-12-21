// Package motion provides AsterUI's 4-tier Oklab spring and ease motion tokens,
// ReduceMotion-aware transition presets, and edge-fade / tactile interaction helpers
// built natively on MyGo v1.0.0-beta.14.
package motion

import (
	"sync/atomic"
	"time"

	"github.com/LLLin000/AsterUI/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SheetBackdropScale is the background canvas depth-recede scale when a mobile
// bottom sheet rises over the workspace.
const SheetBackdropScale = float32(0.94)

// 4-tier Oklab spring/ease motion tokens and surface-calibrated presets.
// Every spring preserves velocity on interruption, mixes colors in Oklab space,
// and respects OS ReduceMotion preferences in MyGo v1.0.0-beta.4.
var (
	// Instant drives high-frequency hover/tab color snaps.
	Instant = ui.Animation{
		Duration: 60 * time.Millisecond,
		Ease:     ui.EaseOut,
		Oklab:    true,
	}

	// Micro drives immediate tactile press states (:active 0.97) and hover reveals.
	Micro = ui.Animation{
		Duration: 100 * time.Millisecond,
		Ease:     ui.EaseOut,
		Oklab:    true,
	}

	// MicroFade drives pure opacity/color shifts that remain smooth even under ReduceMotion.
	MicroFade = ui.Animation{
		Duration:  110 * time.Millisecond,
		Ease:      ui.EaseOut,
		Oklab:     true,
		NonMotion: true,
	}

	// Snappy is a critically damped spring (~160ms, zero overshoot) for magnetic
	// shared-layout pills, interactive controls, and crisp popover/bar entrances.
	Snappy = ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 160 * time.Millisecond,
			Bounce:   0,
		},
		Oklab: true,
	}

	// Fluid is a gentle physical spring (~220ms, subtle 0.04 bounce) for accordion
	// height expand/collapse, split drop-zone morphing, and numeric rolling wheels.
	Fluid = ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 220 * time.Millisecond,
			Bounce:   0.04,
		},
		Oklab: true,
	}

	// Hero drives spatial continuity across larger distances (figure & plate lightbox zoom).
	Hero = ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 260 * time.Millisecond,
			Bounce:   0.03,
		},
		Oklab: true,
	}

	// TouchPress drives mobile 90ms :active press feedback.
	TouchPress = ui.Animation{
		Duration: 90 * time.Millisecond,
		Ease:     ui.EaseOut,
		Oklab:    true,
	}

	// Effect drives pure opacity/scrim/color transitions (zero spatial overshoot, NonMotion).
	Effect = ui.Animation{
		Duration:  180 * time.Millisecond,
		Ease:      ui.EaseOut,
		Oklab:     true,
		NonMotion: true,
	}

	// Inline drives compact inline accordions and dock <-> edit bar crossfades.
	Inline = ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 260 * time.Millisecond,
			Bounce:   0,
		},
		Oklab: true,
	}

	// Drawer drives symmetric 1:1 mobile drawer open/close settle springs.
	Drawer = ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 300 * time.Millisecond,
			Bounce:   0,
		},
		Oklab: true,
	}

	// PagePush drives full-screen mobile page push/pop transitions.
	PagePush = ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 330 * time.Millisecond,
			Bounce:   0,
		},
		Oklab: true,
	}

	// Sheet drives mobile bottom sheets and tab overview spatial scaling.
	Sheet = ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 340 * time.Millisecond,
			Bounce:   0.04,
		},
		Oklab: true,
	}

	// SwitchSpring drives iOS-style switch thumb bounce (~220ms, subtle 0.14 bounce).
	SwitchSpring = ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 220 * time.Millisecond,
			Bounce:   0.14,
		},
		Oklab: true,
	}

	// CheckmarkSpring drives crisp checkmark / radio dot spring entry (~180ms, 0.25 bounce).
	CheckmarkSpring = ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 180 * time.Millisecond,
			Bounce:   0.25,
		},
		Oklab: true,
	}

	// QuickPalette drives ultra-snappy ~95ms ease-out emergence for high-frequency command palettes.
	QuickPalette = ui.Animation{
		Duration: 95 * time.Millisecond,
		Ease:     ui.EaseOut,
		Oklab:    true,
	}

	// Popover drives crisp ~150ms critically damped anchored popover & menu emergence.
	Popover = ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 150 * time.Millisecond,
			Bounce:   0,
		},
		Oklab: true,
	}

	// Modal drives smooth ~190ms modal/dialog spring emergence.
	Modal = ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 190 * time.Millisecond,
			Bounce:   0.02,
		},
		Oklab: true,
	}

	// Lightbox drives calm ~220ms darkroom lightbox image emergence.
	Lightbox = ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 220 * time.Millisecond,
			Bounce:   0,
		},
		Oklab: true,
	}

	// SheetBackdrop drives synchronized ~340ms background canvas depth-recede when a sheet rises.
	SheetBackdrop = ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 340 * time.Millisecond,
			Bounce:   0,
		},
		Oklab: true,
	}
)

var reduceMotion atomic.Bool

// SetReduceMotion toggles app-level reduced-motion preference (thread-safe).
// MyGo also honors the host OS ReduceMotion preference automatically for
// transitions and Animated values.
func SetReduceMotion(reduce bool) {
	reduceMotion.Store(reduce)
}

// ReducedMotionEnabled reports whether app-level reduced motion is active.
func ReducedMotionEnabled() bool {
	return reduceMotion.Load()
}

// Effective returns a when reduced motion is off (or when a.NonMotion is true),
// or a near-instant 1ms ease-out snap preserving Oklab when reduced motion is active.
func Effective(a ui.Animation) ui.Animation {
	return EffectiveWith(a, ReducedMotionEnabled())
}

// EffectiveWith returns a when reduce is false (or a.NonMotion is true),
// or a 1ms snap when reduce is true.
func EffectiveWith(a ui.Animation, reduce bool) ui.Animation {
	if !reduce || a.NonMotion {
		return a
	}
	return ui.Animation{
		Duration: 1 * time.Millisecond,
		Ease:     ui.EaseOut,
		Oklab:    a.Oklab,
	}
}

// EffectiveFor returns the animation resolved against both app-level and
// window-context ReduceMotion preferences.
func EffectiveFor(c *ui.Context, a ui.Animation) ui.Animation {
	reduce := ReducedMotionEnabled()
	if !reduce && c != nil && c.Preferences().ReduceMotion {
		reduce = true
	}
	return EffectiveWith(a, reduce)
}

func reducedFadeAttr(exit time.Duration, anim ui.Animation) s.Attr {
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation:    anim,
			Opacity:      true,
			ExitDuration: exit,
			ExitEase:     ui.EaseOut,
		}),
		s.Enter(s.Opacity(0)),
		s.Exit(s.Opacity(0)),
	)
}

// AccordionTransition smoothly expands and collapses list items, folder children,
// and newly inserted document blocks without jarring layout jumps.
func AccordionTransition() s.Attr {
	if ReducedMotionEnabled() {
		return reducedFadeAttr(80*time.Millisecond, MicroFade)
	}
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation:    Fluid,
			Opacity:      true,
			Pose:         true,
			ExitDuration: 115 * time.Millisecond,
			ExitEase:     ui.EaseOut,
		}),
		s.Enter(s.Collapse(true), s.Opacity(0), s.Y(-4)),
		s.Exit(s.Collapse(true), s.Opacity(0), s.Y(-4)),
	)
}

// FloatingBarTransition lifts a contextual toolbar from 0.97 scale + 6px below,
// and tucks it away swiftly in 110ms when dismissed.
func FloatingBarTransition() s.Attr {
	if ReducedMotionEnabled() {
		return reducedFadeAttr(80*time.Millisecond, MicroFade)
	}
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation:    Snappy,
			Opacity:      true,
			Pose:         true,
			ExitDuration: 110 * time.Millisecond,
			ExitEase:     ui.EaseOut,
		}),
		s.Enter(s.Collapse(true), s.Opacity(0), s.Y(6), s.Scale(0.97)),
		s.Exit(s.Collapse(true), s.Opacity(0), s.Y(4), s.Scale(0.98)),
	)
}

// DialogSurfaceTransition gives custom overlay surfaces an origin-grounded 0.96 -> 1.0
// entrance and a fast 110ms exit.
func DialogSurfaceTransition() s.Attr {
	if ReducedMotionEnabled() {
		return reducedFadeAttr(90*time.Millisecond, MicroFade)
	}
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation:    Snappy,
			Opacity:      true,
			Pose:         true,
			ExitDuration: 110 * time.Millisecond,
			ExitEase:     ui.EaseOut,
		}),
		s.Enter(s.Opacity(0), s.Scale(0.96), s.Y(6)),
		s.Exit(s.Opacity(0), s.Scale(0.98), s.Y(4)),
	)
}

// TooltipTransition drives crisp 100ms anchored tooltip emergence with automatic
// Flip mirroring when the tooltip flips above or below its anchor.
func TooltipTransition() s.Attr {
	if ReducedMotionEnabled() {
		return reducedFadeAttr(75*time.Millisecond, MicroFade)
	}
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation:    Micro,
			Opacity:      true,
			Pose:         true,
			Flip:         true,
			ExitDuration: 75 * time.Millisecond,
			ExitEase:     ui.EaseOut,
		}),
		s.Enter(s.Opacity(0), s.Scale(0.97), s.Y(-4)),
		s.Exit(s.Opacity(0), s.Scale(0.98), s.Y(-2)),
	)
}

// HoverFadeTransition fades progressive-disclosure hover slots in and out smoothly.
func HoverFadeTransition() s.Attr {
	return reducedFadeAttr(80*time.Millisecond, MicroFade)
}

// QuickPaletteTransition drives ultra-snappy ~95ms emergence for high-frequency
// command palette and global search overlays.
func QuickPaletteTransition() s.Attr {
	if ReducedMotionEnabled() {
		return reducedFadeAttr(75*time.Millisecond, MicroFade)
	}
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation:    QuickPalette,
			Opacity:      true,
			Pose:         true,
			ExitDuration: 75 * time.Millisecond,
			ExitEase:     ui.EaseOut,
		}),
		s.Enter(s.Opacity(0), s.Scale(0.98), s.Y(-4)),
		s.Exit(s.Opacity(0), s.Scale(0.99), s.Y(-2)),
	)
}

// AnchoredPopoverTransition drives crisp ~150ms anchored emergence with 6px directional
// slide (automatically mirrored via Flip when flipped above an anchor) and 0.96 -> 1.0 scale.
func AnchoredPopoverTransition() s.Attr {
	if ReducedMotionEnabled() {
		return reducedFadeAttr(80*time.Millisecond, MicroFade)
	}
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation:    Popover,
			Opacity:      true,
			Pose:         true,
			Flip:         true,
			ExitDuration: 105 * time.Millisecond,
			ExitEase:     ui.EaseOut,
		}),
		s.Enter(s.Opacity(0), s.Scale(0.96), s.Y(-6)),
		s.Exit(s.Opacity(0), s.Scale(0.98), s.Y(-4)),
	)
}

// ModalDialogTransition drives smooth ~190ms modal/dialog spring emergence (0.96 -> 1.0).
func ModalDialogTransition() s.Attr {
	if ReducedMotionEnabled() {
		return reducedFadeAttr(90*time.Millisecond, MicroFade)
	}
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation:    Modal,
			Opacity:      true,
			Pose:         true,
			ExitDuration: 120 * time.Millisecond,
			ExitEase:     ui.EaseOut,
		}),
		s.Enter(s.Opacity(0), s.Scale(0.96), s.Y(6)),
		s.Exit(s.Opacity(0), s.Scale(0.98), s.Y(4)),
	)
}

// LightboxTransition drives calm ~220ms fade + 0.93 -> 1.0 image scale-in.
func LightboxTransition() s.Attr {
	if ReducedMotionEnabled() {
		return reducedFadeAttr(120*time.Millisecond, Effect)
	}
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation:    Lightbox,
			Opacity:      true,
			Pose:         true,
			ExitDuration: 150 * time.Millisecond,
			ExitEase:     ui.EaseOut,
		}),
		s.Enter(s.Opacity(0), s.Scale(0.93)),
		s.Exit(s.Opacity(0), s.Scale(0.95)),
	)
}

// ContactSheetCardTransition drives crisp ~150ms thumbnail/card emergence.
func ContactSheetCardTransition() s.Attr {
	if ReducedMotionEnabled() {
		return reducedFadeAttr(80*time.Millisecond, MicroFade)
	}
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation:    Popover,
			Opacity:      true,
			Pose:         true,
			ExitDuration: 100 * time.Millisecond,
			ExitEase:     ui.EaseOut,
		}),
		s.Enter(s.Opacity(0), s.Scale(0.96)),
		s.Exit(s.Opacity(0), s.Scale(0.97)),
	)
}

// SharedPillTransition creates a magnetic shared-geometry transition (matchedGeometryEffect)
// for active tab indicators, command palette cursor highlight, and layer pills.
func SharedPillTransition(matchKey any) s.Attr {
	return ui.Animate(&ui.Transition{
		Match:     matchKey,
		Animation: Effective(Snappy),
	})
}

// LiquidSplitTransition morphs a drag-to-split preview rectangle continuously across
// drop zones within a pane.
func LiquidSplitTransition(matchKey any) s.Attr {
	if ReducedMotionEnabled() {
		return reducedFadeAttr(80*time.Millisecond, MicroFade)
	}
	return s.Of(
		ui.Animate(&ui.Transition{
			Match:        matchKey,
			Animation:    Fluid,
			Opacity:      true,
			Pose:         true,
			ExitDuration: 100 * time.Millisecond,
			ExitEase:     ui.EaseOut,
		}),
		s.Enter(s.Opacity(0), s.Scale(0.96)),
		s.Exit(s.Opacity(0), s.Scale(0.98)),
	)
}

// HeroFlyTransition flies a thumbnail smoothly into its enlarged lightbox modal
// and back into its slot on close.
func HeroFlyTransition(matchKey any) s.Attr {
	return ui.Animate(&ui.Transition{
		Match:        matchKey,
		Fly:          true,
		ScaleContent: true,
		Animation:    Effective(Hero),
	})
}

// LiquidSurfaceTransition drives fluid Oklab spring interpolation across surface
// colors, borders, shadow, opacity, and pose for Liquid Glass interactive surfaces.
func LiquidSurfaceTransition() s.Attr {
	if ReducedMotionEnabled() {
		return ui.Animate(&ui.Transition{
			Colors:    true,
			Shadow:    true,
			Opacity:   true,
			Animation: Effective(MicroFade),
		})
	}
	return ui.Animate(&ui.Transition{
		Colors:    true,
		Shadow:    true,
		Opacity:   true,
		Pose:      true,
		Animation: PopSpring(5, 16),
	})
}

// LiquidCapsuleTransition drives Apple Liquid Glass shared-element capsule morphing
// across position, size, colors, and corner radius for a shared matchKey.
func LiquidCapsuleTransition(matchKey string) s.Attr {
	return ui.Animate(&ui.Transition{
		Match:     matchKey,
		Position:  true,
		Size:      true,
		Colors:    true,
		Radius:    true,
		Animation: Effective(PopSpring(5, 16)),
	})
}

// LiquidLens drives a mercury-like shared-element morphing active lens across
// tabs, mode switches, rail icons, and segmented toggles.
func LiquidLens(matchKey string) s.Attr {
	return ui.Animate(&ui.Transition{
		Match:     matchKey,
		Position:  true,
		Size:      true,
		Colors:    true,
		Radius:    true,
		Animation: Effective(PopSpring(4.5, 15)),
	})
}

// LiquidDrawerTransition gives drawers and side sheets a non-empty first-frame
// glass materialization entrance (Scale 0.965 -> 1.0, Opacity 0.42 -> 1.0, Y 6 -> 0)
// and swift exit fade.
func LiquidDrawerTransition() s.Attr {
	if ReducedMotionEnabled() {
		return reducedFadeAttr(100*time.Millisecond, MicroFade)
	}
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation:    PopSpring(3.5, 15),
			Opacity:      true,
			Pose:         true,
			ExitDuration: 120 * time.Millisecond,
			ExitEase:     ui.EaseOut,
		}),
		s.Enter(s.Opacity(0.42), s.Scale(0.965), s.Y(6)),
		s.Exit(s.Opacity(0), s.Scale(0.97), s.Y(4)),
	)
}

// LiquidDialogTransition gives modal dialogs and floating command surfaces a
// non-empty first-frame glass materialization entrance (Scale 0.965 -> 1.0,
// Opacity 0.42 -> 1.0, Y 6 -> 0) and smooth exit fade.
func LiquidDialogTransition() s.Attr {
	if ReducedMotionEnabled() {
		return reducedFadeAttr(90*time.Millisecond, MicroFade)
	}
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation:    PopSpring(4, 16),
			Opacity:      true,
			Pose:         true,
			ExitDuration: 110 * time.Millisecond,
			ExitEase:     ui.EaseOut,
		}),
		s.Enter(s.Opacity(0.42), s.Scale(0.965), s.Y(6)),
		s.Exit(s.Opacity(0), s.Scale(0.97), s.Y(4)),
	)
}

// LiquidPanelTransition drives fluid spring enter/exit transitions combining
// scale, opacity, and height collapse for expandable Liquid Glass panels.
func LiquidPanelTransition() s.Attr {
	if ReducedMotionEnabled() {
		return reducedFadeAttr(90*time.Millisecond, MicroFade)
	}
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation:    PopSpring(3, 15),
			Opacity:      true,
			Pose:         true,
			Height:       true,
			ExitDuration: 120 * time.Millisecond,
			ExitEase:     ui.EaseOut,
		}),
		s.Enter(s.Collapse(true), s.Opacity(0), s.Scale(0.97), s.Y(4)),
		s.Exit(s.Collapse(true), s.Opacity(0), s.Scale(0.98), s.Y(2)),
	)
}

// MobilePagePushTransition pushes full-screen mobile overlay views in from the
// trailing edge with PagePush spring and exits swiftly in 200ms.
func MobilePagePushTransition() s.Attr {
	if ReducedMotionEnabled() {
		return reducedFadeAttr(120*time.Millisecond, Effect)
	}
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation:    PagePush,
			Pose:         true,
			ExitDuration: 200 * time.Millisecond,
			ExitEase:     ui.EaseOut,
		}),
		s.Enter(s.TranslatePercent(100, 0)),
		s.Exit(s.TranslatePercent(100, 0)),
	)
}

// MobileOverlayFadeTransition drives pure scrim/backdrop opacity without spatial overshoot.
func MobileOverlayFadeTransition() s.Attr {
	return reducedFadeAttr(150*time.Millisecond, Effect)
}

// MobileTabOverviewTransition scales the mobile tab switcher cleanly into view.
func MobileTabOverviewTransition() s.Attr {
	if ReducedMotionEnabled() {
		return reducedFadeAttr(120*time.Millisecond, Effect)
	}
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation:    Sheet,
			Opacity:      true,
			Pose:         true,
			ExitDuration: 180 * time.Millisecond,
			ExitEase:     ui.EaseOut,
		}),
		s.Enter(s.Opacity(0), s.Scale(0.94)),
		s.Exit(s.Opacity(0), s.Scale(0.96)),
	)
}

// MobileInlineAccordionTransition collapses/expands inline mobile footnotes cleanly.
func MobileInlineAccordionTransition() s.Attr {
	if ReducedMotionEnabled() {
		return reducedFadeAttr(100*time.Millisecond, MicroFade)
	}
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation:    Inline,
			Opacity:      true,
			Pose:         true,
			ExitDuration: 170 * time.Millisecond,
			ExitEase:     ui.EaseOut,
		}),
		s.Enter(s.Collapse(true), s.Opacity(0), s.Y(-4)),
		s.Exit(s.Collapse(true), s.Opacity(0), s.Y(-4)),
	)
}

// MobileComposerCardTransition lifts keyboard-docked mobile floating composers cleanly.
func MobileComposerCardTransition() s.Attr {
	if ReducedMotionEnabled() {
		return reducedFadeAttr(100*time.Millisecond, MicroFade)
	}
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation:    Inline,
			Opacity:      true,
			Pose:         true,
			ExitDuration: 160 * time.Millisecond,
			ExitEase:     ui.EaseOut,
		}),
		s.Enter(s.Opacity(0), s.Y(14), s.Scale(0.97)),
		s.Exit(s.Opacity(0), s.Y(10), s.Scale(0.98)),
	)
}

// MobileDockCrossfadeTransition crossfades between Navigation Dock and Keyboard Edit Toolbar.
func MobileDockCrossfadeTransition() s.Attr {
	if ReducedMotionEnabled() {
		return reducedFadeAttr(100*time.Millisecond, MicroFade)
	}
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation:    Inline,
			Opacity:      true,
			Pose:         true,
			ExitDuration: 140 * time.Millisecond,
			ExitEase:     ui.EaseOut,
		}),
		s.Enter(s.Opacity(0), s.Y(8)),
		s.Exit(s.Opacity(0), s.Y(6)),
	)
}

// NumericRoll returns a mechanical digit-rolling ContentTransition where unchanged
// digits stay rock-solid while changed digits roll vertically.
func NumericRoll() ui.ContentTransition {
	return ui.ContentTransition{
		Numeric:   true,
		Animation: Effective(Fluid),
	}
}

// IconMorph smoothly shrinks an outgoing icon/label while growing the replacement in.
func IconMorph() ui.ContentTransition {
	return ui.ContentTransition{
		Animation: Effective(Snappy),
	}
}

// TextMorph smoothly morphs common characters between old and new text.
func TextMorph() ui.ContentTransition {
	return ui.ContentTransition{
		Morph:     true,
		Animation: Effective(Snappy),
	}
}

// TactilePress applies a subtle physical :active 0.97 press scale to interactive controls.
func TactilePress() s.Attr {
	if ReducedMotionEnabled() {
		return s.Of()
	}
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation: Micro,
			Pose:      true,
		}),
		s.Pressed(s.Scale(0.97)),
	)
}

// TactileRowPress applies a subtle 0.992 :active press scale and Micro color transition
// calibrated for wide list rows and cards without excessive horizontal shrinkage.
func TactileRowPress() s.Attr {
	if ReducedMotionEnabled() {
		return ui.Animate(&ui.Transition{
			Animation: Effective(Micro),
			Colors:    true,
		})
	}
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation: Micro,
			Pose:      true,
			Colors:    true,
		}),
		s.Pressed(s.Scale(0.992)),
	)
}

// SheetBackdropDepth scales the underlying canvas subtly to SheetBackdropScale (0.94)
// while a bottom sheet is open, creating layered spatial depth.
func SheetBackdropDepth[V s.BoolValue](open V) s.Attr {
	if ReducedMotionEnabled() {
		return s.Of()
	}
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation: SheetBackdrop,
			Pose:      true,
		}),
		s.When(open, s.Scale(SheetBackdropScale)),
	)
}

// ParentParallaxRecede implements directional motion for push-style child views:
// when childOpen is true, the parent canvas shifts left by 48px and dims to 0.86 opacity.
func ParentParallaxRecede[V s.BoolValue](childOpen V) s.Attr {
	if ReducedMotionEnabled() {
		return s.Of(
			ui.Animate(&ui.Transition{
				Animation: Effect,
				Opacity:   true,
			}),
			s.When(childOpen, s.Opacity(0.86)),
		)
	}
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation: PagePush,
			Pose:      true,
			Opacity:   true,
		}),
		s.When(childOpen, s.X(-48), s.Opacity(0.86)),
	)
}

// NewNudge creates a zero-resting Animated value for horizontal validation shake feedback.
func NewNudge() *ui.Animated {
	return ui.NewAnimated(0, ui.Animation{
		Spring: ui.SpringOptions{
			Mass:      1,
			Stiffness: 580,
			Damping:   16,
		},
	})
}

// TriggerNudge imparts a horizontal velocity-injected spring shake (~±5px settling in ~200ms)
// onto a without timers or goroutines.
func TriggerNudge(a *ui.Animated) {
	if a == nil || ReducedMotionEnabled() {
		return
	}
	if cur := a.Peek(); cur > -0.002 && cur < 0.002 {
		a.Jump(0.002)
	}
	a.Animate(0, ui.Animation{
		Spring: ui.SpringOptions{
			Mass:      1,
			Stiffness: 580,
			Damping:   16,
			Velocity:  240,
		},
	})
}

// NudgePose binds a horizontal nudge Animated value to an element via LivePose.
func NudgePose(a *ui.Animated) s.Attr {
	if a == nil {
		return s.Of()
	}
	return ui.LivePose(ui.AnimatedPose{X: a})
}

func applyEdgeFade(el ui.Element, angle, feather float32, startFade, endFade bool) ui.Element {
	if !startFade && !endFade {
		return el.Mask()
	}
	solid := tokens.LightTokens().MaskSolid
	stops := make([]ui.GradientStop, 0, 4)
	if startFade {
		stops = append(stops,
			ui.GradientStop{Color: s.Transparent, At: 0},
			ui.GradientStop{Color: solid, At: feather},
		)
	} else {
		stops = append(stops, ui.GradientStop{Color: solid, At: 0})
	}
	if endFade {
		stops = append(stops,
			ui.GradientStop{Color: solid, At: 1 - feather},
			ui.GradientStop{Color: s.Transparent, At: 1},
		)
	} else {
		stops = append(stops, ui.GradientStop{Color: solid, At: 1})
	}
	return el.Mask(ui.Mask{
		Image: ui.LinearGradient{
			Angle: angle,
			Stops: stops,
		},
	})
}

// EdgeFadeX applies horizontal alpha mask feathering (8% on enabled edges)
// for scrollable strips, tab bars, and horizontal ribbons.
func EdgeFadeX(el ui.Element, leftFade, rightFade bool) ui.Element {
	return applyEdgeFade(el, 90, 0.08, leftFade, rightFade)
}

// EdgeFadeY applies vertical alpha mask feathering (6% on enabled edges)
// for scrollable lists and drawers.
func EdgeFadeY(el ui.Element, topFade, bottomFade bool) ui.Element {
	return applyEdgeFade(el, 180, 0.06, topFade, bottomFade)
}

// EdgeFadeYWith applies vertical alpha mask feathering with a custom feather
// fraction (e.g. 0.13 above a floating mobile capsule dock).
func EdgeFadeYWith(el ui.Element, topFade, bottomFade bool, feather float32) ui.Element {
	return applyEdgeFade(el, 180, feather, topFade, bottomFade)
}
