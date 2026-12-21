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
	if def.ControlRadius != 6 || def.PanelRadius != 10 || def.DialogRadius != 14 || def.PillRadius != 999 {
		t.Fatalf("unexpected radii: control=%d panel=%d dialog=%d pill=%d",
			def.ControlRadius, def.PanelRadius, def.DialogRadius, def.PillRadius)
	}
	if def.TextPage != 22 || def.TextSection != 15 || def.TextBody != 14 || def.TextProse != 15 || def.TextData != 13 || def.TextMeta != 12 {
		t.Fatalf("unexpected typography scale: page=%d section=%d body=%d prose=%d data=%d meta=%d",
			def.TextPage, def.TextSection, def.TextBody, def.TextProse, def.TextData, def.TextMeta)
	}
	if def.IconSm != 14 || def.IconMd != 16 || def.IconLg != 18 || def.IconBoxSize != 20 {
		t.Fatalf("unexpected icon sizes: sm=%d md=%d lg=%d box=%d",
			def.IconSm, def.IconMd, def.IconLg, def.IconBoxSize)
	}
	if def.ButtonHeight != 28 || def.InputHeight != 28 || def.RowHeight != 28 {
		t.Fatalf("unexpected default control heights: btn=%d inp=%d row=%d",
			def.ButtonHeight, def.InputHeight, def.RowHeight)
	}

	comp := TokensForConfig(PresetPaper, DensityCompact, false, true, 1.0)
	if comp.ButtonHeight != 24 || comp.InputHeight != 24 || comp.RowHeight != 24 {
		t.Fatalf("unexpected compact control heights: btn=%d inp=%d row=%d",
			comp.ButtonHeight, comp.InputHeight, comp.RowHeight)
	}
	comf := TokensForConfig(PresetPaper, DensityComfortable, false, true, 1.0)
	if comf.ButtonHeight != 32 || comf.InputHeight != 32 || comf.RowHeight != 36 {
		t.Fatalf("unexpected comfortable control heights: btn=%d inp=%d row=%d",
			comf.ButtonHeight, comf.InputHeight, comf.RowHeight)
	}

	// Verify MyGo Theme base FontSize (13px TextData) and density-scaled Spacing (3/4/5).
	for _, tc := range []struct {
		density Density
		wantSp  float32
	}{
		{DensityCompact, 3},
		{DensityDefault, 4},
		{DensityComfortable, 5},
	} {
		tok := TokensForConfig(PresetPaper, tc.density, false, true, 1.0)
		th := applyTokensToTheme(tok)
		if th.FontSize != float32(tok.TextData) {
			t.Errorf("density=%s: Theme.FontSize=%g, want %g", tc.density, th.FontSize, float32(tok.TextData))
		}
		if th.Spacing != tc.wantSp {
			t.Errorf("density=%s: Theme.Spacing=%g, want %g", tc.density, th.Spacing, tc.wantSp)
		}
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
	if tok.InnerControlRadius(2) != 4 || tok.InnerPanelRadius(4) != 6 || tok.InnerDialogRadius(4) != 10 {
		t.Fatalf("unexpected Inner*Radius helpers: control=%g panel=%g dialog=%g",
			tok.InnerControlRadius(2), tok.InnerPanelRadius(4), tok.InnerDialogRadius(4))
	}
}

func TestPresetPaperV2Palette(t *testing.T) {
	defer resetDefaults()

	light := TokensForConfig(PresetPaper, DensityDefault, false, true, 1.0)
	lightChecks := []struct {
		name string
		got  s.Color
		want s.Color
	}{
		{"RailBackground", light.RailBackground, s.Hex("#ECEFF4")},
		{"SidebarBackground", light.SidebarBackground, s.Hex("#F2F4F8")},
		{"Canvas", light.Canvas, s.Hex("#F7F8FB")},
		{"Surface", light.Surface, s.Hex("#FFFFFF")},
		{"Elevated", light.Elevated, s.Hex("#F0F3F8")},
		{"RecessedWell", light.RecessedWell, s.Hex("#E7ECF3")},
		{"SelectedRow", light.SelectedRow, s.Hex("#E4EBF5")},
		{"Text", light.Text, s.Hex("#11141B")},
		{"TextMuted", light.TextMuted, s.Hex("#636B7A")},
		{"Accent", light.Accent, s.Hex("#141821")},
		{"AccentHover", light.AccentHover, s.Hex("#252B3B")},
		{"AccentText", light.AccentText, s.Hex("#FFFFFF")},
		{"Border", light.Border, s.RGBA(15, 23, 42, 0.065)},
		{"Fill1", light.Fill1, s.RGBA(24, 26, 44, 0.03)},
		{"Fill2", light.Fill2, s.RGBA(24, 26, 44, 0.06)},
		{"Fill3", light.Fill3, s.RGBA(24, 26, 44, 0.10)},
		{"Fill4", light.Fill4, s.RGBA(24, 26, 44, 0.15)},
		{"Line1", light.Line1, s.RGBA(24, 26, 44, 0.06)},
		{"Line2", light.Line2, s.RGBA(24, 26, 44, 0.09)},
		{"Line3", light.Line3, s.RGBA(24, 26, 44, 0.14)},
		{"Line4", light.Line4, s.RGBA(24, 26, 44, 0.22)},
		{"BorderSubtle", light.BorderSubtle, s.RGBA(15, 23, 42, 0.04)},
		{"BorderStrong", light.BorderStrong, s.RGBA(15, 23, 42, 0.14)},
		{"HairlineDivider", light.HairlineDivider, s.RGBA(15, 23, 42, 0.05)},
		{"ShadowAmbient", light.ShadowAmbient, s.RGBA(15, 23, 42, 0.045)},
		{"ShadowColor", light.ShadowColor, s.RGBA(15, 23, 42, 0.10)},
		{"Success", light.Success, s.Hex("#0F8A5F")},
		{"Warning", light.Warning, s.Hex("#B45309")},
		{"Danger", light.Danger, s.Hex("#DC2626")},
		{"InfoText", light.InfoText, s.Hex("#2563EB")},
		{"InfoBg", light.InfoBg, s.RGBA(37, 99, 235, 0.085)},
	}
	for _, c := range lightChecks {
		if c.got != c.want {
			t.Errorf("PresetPaper light %s = %+v, want %+v", c.name, c.got, c.want)
		}
	}

	dark := TokensForConfig(PresetPaper, DensityDefault, true, true, 1.0)
	darkChecks := []struct {
		name string
		got  s.Color
		want s.Color
	}{
		{"RailBackground", dark.RailBackground, s.Hex("#090B10")},
		{"SidebarBackground", dark.SidebarBackground, s.Hex("#0D1017")},
		{"Canvas", dark.Canvas, s.Hex("#0F131B")},
		{"Surface", dark.Surface, s.Hex("#151B26")},
		{"Elevated", dark.Elevated, s.Hex("#1C2332")},
		{"RecessedWell", dark.RecessedWell, s.Hex("#0B0E14")},
		{"SelectedRow", dark.SelectedRow, s.Hex("#222C3F")},
		{"Text", dark.Text, s.Hex("#F3F6FB")},
		{"TextMuted", dark.TextMuted, s.Hex("#8E9AB0")},
		{"Accent", dark.Accent, s.Hex("#F1F4F9")},
		{"AccentHover", dark.AccentHover, s.Hex("#FFFFFF")},
		{"AccentText", dark.AccentText, s.Hex("#10131A")},
		{"Border", dark.Border, s.RGBA(255, 255, 255, 0.075)},
		{"Fill1", dark.Fill1, s.RGBA(255, 255, 255, 0.03)},
		{"Fill2", dark.Fill2, s.RGBA(255, 255, 255, 0.06)},
		{"Fill3", dark.Fill3, s.RGBA(255, 255, 255, 0.10)},
		{"Fill4", dark.Fill4, s.RGBA(255, 255, 255, 0.15)},
		{"Line1", dark.Line1, s.RGBA(255, 255, 255, 0.07)},
		{"Line2", dark.Line2, s.RGBA(255, 255, 255, 0.10)},
		{"Line3", dark.Line3, s.RGBA(255, 255, 255, 0.15)},
		{"Line4", dark.Line4, s.RGBA(255, 255, 255, 0.24)},
		{"BorderSubtle", dark.BorderSubtle, s.RGBA(255, 255, 255, 0.045)},
		{"BorderStrong", dark.BorderStrong, s.RGBA(255, 255, 255, 0.14)},
		{"HairlineDivider", dark.HairlineDivider, s.RGBA(255, 255, 255, 0.055)},
		{"SpecularRimTop", dark.SpecularRimTop, s.RGBA(255, 255, 255, 0.13)},
		{"ShadowAmbient", dark.ShadowAmbient, s.RGBA(0, 0, 0, 0.38)},
		{"ShadowColor", dark.ShadowColor, s.RGBA(0, 0, 0, 0.56)},
		{"InfoText", dark.InfoText, s.Hex("#60A5FA")},
		{"InfoBg", dark.InfoBg, s.RGBA(96, 165, 250, 0.13)},
	}
	for _, c := range darkChecks {
		if c.got != c.want {
			t.Errorf("PresetPaper dark %s = %+v, want %+v", c.name, c.got, c.want)
		}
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
	mid := GradientRampColor(0.5, false)
	if lo == hi {
		t.Fatal("GradientRampColor endpoints should differ")
	}
	if wantMid := s.Hex("#dbeafe").MixOklab(s.Hex("#1d4ed8"), 0.5); mid != wantMid {
		t.Fatalf("GradientRampColor(0.5, false) = %+v, want Oklab midpoint %+v", mid, wantMid)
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
				ApplyCeramicSheet(ui.Column().Label("ceramic").Style(s.Width(120), s.Height(40)), tok)
				ApplyFluidFloatingBar(ui.Row().Label("fluidbar").Style(s.Width(140), s.Height(36)), tok, true)
				ApplyCapsuleGlass(ui.Row().Label("capsule").Style(s.Radius(float32(tok.PillRadius)), s.Width(120), s.Height(32)), tok, true)
				ApplyLiquidGroup(ui.Row().Label("liqgroup").Style(s.Radius(float32(tok.PillRadius)), s.Width(120), s.Height(32)), tok)
				grp := NewLiquidGroup(tok)
				grp.Label("glassgroup").Style(s.Gap(6)).Children(func() {
					grp.Pane(ui.Box().Label("pane1").Style(s.Width(48), s.Height(28)))
					grp.Pane(ui.Box().Label("pane2").Style(s.Width(48), s.Height(28)))
				})
				ApplyScrollEdgeGlass(ui.Box().Label("scrolledge").Style(s.Width(120), s.Height(24)), tok, ScrollEdgeTopSoft)
				ApplyScrollEdgeGlass(ui.Box().Label("scrolledge-fallback").Style(s.Width(120), s.Height(24)), TokensForConfig(PresetPaper, DensityDefault, dark, false, 1), ScrollEdgeBottomSoft)
				ApplyLiquidCard(ui.Box().Label("liqcard").Style(s.Width(120), s.Height(36)), tok)
				ApplyPanelGlass(ui.Column().Label("panel").Style(s.Width(120), s.Height(32)), tok, 0.5)
				ApplyComposerFrost(ui.Column().Label("composerfrost").Style(s.Width(140), s.Height(40)), tok)
				ApplyAccentGlass(ui.ButtonBase().Label("cta").Style(s.Width(80), s.Height(float32(tok.ButtonHeight))), tok, true)
			})
		}, 400, 600, ui.TesterOptions{
			Dark: dark,
			Preferences: ui.Preferences{
				HighContrast: true,
				TextScale:    1.25,
			},
		})
		for _, label := range []string{"surface", "elevated", "well", "chrome", "ceramic", "fluidbar", "capsule", "liqgroup", "glassgroup", "pane1", "pane2", "scrolledge", "scrolledge-fallback", "liqcard", "panel", "composerfrost", "cta"} {
			if _, ok := tt.Find(label); !ok {
				t.Errorf("dark=%t: element %q not found", dark, label)
			}
		}
		if img := tt.Image(); img == nil {
			t.Fatal("nil rendered image")
		}
	}
}
