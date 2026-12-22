package gallery

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/geo"
	"github.com/LLLin000/AsterUI/icons/lucide"
	"github.com/LLLin000/AsterUI/tokens"
)

func renderGeoSection(tok tokens.Tokens, mobile bool, state *galleryDemoState) {
	// 1. StatusGlyph & ProgressRing
	twoColLayout(tok, mobile, func() {
		specimenCard(tok, "StatusGlyph", "GPU-vector status vocabulary", func() {
			items := []struct {
				label string
				state geo.StatusState
				opts  []geo.StatusOption
			}{
				{"Draft", geo.StatusDraft, nil},
				{"Planned", geo.StatusPlanned, nil},
				{"Active (50%)", geo.StatusActive, []geo.StatusOption{geo.WithStatusProgress(0.50)}},
				{"Done (quiet)", geo.StatusDone, nil},
				{"Done (QC pass)", geo.StatusDone, []geo.StatusOption{geo.WithSignalDone()}},
				{"Excluded", geo.StatusExcluded, nil},
				{"Blocked", geo.StatusBlocked, nil},
				{"Overdue", geo.StatusOverdue, nil},
				{"Danger", geo.StatusDanger, nil},
				{"Locked", geo.StatusLocked, nil},
			}
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(float32(tok.Spacing8))).Children(func() {
				for _, it := range items {
					it := it
					ui.Row().Style(
						s.Padding(float32(tok.Spacing4), float32(tok.Spacing8)),
						s.Radius(float32(tok.PillRadius)),
						s.Background(tok.Elevated),
						s.BorderWidth(1),
						s.BorderColor(tok.BorderSubtle),
						s.Align(s.Center),
						s.Gap(float32(tok.Spacing4)),
					).Children(func() {
						geo.StatusGlyph(tok, it.state, append(it.opts, geo.WithStatusBoxSize(float32(tok.IconBoxSize)))...)
						ui.Text(it.label).Style(
							s.FontSize(float32(tok.TextMeta)),
							s.TextColor(tok.Text),
							s.SingleLine(true),
						)
					})
				}
			})
		})
	}, func() {
		specimenCard(tok, "ProgressRing", "StylePie (2px inset gap) & StyleRing (Trim)", func() {
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(float32(tok.Spacing16)), s.Align(s.Center)).Children(func() {
				for _, frac := range []float32{0.18, 0.42, 0.72, 1.0} {
					f := frac
					ui.Row().Style(s.Align(s.Center), s.Gap(float32(tok.Spacing8))).Children(func() {
						geo.ProgressRing(tok, f, geo.WithProgressSize(20), geo.WithProgressLabel(fmt.Sprintf("Pie %d%%", int(f*100))))
						ui.Text(fmt.Sprintf("%d%%", int(f*100))).Style(
							s.FontSize(float32(tok.TextMeta)),
							s.FontFeatures("tnum"),
							s.TextColor(tok.TextMuted),
						)
					})
				}
				ui.Row().Style(s.Align(s.Center), s.Gap(float32(tok.Spacing8))).Children(func() {
					geo.ProgressRing(tok, 0.65, geo.WithProgressStyle(geo.StyleRing), geo.WithProgressSize(28), geo.WithProgressLabel("Timer Ring"))
					geo.ProgressRing(tok, 0.88, geo.WithProgressStyle(geo.StyleRing), geo.WithCountdownWarn(true), geo.WithProgressSize(28), geo.WithProgressLabel("Timer Warning"))
					ui.Text("Timer").Style(
						s.FontSize(float32(tok.TextMeta)),
						s.TextColor(tok.TextMuted),
					)
				})
			})
		})
	})

	// 2. RatioBar & RangeGauge
	twoColLayout(tok, mobile, func() {
		specimenCard(tok, "RatioBar", "Trace ≥2px minimum + dashed overfill cap", func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(float32(tok.Spacing12))).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(float32(tok.Spacing4))).Children(func() {
					ui.Text("Master Mix (78% buffer / 20.5% reagent / 1.5% enzyme trace)").Style(
						s.FontSize(float32(tok.TextMeta)),
						s.TextColor(tok.TextMuted),
					)
					geo.RatioBar(tok, []geo.RatioSegment{
						{Fraction: 0.78, Color: tok.TextMuted.Alpha(0.55), Label: "Buffer"},
						{Fraction: 0.205, Color: tok.Accent, Label: "Reagent"},
						{Fraction: 0.015, Color: tok.Warning, Label: "Enzyme"},
					}, geo.WithRatioLabel("Master Mix Ratio"))
				})
				ui.Column().Style(s.Width(s.Fill), s.Gap(float32(tok.Spacing4))).Children(func() {
					ui.Text("With +12% overfill dead-volume cap").Style(
						s.FontSize(float32(tok.TextMeta)),
						s.TextColor(tok.TextMuted),
					)
					geo.RatioBar(tok, []geo.RatioSegment{
						{Fraction: 0.62, Color: tok.TextMuted.Alpha(0.65), Label: "Base"},
						{Fraction: 0.38, Color: tok.Success, Label: "Sample"},
					}, geo.WithOverfill(0.12), geo.WithRatioLabel("Overfill Ratio"))
				})
			})
		})
	}, func() {
		specimenCard(tok, "RangeGauge", "5px capsule track + [LLOQ, ULOQ] ticks + elevated orb", func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(float32(tok.Spacing8))).Children(func() {
				rows := []struct {
					label string
					val   float32
					flag  geo.RangeFlag
				}{
					{"In-Range", 62, geo.RangeIn},
					{"Below LLOQ", 4, geo.RangeBelow},
					{"Above ULOQ", 118, geo.RangeAbove},
				}
				for _, rw := range rows {
					rw := rw
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(float32(tok.Spacing12))).Children(func() {
						ui.Text(rw.label).Style(
							s.Width(84),
							s.NoShrink(true),
							s.FontSize(float32(tok.TextMeta)),
							s.TextColor(tok.TextMuted),
						)
						geo.RangeGauge(tok, rw.val, 20, 90, geo.WithOutOfRangeState(rw.flag), geo.WithRangeLabel(rw.label))
					})
				}
			})
		})
	})

	// 3. DotMatrix & DensityMeter
	twoColLayout(tok, mobile, func() {
		specimenCard(tok, "DotMatrix", "n clusters × rep dots (auto pseudoreplication guard)", func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(float32(tok.Spacing8))).Children(func() {
				rows := []struct {
					label string
					n, k  int
					role  geo.DotRole
				}{
					{"Control (n=3×3)", 3, 3, geo.DotControl},
					{"Treatment (n=4×2)", 4, 2, geo.DotTreatment},
					{"Blank (n=2×3)", 2, 3, geo.DotBlank},
					{"Pseudoreplication (n=1×9)", 1, 9, geo.DotTreatment},
				}
				for _, rw := range rows {
					rw := rw
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(float32(tok.Spacing8))).Children(func() {
						ui.Text(rw.label).Style(
							s.FontSize(float32(tok.TextMeta)),
							s.FontFeatures("tnum"),
							s.TextColor(tok.TextMuted),
						)
						geo.DotMatrix(tok, rw.n, rw.k, geo.WithRole(rw.role), geo.WithDotLabel(rw.label))
					})
				}
			})
		})
	}, func() {
		specimenCard(tok, "DensityMeter", "Fluid capsule & discrete N-bar meters", func() {
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(float32(tok.Spacing16)), s.Align(s.Center)).Children(func() {
				for _, v := range []float32{0.82, 0.48, 0.18} {
					v := v
					ui.Row().Style(s.Align(s.Center), s.Gap(float32(tok.Spacing8))).Children(func() {
						geo.DensityMeter(tok, v, geo.WithDensityLabel(fmt.Sprintf("Fluid %d%%", int(v*100))))
						ui.Text(fmt.Sprintf("%d%%", int(v*100))).Style(
							s.FontSize(float32(tok.TextMeta)),
							s.FontFeatures("tnum"),
							s.TextColor(tok.TextMuted),
						)
					})
				}
				ui.Row().Style(s.Align(s.Center), s.Gap(float32(tok.Spacing8))).Children(func() {
					geo.DensityMeter(tok, 0.65, geo.WithDensityStyle(geo.DensityDiscrete), geo.WithDensityBars(5), geo.WithDensityWidth(44), geo.WithDensityLabel("Discrete 65%"))
					geo.DensityMeter(tok, 0.20, geo.WithDensityStyle(geo.DensityDiscrete), geo.WithDensityBars(5), geo.WithDensityWidth(44), geo.WithDensityLabel("Discrete 20%"))
				})
			})
		})
	})

	// 4. SegmentIconBar (all 3 modes)
	specimenCard(tok, "SegmentIconBar", "ModeActiveExpanded (1.A) · ModeIconOnly · ModeAlwaysLabel", func() {
		segOpts := []geo.SegmentIconOption[string]{
			{Value: "edit", Icon: lucide.Pencil(), Label: "编辑", Short: "编辑"},
			{Value: "run", Icon: lucide.FlaskConical(), Label: "执行", Short: "执行"},
			{Value: "review", Icon: lucide.RotateCcwClock(), Label: "回顾", Short: "回顾"},
			{Value: "guide", Icon: lucide.BookOpen(), Label: "手册", Short: "手册"},
		}
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(float32(tok.Spacing16)), s.Align(s.Center)).Children(func() {
			geo.SegmentIconBar(tok, state.geoMode, segOpts, geo.WithSegmentLabel("Active Expanded Mode"))
			geo.SegmentIconBar(tok, state.geoZoom, []geo.SegmentIconOption[string]{
				{Value: "overview", Icon: lucide.LayoutGrid(), Label: "概览"},
				{Value: "focus", Icon: lucide.Crosshair(), Label: "聚焦"},
				{Value: "full", Icon: lucide.FileText(), Label: "全文"},
			}, geo.WithSegmentMode(geo.ModeIconOnly), geo.WithSegmentLabel("Semantic Zoom"))
			geo.SegmentIconBar(tok, state.geoMode, segOpts[:3], geo.WithSegmentMode(geo.ModeAlwaysLabel), geo.WithSegmentLabel("Always Label Mode"))
		})
	})

	// 5. StepRail (horizontal QC gate chain + vertical outline rail)
	twoColLayout(tok, mobile, func() {
		specimenCard(tok, "StepRail (Horizontal)", "QC Gate decision chain", func() {
			geo.StepRail(tok, []geo.StepRailNode{
				{Label: "Prepare", Meta: "100%", State: geo.StatusDone},
				{Label: "Mix", Meta: "100%", State: geo.StatusDone},
				{Label: "Incubate", Meta: "62%", State: geo.StatusActive, Progress: 0.62, Active: true},
				{Label: "QC Gate", Meta: "Pending", State: geo.StatusPlanned},
			}, geo.WithStepRailLabel("QC Gate Chain"))
		})
	}, func() {
		specimenCard(tok, "StepRail (Vertical)", "Aligned step outline rail", func() {
			geo.StepRail(tok, []geo.StepRailNode{
				{Index: "01", Label: "Seed Cells", Meta: "Completed", State: geo.StatusDone},
				{Index: "02", Label: "Dose Dilution", Meta: "In progress · 62%", State: geo.StatusActive, Progress: 0.62, Active: true},
				{Index: "03", Label: "Read Plate", Meta: "Scheduled", State: geo.StatusPlanned},
			}, geo.WithStepAxis(geo.AxisVertical), geo.WithStepRailLabel("Vertical Step Outline"))
		})
	})

	// 6. All 4 Material Presets Preview Matrix (Light / Dark)
	specimenCard(tok, "4 Material Presets Matrix", "Paper · Warm · Amber · Zinc (Light & Dark)", func() {
		presets := []struct {
			id   tokens.Preset
			name string
		}{
			{tokens.PresetPaper, "2A Paper"},
			{tokens.PresetWarm, "2B Warm"},
			{tokens.PresetAmber, "2C Amber"},
			{tokens.PresetZinc, "2D Zinc"},
		}
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(float32(tok.Spacing8))).Children(func() {
			for _, pr := range presets {
				pr := pr
				for _, dk := range []bool{false, true} {
					pt := tokens.TokensForConfig(pr.id, tokens.DensityDefault, dk, true, 1.0)
					mode := "Light"
					if dk {
						mode = "Dark"
					}
					ui.Column().Style(
						s.Grow(1),
						s.MinWidth(148),
						s.Padding(float32(tok.Spacing8)),
						s.Radius(float32(pt.PanelRadius)),
						s.Background(pt.Surface),
						s.BorderWidth(1),
						s.BorderColor(pt.Border),
						s.Gap(float32(tok.Spacing8)),
					).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
							ui.Text(pr.name+" · "+mode).Style(
								s.FontSize(float32(pt.TextMeta)),
								s.FontWeight(s.Semibold),
								s.TextColor(pt.Text),
								s.SingleLine(true),
							)
							geo.StatusGlyph(pt, geo.StatusActive, geo.WithStatusProgress(0.65), geo.WithStatusSize(12))
						})
						geo.RatioBar(pt, []geo.RatioSegment{
							{Fraction: 0.65, Color: pt.Accent},
							{Fraction: 0.25, Color: pt.TextMuted.Alpha(0.55)},
							{Fraction: 0.10, Color: pt.Warning},
						}, geo.WithRatioHeight(5))
						geo.RangeGauge(pt, 54, 20, 90, geo.WithRangeHeight(14))
					})
				}
			}
		})
	})
}
