package motion

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestMotionTokensOklabAndTiers(t *testing.T) {
	all := []struct {
		name string
		anim ui.Animation
	}{
		{"Instant", Instant},
		{"Micro", Micro},
		{"MicroFade", MicroFade},
		{"Snappy", Snappy},
		{"Fluid", Fluid},
		{"Hero", Hero},
		{"TouchPress", TouchPress},
		{"Effect", Effect},
		{"Inline", Inline},
		{"Drawer", Drawer},
		{"PagePush", PagePush},
		{"Sheet", Sheet},
		{"QuickPalette", QuickPalette},
		{"Popover", Popover},
		{"Modal", Modal},
		{"Lightbox", Lightbox},
		{"SheetBackdrop", SheetBackdrop},
	}
	for _, item := range all {
		if !item.anim.Oklab {
			t.Errorf("%s should enable Oklab color mixing", item.name)
		}
	}
	if !MicroFade.NonMotion || !Effect.NonMotion {
		t.Error("MicroFade and Effect must set NonMotion=true")
	}
	if Snappy.Spring.Duration <= 0 || Fluid.Spring.Duration <= 0 || Hero.Spring.Duration <= 0 ||
		Drawer.Spring.Duration <= 0 || Sheet.Spring.Duration <= 0 {
		t.Error("spring motion tokens must configure positive spring durations")
	}
}

func TestReduceMotionHelpers(t *testing.T) {
	defer SetReduceMotion(false)

	SetReduceMotion(false)
	if ReducedMotionEnabled() {
		t.Fatal("expected ReducedMotionEnabled() == false")
	}
	if got := Effective(Snappy); got.Duration != Snappy.Duration || got.Spring != Snappy.Spring {
		t.Fatalf("Effective(Snappy) altered when reduce=false: %+v", got)
	}

	SetReduceMotion(true)
	if !ReducedMotionEnabled() {
		t.Fatal("expected ReducedMotionEnabled() == true")
	}
	snap := Effective(Snappy)
	if snap.Duration != 1*time.Millisecond || !snap.Oklab || snap.Spring != (ui.SpringOptions{}) {
		t.Fatalf("Effective(Snappy) under ReduceMotion = %+v", snap)
	}
	fade := Effective(MicroFade)
	if fade.Duration != MicroFade.Duration || !fade.NonMotion {
		t.Fatalf("NonMotion token should preserve duration under ReduceMotion: %+v", fade)
	}
}

func TestTransitionPresetsInTester(t *testing.T) {
	defer SetReduceMotion(false)

	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(400), s.Height(400)).Children(func() {
			ui.ButtonBase().Label("press").Style(
				TactilePress(),
				s.Width(80), s.Height(32),
				s.Background(s.Hex("#ffffff")),
			)
			ui.Show(open, func() {
				ui.Box().Label("accordion").Style(AccordionTransition(), s.Width(200), s.Height(40))
				ui.Box().Label("popover").Style(AnchoredPopoverTransition(), s.Width(120), s.Height(40))
				ui.Box().Label("modal").Style(ModalDialogTransition(), s.Width(200), s.Height(120))
				ui.Box().Label("palette").Style(QuickPaletteTransition(), s.Width(200), s.Height(40))
				ui.Box().Label("floating").Style(FloatingBarTransition(), s.Width(200), s.Height(32))
				ui.Box().Label("dialog").Style(DialogSurfaceTransition(), s.Width(200), s.Height(80))
				ui.Box().Label("lightbox").Style(LightboxTransition(), s.Width(200), s.Height(100))
				ui.Box().Label("contact").Style(ContactSheetCardTransition(), s.Width(80), s.Height(80))
				ui.Box().Label("push").Style(MobilePagePushTransition(), s.Width(200), s.Height(200))
				ui.Box().Label("fade").Style(MobileOverlayFadeTransition(), s.Width(200), s.Height(200))
				ui.Box().Label("tab").Style(MobileTabOverviewTransition(), s.Width(200), s.Height(200))
				ui.Box().Label("inline").Style(MobileInlineAccordionTransition(), s.Width(200), s.Height(40))
				ui.Box().Label("composer").Style(MobileComposerCardTransition(), s.Width(200), s.Height(60))
				ui.Box().Label("dock").Style(MobileDockCrossfadeTransition(), s.Width(200), s.Height(40))
				ui.Box().Label("pill").Style(SharedPillTransition("tab-pill"), s.Width(60), s.Height(24))
				ui.Box().Label("split").Style(LiquidSplitTransition("split-zone"), s.Width(60), s.Height(60))
				ui.Box().Label("hero").Style(HeroFlyTransition("hero-img"), s.Width(60), s.Height(60))
				ui.Box().Label("liq-surface").Style(LiquidSurfaceTransition(), s.Width(80), s.Height(32))
				ui.Box().Label("liq-capsule").Style(LiquidCapsuleTransition("liq-cap"), s.Width(60), s.Height(24))
				ui.Box().Label("liq-lens").Style(LiquidLens("mode-lens"), s.Width(60), s.Height(24))
				ui.Box().Label("liq-drawer").Style(LiquidDrawerTransition(), s.Width(160), s.Height(120))
				ui.Box().Label("liq-dialog").Style(LiquidDialogTransition(), s.Width(180), s.Height(120))
				ui.Box().Label("liq-panel").Style(LiquidPanelTransition(), s.Width(120), s.Height(48))
			})
			ui.Box().Label("backdrop").Style(SheetBackdropDepth(open), s.Width(200), s.Height(200))
			ui.Box().Label("parent").Style(ParentParallaxRecede(open), s.Width(200), s.Height(200))
			EdgeFadeX(ui.Row().Label("fadex").Style(s.Width(100), s.Height(20)), true, true)
			EdgeFadeY(ui.Column().Label("fadey").Style(s.Width(100), s.Height(40)), true, false)
			ui.Text("123").ContentTransition(NumericRoll())
			ui.Text("abc").ContentTransition(TextMorph())
		})
	}, 400, 400)

	open.Set(true)
	tt.Frame()
	if _, ok := tt.Find("accordion"); !ok {
		t.Fatal("accordion not shown after open.Set(true)")
	}
	if !tt.Animating() {
		t.Fatal("expected active transition animations after Show")
	}
	tt.Advance(1500 * time.Millisecond)
	if tt.Animating() {
		t.Fatal("animations should settle after 1500ms")
	}

	// Test ReduceMotion branch
	SetReduceMotion(true)
	open.Set(false)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if _, ok := tt.Find("accordion"); ok {
		t.Fatal("accordion should be gone after exit")
	}
}

func TestNudgeAnimation(t *testing.T) {
	defer SetReduceMotion(false)

	var nudge *ui.Animated
	tt := ui.NewTester(func() {
		nudge = NewNudge()
		ui.Box().Label("input").Style(NudgePose(nudge), s.Width(100), s.Height(32))
	}, 200, 100)

	TriggerNudge(nudge)
	tt.Advance(16 * time.Millisecond)
	if nudge.Peek() == 0 {
		t.Fatal("expected nudge to displace horizontally after TriggerNudge")
	}
	tt.Advance(2 * time.Second)
	if !nudge.Settled() {
		t.Fatal("expected nudge to settle back to 0")
	}
}
