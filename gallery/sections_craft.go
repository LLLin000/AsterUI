package gallery

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/asterui/components"
	"github.com/LLLin000/asterui/craft"
	"github.com/LLLin000/asterui/icons/lucide"
	"github.com/LLLin000/asterui/tokens"
)

func renderCraftSection(tok tokens.Tokens, mobile bool, state *galleryDemoState) {
	// 1. Elevation Hierarchy, TopLitBorder & RecessedWell + ShortcutKeycaps
	specimenCard(tok, "Elevation Hierarchy, TopLitBorder & RecessedWell", "Zed GPUI surface levels", func() {
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(float32(tok.Spacing12))).Children(func() {
			elevs := []struct {
				name  string
				desc  string
				level craft.Elevation
			}{
				{"LevelCanvas", "Window paper base", craft.LevelCanvas},
				{"LevelSurface", "Flat 1px work area", craft.LevelSurface},
				{"LevelCard", "Subtle rim + TopLitBorder", craft.LevelCard},
				{"LevelFloating", "Popover / menu glass", craft.LevelFloating},
			}
			for _, ev := range elevs {
				ev := ev
				box := craft.ApplyElevation(ui.Column(), tok, ev.level).Style(
					s.Grow(1),
					s.MinWidth(170),
					s.Padding(float32(tok.Spacing12)),
					s.Radius(float32(tok.PanelRadius)),
					s.BorderWidth(1),
					s.BorderColor(tok.Border),
					s.Gap(2),
				)
				if tok.Dark && ev.level >= craft.LevelCard {
					box.Style(craft.TopLitBorder(tok, 1))
				}
				box.Children(func() {
					ui.Text(ev.name).Style(
						s.FontSize(float32(tok.TextData)),
						s.FontWeight(s.Semibold),
						s.TextColor(tok.Text),
					)
					ui.Text(ev.desc).Style(
						s.FontSize(float32(tok.TextMeta)),
						s.TextColor(tok.TextMuted),
					)
				})
			}
		})

		// RecessedWell + ShortcutKeycaps + IconBox row
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(float32(tok.Spacing12))).Children(func() {
			craft.RecessedWell(tok).Style(
				s.Padding(float32(tok.Spacing8), float32(tok.Spacing12)),
				s.Align(s.Center),
				s.Gap(float32(tok.Spacing12)),
			).Children(func() {
				ui.Text("RecessedWell").Style(
					s.FontSize(float32(tok.TextMeta)),
					s.FontWeight(s.Medium),
					s.TextColor(tok.TextMuted),
				)
				craft.ShortcutKeycaps(tok, "Ctrl", "K")
				craft.Keycap(tok, "Cmd+Shift+P / F1")
			})

			craft.RecessedWell(tok).Style(
				s.Padding(float32(tok.Spacing4), float32(tok.Spacing12)),
				s.Align(s.Center),
				s.Gap(float32(tok.Spacing8)),
			).Children(func() {
				ui.Text("24×24 IconBox").Style(
					s.FontSize(float32(tok.TextMeta)),
					s.TextColor(tok.TextMuted),
				)
				for _, ic := range []*ui.SVG{lucide.FlaskConical(), lucide.SlidersHorizontal(), lucide.Zap(), lucide.Activity()} {
					ui.Box().Style(
						s.Radius(float32(tok.ControlRadius)),
						s.BorderWidth(1),
						s.BorderColor(tok.BorderSubtle),
						s.Background(tok.Surface),
					).Children(func() {
						craft.IconBox(tok, ic, tok.Accent)
					})
				}
			})
		})
	})

	// 2. Motion & Interactive Craft Controls vs Progressive-Disclosure ListItem & Safe-Triangle ContextMenu
	twoColLayout(tok, mobile, func() {
		specimenCard(tok, "SharedPill, NumericRoll & ScrubNumber", "Oklab Snappy / Fluid", func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(float32(tok.Spacing12))).Children(func() {
				// SharedPill
				ui.Column().Style(s.Width(s.Fill), s.Gap(float32(tok.Spacing4))).Children(func() {
					ui.Text("craft.SharedPill (magnetic capsule)").Style(
						s.FontSize(float32(tok.TextMeta)),
						s.TextColor(tok.TextMuted),
					)
					craft.SharedPill(tok, state.pillMode, []craft.SharedPillOption[string]{
						{Value: "overview", Label: "Overview", Icon: lucide.LayoutGrid()},
						{Value: "telemetry", Label: "Telemetry", Icon: lucide.Activity()},
						{Value: "specs", Label: "Specs", Icon: lucide.SlidersHorizontal()},
					}, craft.SharedPillOptions{FillWidth: true, Label: "Craft Pill Mode"})
				})

				// NumericRoll + step buttons
				ui.Row().Style(
					s.Width(s.Fill),
					s.Padding(float32(tok.Spacing8), float32(tok.Spacing12)),
					s.Radius(float32(tok.ControlRadius)),
					s.Background(tok.Elevated),
					s.BorderWidth(1),
					s.BorderColor(tok.BorderSubtle),
					s.Align(s.Center),
					s.Justify(s.SpaceBetween),
					s.Gap(float32(tok.Spacing8)),
				).Children(func() {
					ui.Column().Style(s.Gap(1)).Children(func() {
						ui.Text("craft.NumericRoll").Style(
							s.FontSize(float32(tok.TextMeta)),
							s.TextColor(tok.TextMuted),
						)
						craft.NumericRollInt(tok, state.rollCount, "Cell count: %04d")
					})
					ui.Row().Style(s.Align(s.Center), s.Gap(float32(tok.Spacing4))).Children(func() {
						components.Button("-1", components.ButtonSecondary).Label("Roll Decrease").OnClick(func() {
							state.rollCount.Update(func(v int) int { return max(0, v-1) })
						})
						components.Button("+1", components.ButtonSecondary).Label("Roll Increase").OnClick(func() {
							state.rollCount.Update(func(v int) int { return v + 1 })
						})
						components.Button("+25", components.ButtonPrimary).Label("Roll Jump").OnClick(func() {
							state.rollCount.Update(func(v int) int { return v + 25 })
						})
					})
				})

				// ScrubNumber
				ui.Row().Style(
					s.Width(s.Fill),
					s.Align(s.Center),
					s.Justify(s.SpaceBetween),
					s.Gap(float32(tok.Spacing12)),
				).Children(func() {
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
						ui.Text("craft.ScrubNumber").Style(
							s.FontSize(float32(tok.TextData)),
							s.FontWeight(s.Medium),
							s.TextColor(tok.Text),
						)
						ui.Text("Drag horizontally (Shift 10×, Alt 0.1×) or click to edit").Style(
							s.FontSize(float32(tok.TextMeta)),
							s.TextColor(tok.TextMuted),
						)
					})
					craft.ScrubNumber(tok, state.scrubExposure, craft.ScrubNumberOptions{
						Label:    "Exposure",
						Unit:     "ms",
						Min:      10,
						Max:      500,
						Step:     5,
						Decimals: 0,
						Width:    196,
					})
				})
			})
		})
	}, func() {
		specimenCard(tok, "ListItem (HoverEndSlot) & ContextMenu", "Native PopoverMenu · 90/10 Paper", func() {
			rows := []struct {
				id       string
				title    string
				subtitle string
				meta     string
				icon     *ui.SVG
			}{
				{"run-01", "Run-042 · HeLa Viability", "96-well plate · 37.0 °C · CO₂ 5%", "Active", lucide.FlaskConical()},
				{"run-02", "Run-041 · Drug Titration", "IC50 curve · 8 replicates", "Done", lucide.Activity()},
				{"run-03", "Run-040 · Control Baseline", "Vehicle DMSO 0.1%", "Archived", lucide.Folder()},
			}

			ui.Column().Style(
				s.Width(s.Fill),
				s.Padding(float32(tok.Spacing4)),
				s.Radius(float32(tok.PanelRadius)),
				s.Background(tok.Elevated),
				s.BorderWidth(1),
				s.BorderColor(tok.BorderSubtle),
				s.Gap(2),
			).Children(func() {
				for _, r := range rows {
					r := r
					craft.ListItem(tok, craft.ListItemOptions{
						Label:        r.title,
						Title:        r.title,
						Subtitle:     r.subtitle,
						SelectedWhen: func() bool { return state.selectedRowID.Get() == r.id },
						StartSlot: func() {
							craft.IconBox(tok, r.icon, tok.TextMuted)
						},
						EndSlot: func() {
							components.Badge(r.meta, components.BadgeNeutral)
						},
						HoverEndSlot: func() {
							components.IconButton(lucide.Copy(), "Duplicate "+r.id, components.ButtonGhost).OnClick(func() {
								state.lastMenuAction.Set("Duplicated " + r.id)
							})
							components.IconButton(lucide.Download(), "Export "+r.id, components.ButtonGhost).OnClick(func() {
								state.lastMenuAction.Set("Exported " + r.id)
							})
						},
						OnClick: func() {
							state.selectedRowID.Set(r.id)
						},
					})
				}
			})

			// ContextMenu target surface
			menuTarget := ui.ButtonBase().Label("Context Menu Target").Style(
				s.Width(s.Fill),
				s.Padding(float32(tok.Spacing12), float32(tok.Spacing16)),
				s.Radius(float32(tok.ControlRadius)),
				s.Background(tok.Surface),
				s.BorderWidth(1),
				s.BorderColor(tok.BorderStrong),
				s.Hover(s.Background(tok.ElementHover)),
				s.Justify(s.SpaceBetween),
				s.Align(s.Center),
				s.Gap(float32(tok.Spacing12)),
			)
			menuTarget.Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(float32(tok.Spacing8)), s.Grow(1), s.MinWidth(0)).Children(func() {
					craft.IconBox(tok, lucide.Layers(), tok.Accent)
					ui.Column().Style(s.Gap(1), s.Grow(1), s.MinWidth(0)).Children(func() {
						ui.Text("craft.ContextMenu Safe-Triangle Target").Style(
							s.FontSize(float32(tok.TextData)),
							s.FontWeight(s.Semibold),
							s.TextColor(tok.Text),
							s.SingleLine(true),
						)
						ui.Text(func() string { return state.lastMenuAction.Get() }).Style(
							s.FontSize(float32(tok.TextMeta)),
							s.TextColor(tok.TextMuted),
							s.SingleLine(true),
							s.Ellipsis("…"),
						)
					})
				})
				craft.ShortcutKeycaps(tok, "Right-Click")
			})

			craft.ContextMenu(tok, menuTarget, func(m *craft.Menu) {
				m.Item("Inspect Run").Icon(lucide.Eye()).Shortcut("Enter").OnClick(func() {
					state.lastMenuAction.Set(fmt.Sprintf("Inspecting %s", state.selectedRowID.Peek()))
				})
				m.Item("Pin to Workspace").Checked(true).OnClick(func() {
					state.lastMenuAction.Set("Toggled workspace pin")
				})
				m.Separator()
				m.Submenu("Export Dataset", func(sub *craft.Menu) {
					sub.Item("CSV Matrix (.csv)").Icon(lucide.Download()).OnClick(func() {
						state.lastMenuAction.Set("Exported CSV Matrix")
					})
					sub.Item("Prism Table (.pzfx)").OnClick(func() {
						state.lastMenuAction.Set("Exported Prism Table")
					})
					sub.Item("JSON Snapshot (.json)").OnClick(func() {
						state.lastMenuAction.Set("Exported JSON Snapshot")
					})
				})
				m.Separator()
				m.Item("Archive Run").Danger().Shortcut("Del").OnClick(func() {
					state.lastMenuAction.Set("Archived selected run")
				})
			})
		})
	})
}
