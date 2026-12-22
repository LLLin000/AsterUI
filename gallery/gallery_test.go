package gallery

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/tokens"
)

func assertNoUntracked(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if untracked := tt.Untracked(); len(untracked) > 0 {
		t.Fatalf("unexpected untracked signal reads: %v", untracked)
	}
}

func boolPtr(v bool) *bool { return &v }

func TestGalleryAllSectionsLightAndDark(t *testing.T) {
	sections := []struct {
		sec      Section
		wantText string
	}{
		{SectionTokens, "90/10 Monochrome Surfaces & Ink"},
		{SectionCraft, "Elevation Hierarchy, TopLitBorder & RecessedWell"},
		{SectionGeo, "4 Material Presets Matrix"},
		{SectionComponents, "Buttons, IconButtons & Badges"},
		{SectionData, "Virtualized Table"},
		{SectionMobile, "MobileSheet Spec Preview"},
	}

	for _, dark := range []bool{false, true} {
		mode := "light"
		if dark {
			mode = "dark"
		}
		for _, sc := range sections {
			sc := sc
			t.Run(mode+"/"+string(sc.sec), func(t *testing.T) {
				tt := ui.NewTesterWith(func() {
					App(Options{Section: sc.sec, Dark: boolPtr(dark)})
				}, 1360, 900, ui.TesterOptions{Dark: dark})
				tt.Advance(250 * time.Millisecond)

				assertNoUntracked(t, tt)
				if !tt.HasText(sc.wantText) {
					t.Fatalf("section %s (%s): missing expected text %q", sc.sec, mode, sc.wantText)
				}
				if tt.Image() == nil {
					t.Fatalf("section %s (%s): nil image", sc.sec, mode)
				}
			})
		}
	}
}

func TestGalleryMobileViewport402x874(t *testing.T) {
	for _, dark := range []bool{false, true} {
		mode := "light"
		if dark {
			mode = "dark"
		}
		t.Run(mode, func(t *testing.T) {
			tt := ui.NewTesterWith(func() {
				App(Options{Section: SectionMobile, Dark: boolPtr(dark)})
			}, 402, 874, ui.TesterOptions{Dark: dark})
			tt.Advance(250 * time.Millisecond)

			assertNoUntracked(t, tt)
			if !tt.HasText("Protocol Settings") || !tt.HasText("Open Mobile Sheet") {
				t.Fatalf("mobile (%s): missing expected MobileNavBar/MobileListGroup text", mode)
			}

			// Trigger live MobileSheet
			if err := tt.Click("Launch Live MobileSheet"); err != nil {
				t.Fatalf("mobile (%s): click Launch Live MobileSheet: %v", mode, err)
			}
			tt.Advance(300 * time.Millisecond)
			assertNoUntracked(t, tt)
			if !tt.HasText("Duplicate Protocol") {
				t.Fatalf("mobile (%s): MobileSheet content not visible", mode)
			}

			if err := tt.Click("Close Sheet"); err != nil {
				t.Fatalf("mobile (%s): click Close Sheet: %v", mode, err)
			}
			tt.Advance(250 * time.Millisecond)
			assertNoUntracked(t, tt)
		})
	}
}

func TestGalleryEnvOverridesAndNavigation(t *testing.T) {
	t.Setenv("ASTERUI_GALLERY_SECTION", "craft")
	t.Setenv("ASTERUI_GALLERY_DARK", "1")

	tt := ui.NewTester(func() {
		App()
	}, 1360, 900)
	tt.Advance(250 * time.Millisecond)
	assertNoUntracked(t, tt)

	if !tt.HasText("Elevation Hierarchy, TopLitBorder & RecessedWell") {
		t.Fatal("expected ASTERUI_GALLERY_SECTION=craft to load craft section")
	}

	// Switch sections via sidebar
	if err := tt.Click("Core Controls"); err != nil {
		t.Fatalf("click Core Controls: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	assertNoUntracked(t, tt)
	if !tt.HasText("Buttons, IconButtons & Badges") {
		t.Fatal("expected Core Controls section after clicking sidebar item")
	}

	// Switch density
	if err := tt.Click("Compact"); err != nil {
		t.Fatalf("click Compact density: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	assertNoUntracked(t, tt)
	if tokens.ActiveDensity() != tokens.DensityCompact {
		t.Fatalf("ActiveDensity() = %q, want %q", tokens.ActiveDensity(), tokens.DensityCompact)
	}

	// Toggle theme back to light
	if err := tt.Click("Toggle Theme"); err != nil {
		t.Fatalf("click Toggle Theme: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	assertNoUntracked(t, tt)

	// Navigate to Data & Overlays and open Dialog + SidePeek
	if err := tt.Click("Data & Overlays"); err != nil {
		t.Fatalf("click Data & Overlays: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	assertNoUntracked(t, tt)
	if !tt.HasText("Virtualized Table") {
		t.Fatal("expected Data & Overlays section")
	}

	if err := tt.Click("Open Dialog"); err != nil {
		t.Fatalf("click Open Dialog: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	assertNoUntracked(t, tt)
	if !tt.HasText("Freeze Experiment Run") {
		t.Fatal("expected Dialog to open")
	}
	if err := tt.Click("Cancel"); err != nil {
		t.Fatalf("click Cancel dialog: %v", err)
	}
	tt.Advance(200 * time.Millisecond)

	if err := tt.Click("Open SidePeek"); err != nil {
		t.Fatalf("click Open SidePeek: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	assertNoUntracked(t, tt)
	if !tt.HasText("Assay SidePeek Inspector") {
		t.Fatal("expected SidePeek drawer to open")
	}
}

func TestGalleryDataSectionNewPresets(t *testing.T) {
	tt := ui.NewTesterWith(func() {
		App(Options{Section: SectionData, Dark: boolPtr(false)})
	}, 1360, 900, ui.TesterOptions{Dark: false})
	tt.Advance(250 * time.Millisecond)
	assertNoUntracked(t, tt)

	if !tt.HasText("90/10 Paper Plot (ui/chart)") {
		t.Fatal("expected ui/chart 90/10 Paper Plot card in Data section")
	}

	// Hover PreviewCard opens after 0.6s delay
	if err := tt.Hover("Hover PreviewCard"); err != nil {
		t.Fatalf("hover Hover PreviewCard: %v", err)
	}
	tt.Advance(650 * time.Millisecond)
	assertNoUntracked(t, tt)
	if !tt.HasText("Protocol P-042") {
		t.Fatal("expected PreviewCard content after hover delay")
	}
	tt.MoveTo(ui.Point{X: 0, Y: 0})
	tt.Advance(350 * time.Millisecond)

	// Command Palette opens, filters, and executes navigation
	if err := tt.Click("Command Palette"); err != nil {
		t.Fatalf("click Command Palette: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	assertNoUntracked(t, tt)
	if !tt.HasText("Go to Motion & Craft") {
		t.Fatal("expected Command Palette items when opened")
	}
	tt.Type("Motion & Craft")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Advance(250 * time.Millisecond)
	assertNoUntracked(t, tt)
	if !tt.HasText("Elevation Hierarchy, TopLitBorder & RecessedWell") {
		t.Fatal("expected Command Palette selection to navigate to Craft section")
	}
}

func TestExportGalleryScreenshots(t *testing.T) {
	outDir := os.Getenv("ASTERUI_EXPORT_SHOTS")
	if outDir == "" {
		t.Skip("ASTERUI_EXPORT_SHOTS not set")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", outDir, err)
	}

	shots := []struct {
		filename string
		w, h     float32
		sec      Section
		dark     bool
	}{
		{"gallery_tokens_light.png", 1360, 900, SectionTokens, false},
		{"gallery_craft_dark.png", 1360, 900, SectionCraft, true},
		{"gallery_geo_light.png", 1360, 900, SectionGeo, false},
		{"gallery_geo_dark.png", 1360, 900, SectionGeo, true},
		{"gallery_components_light.png", 1360, 900, SectionComponents, false},
		{"gallery_data_light.png", 1360, 900, SectionData, false},
		{"gallery_data_dark.png", 1360, 900, SectionData, true},
		{"gallery_mobile_spec.png", 402, 874, SectionMobile, false},
	}

	for _, sh := range shots {
		sh := sh
		t.Run(sh.filename, func(t *testing.T) {
			tt := ui.NewTesterWith(func() {
				App(Options{Section: sh.sec, Dark: boolPtr(sh.dark), Density: tokens.DensityDefault})
			}, sh.w, sh.h, ui.TesterOptions{Dark: sh.dark})
			tt.Advance(300 * time.Millisecond)
			assertNoUntracked(t, tt)

			img := tt.Image()
			if img == nil {
				t.Fatalf("nil rendered image for %s", sh.filename)
			}
			dest := filepath.Join(outDir, sh.filename)
			f, err := os.Create(dest)
			if err != nil {
				t.Fatalf("create %s: %v", dest, err)
			}
			if err := png.Encode(f, img); err != nil {
				_ = f.Close()
				t.Fatalf("encode %s: %v", dest, err)
			}
			if err := f.Close(); err != nil {
				t.Fatalf("close %s: %v", dest, err)
			}
		})
	}
}
