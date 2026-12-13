package gallery

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"

	"github.com/LLLin000/AsterUI/components"
	"github.com/LLLin000/AsterUI/craft"
	"github.com/LLLin000/AsterUI/icons/lucide"
	"github.com/LLLin000/AsterUI/tokens"
)

type plateRow struct {
	ID         string
	Assay      string
	Replicates int
	Status     string
}

type fileNode struct {
	ID       string
	Name     string
	Children []fileNode
}

func renderDataSection(tok tokens.Tokens, mobile bool, state *galleryDemoState) {
	// 1. Multi-condition FilterBar
	fields := []craft.FilterField{
		{
			Key:   "status",
			Label: "Status",
			Options: []craft.FilterOption{
				{Value: "active", Label: "Active"},
				{Value: "review", Label: "In Review"},
				{Value: "archived", Label: "Archived"},
			},
		},
		{
			Key:   "modality",
			Label: "Modality",
			Options: []craft.FilterOption{
				{Value: "imaging", Label: "Imaging"},
				{Value: "plate", Label: "96-Well Plate"},
				{Value: "qPCR", Label: "qPCR"},
			},
		},
	}
	savedViews := []craft.SavedFilterView{
		{ID: "all", Label: "All Runs", Filters: nil},
		{ID: "active", Label: "Active", Filters: []craft.ActiveFilter{{FieldKey: "status", Value: "active"}}},
		{ID: "imaging", Label: "Imaging", Filters: []craft.ActiveFilter{{FieldKey: "modality", Value: "imaging"}}},
	}
	craft.FilterBar(tok, state.filterState, fields, savedViews, "Filter experiments, protocols, or plates…")

	// 2. Overlays, PreviewCard, CommandPalette, Tooltip, Toast & SidePeek Triggers
	specimenCard(tok, "Overlays, PreviewCard & CommandPalette", "Modal · Hover · Palette · Drawer · Toast", func() {
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Gap(float32(tok.Spacing8))).Children(func() {
			components.Button("Open Dialog", components.ButtonPrimary).OnClick(func() {
				state.dialogOpen.Set(true)
			})
			components.Button("Open SidePeek", components.ButtonSecondary).OnClick(func() {
				state.sidePeekOpen.Set(true)
			})
			components.Button("Command Palette", components.ButtonSecondary).OnClick(func() {
				state.cmdPalette.Open.Set(true)
			})
			previewBtn := components.Button("Hover PreviewCard", components.ButtonOutline)
			components.PreviewCard(previewBtn, func(panel ui.Element) {
				ui.Text("Protocol P-042 · HeLa Viability").Style(
					s.FontSize(float32(tok.TextData)),
					s.FontWeight(s.Semibold),
					s.TextColor(tok.Text),
				)
				ui.Text("96-well plate · 37.0 °C · 24h incubation").Style(
					s.FontSize(float32(tok.TextMeta)),
					s.TextColor(tok.TextMuted),
				)
			})
			popBtn := components.Button("Popover", components.ButtonOutline).OnClick(func() {
				state.popoverOpen.Update(func(v bool) bool { return !v })
			})
			components.Tooltip(popBtn, "Inspect quick actions", "Ctrl+P")

			components.Button("Push Toast", components.ButtonGhost).OnClick(func() {
				components.PushToast(ui.Toast{
					Title:       "Protocol Exported",
					Description: "Saved deterministic snapshot to workspace.",
					Type:        "success",
				})
			})

			components.Popover(popBtn, state.popoverOpen, func(panel ui.Element) {
				ui.Text("Quick Inspector").Style(
					s.FontSize(float32(tok.TextData)),
					s.FontWeight(s.Semibold),
					s.TextColor(tok.Text),
				)
				ui.Text("Anchored popover using Oklab Snappy motion.").Style(
					s.FontSize(float32(tok.TextMeta)),
					s.TextColor(tok.TextMuted),
				)
				components.Button("Close Popover", components.ButtonSecondary).OnClick(func() {
					state.popoverOpen.Set(false)
				})
			})
		})
	})

	// 3. Split (List + Tree) & Table vs Hairline SettingsGroup
	plateData := []plateRow{
		{ID: "EXP-01", Assay: "HeLa Viability", Replicates: 12, Status: "Active"},
		{ID: "EXP-02", Assay: "CRISPR Screen", Replicates: 24, Status: "In Review"},
		{ID: "EXP-03", Assay: "IC50 Curve Fit", Replicates: 8, Status: "Active"},
		{ID: "EXP-04", Assay: "Vehicle Control", Replicates: 6, Status: "Archived"},
	}

	treeRoots := []fileNode{
		{
			ID:   "asterui",
			Name: "asterui/",
			Children: []fileNode{
				{ID: "tokens.go", Name: "tokens.go"},
				{ID: "motion.go", Name: "motion.go"},
				{ID: "craft.go", Name: "craft.go"},
			},
		},
	}

	twoColLayout(tok, mobile, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(float32(tok.Spacing12))).Children(func() {
			specimenCard(tok, "Split (List + Tree)", "Resizable pane", func() {
				ui.Box().Style(
					s.Width(s.Fill),
					s.Height(156),
					s.Radius(float32(tok.PanelRadius)),
					s.BorderWidth(1),
					s.BorderColor(tok.BorderSubtle),
					s.Overflow(s.Clip),
				).Children(func() {
					components.Split(state.splitSize, func() {
						components.List(plateData, func(r plateRow) string { return r.ID }, func(r plateRow, _ ui.ListRow) {
							ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
								ui.Text(r.ID).Style(s.FontSize(float32(tok.TextData)), s.FontFeatures("tnum"))
								ui.Text(r.Status).Style(s.FontSize(float32(tok.TextMeta)), s.TextColor(tok.TextMuted))
							})
						}).Select(state.listSelected).
							RowLabel(func(r plateRow) string { return r.ID }).
							Style(s.Width(s.Fill), s.Height(s.Fill))
					}, func() {
						components.Tree(treeRoots, func(n fileNode) string { return n.ID }, func(n fileNode) []fileNode { return n.Children }, func(n fileNode, r ui.TreeRow) {
							ic := lucide.File()
							if r.HasChildren() {
								ic = lucide.Folder()
							}
							components.IconBoxSized(ic, tok.IconSm, tok.TextMuted)
							ui.Text(n.Name).Style(s.FontSize(float32(tok.TextData)), s.SingleLine(true))
						}).Expanded(state.treeExpanded).
							Select(state.treeSel).
							RowLabel(func(n fileNode) string { return n.Name }).
							Style(s.Width(s.Fill), s.Height(s.Fill))
					})
				})
			})

			specimenCard(tok, "Virtualized Table", "Tabular columns", func() {
				components.Table(plateData, func(r plateRow) string { return r.ID }, []ui.TableColumn{
					{Title: "ID", Width: 74},
					{Title: "Assay"},
					{Title: "Reps", Width: 56},
					{Title: "Status", Width: 88},
				}, func(r plateRow, col int) {
					switch col {
					case 0:
						ui.Text(r.ID).Style(s.FontSize(float32(tok.TextData)), s.FontFeatures("tnum"), s.FontWeight(s.Medium))
					case 1:
						ui.Text(r.Assay).Style(s.FontSize(float32(tok.TextData)), s.SingleLine(true))
					case 2:
						ui.Text(fmt.Sprintf("%d", r.Replicates)).Style(s.FontSize(float32(tok.TextData)), s.FontFeatures("tnum"))
					default:
						ui.Text(r.Status).Style(s.FontSize(float32(tok.TextMeta)), s.TextColor(tok.TextMuted))
					}
				}).Select(state.tableSel).Style(s.Width(s.Fill), s.Height(168))
			})
		})
	}, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(float32(tok.Spacing12))).Children(func() {
			components.SettingsGroup("HAIRLINE SETTINGS GROUP (NO NESTED CARDS)", func() {
				components.SettingsToggle("Auto-Sync Workspace", state.setAutoSync, components.SettingsRowOptions{
					Subtitle: "Persist frozen protocol snapshots automatically",
					Icon:     lucide.Zap(),
				})
				components.SettingsSelect("Default Export Format", state.setExportFmt, []components.SelectOption[string]{
					{Value: "csv", Label: "CSV Matrix"},
					{Value: "json", Label: "JSON Schema"},
					{Value: "xlsx", Label: "Excel Workbook"},
				}, components.SettingsRowOptions{
					Subtitle: "Used by batch export and CLI hooks",
					Icon:     lucide.Download(),
				})
				components.SettingsRow("Active Table Selection", func() {
					ui.Text(func() string { return state.tableSel.Get() }).Style(
						s.FontSize(float32(tok.TextData)),
						s.FontWeight(s.Semibold),
						s.FontFeatures("tnum"),
						s.TextColor(tok.Accent),
					)
				}, components.SettingsRowOptions{
					Subtitle: "Reactive readout bound to Table.Select",
					Icon:     lucide.Database(),
				})
				components.SettingsAction("Calibration Snapshot", "Verify Grid", func() {
					components.PushToast(ui.Toast{Title: "Grid Verified", Description: "All spacing tokens aligned to 4px.", Type: "info"})
				}, components.SettingsRowOptions{
					Subtitle: "Run deterministic 4px hygiene check",
					Icon:     lucide.Settings(),
				})
			})

			specimenCard(tok, "90/10 Paper Plot (ui/chart)", "Dose-response · Categorical palette", func() {
				x := chart.NewBand("Ctrl", "1 nM", "10 nM", "100 nM", "1 µM").Padding(0.32, 0.16)
				y := chart.NewLinear(0, 100).Nice(4)
				ct := components.ChartThemeFor(tok)
				components.ChartPlot(chart.Axes{
					Left:   y.Ticks(4),
					Bottom: x.Ticks(),
					Gap:    float32(tok.Spacing8),
				}, func(area ui.Element) {
					area.Draw(func(p *ui.Painter, r ui.Rect) {
						components.ChartGridDraw(p, r, x.Ticks(), y.Ticks(4))
					})
					for i, v := range []float64{92, 78, 54, 31, 16} {
						chart.Rect(x.Band(i), y.Span(0, v)).Style(
							s.Background(ct.SeriesColor(i)),
							s.Radius(float32(tok.ControlRadius)),
						)
					}
				}).Style(s.Width(s.Fill), s.Height(168))
			})
		})
	})

	// Modal Dialog & SidePeek instances
	components.DialogWith(state.dialogOpen, components.DialogOptions{
		Title:     "Freeze Experiment Run",
		Subtitle:  "Creates an immutable snapshot of protocol blocks and plate parameters.",
		ShowClose: true,
		Footer: func() {
			components.Button("Cancel", components.ButtonGhost).OnClick(func() {
				state.dialogOpen.Set(false)
			})
			components.Button("Confirm Freeze", components.ButtonPrimary).OnClick(func() {
				state.dialogOpen.Set(false)
				components.PushToast(ui.Toast{Title: "Run Frozen", Description: "Snapshot locked for execution.", Type: "success"})
			})
		},
	}, func() {
		ui.Text("All numeric parameters and plate coordinates are preserved with full audit provenance.").Style(
			s.FontSize(float32(tok.TextData)),
			s.TextColor(tok.TextMuted),
		)
	})

	craft.SidePeek(tok, state.sidePeekOpen, craft.SidePeekOptions{
		Title:    "Assay SidePeek Inspector",
		Subtitle: "Desktop right-drawer · Mobile full-screen SafeArea",
		Icon:     lucide.FlaskConical(),
		Footer: func() {
			components.Button("Close Drawer", components.ButtonSecondary).OnClick(func() {
				state.sidePeekOpen.Set(false)
			})
		},
	}, func() {
		craft.InlineBanner(tok, craft.InlineBannerOptions{
			Icon:    lucide.Info(),
			Tone:    craft.BannerInfo,
			Message: "SidePeek preserves the left workspace context on desktop (>= 680dp) and adapts into a full-screen SafeArea page on mobile.",
		})
		components.SettingsGroup("INSPECTOR METADATA", func() {
			components.SettingsRow("Selected Run", func() {
				ui.Text(func() string { return state.tableSel.Get() }).Style(s.FontFeatures("tnum"), s.FontWeight(s.Semibold))
			})
			components.SettingsRow("Selected Tree File", func() {
				ui.Text(func() string { return state.treeSel.Get() }).Style(s.FontWeight(s.Medium))
			})
		})
	})
}
