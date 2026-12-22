// Package gallery provides the runnable, museum-grade AsterUI showcase
// application covering tokens, motion & craft primitives, core Signals
// controls, data & overlays, and the 402x874 mobile specification.
package gallery

import (
	"os"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"

	"github.com/LLLin000/AsterUI/components"
	"github.com/LLLin000/AsterUI/craft"
	"github.com/LLLin000/AsterUI/icons/lucide"
	"github.com/LLLin000/AsterUI/motion"
	"github.com/LLLin000/AsterUI/tokens"
)

// Section identifies one of the 5 AsterUI Gallery sections.
type Section string

const (
	SectionTokens     Section = "tokens"
	SectionCraft      Section = "craft"
	SectionGeo        Section = "geo"
	SectionComponents Section = "components"
	SectionData       Section = "data"
	SectionMobile     Section = "mobile"
)

const mobileBreakpoint = float32(680)

// Options configures initial deterministic state for App.
type Options struct {
	Section Section
	Dark    *bool
	Density tokens.Density
}

type sectionMeta struct {
	ID       Section
	Label    string
	Short    string
	Title    string
	Subtitle string
	Icon     *ui.SVG
}

var allSections = []sectionMeta{
	{
		ID:       SectionTokens,
		Label:    "Tokens & Paper",
		Short:    "Tokens",
		Title:    "Tokens & Paper Typography",
		Subtitle: "90/10 monochrome surfaces, strict 4px spacing ruler, four corner radii, tabular numerals, and scientific categorical palette.",
		Icon:     lucide.Palette(),
	},
	{
		ID:       SectionCraft,
		Label:    "Motion & Craft",
		Short:    "Craft",
		Title:    "Motion & Craft Primitives",
		Subtitle: "Top-lit specular elevations, recessed wells, magnetic shared pills, digit rolls, scrubbable numbers, and safe-triangle menus.",
		Icon:     lucide.Sparkles(),
	},
	{
		ID:       SectionGeo,
		Label:    "Geo Primitives",
		Short:    "Geo",
		Title:    "Geometric Micro-Primitives",
		Subtitle: "GPU-vector status glyphs, inset-gap pie rings, ratio tubes, range gauges, replicate dot matrices, floating capsules, and step rails across all 4 material presets.",
		Icon:     lucide.Compass(),
	},
	{
		ID:       SectionComponents,
		Label:    "Core Controls",
		Short:    "Controls",
		Title:    "Core Signals Controls",
		Subtitle: "Fine-grained MyGo v1.0.0-beta.4 Signals controls styled exclusively with AsterUI tokens and Oklab motion.",
		Icon:     lucide.SlidersHorizontal(),
	},
	{
		ID:       SectionData,
		Label:    "Data & Overlays",
		Short:    "Data",
		Title:    "Data, Overlays & Layout",
		Subtitle: "Virtualized lists, tables, trees, split panes, hairline settings groups, multi-condition FilterBar, dialogs, toasts, and SidePeek.",
		Icon:     lucide.Layers(),
	},
	{
		ID:       SectionMobile,
		Label:    "Mobile 402×874",
		Short:    "Mobile",
		Title:    "Mobile 402×874 Spec",
		Subtitle: "Full-bleed Obsidian-style navigation bar, 48dp+ touch targets, hairline list groups, and SafeArea bottom sheets.",
		Icon:     lucide.Smartphone(),
	},
}

func normalizeSection(raw string) Section {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "craft":
		return SectionCraft
	case "geo":
		return SectionGeo
	case "components", "controls":
		return SectionComponents
	case "data", "overlays":
		return SectionData
	case "mobile":
		return SectionMobile
	default:
		return SectionTokens
	}
}

func metaFor(sec Section) sectionMeta {
	for _, m := range allSections {
		if m.ID == sec {
			return m
		}
	}
	return allSections[0]
}

func parseEnvBool(raw string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes", "dark":
		return true, true
	case "0", "false", "no", "light":
		return false, true
	default:
		return false, false
	}
}

type renderStateKey struct {
	Section Section
	Dark    bool
	Density tokens.Density
	Preset  tokens.Preset
	Mobile  bool
}

// App mounts the full AsterUI Gallery inside the current MyGo window or Tester.
func App(opts ...Options) {
	var opt Options
	if len(opts) > 0 {
		opt = opts[0]
	}

	initSection := SectionTokens
	if opt.Section != "" {
		initSection = normalizeSection(string(opt.Section))
	} else if envSec := os.Getenv("ASTERUI_GALLERY_SECTION"); envSec != "" {
		initSection = normalizeSection(envSec)
	}

	initDensity := tokens.DensityDefault
	if opt.Density != "" {
		initDensity = tokens.NormalizeDensity(opt.Density)
	}
	tokens.SetActiveLook(tokens.PresetPaper, true)
	tokens.SetActiveDensity(initDensity)

	c := ui.Current()
	tokens.ApplyThemes(c)

	// -1 = follow host theme (c.Theme().Dark), 0 = explicit light, 1 = explicit dark
	darkOverrideInit := -1
	if opt.Dark != nil {
		if *opt.Dark {
			darkOverrideInit = 1
		} else {
			darkOverrideInit = 0
		}
	} else if envDark, ok := parseEnvBool(os.Getenv("ASTERUI_GALLERY_DARK")); ok {
		if envDark {
			darkOverrideInit = 1
		} else {
			darkOverrideInit = 0
		}
	}
	if darkOverrideInit >= 0 {
		c.SetTheme(tokens.ThemeFor(tokens.PresetPaper, darkOverrideInit == 1, true))
	}

	sectionSig := ui.NewSignal(initSection)
	darkOverrideSig := ui.NewSignal(darkOverrideInit)
	densitySig := ui.NewSignal(initDensity)
	presetSig := ui.NewSignal(tokens.PresetPaper)

	isDarkNow := func() bool {
		if ov := darkOverrideSig.Get(); ov >= 0 {
			return ov == 1
		}
		if th := c.Theme(); th != nil {
			return th.Dark
		}
		return false
	}

	isDarkPeek := func() bool {
		if ov := darkOverrideSig.Peek(); ov >= 0 {
			return ov == 1
		}
		if th := c.Theme(); th != nil {
			return th.Dark
		}
		return false
	}

	applyLook := func(preset tokens.Preset, density tokens.Density, darkOverride int) {
		tokens.SetActiveLook(preset, true)
		tokens.SetActiveDensity(density)
		if darkOverride >= 0 {
			c.SetTheme(tokens.ThemeFor(preset, darkOverride == 1, true))
		} else {
			c.SetThemes(
				tokens.ThemeFor(preset, false, true),
				tokens.ThemeFor(preset, true, true),
			)
		}
	}

	toggleDark := func() {
		next := !isDarkPeek()
		ov := 0
		if next {
			ov = 1
		}
		darkOverrideSig.Set(ov)
		applyLook(presetSig.Peek(), densitySig.Peek(), ov)
	}

	setDensity := func(d tokens.Density) {
		nd := tokens.NormalizeDensity(d)
		densitySig.Set(nd)
		applyLook(presetSig.Peek(), nd, darkOverrideSig.Peek())
	}

	setPreset := func(p tokens.Preset) {
		presetSig.Set(p)
		applyLook(p, densitySig.Peek(), darkOverrideSig.Peek())
	}

	isMobileNow := func() bool {
		w := c.Size().Get().Width
		return w > 0 && w < mobileBreakpoint
	}

	currentKey := func() renderStateKey {
		return renderStateKey{
			Section: sectionSig.Get(),
			Dark:    isDarkNow(),
			Density: densitySig.Get(),
			Preset:  presetSig.Get(),
			Mobile:  isMobileNow(),
		}
	}

	// Install root toast viewport once.
	components.Toasts()

	// Persistent state across section/theme switches so interactions survive navigation.
	state := newGalleryDemoState()

	cmdItems := []command.Item{
		{ID: "sec:tokens", Title: "Go to Tokens & Paper", Detail: "90/10 surfaces, spacing & palette", Keywords: "navigation tokens paper"},
		{ID: "sec:craft", Title: "Go to Motion & Craft", Detail: "ScrubNumber, ContextMenu, SharedPill", Keywords: "navigation craft scrub"},
		{ID: "sec:geo", Title: "Go to Geo Primitives", Detail: "StatusGlyph, ProgressRing, RatioBar, RangeGauge", Keywords: "navigation geo primitives"},
		{ID: "sec:components", Title: "Go to Core Controls", Detail: "Signals buttons, inputs & tabs", Keywords: "navigation controls"},
		{ID: "sec:data", Title: "Go to Data & Overlays", Detail: "ChartPlot, Split, Table, Tree & SidePeek", Keywords: "navigation data chart split"},
		{ID: "sec:mobile", Title: "Go to Mobile 402×874", Detail: "SafeArea & MobileSheet spec", Keywords: "navigation mobile"},
		{ID: "act:theme", Title: "Toggle Light / Dark Paper", Detail: "Switch monochrome paper polarity", Keywords: "theme dark light"},
		{ID: "act:compact", Title: "Set Compact Density", Detail: "Tighten 4px spacing tier", Keywords: "density compact"},
		{ID: "act:default", Title: "Set Default Density", Detail: "Restore standard 4px spacing tier", Keywords: "density default"},
	}
	components.CommandPalette(state.cmdPalette, cmdItems, func(id string) {
		state.lastCommand.Set(id)
		switch id {
		case "sec:tokens":
			sectionSig.Set(SectionTokens)
		case "sec:craft":
			sectionSig.Set(SectionCraft)
		case "sec:geo":
			sectionSig.Set(SectionGeo)
		case "sec:components":
			sectionSig.Set(SectionComponents)
		case "sec:data":
			sectionSig.Set(SectionData)
		case "sec:mobile":
			sectionSig.Set(SectionMobile)
		case "act:theme":
			toggleDark()
		case "act:compact":
			setDensity(tokens.DensityCompact)
		case "act:default":
			setDensity(tokens.DensityDefault)
		}
		components.PushToast(ui.Toast{
			Title:       "Command Executed",
			Description: id,
			Type:        "info",
		})
	})

	ui.DynamicOn(currentKey, func(k renderStateKey) {
		tok := tokens.TokensForConfig(k.Preset, k.Density, k.Dark, true, 1.0)
		if k.Mobile {
			renderMobileShell(tok, k, sectionSig, toggleDark, setDensity, setPreset, state)
			return
		}
		renderDesktopShell(tok, k, sectionSig, toggleDark, setDensity, setPreset, state)
	})
}

func renderDesktopShell(
	tok tokens.Tokens,
	k renderStateKey,
	sectionSig *ui.Signal[Section],
	toggleDark func(),
	setDensity func(tokens.Density),
	setPreset func(tokens.Preset),
	state *galleryDemoState,
) {
	meta := metaFor(k.Section)
	densitySig := ui.NewSignal(k.Density)
	ui.Watch(densitySig.Get, func(v, prev tokens.Density) {
		if v != prev {
			setDensity(v)
		}
	})

	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		tokens.CanvasStyle(tok),
	).Children(func() {
		// Left Navigation Sidebar
		ui.Column().Role(ui.RoleNavigation).Style(
			s.Width(224),
			s.Height(s.Fill),
			s.NoShrink(true),
			s.Background(tok.SidebarBackground),
			s.BorderWidth(0, 1, 0, 0),
			s.BorderColor(tok.BorderSubtle),
			s.Padding(float32(tok.Spacing16), float32(tok.Spacing12)),
			s.Gap(float32(tok.Spacing16)),
		).Children(func() {
			// Brand header
			ui.Column().Style(
				s.Padding(float32(tok.Spacing4), float32(tok.Spacing8)),
				s.Gap(2),
			).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
					ui.Text("AsterUI").Style(
						s.FontSize(float32(tok.TextSection)),
						s.FontWeight(s.Bold),
						s.TextColor(tok.Text),
					)
					components.Badge("v1.0", components.BadgeNeutral)
				})
				ui.Text("90/10 Paper · Signals UIKit").Style(
					s.FontSize(float32(tok.TextMeta)),
					s.TextColor(tok.TextMuted),
					s.SingleLine(true),
				)
			})

			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(tok.HairlineDivider))

			// 5 Section items
			ui.Column().Style(s.Width(s.Fill), s.Gap(float32(tok.Spacing4))).Children(func() {
				ui.Text("SECTIONS").Style(
					s.Padding(0, float32(tok.Spacing8)),
					s.FontSize(float32(tok.TextMeta)-1),
					s.FontWeight(s.Semibold),
					s.TextColor(tok.TextMuted),
				)
				for _, sec := range allSections {
					sec := sec
					selected := sec.ID == k.Section
					craft.ListItem(tok, craft.ListItemOptions{
						Label:    sec.Label,
						Title:    sec.Label,
						Selected: selected,
						StartSlot: func() {
							col := tok.TextMuted
							if selected {
								col = tok.Accent
							}
							craft.IconBox(tok, sec.Icon, col)
						},
						OnClick: func() {
							sectionSig.Set(sec.ID)
						},
					})
				}
			})

			ui.Spacer()

			// Sidebar footer: paper preset + package info
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(tok.HairlineDivider))
			ui.Column().Style(s.Width(s.Fill), s.Gap(float32(tok.Spacing8)), s.Padding(0, float32(tok.Spacing4))).Children(func() {
				ui.Text("SURFACE PRESET").Style(
					s.FontSize(float32(tok.TextMeta)-1),
					s.FontWeight(s.Semibold),
					s.TextColor(tok.TextMuted),
				)
				presetSig := ui.NewSignal(k.Preset)
				ui.Watch(presetSig.Get, func(v, prev tokens.Preset) {
					if v != prev {
						setPreset(v)
					}
				})
				presetItems := [][]craft.SharedPillOption[tokens.Preset]{
					{
						{Value: tokens.PresetPaper, Label: "Paper"},
						{Value: tokens.PresetWarm, Label: "Warm"},
					},
					{
						{Value: tokens.PresetAmber, Label: "Amber"},
						{Value: tokens.PresetZinc, Label: "Zinc"},
					},
				}
				trayBg := tok.Elevated
				if tok.Dark {
					trayBg = tok.Surface
				}
				ui.Column().Role(ui.RoleRadioGroup).Label("Surface Preset").Style(
					s.Width(s.Fill),
					s.Padding(float32(tok.Spacing4)*0.5),
					s.Gap(float32(tok.Spacing4)*0.5),
					s.Radius(float32(tok.PanelRadius)),
					s.Background(trayBg),
					s.BorderWidth(1),
					s.BorderColor(tok.Line1),
				).Children(func() {
					for _, row := range presetItems {
						row := row
						ui.Row().Style(s.Width(s.Fill), s.Gap(float32(tok.Spacing4)*0.5)).Children(func() {
							for _, it := range row {
								it := it
								active := it.Value == k.Preset
								bg := s.Transparent
								bd := s.Transparent
								fg := tok.TextMuted
								fw := s.Regular
								if active {
									bg = tok.Surface
									if tok.Dark {
										bg = tok.Elevated
									}
									bd = tok.Line2
									fg = tok.Text
									fw = s.Semibold
								}
								ui.ButtonBase().Role(ui.RoleRadio).Label(it.Label).Checked(active).OnClick(func() {
									presetSig.Set(it.Value)
								}).Style(
									s.Grow(1),
									s.Basis(0),
									s.MinWidth(0),
									s.Height(24),
									s.Radius(float32(tok.ControlRadius)),
									s.Background(bg),
									s.BorderWidth(1),
									s.BorderColor(bd),
									s.Align(s.Center),
									s.Justify(s.Center),
								).Children(func() {
									ui.Text(it.Label).Style(
										s.FontSize(float32(tok.TextMeta)),
										s.FontWeight(fw),
										s.TextColor(fg),
										s.SingleLine(true),
									)
								})
							}
						})
					}
				})

				ui.Text("mygo v1.0.0-beta.4").Style(
					s.FontSize(float32(tok.TextMeta)-1),
					s.FontFeatures("tnum"),
					s.TextColor(tok.TextMuted),
				)
			})
		})

		// Right Workspace Column
		ui.Column().Style(
			s.Grow(1),
			s.MinWidth(0),
			s.Height(s.Fill),
		).Children(func() {
			// Top Toolbar
			ui.Row().Style(
				s.Width(s.Fill),
				s.MinHeight(48),
				s.NoShrink(true),
				s.Padding(float32(tok.Spacing8), float32(tok.Spacing24)),
				s.Background(tok.Surface),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(tok.BorderSubtle),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				s.Gap(float32(tok.Spacing16)),
			).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(float32(tok.Spacing8))).Children(func() {
					craft.IconBoxSized(tok, meta.Icon, float32(tok.IconBoxSize), float32(tok.IconSm), tok.TextMuted)
					ui.Text("AsterUI").Style(
						s.FontSize(float32(tok.TextData)),
						s.TextColor(tok.TextMuted),
						s.SingleLine(true),
					)
					ui.Text("/").Style(
						s.FontSize(float32(tok.TextData)),
						s.TextColor(tok.TextPlaceholder),
					)
					ui.Text(meta.Label).Style(
						s.FontSize(float32(tok.TextData)),
						s.FontWeight(s.Semibold),
						s.TextColor(tok.Text),
						s.SingleLine(true),
					)
				})

				ui.Row().Style(s.Align(s.Center), s.Gap(float32(tok.Spacing12)), s.NoShrink(true)).Children(func() {
					craft.SharedPill(tok, densitySig, []craft.SharedPillOption[tokens.Density]{
						{Value: tokens.DensityCompact, Label: "Compact"},
						{Value: tokens.DensityDefault, Label: "Default"},
						{Value: tokens.DensityComfortable, Label: "Comfortable"},
					}, craft.SharedPillOptions{Compact: true, Label: "Density"})

					themeLabel := "Dark"
					themeIcon := lucide.Moon()
					if k.Dark {
						themeLabel = "Light"
						themeIcon = lucide.Sun()
					}
					components.ButtonWith(themeLabel, components.ButtonOptions{
						Variant:     components.ButtonSecondary,
						LeadingIcon: themeIcon,
					}).Label("Toggle Theme").OnClick(toggleDark)
				})
			})

			// Scrollable Section Canvas
			ui.ScrollView().Style(
				s.Width(s.Fill),
				s.Grow(1),
				s.MinHeight(0),
			).Children(func() {
				ui.Column().Style(
					s.Width(s.Fill),
					s.Padding(float32(tok.Spacing16), float32(tok.Spacing24), float32(tok.Spacing20), float32(tok.Spacing24)),
					s.Gap(float32(tok.Spacing12)),
				).Children(func() {
					renderSectionHeader(tok, meta)
					renderSectionContent(tok, k.Section, false, state)
				})
			})
		})
	})
}

func renderMobileShell(
	tok tokens.Tokens,
	k renderStateKey,
	sectionSig *ui.Signal[Section],
	toggleDark func(),
	setDensity func(tokens.Density),
	_ func(tokens.Preset),
	state *galleryDemoState,
) {
	meta := metaFor(k.Section)
	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		tokens.CanvasStyle(tok),
	).Children(func() {
		// Compact Mobile Gallery Header
		ui.Column().Style(
			s.Width(s.Fill),
			s.NoShrink(true),
			s.Background(tok.Surface),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(tok.BorderSubtle),
		).Children(func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Padding(float32(tok.Spacing8), float32(tok.Spacing12)),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				s.Gap(float32(tok.Spacing8)),
			).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(float32(tok.Spacing8))).Children(func() {
					ui.Text("AsterUI").Style(
						s.FontSize(float32(tok.TextBody)),
						s.FontWeight(s.Bold),
						s.TextColor(tok.Text),
					)
					components.Badge("402×874", components.BadgeNeutral)
				})
				ui.Row().Style(s.Align(s.Center), s.Gap(float32(tok.Spacing4))).Children(func() {
					nextDensity := tokens.DensityCompact
					dLabel := "Default"
					switch k.Density {
					case tokens.DensityCompact:
						nextDensity = tokens.DensityDefault
						dLabel = "Compact"
					case tokens.DensityDefault:
						nextDensity = tokens.DensityComfortable
						dLabel = "Default"
					case tokens.DensityComfortable:
						nextDensity = tokens.DensityCompact
						dLabel = "Comfy"
					}
					components.Button(dLabel, components.ButtonGhost).Label("Cycle Density").OnClick(func() {
						setDensity(nextDensity)
					})
					themeIcon := lucide.Moon()
					if k.Dark {
						themeIcon = lucide.Sun()
					}
					components.IconButton(themeIcon, "Toggle Theme", components.ButtonGhost).OnClick(toggleDark)
				})
			})

			// Horizontal section strip
			ui.Row().Style(
				s.Width(s.Fill),
				s.Padding(0, float32(tok.Spacing8), float32(tok.Spacing8), float32(tok.Spacing8)),
				s.Gap(float32(tok.Spacing4)),
			).Children(func() {
				for _, sec := range allSections {
					sec := sec
					active := sec.ID == k.Section
					bg := s.Transparent
					fg := tok.TextMuted
					bd := s.Transparent
					if active {
						bg = tok.SelectedRow
						fg = tok.Text
						bd = tok.Border
					}
					ui.ButtonBase().Label(sec.Label).OnClick(func() {
						sectionSig.Set(sec.ID)
					}).Style(
						motion.TactilePress(),
						s.Grow(1),
						s.MinWidth(0),
						s.MinHeight(32),
						s.Padding(float32(tok.Spacing4), float32(tok.Spacing4)),
						s.Radius(float32(tok.ControlRadius)),
						s.Background(bg),
						s.BorderWidth(1),
						s.BorderColor(bd),
						s.Align(s.Center),
						s.Justify(s.Center),
					).Children(func() {
						ui.Text(sec.Short).Style(
							s.FontSize(float32(tok.TextMeta)),
							s.TextColor(fg),
							s.SingleLine(true),
						)
					})
				}
			})
		})

		ui.ScrollView().Style(
			s.Width(s.Fill),
			s.Grow(1),
			s.MinHeight(0),
		).Children(func() {
			if k.Section == SectionMobile {
				// Full-bleed mobile spec layout
				renderMobileSection(tok, state)
				return
			}
			ui.Column().Style(
				s.Width(s.Fill),
				s.Padding(float32(tok.Spacing16)),
				s.Gap(float32(tok.Spacing12)),
			).Children(func() {
				renderSectionHeader(tok, meta)
				renderSectionContent(tok, k.Section, true, state)
			})
		})
	})
}

func renderSectionHeader(tok tokens.Tokens, meta sectionMeta) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(float32(tok.Spacing4))).Children(func() {
		ui.Text(meta.Title).Style(
			s.FontSize(float32(tok.TextPage)),
			s.FontWeight(s.Bold),
			s.TextColor(tok.Text),
		)
		ui.Text(meta.Subtitle).Style(
			s.FontSize(float32(tok.TextData)),
			s.TextColor(tok.TextMuted),
		)
	})
}

func renderSectionContent(tok tokens.Tokens, sec Section, mobile bool, state *galleryDemoState) {
	switch sec {
	case SectionCraft:
		renderCraftSection(tok, mobile, state)
	case SectionGeo:
		renderGeoSection(tok, mobile, state)
	case SectionComponents:
		renderComponentsSection(tok, mobile, state)
	case SectionData:
		renderDataSection(tok, mobile, state)
	case SectionMobile:
		renderMobileSection(tok, state)
	default:
		renderTokensSection(tok, mobile)
	}
}

// specimenCard renders a calm 90/10 specimen card with title and optional right meta.
func specimenCard(tok tokens.Tokens, title, meta string, body func()) ui.Element {
	card := craft.ElevationCard(tok).Style(
		s.Width(s.Fill),
		s.Padding(float32(tok.Spacing12), float32(tok.Spacing16)),
		s.Gap(float32(tok.Spacing8)),
	)
	card.Children(func() {
		if title != "" {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				s.Gap(float32(tok.Spacing8)),
			).Children(func() {
				ui.Text(title).Style(
					s.FontSize(float32(tok.TextSection)),
					s.FontWeight(s.Semibold),
					s.TextColor(tok.Text),
				)
				if meta != "" {
					ui.Text(meta).Style(
						s.FontSize(float32(tok.TextMeta)),
						s.FontFeatures("tnum"),
						s.TextColor(tok.TextMuted),
						s.SingleLine(true),
					)
				}
			})
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(tok.HairlineDivider))
		}
		if body != nil {
			body()
		}
	})
	return card
}

// twoColLayout places left and right columns side-by-side on desktop, stacked on mobile.
func twoColLayout(tok tokens.Tokens, mobile bool, left, right func()) {
	if mobile {
		ui.Column().Style(s.Width(s.Fill), s.Gap(float32(tok.Spacing12))).Children(func() {
			left()
			right()
		})
		return
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(float32(tok.Spacing16)), s.Align(s.Stretch)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(left)
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(right)
	})
}

type galleryDemoState struct {
	// Section 2: Craft
	pillMode       *ui.Signal[string]
	rollCount      *ui.Signal[int]
	scrubExposure  *ui.Signal[float64]
	selectedRowID  *ui.Signal[string]
	lastMenuAction *ui.Signal[string]

	// Section Geo
	geoMode *ui.Signal[string]
	geoZoom *ui.Signal[string]

	// Section 3: Components
	chkTelemetry *ui.Signal[bool]
	chkAutosave  *ui.Signal[bool]
	swSnap       *ui.Signal[bool]
	swReduce     *ui.Signal[bool]
	sliderVal    *ui.Signal[float64]
	boxText      *ui.Signal[string]
	numReplicates *ui.Signal[float64]
	selectPreset *ui.Signal[string]
	tags         *ui.Signal[[]string]
	segTab       *ui.Signal[int]
	hlTab        *ui.Signal[int]
	crumbIdx     *ui.Signal[int]
	collapsible  *ui.Signal[bool]

	// Section 4: Data & Overlays
	filterState  *craft.FilterBarState
	cmdPalette   *command.State
	lastCommand  *ui.Signal[string]
	splitSize    *ui.Signal[float32]
	listSelected *ui.Signal[string]
	tableSel     *ui.Signal[string]
	treeSel      *ui.Signal[string]
	treeExpanded *ui.Set[string]
	dialogOpen   *ui.Signal[bool]
	popoverOpen  *ui.Signal[bool]
	sidePeekOpen *ui.Signal[bool]
	setAutoSync  *ui.Signal[bool]
	setExportFmt *ui.Signal[string]

	// Section 5: Mobile
	mobileSheetOpen *ui.Signal[bool]
	mobileStatus    *ui.Signal[string]
}

func newGalleryDemoState() *galleryDemoState {
	exp := ui.NewSet("asterui")
	fState := craft.NewFilterBarState()
	fState.ToggleFilter("status", "active")

	pal := components.NewCommandPaletteState()
	pal.Label = "Gallery Commands"

	return &galleryDemoState{
		pillMode:       ui.NewSignal("overview"),
		rollCount:      ui.NewSignal(1042),
		scrubExposure:  ui.NewSignal(125.0),
		selectedRowID:  ui.NewSignal("run-01"),
		lastMenuAction: ui.NewSignal("Right-click card or press Shift+F10"),

		geoMode: ui.NewSignal("run"),
		geoZoom: ui.NewSignal("overview"),

		chkTelemetry:  ui.NewSignal(true),
		chkAutosave:   ui.NewSignal(false),
		swSnap:        ui.NewSignal(true),
		swReduce:      ui.NewSignal(false),
		sliderVal:     ui.NewSignal(64.0),
		boxText:       ui.NewSignal("HeLa Dose-Response Assay"),
		numReplicates: ui.NewSignal(3.0),
		selectPreset:  ui.NewSignal("PresetPaper"),
		tags:          ui.NewSignalFunc([]string{"signals", "mygo", "90-10"}, slices.Equal[[]string]),
		segTab:        ui.NewSignal(0),
		hlTab:         ui.NewSignal(0),
		crumbIdx:      ui.NewSignal(2),
		collapsible:   ui.NewSignal(true),

		filterState:  fState,
		cmdPalette:   pal,
		lastCommand:  ui.NewSignal("none"),
		splitSize:    ui.NewSignal(float32(180)),
		listSelected: ui.NewSignal("plate-01"),
		tableSel:     ui.NewSignal("EXP-01"),
		treeSel:      ui.NewSignal("tokens.go"),
		treeExpanded: exp,
		dialogOpen:   ui.NewSignal(false),
		popoverOpen:  ui.NewSignal(false),
		sidePeekOpen: ui.NewSignal(false),
		setAutoSync:  ui.NewSignal(true),
		setExportFmt: ui.NewSignal("csv"),

		mobileSheetOpen: ui.NewSignal(false),
		mobileStatus:    ui.NewSignal("Ready · 48dp touch targets verified"),
	}
}
