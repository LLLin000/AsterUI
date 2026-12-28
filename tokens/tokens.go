// Package tokens defines AsterUI's 90/10 monochrome paper design system:
// color tokens, strict 4px spacing grid, density tiers, four corner radii,
// typography scale, even icon sizes, scientific categorical palettes, and
// ui.Theme builders for MyGo v1.0.0-beta.14.
package tokens

import (
	"math"
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Preset identifies a surface paper palette.
type Preset = string

const (
	PresetPaper    Preset = "paper"    // 2A: Cold Porcelain Mercury / True OLED Obsidian × Machined Titanium (default, 0% AI blue)
	PresetWarm     Preset = "warm"     // 2B: Warm Alabaster × Mineral Celadon / Pine-Jade × Song Celadon
	PresetAmber    Preset = "amber"    // 2C: Mineral Stone × Burnished Amber / Smoked Walnut × Braun Atelier Amber
	PresetZinc     Preset = "zinc"     // 2D: Nordic Paper × Prussian Ink / Architectural Slate × Frosted Steel
	PresetDarkroom Preset = "darkroom" // 630nm Darkroom Red OLED Night-Vision (always dark, zero blue/white glare)
)

// Density identifies the spacing density tier.
type Density = string

const (
	DensityCompact     Density = "compact"
	DensityDefault     Density = "default"
	DensityComfortable Density = "comfortable"
)

var (
	cfgMu           sync.RWMutex
	activePreset          = PresetPaper
	activeGlass           = true
	activeDensity         = DensityDefault
	activeTextScale float32
	activeSysScale  float32 = 1.0
	activeHighContrast bool
)

// SetActiveLook configures the active surface preset ("paper" | "warm" | "amber" | "zinc" | "darkroom")
// and whether Liquid Glass refractive surfaces are enabled.
func SetActiveLook(preset Preset, liquidGlass bool) {
	p := normalizePreset(preset)
	cfgMu.Lock()
	activePreset = p
	activeGlass = liquidGlass
	cfgMu.Unlock()
}

// ActiveLook returns the currently active preset and Liquid Glass toggle.
func ActiveLook() (preset Preset, liquidGlass bool) {
	cfgMu.RLock()
	p, g := activePreset, activeGlass
	cfgMu.RUnlock()
	return p, g
}

// SetActiveDensity updates the active UI spacing density tier.
func SetActiveDensity(density Density) {
	d := NormalizeDensity(density)
	cfgMu.Lock()
	activeDensity = d
	cfgMu.Unlock()
}

// ActiveDensity returns the active UI spacing density tier.
func ActiveDensity() Density {
	cfgMu.RLock()
	d := activeDensity
	cfgMu.RUnlock()
	return NormalizeDensity(d)
}

// NormalizeDensity normalizes a density string to compact, default, or comfortable.
func NormalizeDensity(density string) Density {
	switch strings.ToLower(strings.TrimSpace(density)) {
	case DensityCompact:
		return DensityCompact
	case DensityComfortable:
		return DensityComfortable
	default:
		return DensityDefault
	}
}

// SetTextScale configures user-selected in-app text scale (0 = follow OS).
func SetTextScale(scale float32) {
	if scale < 0 {
		scale = 0
	}
	cfgMu.Lock()
	activeTextScale = scale
	cfgMu.Unlock()
}

// TextScale returns the configured user text scale (0 = follow OS).
func TextScale() float32 {
	cfgMu.RLock()
	sc := activeTextScale
	cfgMu.RUnlock()
	return sc
}

// SetSystemTextScale records the OS accessibility text scale reported by MyGo
// so token sizing stays in lockstep without double-scaling.
func SetSystemTextScale(scale float32) {
	if scale <= 0 {
		scale = 1.0
	}
	if scale < 0.80 {
		scale = 0.80
	} else if scale > 2.0 {
		scale = 2.0
	}
	cfgMu.Lock()
	activeSysScale = scale
	cfgMu.Unlock()
}

// EffectiveScale returns the single unified scale factor applied across
// typography, icons, spacing, and control heights.
func EffectiveScale() float32 {
	cfgMu.RLock()
	userScale := activeTextScale
	sysScale := activeSysScale
	cfgMu.RUnlock()
	if userScale > 0 {
		if userScale < 0.85 {
			return 0.85
		}
		if userScale > 1.50 {
			return 1.50
		}
		return userScale
	}
	if sysScale > 0 {
		return sysScale
	}
	return 1.0
}

func normalizePreset(preset string) Preset {
	switch strings.ToLower(strings.TrimSpace(preset)) {
	case PresetWarm:
		return PresetWarm
	case PresetAmber:
		return PresetAmber
	case PresetZinc:
		return PresetZinc
	case PresetDarkroom:
		return PresetDarkroom
	default:
		return PresetPaper
	}
}

// ParseHexColor parses a #RGB, #RRGGBB, or #RRGGBBAA hex color string cleanly.
func ParseHexColor(raw string) (s.Color, bool) {
	c, err := s.ParseHex(strings.TrimSpace(raw))
	if err != nil {
		return s.Transparent, false
	}
	return c, true
}

// MixColor linearly interpolates between c0 and c1 in sRGB space.
func MixColor(c0, c1 s.Color, frac float32) s.Color {
	return c0.Mix(c1, frac)
}

// Tokens holds the complete AsterUI design token set for a given appearance,
// preset, density, and scale.
type Tokens struct {
	Preset      Preset
	Density     Density
	LiquidGlass bool
	Dark        bool

	// 90/10 monochrome paper surfaces
	Canvas       s.Color
	Surface      s.Color
	Elevated     s.Color
	RecessedWell s.Color
	SelectedRow  s.Color

	// Text hierarchy
	Text            s.Color
	TextMuted       s.Color
	TextPlaceholder s.Color
	TextDisabled    s.Color

	// 4-step translucent ink washes (fills ONLY, never used as lines)
	Fill1 s.Color
	Fill2 s.Color
	Fill3 s.Color
	Fill4 s.Color

	// 4-step hairlines, dividers, and rings (lines ONLY, never used as fills)
	Line1 s.Color
	Line2 s.Color
	Line3 s.Color
	Line4 s.Color

	// Borders & optical rims
	Border            s.Color
	BorderSubtle      s.Color
	BorderStrong      s.Color
	BorderFocused     s.Color
	BorderSelected    s.Color
	BorderDisabled    s.Color
	TopHighlight      s.Color
	SpecularRim       s.Color
	SpecularRimTop    s.Color
	SpecularRimBottom s.Color
	HairlineDivider   s.Color
	InsetShadow       s.Color
	ShadowAmbient     s.Color
	ShadowColor       s.Color
	AmbientGlow       s.Color // Subtle top-edge studio lamp glow in dark mode (Transparent in light)
	Scrim             s.Color
	MaskSolid         s.Color

	// Accent (10% ink contrast)
	Accent       s.Color
	AccentHover  s.Color
	AccentSoftBg s.Color
	AccentText   s.Color

	// Semantic status signals
	Success     s.Color
	Warning     s.Color
	Danger      s.Color
	SuccessBg   s.Color
	SuccessText s.Color
	WarningBg   s.Color
	WarningText s.Color
	DangerBg    s.Color
	DangerText  s.Color
	NeutralBg   s.Color
	NeutralText s.Color
	InfoBg      s.Color
	InfoText    s.Color
	CodeBg      s.Color

	// Interactive element states
	ElementBg       s.Color
	ElementHover    s.Color
	ElementActive   s.Color
	ElementSelected s.Color
	ElementDisabled s.Color
	GhostHover      s.Color
	GhostActive     s.Color
	GhostSelected   s.Color
	DropTargetBg    s.Color
	DropTargetBorder s.Color
	TableStripe     s.Color

	// Chrome & card aliases
	RailBackground    s.Color
	SidebarBackground s.Color
	CardBackground    s.Color
	CardBorder        s.Color

	// Strict 4px spacing grid
	Spacing4  int
	Spacing8  int
	Spacing12 int
	Spacing16 int
	Spacing20 int
	Spacing24 int
	Spacing32 int
	Spacing48 int

	// Typography scale (Obsidian × Tern Precision Scale)
	TextPage    int
	TextSection int
	TextBody    int
	TextProse   int
	TextData    int
	TextMeta    int

	// Even icon sizes + 20px optical alignment box
	IconSm      int
	IconMd      int
	IconLg      int
	IconBoxSize int

	// Control metrics (even-pixel Obsidian × Tern scale)
	ButtonHeight int
	InputHeight  int
	RowHeight    int

	// Four corner radii
	ControlRadius int
	PanelRadius   int
	DialogRadius  int
	PillRadius    int

	spaceUnit float32
}

// Space returns n units of the 4px spacing grid (scaled by density and EffectiveScale,
// and always snapped to a multiple of 4px for n > 0).
func (t Tokens) Space(n float32) float32 {
	if n <= 0 {
		return 0
	}
	unit := t.spaceUnit
	if unit <= 0 {
		unit = 4
	}
	return float32(snap4px(n*unit, 4))
}

// ConcentricRadius computes the optically matched inner corner radius for a child
// inset by pad DIPs inside a container with radius outer: max(2, outer - pad),
// or 0 when outer <= 0.
func ConcentricRadius(outer, pad float32) float32 {
	if outer <= 0 {
		return 0
	}
	if pad < 0 {
		pad = 0
	}
	r := outer - pad
	if r < 2 {
		return 2
	}
	return r
}

// InnerRadius returns ConcentricRadius for integer outer radius and inset padding.
func (t Tokens) InnerRadius(outer, pad int) float32 {
	return ConcentricRadius(float32(outer), float32(pad))
}

// InnerControlRadius returns the concentric radius nested inside ControlRadius by pad.
func (t Tokens) InnerControlRadius(pad int) float32 {
	return ConcentricRadius(float32(t.ControlRadius), float32(pad))
}

// InnerPanelRadius returns the concentric radius nested inside PanelRadius by pad.
func (t Tokens) InnerPanelRadius(pad int) float32 {
	return ConcentricRadius(float32(t.PanelRadius), float32(pad))
}

// InnerDialogRadius returns the concentric radius nested inside DialogRadius by pad.
func (t Tokens) InnerDialogRadius(pad int) float32 {
	return ConcentricRadius(float32(t.DialogRadius), float32(pad))
}

func scaleToken(base int, scale float32, minVal int) int {
	if scale <= 0 || scale == 1 {
		return base
	}
	v := int(math.Round(float64(base) * float64(scale)))
	if v < minVal {
		return minVal
	}
	return v
}

func scaleEvenToken(base int, scale float32, minVal int) int {
	v := scaleToken(base, scale, minVal)
	if v%2 != 0 {
		v++
	}
	if v < minVal {
		return minVal
	}
	return v
}

func snap4px(raw float32, minVal int) int {
	v := ((int(math.Round(float64(raw))) + 2) / 4) * 4
	if v < minVal {
		return minVal
	}
	return v
}

func scaleGridToken(base int, scale float32, minVal int) int {
	raw := float32(base)
	if scale > 0 && scale != 1 {
		raw *= scale
	}
	return snap4px(raw, minVal)
}

// TokensFor returns the full design token set for an explicit preset, dark flag,
// and Liquid Glass toggle using the active density and EffectiveScale().
func TokensFor(preset Preset, dark, liquidGlass bool) Tokens {
	return TokensForConfig(preset, ActiveDensity(), dark, liquidGlass, EffectiveScale())
}

// TokensForConfig constructs Tokens deterministically from explicit configuration.
func TokensForConfig(preset Preset, density Density, dark, liquidGlass bool, scale float32) Tokens {
	p := normalizePreset(preset)
	d := NormalizeDensity(density)
	if scale <= 0 {
		scale = 1.0
	}

	sp8, sp12, sp16, sp20, sp24, sp32, sp48 := 8, 12, 16, 20, 24, 32, 48
	btnH, inpH, rowH := 28, 30, 28
	spaceUnit := float32(4.0) * scale
	switch d {
	case DensityCompact:
		sp8, sp12, sp16, sp20, sp24, sp32, sp48 = 4, 8, 12, 16, 20, 24, 40
		btnH, inpH, rowH = 24, 24, 24
		spaceUnit = float32(3.0) * scale
	case DensityComfortable:
		sp8, sp12, sp16, sp20, sp24, sp32, sp48 = 12, 16, 20, 24, 28, 36, 56
		btnH, inpH, rowH = 34, 34, 32
		spaceUnit = float32(5.0) * scale
	}

	t := Tokens{
		Preset:        p,
		Density:       d,
		LiquidGlass:   liquidGlass,
		Dark:          dark,
		Spacing4:      4,
		Spacing8:      scaleGridToken(sp8, scale, 4),
		Spacing12:     scaleGridToken(sp12, scale, 8),
		Spacing16:     scaleGridToken(sp16, scale, 12),
		Spacing20:     scaleGridToken(sp20, scale, 16),
		Spacing24:     scaleGridToken(sp24, scale, 16),
		Spacing32:     scaleGridToken(sp32, scale, 24),
		Spacing48:     scaleGridToken(sp48, scale, 36),
		TextPage:      scaleToken(22, scale, 18),
		TextSection:   scaleToken(15, scale, 13),
		TextBody:      scaleToken(14, scale, 12),
		TextProse:     scaleToken(15, scale, 13),
		TextData:      scaleToken(13, scale, 11),
		TextMeta:      scaleToken(12, scale, 10),
		IconSm:        scaleEvenToken(14, scale, 12),
		IconMd:        scaleEvenToken(16, scale, 14),
		IconLg:        scaleEvenToken(18, scale, 16),
		IconBoxSize:   scaleGridToken(24, scale, 20),
		ButtonHeight:  scaleEvenToken(btnH, scale, 22),
		InputHeight:   scaleEvenToken(inpH, scale, 22),
		RowHeight:     scaleEvenToken(rowH, scale, 22),
		ControlRadius: 6,
		PanelRadius:   10,
		DialogRadius:  14,
		PillRadius:    999,
		spaceUnit:     spaceUnit,
	}

	switch p {
	case PresetDarkroom: // True Black Studio Darkroom (DaVinci Resolve / Capture One / Obsidian OLED): R=G=B zero color cast, anti-halation low glare
		t.Dark = true
		t.RailBackground, t.SidebarBackground = s.Hex("#000000"), s.Hex("#060606")
		t.Canvas, t.Surface, t.Elevated = s.Hex("#000000"), s.Hex("#0C0C0C"), s.Hex("#141414")
		t.RecessedWell = s.Hex("#1A1A1A")
		t.SelectedRow = s.Hex("#202020")
		t.Text, t.TextMuted = s.Hex("#C4C4C4"), s.Hex("#8A8A8A")
		t.Accent, t.AccentHover, t.AccentText = s.Hex("#E2E2E2"), s.Hex("#EFEFEF"), s.Hex("#0A0A0A")
		t.InfoText, t.InfoBg = s.Hex("#7DB4F0"), s.RGBA(125, 180, 240, 0.16)
		t.SpecularRimTop = s.RGBA(255, 255, 255, 0.14)
		t.Border = s.RGBA(255, 255, 255, 0.11)
		t.BorderSubtle = s.RGBA(255, 255, 255, 0.065)
		t.BorderStrong = s.RGBA(255, 255, 255, 0.20)
		t.HairlineDivider = s.RGBA(255, 255, 255, 0.075)
		t.ShadowAmbient = s.RGBA(0, 0, 0, 0.78)
		t.ShadowColor = s.RGBA(0, 0, 0, 0.94)
		t.AmbientGlow = s.Transparent
		t.Warning, t.Danger, t.Success = s.Hex("#D99B52"), s.Hex("#F47B76"), s.Hex("#66B589")
	case PresetWarm: // 2B: Warm Alabaster × Mineral Celadon / Deep Botanical Pine-Jade × Song Celadon
		if dark {
			t.RailBackground, t.SidebarBackground = s.Hex("#0B1210"), s.Hex("#0F1815")
			t.Canvas, t.Surface, t.Elevated = s.Hex("#121D1A"), s.Hex("#172420"), s.Hex("#1E2E29")
			t.RecessedWell = s.Hex("#263933")
			t.SelectedRow = s.Hex("#233630")
			t.Text, t.TextMuted = s.Hex("#E9F1ED"), s.Hex("#8CA59C")
			t.Accent, t.AccentHover, t.AccentText = s.Hex("#6DC4B0"), s.Hex("#88D4C2"), s.Hex("#0B1210")
			t.InfoText, t.InfoBg = s.Hex("#6DC4B0"), s.RGBA(109, 196, 176, 0.13)
			t.SpecularRimTop = s.RGBA(148, 220, 202, 0.16)
			t.Border = s.RGBA(160, 215, 198, 0.10)
			t.BorderSubtle = s.RGBA(160, 215, 198, 0.07)
			t.BorderStrong = s.RGBA(168, 224, 208, 0.22)
			t.HairlineDivider = s.RGBA(160, 215, 198, 0.075)
			t.ShadowAmbient = s.RGBA(3, 10, 8, 0.42)
			t.ShadowColor = s.RGBA(2, 8, 6, 0.62)
			t.AmbientGlow = s.RGBA(105, 196, 174, 0.045)
			t.Warning, t.Danger, t.Success = s.Hex("#E37C54"), s.Hex("#F28A82"), s.Hex("#6DC4B0")
		} else {
			t.RailBackground, t.SidebarBackground = s.Hex("#ECE9E1"), s.Hex("#ECE9E1")
			t.Canvas, t.Surface, t.Elevated = s.Hex("#F5F3EE"), s.Hex("#FCFBF8"), s.Hex("#F3F0E8")
			t.RecessedWell = s.Hex("#ECE8DE")
			t.SelectedRow = s.Hex("#E8E3D8")
			t.Text, t.TextMuted = s.Hex("#1D1B18"), s.Hex("#736E65")
			t.Accent, t.AccentHover, t.AccentText = s.Hex("#2B6457"), s.Hex("#24554A"), s.Hex("#FCFBF8")
			t.InfoText, t.InfoBg = s.Hex("#2B6457"), s.RGBA(43, 100, 87, 0.09)
			t.SpecularRimTop = s.RGBA(255, 255, 252, 0.90)
			t.Border = s.RGBA(29, 27, 24, 0.082)
			t.BorderSubtle = s.RGBA(29, 27, 24, 0.055)
			t.BorderStrong = s.RGBA(29, 27, 24, 0.16)
			t.HairlineDivider = s.RGBA(29, 27, 24, 0.062)
			t.ShadowAmbient = s.RGBA(29, 27, 24, 0.048)
			t.ShadowColor = s.RGBA(29, 27, 24, 0.072)
			t.AmbientGlow = s.Transparent
			t.Warning, t.Danger, t.Success = s.Hex("#B8502A"), s.Hex("#B8443A"), s.Hex("#2B6457")
		}
	case PresetAmber: // 2C: Mineral Stone × Burnished Amber / Warm Smoked Walnut × Braun Atelier Amber
		if dark {
			t.RailBackground, t.SidebarBackground = s.Hex("#110E0C"), s.Hex("#171310")
			t.Canvas, t.Surface, t.Elevated = s.Hex("#1B1613"), s.Hex("#221C18"), s.Hex("#2A231E")
			t.RecessedWell = s.Hex("#332A24")
			t.SelectedRow = s.Hex("#2E2620")
			t.Text, t.TextMuted = s.Hex("#F2EBE0"), s.Hex("#A39686")
			t.Accent, t.AccentHover, t.AccentText = s.Hex("#E59642"), s.Hex("#EDAF66"), s.Hex("#14100D")
			t.InfoText, t.InfoBg = s.Hex("#E59642"), s.RGBA(229, 150, 66, 0.14)
			t.SpecularRimTop = s.RGBA(255, 222, 175, 0.15)
			t.Border = s.RGBA(235, 205, 170, 0.10)
			t.BorderSubtle = s.RGBA(235, 205, 170, 0.07)
			t.BorderStrong = s.RGBA(242, 215, 180, 0.22)
			t.HairlineDivider = s.RGBA(235, 205, 170, 0.075)
			t.ShadowAmbient = s.RGBA(10, 6, 3, 0.44)
			t.ShadowColor = s.RGBA(6, 3, 1, 0.64)
			t.AmbientGlow = s.RGBA(230, 152, 65, 0.045)
			t.Warning, t.Danger, t.Success = s.Hex("#E59642"), s.Hex("#F47D70"), s.Hex("#67AD84")
		} else {
			t.RailBackground, t.SidebarBackground = s.Hex("#E9E8E4"), s.Hex("#E9E8E4")
			t.Canvas, t.Surface, t.Elevated = s.Hex("#F2F1EE"), s.Hex("#FAF9F7"), s.Hex("#F0EFEA")
			t.RecessedWell = s.Hex("#EAE8E2")
			t.SelectedRow = s.Hex("#E6E4DD")
			t.Text, t.TextMuted = s.Hex("#171718"), s.Hex("#6D6C68")
			t.Accent, t.AccentHover, t.AccentText = s.Hex("#171718"), s.Hex("#2A2A2C"), s.Hex("#FAF9F7")
			t.InfoText, t.InfoBg = s.Hex("#B4631E"), s.RGBA(180, 99, 30, 0.10)
			t.SpecularRimTop = s.RGBA(255, 255, 255, 0.90)
			t.Border = s.RGBA(23, 23, 24, 0.082)
			t.BorderSubtle = s.RGBA(23, 23, 24, 0.055)
			t.BorderStrong = s.RGBA(23, 23, 24, 0.16)
			t.HairlineDivider = s.RGBA(23, 23, 24, 0.062)
			t.ShadowAmbient = s.RGBA(23, 23, 24, 0.048)
			t.ShadowColor = s.RGBA(23, 23, 24, 0.072)
			t.AmbientGlow = s.Transparent
			t.Warning, t.Danger, t.Success = s.Hex("#B4631E"), s.Hex("#B53D37"), s.Hex("#367255")
		}
	case PresetZinc: // 2D: Nordic Paper × Prussian Ink / Elevated Nordic Architectural Slate × Frosted Steel
		if dark {
			t.RailBackground, t.SidebarBackground = s.Hex("#13181E"), s.Hex("#181E26")
			t.Canvas, t.Surface, t.Elevated = s.Hex("#1C232C"), s.Hex("#222B35"), s.Hex("#293440")
			t.RecessedWell = s.Hex("#313E4C")
			t.SelectedRow = s.Hex("#2B3744")
			t.Text, t.TextMuted = s.Hex("#ECF1F6"), s.Hex("#92A2B3")
			t.Accent, t.AccentHover, t.AccentText = s.Hex("#8AB0CE"), s.Hex("#A8C6DD"), s.Hex("#11161C")
			t.InfoText, t.InfoBg = s.Hex("#8AB0CE"), s.RGBA(138, 176, 206, 0.14)
			t.SpecularRimTop = s.RGBA(210, 228, 248, 0.15)
			t.Border = s.RGBA(190, 214, 238, 0.11)
			t.BorderSubtle = s.RGBA(190, 214, 238, 0.075)
			t.BorderStrong = s.RGBA(205, 226, 248, 0.24)
			t.HairlineDivider = s.RGBA(190, 214, 238, 0.08)
			t.ShadowAmbient = s.RGBA(8, 12, 18, 0.36)
			t.ShadowColor = s.RGBA(6, 9, 14, 0.54)
			t.AmbientGlow = s.RGBA(145, 180, 215, 0.045)
			t.Warning, t.Danger, t.Success = s.Hex("#EA8679"), s.Hex("#F39089"), s.Hex("#6FB89C")
		} else {
			t.RailBackground, t.SidebarBackground = s.Hex("#EAECEB"), s.Hex("#EAECEB")
			t.Canvas, t.Surface, t.Elevated = s.Hex("#F3F4F3"), s.Hex("#FFFFFF"), s.Hex("#F6F7F7")
			t.RecessedWell = s.Hex("#ECEFEE")
			t.SelectedRow = s.Hex("#E5E9EC")
			t.Text, t.TextMuted = s.Hex("#181D22"), s.Hex("#69727A")
			t.Accent, t.AccentHover, t.AccentText = s.Hex("#344E63"), s.Hex("#283E50"), s.Hex("#FFFFFF")
			t.InfoText, t.InfoBg = s.Hex("#344E63"), s.RGBA(52, 78, 99, 0.09)
			t.SpecularRimTop = s.RGBA(255, 255, 255, 0.92)
			t.Border = s.RGBA(24, 29, 34, 0.082)
			t.BorderSubtle = s.RGBA(24, 29, 34, 0.055)
			t.BorderStrong = s.RGBA(24, 29, 34, 0.16)
			t.HairlineDivider = s.RGBA(24, 29, 34, 0.062)
			t.ShadowAmbient = s.RGBA(24, 29, 34, 0.046)
			t.ShadowColor = s.RGBA(24, 29, 34, 0.07)
			t.AmbientGlow = s.Transparent
			t.Warning, t.Danger, t.Success = s.Hex("#B35C32"), s.Hex("#B3473B"), s.Hex("#37715B")
		}
	default: // PresetPaper: 2A — Cold Porcelain Mercury / True OLED Obsidian × Machined Titanium (0% AI blue)
		if dark {
			t.RailBackground, t.SidebarBackground = s.Hex("#070708"), s.Hex("#0B0B0D")
			t.Canvas, t.Surface, t.Elevated = s.Hex("#0E0E10"), s.Hex("#131316"), s.Hex("#1A1A1E")
			t.RecessedWell = s.Hex("#222227")
			t.SelectedRow = s.Hex("#222227")
			t.Text, t.TextMuted = s.Hex("#F2F2F4"), s.Hex("#888890")
			t.Accent, t.AccentHover, t.AccentText = s.Hex("#EAEAEF"), s.Hex("#FFFFFF"), s.Hex("#0D0D0F")
			t.InfoText, t.InfoBg = s.Hex("#EAEAEF"), s.RGBA(234, 234, 239, 0.10)
			t.SpecularRimTop = s.RGBA(255, 255, 255, 0.13)
			t.Border = s.RGBA(255, 255, 255, 0.10)
			t.BorderSubtle = s.RGBA(255, 255, 255, 0.065)
			t.BorderStrong = s.RGBA(255, 255, 255, 0.21)
			t.HairlineDivider = s.RGBA(255, 255, 255, 0.07)
			t.ShadowAmbient = s.RGBA(0, 0, 0, 0.54)
			t.ShadowColor = s.RGBA(0, 0, 0, 0.80)
			t.AmbientGlow = s.RGBA(255, 255, 255, 0.03)
			t.Warning, t.Danger, t.Success = s.Hex("#E06B4D"), s.Hex("#F47B76"), s.Hex("#52A67A")
		} else {
			t.RailBackground, t.SidebarBackground = s.Hex("#EDEDEB"), s.Hex("#EDEDEB")
			t.Canvas, t.Surface, t.Elevated = s.Hex("#F4F4F3"), s.Hex("#FFFFFF"), s.Hex("#F7F7F5")
			t.RecessedWell = s.Hex("#F0F0EE")
			t.SelectedRow = s.Hex("#E9E9E7")
			t.Text, t.TextMuted = s.Hex("#141416"), s.Hex("#6E6E73")
			t.Accent, t.AccentHover, t.AccentText = s.Hex("#18181B"), s.Hex("#27272A"), s.Hex("#FFFFFF")
			t.InfoText, t.InfoBg = s.Hex("#18181B"), s.RGBA(24, 24, 27, 0.07)
			t.SpecularRimTop = s.RGBA(255, 255, 255, 0.92)
			t.Border = s.RGBA(20, 20, 22, 0.082)
			t.BorderSubtle = s.RGBA(20, 20, 22, 0.055)
			t.BorderStrong = s.RGBA(20, 20, 22, 0.16)
			t.HairlineDivider = s.RGBA(20, 20, 22, 0.062)
			t.ShadowAmbient = s.RGBA(20, 20, 22, 0.048)
			t.ShadowColor = s.RGBA(20, 20, 22, 0.072)
			t.AmbientGlow = s.Transparent
			t.Warning, t.Danger, t.Success = s.Hex("#B84323"), s.Hex("#B83B37"), s.Hex("#2E6F4E")
		}
	}
	return populateAliases(t)
}

func populateAliases(t Tokens) Tokens {
	t.CardBackground, t.CardBorder = t.Elevated, t.Border
	if !t.AccentHover.IsSet() {
		if t.Dark {
			t.AccentHover = t.Accent.MixOklab(s.RGB(255, 255, 255), 0.35)
		} else {
			t.AccentHover = t.Accent.MixOklab(t.Surface, 0.12)
		}
	}
	if t.Dark {
		if t.Preset == PresetDarkroom {
			// Whisper-quiet achromatic washes & hairlines (DaVinci Resolve / Capture One studio darkroom).
			t.Fill1 = s.RGBA(255, 255, 255, 0.045)
			t.Fill2 = s.RGBA(255, 255, 255, 0.065)
			t.Fill3 = s.RGBA(255, 255, 255, 0.095)
			t.Fill4 = s.RGBA(255, 255, 255, 0.13)
			t.Line1 = s.RGBA(255, 255, 255, 0.05)
			t.Line2 = s.RGBA(255, 255, 255, 0.075)
			t.Line3 = s.RGBA(255, 255, 255, 0.12)
			t.Line4 = s.RGBA(255, 255, 255, 0.18)
			t.TopHighlight = s.RGBA(255, 255, 255, 0.05)
			t.SpecularRim = s.RGBA(255, 255, 255, 0.06)
			t.SpecularRimBottom = s.RGBA(255, 255, 255, 0.025)
			t.GhostHover = s.RGBA(255, 255, 255, 0.055)
			t.GhostActive = s.RGBA(255, 255, 255, 0.095)
			t.TableStripe = s.RGBA(255, 255, 255, 0.02)
		} else {
			t.Fill1 = s.RGBA(255, 255, 255, 0.03)
			t.Fill2 = s.RGBA(255, 255, 255, 0.06)
			t.Fill3 = s.RGBA(255, 255, 255, 0.10)
			t.Fill4 = s.RGBA(255, 255, 255, 0.15)
			t.Line1 = s.RGBA(255, 255, 255, 0.07)
			t.Line2 = s.RGBA(255, 255, 255, 0.10)
			t.Line3 = s.RGBA(255, 255, 255, 0.15)
			t.Line4 = s.RGBA(255, 255, 255, 0.24)
			t.TopHighlight = s.RGBA(255, 255, 255, 0.07)
			t.SpecularRim = s.RGBA(255, 255, 255, 0.08)
			t.SpecularRimBottom = s.RGBA(255, 255, 255, 0.03)
			t.GhostHover = s.RGBA(255, 255, 255, 0.06)
			t.GhostActive = s.RGBA(255, 255, 255, 0.11)
			t.TableStripe = s.RGBA(255, 255, 255, 0.025)
		}
		if !t.BorderSubtle.IsSet() {
			t.BorderSubtle = s.RGBA(255, 255, 255, 0.08)
		}
		if !t.SpecularRimTop.IsSet() {
			t.SpecularRimTop = s.RGBA(255, 253, 248, 0.15)
		}
		t.InsetShadow = s.RGBA(0, 0, 0, 0.48)
		if !t.HairlineDivider.IsSet() {
			t.HairlineDivider = s.RGBA(255, 255, 255, 0.08)
		}
		if !t.ShadowAmbient.IsSet() {
			t.ShadowAmbient = s.RGBA(0, 0, 0, 0.36)
		}
		t.Scrim = s.RGBA(0, 0, 0, 0.68)
		if !t.ShadowColor.IsSet() {
			t.ShadowColor = s.RGBA(0, 0, 0, 0.50)
		}
		t.ElementBg = t.Elevated
		t.ElementHover = t.SelectedRow
		t.ElementActive = t.BorderStrong.Alpha(0.55)
		t.ElementSelected = t.SelectedRow
		t.ElementDisabled = t.Elevated.Alpha(0.55)
		t.GhostSelected = t.Accent.Alpha(0.18)
		t.TextPlaceholder = t.TextMuted.Alpha(0.72)
		t.TextDisabled = t.TextMuted.Alpha(0.48)
		t.DropTargetBg = t.Accent.Alpha(0.16)
		t.DropTargetBorder = t.Accent.Alpha(0.75)
	} else {
		t.Fill1 = s.RGBA(24, 26, 44, 0.03)
		t.Fill2 = s.RGBA(24, 26, 44, 0.06)
		t.Fill3 = s.RGBA(24, 26, 44, 0.10)
		t.Fill4 = s.RGBA(24, 26, 44, 0.15)
		t.Line1 = s.RGBA(24, 26, 44, 0.06)
		t.Line2 = s.RGBA(24, 26, 44, 0.09)
		t.Line3 = s.RGBA(24, 26, 44, 0.14)
		t.Line4 = s.RGBA(24, 26, 44, 0.22)
		if !t.BorderSubtle.IsSet() {
			t.BorderSubtle = t.Border.Alpha(0.65)
		}
		t.TopHighlight = s.Transparent
		t.SpecularRim = s.RGBA(255, 255, 255, 0.65)
		if !t.SpecularRimTop.IsSet() {
			t.SpecularRimTop = s.RGBA(255, 255, 255, 0.85)
		}
		t.SpecularRimBottom = t.Border.Alpha(0.75)
		t.InsetShadow = s.RGBA(15, 23, 42, 0.09)
		if !t.HairlineDivider.IsSet() {
			t.HairlineDivider = t.Border.Alpha(0.55)
		}
		if !t.ShadowAmbient.IsSet() {
			t.ShadowAmbient = s.RGBA(15, 23, 42, 0.08)
		}
		t.Scrim = s.RGBA(0, 0, 0, 0.28)
		if !t.ShadowColor.IsSet() {
			t.ShadowColor = s.RGBA(0, 0, 0, 0.18)
		}
		t.ElementBg = t.Elevated
		t.ElementHover = t.SelectedRow
		t.ElementActive = t.BorderStrong.Alpha(0.42)
		t.ElementSelected = t.SelectedRow
		t.ElementDisabled = t.Elevated.Alpha(0.55)
		t.GhostHover = s.RGBA(15, 23, 42, 0.045)
		t.GhostActive = s.RGBA(15, 23, 42, 0.085)
		t.GhostSelected = t.Accent.Alpha(0.12)
		t.TextPlaceholder = t.TextMuted.Alpha(0.75)
		t.TextDisabled = t.TextMuted.Alpha(0.45)
		t.DropTargetBg = t.Accent.Alpha(0.10)
		t.DropTargetBorder = t.Accent.Alpha(0.65)
		t.TableStripe = s.RGBA(15, 23, 42, 0.025)
	}
	t.MaskSolid = s.RGB(0, 0, 0)
	t.BorderFocused = t.Accent
	t.BorderSelected = t.Accent
	t.BorderDisabled = t.BorderSubtle
	if t.Dark {
		t.SuccessBg = t.Success.Alpha(0.16)
		t.WarningBg = t.Warning.Alpha(0.18)
		t.DangerBg = t.Danger.Alpha(0.18)
	} else {
		t.SuccessBg = t.Success.Alpha(0.11)
		t.WarningBg = t.Warning.Alpha(0.13)
		t.DangerBg = t.Danger.Alpha(0.11)
	}
	t.SuccessText = t.Success
	t.WarningText = t.Warning
	t.DangerText = t.Danger
	t.NeutralBg, t.NeutralText = t.Elevated, t.TextMuted
	t.AccentSoftBg = t.SelectedRow
	if !t.InfoBg.IsSet() {
		t.InfoBg = t.Elevated
	}
	if !t.InfoText.IsSet() {
		t.InfoText = t.Accent
	}
	if !t.AmbientGlow.IsSet() {
		t.AmbientGlow = s.Transparent
	}
	if t.Preset == PresetDarkroom {
		t.CodeBg = s.Hex("#1E242C")
	} else {
		t.CodeBg = t.Elevated
	}
	return t
}

// LightTokens returns Tokens for the active preset in light mode.
func LightTokens() Tokens {
	p, g := ActiveLook()
	return TokensFor(p, false, g)
}

// DarkTokens returns Tokens for the active preset in dark mode.
func DarkTokens() Tokens {
	p, g := ActiveLook()
	return TokensFor(p, true, g)
}

// GetTokens returns the Tokens matching th's appearance.
func GetTokens(th *ui.Theme) Tokens {
	if th != nil && th.Dark {
		return DarkTokens()
	}
	return LightTokens()
}

// LightTheme returns the AsterUI *ui.Theme for light mode using the active look.
func LightTheme() *ui.Theme {
	p, g := ActiveLook()
	return ThemeFor(p, false, g)
}

// DarkTheme returns the AsterUI *ui.Theme for dark mode using the active look.
func DarkTheme() *ui.Theme {
	p, g := ActiveLook()
	return ThemeFor(p, true, g)
}

// Theme returns the AsterUI *ui.Theme for the given appearance.
func Theme(dark bool) *ui.Theme {
	if dark {
		return DarkTheme()
	}
	return LightTheme()
}

// ThemeFor constructs a *ui.Theme for the specified preset, dark mode, and Liquid Glass setting.
func ThemeFor(preset Preset, dark, liquidGlass bool) *ui.Theme {
	return applyTokensToTheme(TokensFor(preset, dark, liquidGlass))
}

func applyTokensToTheme(c Tokens) *ui.Theme {
	var t *ui.Theme
	if c.Dark {
		t = ui.DarkTheme()
	} else {
		t = ui.LightTheme()
	}
	t.Dark = c.Dark
	t.Background = c.Canvas
	t.Surface = c.Surface
	t.SurfaceHover = c.Elevated
	t.SurfacePressed = c.SelectedRow
	t.Border = c.Border
	t.BorderStrong = c.BorderStrong
	t.Text = c.Text
	t.TextMuted = c.TextMuted
	t.Accent = c.Accent
	t.AccentHover = c.AccentHover
	t.AccentPressed = c.AccentHover
	t.AccentText = c.AccentText
	t.InactiveAccent = c.TextMuted
	t.Danger = c.Danger
	t.Warning = c.Warning
	t.Success = c.Success
	t.Selection = c.Accent.Alpha(0.18)
	t.Focus = c.Accent.Alpha(0.55)
	t.Scrollbar = c.Text.Alpha(0.28)
	t.Inverse = c.Text
	t.InverseText = c.Canvas
	t.FocusRingWidth = 2
	t.FocusRingOffset = 1
	t.Radius = float32(c.ControlRadius)
	if c.TextData > 0 {
		t.FontSize = float32(c.TextData)
	}
	switch c.Density {
	case DensityCompact:
		t.Spacing = 3
	case DensityComfortable:
		t.Spacing = 5
	default:
		t.Spacing = 4
	}
	return t
}

// WindowTheme builds a *ui.Theme aligned with the host context's appearance,
// OS text scale, and high-contrast preference without double-scaling.
func WindowTheme(c *ui.Context) *ui.Theme {
	p := ui.Untrack(c.Preferences)
	if p.TextScale > 0 {
		SetSystemTextScale(p.TextScale)
	} else {
		SetSystemTextScale(1.0)
	}
	dark := false
	if cur := ui.Untrack(c.Theme); cur != nil {
		dark = cur.Dark
	}
	t := Theme(dark)
	if p.HighContrast {
		t.Border = t.Border.Mix(t.Text, 0.45)
		t.BorderStrong = t.BorderStrong.Mix(t.Text, 0.45)
		t.TextMuted = t.TextMuted.Mix(t.Text, 0.40)
		t.Scrollbar = t.Scrollbar.Alpha(1.6)
	}
	return t
}

// Apply installs the AsterUI theme onto c for the current window.
func Apply(c *ui.Context) {
	c.SetTheme(WindowTheme(c))
}

// ApplyThemes registers AsterUI's light and dark themes onto c so the window
// automatically follows OS appearance switches.
func ApplyThemes(c *ui.Context) {
	c.SetThemes(LightTheme(), DarkTheme())
}

// CategoricalPalette returns an 8-color accessible scientific categorical palette
// for distinguishing samples, replicates, orthogonal factors, and groups.
func CategoricalPalette(dark bool) []s.Color {
	if dark {
		return []s.Color{
			s.Hex("#6b9cff"), // Cobalt
			s.Hex("#72c997"), // Emerald
			s.Hex("#e3b354"), // Amber
			s.Hex("#b28dff"), // Violet
			s.Hex("#f07c8b"), // Coral
			s.Hex("#57c5c2"), // Teal
			s.Hex("#8c9ae8"), // Indigo
			s.Hex("#d6986a"), // Terracotta
		}
	}
	return []s.Color{
		s.Hex("#3b6fd8"), // Cobalt
		s.Hex("#2f7a4f"), // Emerald
		s.Hex("#c47f17"), // Amber
		s.Hex("#7a49c4"), // Violet
		s.Hex("#c94a5a"), // Coral
		s.Hex("#1b8a88"), // Teal
		s.Hex("#5d6bb8"), // Indigo
		s.Hex("#9e6235"), // Terracotta
	}
}

// CategoricalColor maps an arbitrary label deterministically onto CategoricalPalette.
func CategoricalColor(key string, dark bool) s.Color {
	palette := CategoricalPalette(dark)
	if len(palette) == 0 {
		return Theme(dark).Accent
	}
	idx := 0
	for _, r := range key {
		idx = (idx*31 + int(r)) % len(palette)
	}
	if idx < 0 {
		idx = -idx
	}
	return palette[idx]
}

// GradientRampColor returns a perceptually uniform monotonic sequential color
// along [0, 1] in Oklab space (used by concentration / numeric factor heatmaps).
func GradientRampColor(tNorm float64, dark bool) s.Color {
	if tNorm < 0 {
		tNorm = 0
	}
	if tNorm > 1 {
		tNorm = 1
	}
	if dark {
		return s.Hex("#1e293b").MixOklab(s.Hex("#60a5fa"), float32(tNorm))
	}
	return s.Hex("#dbeafe").MixOklab(s.Hex("#1d4ed8"), float32(tNorm))
}
