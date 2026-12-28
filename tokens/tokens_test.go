package tokens

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func relLuminance(c s.Color) float64 {
	lin := func(u uint8) float64 {
		v := float64(u) / 255.0
		if v <= 0.03928 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}

func contrastRatio(a, b s.Color) float64 {
	la, lb := relLuminance(a), relLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

func resetDefaults() {
	SetActiveLook(PresetPaper, true)
	SetActiveDensity(DensityDefault)
	SetTextScale(0)
	SetSystemTextScale(1.0)
}

func TestRequiredTokensSet(t *testing.T) {
	defer resetDefaults()

	for _, preset := range []Preset{PresetPaper, PresetWarm, PresetAmber, PresetZinc, PresetDarkroom} {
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
			}
			for _, g := range gridVals {
				if g.val <= 0 || g.val%4 != 0 {
					t.Errorf("density=%s scale=%g: %s=%d is not aligned to 4px", density, scale, g.name, g.val)
				}
			}

			evenControlVals := []struct {
				name string
				val  int
			}{
				{"ButtonHeight", tok.ButtonHeight},
				{"InputHeight", tok.InputHeight},
				{"RowHeight", tok.RowHeight},
			}
			for _, cv := range evenControlVals {
				if cv.val <= 0 || cv.val%2 != 0 {
					t.Errorf("density=%s scale=%g: %s=%d is not an even positive pixel height", density, scale, cv.name, cv.val)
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
	if def.IconSm != 14 || def.IconMd != 16 || def.IconLg != 18 || def.IconBoxSize != 24 {
		t.Fatalf("unexpected icon sizes: sm=%d md=%d lg=%d box=%d",
			def.IconSm, def.IconMd, def.IconLg, def.IconBoxSize)
	}
	if def.ButtonHeight != 28 || def.InputHeight != 30 || def.RowHeight != 28 {
		t.Fatalf("unexpected default control heights: btn=%d inp=%d row=%d",
			def.ButtonHeight, def.InputHeight, def.RowHeight)
	}

	comp := TokensForConfig(PresetPaper, DensityCompact, false, true, 1.0)
	if comp.ButtonHeight != 24 || comp.InputHeight != 24 || comp.RowHeight != 24 {
		t.Fatalf("unexpected compact control heights: btn=%d inp=%d row=%d",
			comp.ButtonHeight, comp.InputHeight, comp.RowHeight)
	}
	comf := TokensForConfig(PresetPaper, DensityComfortable, false, true, 1.0)
	if comf.ButtonHeight != 34 || comf.InputHeight != 34 || comf.RowHeight != 32 {
		t.Fatalf("unexpected comfortable control heights: btn=%d inp=%d row=%d",
			comf.ButtonHeight, comf.InputHeight, comf.RowHeight)
	}
	if !(comp.ButtonHeight < def.ButtonHeight && def.ButtonHeight < comf.ButtonHeight &&
		comp.InputHeight < def.InputHeight && def.InputHeight < comf.InputHeight &&
		comp.RowHeight < def.RowHeight && def.RowHeight < comf.RowHeight) {
		t.Fatalf("expected compact < default < comfortable control heights")
	}

	// Verify MyGo Theme base FontSize (12px TextData) and density-scaled Spacing (3/4/5).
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

func TestFourMaterialPresetsLightAndDark(t *testing.T) {
	defer resetDefaults()

	type expectation struct {
		preset   Preset
		dark     bool
		rail     string
		sidebar  string
		canvas   string
		surface  string
		elevated string
		well     string
		selected string
		text     string
		muted    string
		accent   string
		accText  string
		infoText string
		warn     string
		danger   string
		success  string
	}

	cases := []expectation{
		{PresetPaper, false, "#EDEDEB", "#EDEDEB", "#F4F4F3", "#FFFFFF", "#F7F7F5", "#F0F0EE", "#E9E9E7", "#141416", "#6E6E73", "#18181B", "#FFFFFF", "#18181B", "#B84323", "#B83B37", "#2E6F4E"},
		{PresetPaper, true, "#070708", "#0B0B0D", "#0E0E10", "#131316", "#1A1A1E", "#222227", "#222227", "#F2F2F4", "#888890", "#EAEAEF", "#0D0D0F", "#EAEAEF", "#E06B4D", "#F47B76", "#52A67A"},
		{PresetWarm, false, "#ECE9E1", "#ECE9E1", "#F5F3EE", "#FCFBF8", "#F3F0E8", "#ECE8DE", "#E8E3D8", "#1D1B18", "#736E65", "#2B6457", "#FCFBF8", "#2B6457", "#B8502A", "#B8443A", "#2B6457"},
		{PresetWarm, true, "#0B1210", "#0F1815", "#121D1A", "#172420", "#1E2E29", "#263933", "#233630", "#E9F1ED", "#8CA59C", "#6DC4B0", "#0B1210", "#6DC4B0", "#E37C54", "#F28A82", "#6DC4B0"},
		{PresetAmber, false, "#E9E8E4", "#E9E8E4", "#F2F1EE", "#FAF9F7", "#F0EFEA", "#EAE8E2", "#E6E4DD", "#171718", "#6D6C68", "#171718", "#FAF9F7", "#B4631E", "#B4631E", "#B53D37", "#367255"},
		{PresetAmber, true, "#110E0C", "#171310", "#1B1613", "#221C18", "#2A231E", "#332A24", "#2E2620", "#F2EBE0", "#A39686", "#E59642", "#14100D", "#E59642", "#E59642", "#F47D70", "#67AD84"},
		{PresetZinc, false, "#EAECEB", "#EAECEB", "#F3F4F3", "#FFFFFF", "#F6F7F7", "#ECEFEE", "#E5E9EC", "#181D22", "#69727A", "#344E63", "#FFFFFF", "#344E63", "#B35C32", "#B3473B", "#37715B"},
		{PresetZinc, true, "#13181E", "#181E26", "#1C232C", "#222B35", "#293440", "#313E4C", "#2B3744", "#ECF1F6", "#92A2B3", "#8AB0CE", "#11161C", "#8AB0CE", "#EA8679", "#F39089", "#6FB89C"},
	}

	for _, tc := range cases {
		tok := TokensForConfig(tc.preset, DensityDefault, tc.dark, true, 1.0)
		checks := []struct {
			name string
			got  s.Color
			want string
		}{
			{"RailBackground", tok.RailBackground, tc.rail},
			{"SidebarBackground", tok.SidebarBackground, tc.sidebar},
			{"Canvas", tok.Canvas, tc.canvas},
			{"Surface", tok.Surface, tc.surface},
			{"Elevated", tok.Elevated, tc.elevated},
			{"RecessedWell", tok.RecessedWell, tc.well},
			{"SelectedRow", tok.SelectedRow, tc.selected},
			{"Text", tok.Text, tc.text},
			{"TextMuted", tok.TextMuted, tc.muted},
			{"Accent", tok.Accent, tc.accent},
			{"AccentText", tok.AccentText, tc.accText},
			{"InfoText", tok.InfoText, tc.infoText},
			{"Warning", tok.Warning, tc.warn},
			{"Danger", tok.Danger, tc.danger},
			{"Success", tok.Success, tc.success},
		}
		for _, ch := range checks {
			if ch.got != s.Hex(ch.want) {
				t.Errorf("preset=%s dark=%t %s = %+v, want %s", tc.preset, tc.dark, ch.name, ch.got, ch.want)
			}
		}

		// AmbientGlow: transparent in light, subtle non-zero glow in dark.
		if tc.dark && tok.AmbientGlow.A == 0 {
			t.Errorf("preset=%s dark=true: expected non-zero AmbientGlow", tc.preset)
		}
		if !tc.dark && tok.AmbientGlow.A != 0 {
			t.Errorf("preset=%s dark=false: expected transparent AmbientGlow, got %+v", tc.preset, tok.AmbientGlow)
		}

		// WCAG AA contrast sanity checks.
		if r := contrastRatio(tok.Text, tok.Surface); r < 7.0 {
			t.Errorf("preset=%s dark=%t: Text/Surface contrast=%.2f, want >= 7.0", tc.preset, tc.dark, r)
		}
		if r := contrastRatio(tok.TextMuted, tok.Surface); r < 4.5 {
			t.Errorf("preset=%s dark=%t: TextMuted/Surface contrast=%.2f, want >= 4.5", tc.preset, tc.dark, r)
		}
		if r := contrastRatio(tok.AccentText, tok.Accent); r < 4.5 {
			t.Errorf("preset=%s dark=%t: AccentText/Accent contrast=%.2f, want >= 4.5", tc.preset, tc.dark, r)
		}
		if tc.dark {
			if r := contrastRatio(tok.Danger, tok.Surface); r < 5.5 {
				t.Errorf("preset=%s dark=true: Danger/Surface contrast=%.2f, want >= 5.5 for dark menu legibility", tc.preset, r)
			}
		}
	}

	// Backward compatibility: unknown/legacy presets fall back to PresetPaper.
	if got := TokensForConfig("obsidian", DensityDefault, false, true, 1.0); got.Preset != PresetPaper {
		t.Errorf("legacy preset 'obsidian' mapped to %q, want %q", got.Preset, PresetPaper)
	}
	if got := TokensForConfig("amber", DensityDefault, false, true, 1.0); got.Preset != PresetAmber {
		t.Errorf("preset 'amber' mapped to %q, want %q", got.Preset, PresetAmber)
	}
}

func TestDarkroomStudioOLEDTheme(t *testing.T) {
	defer resetDefaults()

	for _, reqDark := range []bool{false, true} {
		tok := TokensForConfig(PresetDarkroom, DensityDefault, reqDark, true, 1.0)
		if !tok.Dark {
			t.Fatalf("reqDark=%t: PresetDarkroom must ALWAYS resolve to Dark=true", reqDark)
		}
		if tok.Preset != PresetDarkroom {
			t.Fatalf("got preset=%q, want %q", tok.Preset, PresetDarkroom)
		}
		if tok.Canvas != s.Hex("#000000") || tok.Surface != s.Hex("#0C0C0C") || tok.Elevated != s.Hex("#141414") || tok.SelectedRow != s.Hex("#202020") {
			t.Fatalf("darkroom surfaces unexpected: canvas=%+v surface=%+v elevated=%+v selected=%+v", tok.Canvas, tok.Surface, tok.Elevated, tok.SelectedRow)
		}
		// Zero color cast (achromatic R == G == B) across all primary surfaces and typography,
		// and calibrated anti-halation luminance (avoiding blinding #FFFFFF).
		for name, col := range map[string]s.Color{
			"Canvas":      tok.Canvas,
			"Surface":     tok.Surface,
			"Elevated":    tok.Elevated,
			"SelectedRow": tok.SelectedRow,
			"Text":        tok.Text,
			"TextMuted":   tok.TextMuted,
			"Accent":      tok.Accent,
			"AccentText":  tok.AccentText,
		} {
			if col.R != col.G || col.G != col.B {
				t.Errorf("reqDark=%t %s must be achromatic (R=G=B) to avoid color cast, got %+v", reqDark, name, col)
			}
			if col.R > 0xE2 {
				t.Errorf("reqDark=%t %s luminance too bright (0x%02X > 0xE2) for low-glare darkroom", reqDark, name, col.R)
			}
		}
		// Contrast: primary Text, Danger, and AccentText must meet high legibility on OLED surfaces.
		if r := contrastRatio(tok.Text, tok.Canvas); r < 4.5 {
			t.Errorf("reqDark=%t Text/Canvas contrast=%.2f, want >= 4.5", reqDark, r)
		}
		if r := contrastRatio(tok.Text, tok.Surface); r < 4.5 {
			t.Errorf("reqDark=%t Text/Surface contrast=%.2f, want >= 4.5", reqDark, r)
		}
		if r := contrastRatio(tok.AccentText, tok.Accent); r < 4.5 {
			t.Errorf("reqDark=%t AccentText/Accent contrast=%.2f, want >= 4.5", reqDark, r)
		}
		if r := contrastRatio(tok.Danger, tok.Surface); r < 6.5 {
			t.Errorf("reqDark=%t OLED Danger/Surface contrast=%.2f, want >= 6.5", reqDark, r)
		}
		if tok.Accent == tok.Text || int(tok.Accent.R)-int(tok.Text.R) < 20 {
			t.Errorf("reqDark=%t OLED Accent (%+v) should stay crisply distinct from body Text (%+v)", reqDark, tok.Accent, tok.Text)
		}
		if tok.InfoText == tok.Text {
			t.Errorf("reqDark=%t OLED InfoText must not equal body Text", reqDark)
		}
		if tok.CodeBg == tok.Surface || tok.CodeBg == tok.Elevated || tok.CodeBg == tok.Canvas {
			t.Errorf("reqDark=%t OLED CodeBg (%+v) should have crisp tint distinction from Canvas/Surface/Elevated", reqDark, tok.CodeBg)
		}
		th := applyTokensToTheme(tok)
		if !th.Dark || th.Background != s.Hex("#000000") || th.Text != s.Hex("#C4C4C4") {
			t.Fatalf("reqDark=%t darkroom ui.Theme mismatch: dark=%t bg=%+v text=%+v", reqDark, th.Dark, th.Background, th.Text)
		}
	}

	SetActiveLook(PresetDarkroom, true)
	if lt := LightTokens(); !lt.Dark || lt.Canvas != s.Hex("#000000") {
		t.Fatalf("LightTokens() with PresetDarkroom must stay dark OLED black, got dark=%t canvas=%+v", lt.Dark, lt.Canvas)
	}
	dk := TokensForConfig(PresetDarkroom, DensityDefault, true, true, 1.0)
	if dk.TextMuted != s.Hex("#8A8A8A") {
		t.Fatalf("PresetDarkroom TextMuted = %+v, want #8A8A8A", dk.TextMuted)
	}
	if r := contrastRatio(dk.TextMuted, dk.Surface); r < 5.0 {
		t.Fatalf("PresetDarkroom TextMuted/Surface contrast = %.2f, want >= 5.0", r)
	}
	if dk.Fill1 != s.RGBA(255, 255, 255, 0.045) {
		t.Fatalf("PresetDarkroom Fill1 = %+v, want rgba(255,255,255,0.045)", dk.Fill1)
	}
	if !(dk.Fill1.A < dk.Fill2.A && dk.Fill2.A < dk.Fill3.A && dk.Fill3.A < dk.Fill4.A) {
		t.Fatalf("PresetDarkroom Fill1..4 must strictly increase: %d %d %d %d", dk.Fill1.A, dk.Fill2.A, dk.Fill3.A, dk.Fill4.A)
	}
	for _, tc := range []struct {
		name string
		tok  Tokens
	}{
		{"light", TokensForConfig(PresetPaper, DensityDefault, false, true, 1.0)},
		{"dark", TokensForConfig(PresetPaper, DensityDefault, true, true, 1.0)},
		{"oled", dk},
	} {
		if tc.tok.NeutralBg != tc.tok.Elevated {
			t.Errorf("%s: NeutralBg = %+v, want Elevated %+v", tc.name, tc.tok.NeutralBg, tc.tok.Elevated)
		}
		if tc.tok.SuccessBg == tc.tok.Surface || tc.tok.WarningBg == tc.tok.Surface || tc.tok.DangerBg == tc.tok.Surface {
			t.Errorf("%s: semantic Bg tokens must not alias plain Surface", tc.name)
		}
		if tc.tok.SuccessBg.A == 0 || tc.tok.WarningBg.A == 0 || tc.tok.DangerBg.A == 0 {
			t.Errorf("%s: semantic Bg tokens must have non-zero translucent alpha", tc.name)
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
