package tokens

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func resetDefaults() {
	SetActiveLook(PresetPaper, true)
	SetActiveDensity(DensityDefault)
	SetTextScale(0)
	SetSystemTextScale(1.0)
}

func TestRequiredTokensSet(t *testing.T) {
	defer resetDefaults()

	for _, preset := range []Preset{PresetPaper, PresetZinc, PresetWarm} {
		for _, dark := range []bool{false, true} {
			tok := TokensFor(preset, dark, true)
			checks := []struct {
				name string
				col  s.Color
			}{
				{"Canvas", tok.Canvas},
				{"Surface", tok.Surface},
				{"Elevated", tok.Elevated},
				{"RecessedWell", tok.RecessedWell},
				{"Text", tok.Text},
				{"TextMuted", tok.TextMuted},
				{"Border", tok.Border},
				{"BorderSubtle", tok.BorderSubtle},
				{"BorderStrong", tok.BorderStrong},
				{"Accent", tok.Accent},
				{"AccentHover", tok.AccentHover},
				{"AccentSoftBg", tok.AccentSoftBg},
				{"AccentText", tok.AccentText},
				{"Success", tok.Success},
				{"Warning", tok.Warning},
				{"Danger", tok.Danger},
				{"Scrim", tok.Scrim},
				{"TableStripe", tok.TableStripe},
			}
			for _, c := range checks {
				if !c.col.IsSet() {
					t.Errorf("preset=%s dark=%t: token %s is not set", preset, dark, c.name)
				}
			}
		}
	}
}

func TestLightDarkTokensAndThemes(t *testing.T) {
	defer resetDefaults()

	lt := LightTokens()
	dt := DarkTokens()
	if lt.Dark || !dt.Dark {
		t.Fatalf("LightTokens.Dark=%t, DarkTokens.Dark=%t", lt.Dark, dt.Dark)
	}
	if lt.Canvas == dt.Canvas {
		t.Fatalf("light and dark Canvas should differ: %+v", lt.Canvas)
	}

	lTheme := LightTheme()
	dTheme := DarkTheme()
	if lTheme.Dark || !dTheme.Dark {
		t.Fatalf("LightTheme.Dark=%t, DarkTheme.Dark=%t", lTheme.Dark, dTheme.Dark)
	}
	if got := GetTokens(nil); got.Dark {
		t.Fatal("GetTokens(nil) should return light tokens")
	}
	if got := GetTokens(lTheme); got.Dark {
		t.Fatal("GetTokens(LightTheme()) should return light tokens")
	}
	if got := GetTokens(dTheme); !got.Dark {
		t.Fatal("GetTokens(DarkTheme()) should return dark tokens")
	}
}

func TestStrict4pxGridAndDensity(t *testing.T) {
	defer resetDefaults()

	for _, density := range []Density{DensityCompact, DensityDefault, DensityComfortable} {
		for _, scale := range []float32{0.85, 1.0, 1.25, 1.5} {
			tok := TokensForConfig(PresetPaper, density, false, true, scale)
			gridVals := []struct {
				name string
				val  int
			}{
				{"Spacing4", tok.Spacing4},
				{"Spacing8", tok.Spacing8},
				{"Spacing12", tok.Spacing12},
				{"Spacing16", tok.Spacing16},
				{"Spacing20", tok.Spacing20},
				{"Spacing24", tok.Spacing24},
				{"Spacing32", tok.Spacing32},
				{"Spacing48", tok.Spacing48},
				{"IconBoxSize", tok.IconBoxSize},
				{"ButtonHeight", tok.ButtonHeight},
				{"InputHeight", tok.InputHeight},
				{"RowHeight", tok.RowHeight},
			}
			for _, g := range gridVals {
				if g.val <= 0 || g.val%4 != 0 {
					t.Errorf("density=%s scale=%g: %s=%d is not aligned to 4px", density, scale, g.name, g.val)
				}
			}

			if tok.Space(0) != 0 || tok.Space(-2) != 0 {
				t.Errorf("Space(<=0) should be 0, got %g", tok.Space(0))
			}
			for _, n := range []float32{0.5, 1, 1.5, 2, 3, 4, 5, 6, 8, 12} {
				sp := tok.Space(n)
				if sp < 4 || int(sp)%4 != 0 {
					t.Errorf("density=%s scale=%g: Space(%g)=%g is not aligned to 4px", density, scale, n, sp)
				}
			}

			// Icons remain even across scales.
			for _, ic := range []int{tok.IconSm, tok.IconMd, tok.IconLg} {
				if ic <= 0 || ic%2 != 0 {
					t.Errorf("density=%s scale=%g: icon size %d is not even", density, scale, ic)
				}
			}
		}
	}

	def := TokensForConfig(PresetPaper, DensityDefault, false, true, 1.0)
	if def.Spacing4 != 4 || def.Spacing8 != 8 || def.Spacing12 != 12 || def.Spacing16 != 16 ||
		def.Spacing20 != 20 || def.Spacing24 != 24 || def.Spacing32 != 32 || def.Spacing48 != 48 {
		t.Fatalf("unexpected default spacings: %+v", def)
	}
	if def.ControlRadius != 6 || def.PanelRadius != 12 || def.DialogRadius != 14 || def.PillRadius != 999 {
		t.Fatalf("unexpected radii: control=%d panel=%d dialog=%d pill=%d",
			def.ControlRadius, def.PanelRadius, def.DialogRadius, def.PillRadius)
	}
	if def.TextPage != 26 || def.TextSection != 18 || def.TextBody != 15 || def.TextData != 14 || def.TextMeta != 13 {
		t.Fatalf("unexpected typography scale: page=%d section=%d body=%d data=%d meta=%d",
			def.TextPage, def.TextSection, def.TextBody, def.TextData, def.TextMeta)
	}
	if def.IconSm != 16 || def.IconMd != 18 || def.IconLg != 20 || def.IconBoxSize != 24 {
		t.Fatalf("unexpected icon sizes: sm=%d md=%d lg=%d box=%d",
			def.IconSm, def.IconMd, def.IconLg, def.IconBoxSize)
	}
}

func TestConcentricRadius(t *testing.T) {
	if got := ConcentricRadius(0, 4); got != 0 {
		t.Fatalf("outer=0: got %g, want 0", got)
	}
	if got := ConcentricRadius(12, 4); got != 8 {
		t.Fatalf("outer=12, pad=4: got %g, want 8", got)
	}
	if got := ConcentricRadius(6, 5); got != 2 {
		t.Fatalf("min concentric radius: got %g, want 2", got)
	}
	tok := LightTokens()
	if tok.InnerControlRadius(2) != 4 || tok.InnerPanelRadius(4) != 8 || tok.InnerDialogRadius(4) != 10 {
		t.Fatal("unexpected Inner*Radius helpers")
	}
}

func TestCategoricalPaletteAndRamp(t *testing.T) {
	light := CategoricalPalette(false)
	dark := CategoricalPalette(true)
	if len(light) != 8 || len(dark) != 8 {
		t.Fatalf("expected 8 categorical colors, got light=%d dark=%d", len(light), len(dark))
	}
	c1 := CategoricalColor("replicate-A", false)
	c2 := CategoricalColor("replicate-A", false)
	if c1 != c2 || !c1.IsSet() {
		t.Fatalf("CategoricalColor not deterministic: %+v vs %+v", c1, c2)
	}
	lo := GradientRampColor(-1, false)
	hi := GradientRampColor(2, false)
	if lo == hi {
		t.Fatal("GradientRampColor endpoints should differ")
	}
}

func TestWindowThemeAndSurfacesInTester(t *testing.T) {
	defer resetDefaults()

	for _, dark := range []bool{false, true} {
		tt := ui.NewTesterWith(func() {
			c := ui.Current()
			Apply(c)
			tok := GetTokens(c.Theme())
			ui.Column().Style(CanvasStyle(tok), s.Width(s.Fill), s.Height(s.Fill), s.Padding(float32(tok.Spacing16)), s.Gap(float32(tok.Spacing8))).Children(func() {
				ui.Box().Label("surface").Style(SurfaceStyle(tok), TopLitBorder(tok, 1), s.Width(120), s.Height(40))
				ui.Box().Label("elevated").Style(ElevatedStyle(tok), s.Width(120), s.Height(40))
				ui.Box().Label("well").Style(RecessedWellStyle(tok), s.Width(120), s.Height(32))
				ApplyChromeGlass(ui.Row().Label("chrome").Style(s.Width(120), s.Height(32)), tok, false)
				ApplyCapsuleGlass(ui.Row().Label("capsule").Style(s.Radius(float32(tok.PillRadius)), s.Width(120), s.Height(32)), tok, true)
				ApplyPanelGlass(ui.Column().Label("panel").Style(s.Width(120), s.Height(32)), tok, 0.5)
				ApplyAccentGlass(ui.ButtonBase().Label("cta").Style(s.Width(80), s.Height(float32(tok.ButtonHeight))), tok, true)
			})
		}, 400, 400, ui.TesterOptions{
			Dark: dark,
			Preferences: ui.Preferences{
				HighContrast: true,
				TextScale:    1.25,
			},
		})
		for _, label := range []string{"surface", "elevated", "well", "chrome", "capsule", "panel", "cta"} {
			if _, ok := tt.Find(label); !ok {
				t.Errorf("dark=%t: element %q not found", dark, label)
			}
		}
		if img := tt.Image(); img == nil {
			t.Fatal("nil rendered image")
		}
	}
}
