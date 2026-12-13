package gallery

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/components"
	"github.com/LLLin000/AsterUI/icons/lucide"
	"github.com/LLLin000/AsterUI/tokens"
)

func renderComponentsSection(tok tokens.Tokens, mobile bool, state *galleryDemoState) {
	// 1. Buttons, IconButtons & Semantic Badges
	specimenCard(tok, "Buttons, IconButtons & Badges", "5 variants · 5 semantic tones", func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(float32(tok.Spacing12))).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Gap(float32(tok.Spacing8))).Children(func() {
				components.Button("Primary CTA", components.ButtonPrimary).OnClick(func() {
					components.PushToast(ui.Toast{Title: "Primary CTA", Description: "10% ink primary action invoked", Type: "success"})
				})
				components.Button("Secondary", components.ButtonSecondary)
				components.Button("Outline", components.ButtonOutline)
				components.Button("Ghost", components.ButtonGhost)
				components.Button("Danger", components.ButtonDanger)
				components.ButtonWith("Run Assay", components.ButtonOptions{
					Variant:      components.ButtonPrimary,
					LeadingIcon:  lucide.FlaskConical(),
					TrailingIcon: lucide.ChevronRight(),
				})
				components.IconButton(lucide.Plus(), "Add item", components.ButtonSecondary)
				components.IconButton(lucide.Copy(), "Copy link", components.ButtonGhost)
				components.IconButton(lucide.Download(), "Export", components.ButtonOutline)
			})

			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(tok.HairlineDivider))

			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Gap(float32(tok.Spacing8))).Children(func() {
				ui.Text("Badges:").Style(
					s.FontSize(float32(tok.TextMeta)),
					s.TextColor(tok.TextMuted),
				)
				components.Badge("Neutral", components.BadgeNeutral)
				components.Badge("Accent", components.BadgeAccent)
				components.Badge("Validated", components.BadgeSuccess)
				components.Badge("Calibration Due", components.BadgeWarning)
				components.Badge("Out of Range", components.BadgeDanger)
			})
		})
	})

	// 2. Selection & Inputs
	twoColLayout(tok, mobile, func() {
		specimenCard(tok, "Selection & Continuous Controls", "Checkbox · Switch · Slider", func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(float32(tok.Spacing12))).Children(func() {
				components.Checkbox(state.chkTelemetry, "Collect anonymous telemetry")
				components.Checkbox(state.chkAutosave, "Auto-save protocol revisions")

				ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(tok.HairlineDivider))

				components.Switch(state.swSnap, "Enforce strict 4px grid snap")
				components.Switch(state.swReduce, "Preview reduced-motion mode")

				ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(tok.HairlineDivider))

				ui.Column().Style(s.Width(s.Fill), s.Gap(float32(tok.Spacing8))).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
						ui.Text("Incubation Humidity").Style(
							s.FontSize(float32(tok.TextData)),
							s.FontWeight(s.Medium),
							s.TextColor(tok.Text),
						)
						ui.Text(func() string {
							return fmt.Sprintf("%.0f%%", state.sliderVal.Get())
						}).Style(
							s.FontSize(float32(tok.TextData)),
							s.FontWeight(s.Semibold),
							s.FontFeatures("tnum"),
							s.TextColor(tok.Accent),
						)
					})
					components.Slider(state.sliderVal, 0, 100, ui.SliderOptions{Step: 2}).Label("Humidity Slider")
				})
			})
		})
	}, func() {
		specimenCard(tok, "Inputs, Select & TagInput", "Reactive Signals bindings", func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(float32(tok.Spacing12))).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(float32(tok.Spacing4))).Children(func() {
					ui.Text("Protocol Title (TextBox)").Style(
						s.FontSize(float32(tok.TextMeta)),
						s.TextColor(tok.TextMuted),
					)
					components.TextBox(state.boxText, components.TextBoxOptions{
						Placeholder: "Enter protocol title…",
						Label:       "Protocol Title",
					}).Style(s.Width(s.Fill))
				})

				ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.End), s.Gap(float32(tok.Spacing12))).Children(func() {
					ui.Column().Style(s.Gap(float32(tok.Spacing4))).Children(func() {
						ui.Text("Replicates (NumberInput)").Style(
							s.FontSize(float32(tok.TextMeta)),
							s.TextColor(tok.TextMuted),
						)
						components.NumberInput(state.numReplicates, 1, 24, 1)
					})
					ui.Column().Style(s.Grow(1), s.MinWidth(150), s.Gap(float32(tok.Spacing4))).Children(func() {
						ui.Text("Paper Preset (Select)").Style(
							s.FontSize(float32(tok.TextMeta)),
							s.TextColor(tok.TextMuted),
						)
						components.Select(state.selectPreset, []components.SelectOption[string]{
							{Value: "PresetPaper", Label: "Paper (Pure White)"},
							{Value: "PresetZinc", Label: "Zinc (Cool Silver)"},
							{Value: "PresetWarm", Label: "Warm (Lab Ivory)"},
						}, "Paper Preset").Style(s.Width(s.Fill))
					})
				})

				ui.Column().Style(s.Width(s.Fill), s.Gap(float32(tok.Spacing4))).Children(func() {
					ui.Text("Keywords (TagInput)").Style(
						s.FontSize(float32(tok.TextMeta)),
						s.TextColor(tok.TextMuted),
					)
					components.TagInput(state.tags, "signals", "mygo", "90-10", "oklab", "4px-grid").
						Label("Protocol Tags").
						Style(s.Width(s.Fill))
				})
			})
		})
	})

	// 3. Navigation, Tabs, Breadcrumbs, Spinner & Collapsible
	specimenCard(tok, "Navigation, Tabs, Spinner & Collapsible", "Segmented · Highlight · Disclosure", func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(float32(tok.Spacing12))).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(float32(tok.Spacing12))).Children(func() {
				components.Tabs(state.segTab, []string{"Matrix", "Curves", "Notes"}, components.TabsSegmented)
				components.Tabs(state.hlTab, []string{"Overview", "Replicates", "Audit"}, components.TabsHighlight)
				ui.Row().Style(s.Align(s.Center), s.Gap(float32(tok.Spacing8))).Children(func() {
					components.Spinner("Syncing")
					ui.Text("Syncing tokens").Style(
						s.FontSize(float32(tok.TextMeta)),
						s.TextColor(tok.TextMuted),
					)
				})
			})

			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(tok.HairlineDivider))

			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(float32(tok.Spacing12))).Children(func() {
				components.Breadcrumbs([]string{"AsterLab", "Studies", "HeLa-2026", "Components"}, func(i int) {
					state.crumbIdx.Set(i)
				}, "Workspace Breadcrumbs")

				ui.Text(func() string {
					return fmt.Sprintf("Active crumb index: %d", state.crumbIdx.Get())
				}).Style(
					s.FontSize(float32(tok.TextMeta)),
					s.FontFeatures("tnum"),
					s.TextColor(tok.TextMuted),
				)
			})

			components.Collapsible("Collapsible Metadata & Signal Readout", state.collapsible, func() {
				ui.Text(func() string {
					return fmt.Sprintf("Title: %q · Replicates: %.0f · Humidity: %.0f%% · Preset: %s",
						state.boxText.Get(), state.numReplicates.Get(), state.sliderVal.Get(), state.selectPreset.Get())
				}).Style(
					s.FontSize(float32(tok.TextData)),
					s.FontFeatures("tnum"),
					s.TextColor(tok.TextMuted),
				)
			})
		})
	})
}
