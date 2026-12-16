package gallery

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/craft"
	"github.com/LLLin000/AsterUI/tokens"
)

func colorHexLabel(c s.Color) string {
	if c.A == 255 {
		return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02x%02x%02x · %d%%", c.R, c.G, c.B, int(float32(c.A)*100/255+0.5))
}

func renderTokensSection(tok tokens.Tokens, mobile bool) {
	// 1. 90/10 Monochrome Surfaces & Semantic Ink
	specimenCard(tok, "90/10 Monochrome Surfaces & Ink", fmt.Sprintf("Preset: %s · Density: %s", tok.Preset, tok.Density), func() {
		swatches := []struct {
			name string
			role string
			col  s.Color
		}{
			{"Canvas", "Base window paper", tok.Canvas},
			{"Surface", "Primary cards & panels", tok.Surface},
			{"Elevated", "Chrome & hover surface", tok.Elevated},
			{"RecessedWell", "Inset wells & tracks", tok.RecessedWell},
			{"SelectedRow", "Active row highlight", tok.SelectedRow},
			{"Border", "1px crisp hairline", tok.Border},
			{"Accent", "10% ink primary CTA", tok.Accent},
			{"Success", "Positive validation", tok.Success},
			{"Warning", "Caution indicator", tok.Warning},
			{"Danger", "Destructive / error", tok.Danger},
		}

		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(float32(tok.Spacing8))).Children(func() {
			tileW := float32(188)
			if mobile {
				tileW = 160
			}
			for _, sw := range swatches {
				sw := sw
				ui.Column().Style(
					s.Width(tileW),
					s.Padding(float32(tok.Spacing8)),
					s.Radius(float32(tok.ControlRadius)),
					s.Background(tok.Surface),
					s.BorderWidth(1),
					s.BorderColor(tok.BorderSubtle),
					s.Gap(float32(tok.Spacing4)),
				).Children(func() {
					ui.Box().Style(
						s.Width(s.Fill),
						s.Height(24),
						s.Radius(tok.InnerControlRadius(tok.Spacing8)),
						s.Background(sw.col),
						s.BorderWidth(1),
						s.BorderColor(tok.BorderSubtle),
					)
					ui.Column().Style(s.Gap(1)).Children(func() {
						ui.Text(sw.name).Style(
							s.FontSize(float32(tok.TextData)),
							s.FontWeight(s.Semibold),
							s.TextColor(tok.Text),
							s.SingleLine(true),
						)
						ui.Text(colorHexLabel(sw.col)).Style(
							s.FontSize(float32(tok.TextMeta)-1),
							s.FontFeatures("tnum"),
							s.TextColor(tok.TextMuted),
							s.SingleLine(true),
						)
						ui.Text(sw.role).Style(
							s.FontSize(float32(tok.TextMeta)-1),
							s.TextColor(tok.TextMuted),
							s.SingleLine(true),
							s.Ellipsis("…"),
						)
					})
				})
			}
		})
	})

	// 2. 4px Spacing Ruler & Four Corner Radii
	twoColLayout(tok, mobile, func() {
		specimenCard(tok, "Strict 4px Spacing Ruler", "Snap-to-4px grid", func() {
			steps := []struct {
				name string
				px   int
			}{
				{"Spacing4", tok.Spacing4},
				{"Spacing8", tok.Spacing8},
				{"Spacing12", tok.Spacing12},
				{"Spacing16", tok.Spacing16},
				{"Spacing20", tok.Spacing20},
				{"Spacing24", tok.Spacing24},
				{"Spacing32", tok.Spacing32},
				{"Spacing48", tok.Spacing48},
			}
			ui.Column().Style(s.Width(s.Fill), s.Gap(float32(tok.Spacing4))).Children(func() {
				for _, st := range steps {
					st := st
					barW := float32(st.px) * 3.2
					if mobile {
						barW = float32(st.px) * 2.2
					}
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(float32(tok.Spacing12))).Children(func() {
						ui.Text(st.name).Style(
							s.Width(82),
							s.FontSize(float32(tok.TextMeta)),
							s.TextColor(tok.TextMuted),
							s.SingleLine(true),
						)
						ui.Box().Style(
							s.Width(barW),
							s.Height(10),
							s.Radius(tok.InnerControlRadius(tok.Spacing4)),
							s.Background(tok.Accent),
						)
						ui.Spacer()
						ui.Text(fmt.Sprintf("%d px", st.px)).Style(
							s.FontSize(float32(tok.TextMeta)),
							s.FontFeatures("tnum"),
							s.FontWeight(s.Medium),
							s.TextColor(tok.Text),
							s.SingleLine(true),
						)
					})
				}
			})
		})
	}, func() {
		specimenCard(tok, "Four Corner Radii & Concentricity", "6 / 12 / 14 / 999 px", func() {
			radii := []struct {
				name string
				r    int
				use  string
			}{
				{"ControlRadius", tok.ControlRadius, "Buttons & inputs"},
				{"PanelRadius", tok.PanelRadius, "Cards & groups"},
				{"DialogRadius", tok.DialogRadius, "Modals & sheets"},
				{"PillRadius", tok.PillRadius, "Pills & badges"},
			}
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(float32(tok.Spacing8))).Children(func() {
				for _, rd := range radii {
					rd := rd
					ui.Column().Style(
						s.Grow(1),
						s.MinWidth(116),
						s.Padding(float32(tok.Spacing12)),
						s.Radius(float32(rd.r)),
						s.Background(tok.Elevated),
						s.BorderWidth(1),
						s.BorderColor(tok.BorderStrong),
						s.Align(s.Center),
						s.Gap(2),
					).Children(func() {
						ui.Text(fmt.Sprintf("%dpx", rd.r)).Style(
							s.FontSize(float32(tok.TextSection)),
							s.FontWeight(s.Bold),
							s.FontFeatures("tnum"),
							s.TextColor(tok.Text),
						)
						ui.Text(rd.name).Style(
							s.FontSize(float32(tok.TextMeta)),
							s.FontWeight(s.Medium),
							s.TextColor(tok.Text),
							s.SingleLine(true),
						)
						ui.Text(rd.use).Style(
							s.FontSize(float32(tok.TextMeta)-1),
							s.TextColor(tok.TextMuted),
							s.SingleLine(true),
						)
					})
				}
			})

			// Concentric radius demonstration
			pad := tok.Spacing4
			innerR := tok.InnerPanelRadius(pad)
			ui.Box().Style(
				s.Width(s.Fill),
				s.Padding(float32(pad)),
				s.Radius(float32(tok.PanelRadius)),
				s.Background(tok.RecessedWell),
				s.BorderWidth(1),
				s.BorderColor(tok.Border),
			).Children(func() {
				ui.Row().Style(
					s.Width(s.Fill),
					s.Padding(float32(tok.Spacing8), float32(tok.Spacing12)),
					s.Radius(innerR),
					s.Background(tok.Surface),
					s.BorderWidth(1),
					s.BorderColor(tok.BorderSubtle),
					s.Justify(s.SpaceBetween),
					s.Align(s.Center),
				).Children(func() {
					ui.Text("Concentric Nesting").Style(
						s.FontSize(float32(tok.TextMeta)),
						s.FontWeight(s.Medium),
						s.TextColor(tok.Text),
					)
					ui.Text(fmt.Sprintf("outer %d − pad %d = inner %.0fpx", tok.PanelRadius, pad, innerR)).Style(
						s.FontSize(float32(tok.TextMeta)),
						s.FontFeatures("tnum"),
						s.TextColor(tok.TextMuted),
					)
				})
			})
		})
	})

	// 3. Paper Typography + Tabular Numerals & Scientific Categorical Palette
	twoColLayout(tok, mobile, func() {
		specimenCard(tok, "Paper Typography & Tabular Numerals", "tnum enabled", func() {
			scales := []struct {
				token string
				size  int
				w     s.Weight
				text  string
			}{
				{"TextPage", tok.TextPage, s.Bold, "Editorial Heading"},
				{"TextSection", tok.TextSection, s.Semibold, "Section Title"},
				{"TextBody", tok.TextBody, s.Regular, "Readable scientific body copy"},
				{"TextData", tok.TextData, s.Medium, "Data row & control label"},
				{"TextMeta", tok.TextMeta, s.Regular, "Caption & secondary metadata"},
			}
			ui.Column().Style(s.Width(s.Fill), s.Gap(float32(tok.Spacing4))).Children(func() {
				for _, sc := range scales {
					sc := sc
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(float32(tok.Spacing8))).Children(func() {
						ui.Text(sc.text).Style(
							s.FontSize(float32(sc.size)),
							s.FontWeight(sc.w),
							s.TextColor(tok.Text),
							s.SingleLine(true),
							s.Ellipsis("…"),
							s.Grow(1),
							s.MinWidth(0),
						)
						ui.Text(fmt.Sprintf("%s · %dpx", sc.token, sc.size)).Style(
							s.FontSize(float32(tok.TextMeta)),
							s.FontFeatures("tnum"),
							s.TextColor(tok.TextMuted),
							s.NoShrink(true),
						)
					})
				}
			})

			craft.RecessedWell(tok).Style(
				s.Width(s.Fill),
				s.Padding(float32(tok.Spacing8), float32(tok.Spacing12)),
				s.Justify(s.SpaceBetween),
				s.Align(s.Center),
			).Children(func() {
				ui.Column().Style(s.Gap(2)).Children(func() {
					ui.Text("TABULAR NUMERALS (tnum)").Style(
						s.FontSize(float32(tok.TextMeta)-1),
						s.FontWeight(s.Semibold),
						s.TextColor(tok.TextMuted),
					)
					ui.Text("0123.45 µM   ·   9876.10 µM   ·   0042.00 µM").Style(
						s.FontSize(float32(tok.TextData)),
						s.FontWeight(s.Medium),
						s.FontFeatures("tnum"),
						s.TextColor(tok.Text),
					)
				})
			})
		})
	}, func() {
		specimenCard(tok, "Scientific Categorical Palette", "8-color accessible ramp", func() {
			names := []string{"Cobalt", "Emerald", "Amber", "Violet", "Coral", "Teal", "Indigo", "Terracotta"}
			pal := tokens.CategoricalPalette(tok.Dark)
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(float32(tok.Spacing8))).Children(func() {
				for i, col := range pal {
					i := i
					col := col
					lbl := fmt.Sprintf("Cat %d", i+1)
					if i < len(names) {
						lbl = names[i]
					}
					ui.Row().Style(
						s.Padding(float32(tok.Spacing4), float32(tok.Spacing8)),
						s.Radius(float32(tok.PillRadius)),
						s.Background(tok.Elevated),
						s.BorderWidth(1),
						s.BorderColor(tok.BorderSubtle),
						s.Align(s.Center),
						s.Gap(float32(tok.Spacing8)),
					).Children(func() {
						ui.Box().Style(
							s.Width(12),
							s.Height(12),
							s.Radius(float32(tok.PillRadius)),
							s.Background(col),
						)
						ui.Text(lbl).Style(
							s.FontSize(float32(tok.TextMeta)),
							s.FontWeight(s.Medium),
							s.TextColor(tok.Text),
						)
						ui.Text(colorHexLabel(col)).Style(
							s.FontSize(float32(tok.TextMeta)-1),
							s.FontFeatures("tnum"),
							s.TextColor(tok.TextMuted),
						)
					})
				}
			})

			ui.Column().Style(s.Width(s.Fill), s.Gap(float32(tok.Spacing4))).Children(func() {
				ui.Text("Sequential Concentration Gradient Ramp (0.0 → 1.0)").Style(
					s.FontSize(float32(tok.TextMeta)),
					s.TextColor(tok.TextMuted),
				)
				ui.Row().Style(
					s.Width(s.Fill),
					s.Radius(float32(tok.ControlRadius)),
					s.Overflow(s.Clip),
					s.BorderWidth(1),
					s.BorderColor(tok.BorderSubtle),
				).Children(func() {
					const steps = 9
					for i := 0; i < steps; i++ {
						tNorm := float64(i) / float64(steps-1)
						ui.Box().Style(
							s.Grow(1),
							s.Height(24),
							s.Background(tokens.GradientRampColor(tNorm, tok.Dark)),
						)
					}
				})
			})
		})
	})
}
