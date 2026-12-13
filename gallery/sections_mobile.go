package gallery

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/components"
	"github.com/LLLin000/AsterUI/craft"
	"github.com/LLLin000/AsterUI/icons/lucide"
	"github.com/LLLin000/AsterUI/motion"
	"github.com/LLLin000/AsterUI/tokens"
)

func renderMobileSection(tok tokens.Tokens, state *galleryDemoState) {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Gap(float32(tok.Spacing16)),
		s.Padding(0, 0, float32(tok.Spacing24), 0),
	).Children(func() {
		// 1. Live craft.MobileNavBar (Cancel | Title | Save)
		craft.MobileNavBar(tok, craft.MobileNavBarOptions{
			Title:       "Protocol Settings",
			CancelLabel: "Cancel",
			SaveLabel:   "Save",
			OnCancel: func() {
				state.mobileStatus.Set("Cancelled edits")
			},
			OnSave: func() {
				state.mobileStatus.Set("Saved protocol settings")
				components.PushToast(ui.Toast{Title: "Saved", Description: "Mobile settings committed.", Type: "success"})
			},
		})

		// Status readout pill strip
		ui.Row().Style(
			s.Width(s.Fill),
			s.Padding(0, float32(tok.Spacing16)),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.Gap(float32(tok.Spacing8)),
		).Children(func() {
			ui.Text(func() string { return state.mobileStatus.Get() }).Style(
				s.FontSize(float32(tok.TextMeta)),
				s.TextColor(tok.TextMuted),
				s.SingleLine(true),
				s.Ellipsis("…"),
				s.Grow(1),
				s.MinWidth(0),
			)
			components.Badge("48dp+ Targets", components.BadgeAccent)
		})

		// 2. Full-bleed craft.MobileListGroup (Parameters)
		craft.MobileListGroup(tok, "INCUBATION PARAMETERS", []craft.MobileListRow{
			{
				Title:         "Temperature",
				Subtitle:      "Chamber setpoint",
				TrailingValue: "37.0 °C",
				Disclosure:    true,
				Leading: func() {
					craft.IconBox(tok, lucide.Activity(), tok.TextMuted)
				},
				OnClick: func() {
					state.mobileStatus.Set("Selected Temperature · 37.0 °C")
				},
			},
			{
				Title:         "Duration",
				Subtitle:      "Total assay window",
				TrailingValue: "24 h",
				Disclosure:    true,
				Leading: func() {
					craft.IconBox(tok, lucide.FlaskConical(), tok.TextMuted)
				},
				OnClick: func() {
					state.mobileStatus.Set("Selected Duration · 24 h")
				},
			},
			{
				Title:         "Appearance Preset",
				TrailingValue: "Paper",
				Disclosure:    true,
				Leading: func() {
					craft.IconBox(tok, lucide.Palette(), tok.TextMuted)
				},
				OnClick: func() {
					state.mobileStatus.Set("Selected Preset · Paper")
				},
			},
		})

		// 3. Full-bleed craft.MobileListGroup (Sheet Trigger & Destructive Row)
		craft.MobileListGroup(tok, "BOTTOM SHEET & ACTIONS", []craft.MobileListRow{
			{
				Label:         "Open Mobile Sheet",
				Title:         "Open Mobile Sheet",
				Subtitle:      "Pure-black tok.Scrim + SafeArea",
				TrailingValue: "Sheet",
				Disclosure:    true,
				Leading: func() {
					craft.IconBox(tok, lucide.Layers(), tok.Accent)
				},
				OnClick: func() {
					state.mobileSheetOpen.Set(true)
				},
			},
			{
				Title:       "Discard Unsaved Draft",
				Destructive: true,
				Leading: func() {
					craft.IconBox(tok, lucide.TriangleAlert(), tok.DangerText)
				},
				OnClick: func() {
					state.mobileStatus.Set("Draft discarded")
				},
			},
		})

		// 4. MobileSheet Preview & Touch-Target Spec Card
		ui.Box().Style(s.Width(s.Fill), s.Padding(0, float32(tok.Spacing16))).Children(func() {
			craft.ElevationModal(tok).Style(
				s.Width(s.Fill),
				s.Radius(float32(tok.DialogRadius)),
				s.Overflow(s.Clip),
			).Children(func() {
				// Grabber pill
				ui.Row().Style(
					s.Width(s.Fill),
					s.Padding(float32(tok.Spacing8), 0, float32(tok.Spacing4), 0),
					s.Justify(s.Center),
				).Children(func() {
					ui.Box().Style(
						s.Width(36),
						s.Height(4),
						s.Radius(float32(tok.PillRadius)),
						s.Background(tok.BorderStrong),
					)
				})
				ui.Column().Style(
					s.Width(s.Fill),
					s.Padding(float32(tok.Spacing8), float32(tok.Spacing16), float32(tok.Spacing16), float32(tok.Spacing16)),
					s.Gap(float32(tok.Spacing12)),
				).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
						ui.Text("MobileSheet Spec Preview").Style(
							s.FontSize(float32(tok.TextSection)),
							s.FontWeight(s.Semibold),
							s.TextColor(tok.Text),
						)
						components.Badge("tok.Scrim", components.BadgeNeutral)
					})
					ui.Text("Bottom sheets rise with motion.Sheet spring, pure-black tok.Scrim backdrop, grabber pill, and SafeArea bottom padding.").Style(
						s.FontSize(float32(tok.TextMeta)),
						s.TextColor(tok.TextMuted),
					)
					ui.ButtonBase().Label("Launch Live MobileSheet").OnClick(func() {
						state.mobileSheetOpen.Set(true)
					}).Style(
						motion.TactilePress(),
						s.Width(s.Fill),
						s.MinHeight(48),
						s.Radius(float32(tok.ControlRadius)),
						s.Background(tok.Accent),
						s.Hover(s.Background(tok.AccentHover)),
						s.Align(s.Center),
						s.Justify(s.Center),
					).Children(func() {
						ui.Text("Launch Live MobileSheet").Style(
							s.FontSize(float32(tok.TextBody)),
							s.FontWeight(s.Semibold),
							s.TextColor(tok.AccentText),
						)
					})
				})
			})
		})
	})

	// Live craft.MobileSheet overlay
	craft.MobileSheet(tok, state.mobileSheetOpen, craft.MobileSheetOptions{
		Label: "Experiment Actions Sheet",
	}, func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.Padding(float32(tok.Spacing8), 0, float32(tok.Spacing16), 0),
			s.Gap(float32(tok.Spacing12)),
		).Children(func() {
			ui.Text("Quick Actions").Style(
				s.Padding(0, float32(tok.Spacing16)),
				s.FontSize(float32(tok.TextSection)),
				s.FontWeight(s.Bold),
				s.TextColor(tok.Text),
			)
			craft.MobileListGroup(tok, "", []craft.MobileListRow{
				{
					Title:    "Duplicate Protocol",
					Subtitle: "Clone blocks into a new draft",
					Leading:  func() { craft.IconBox(tok, lucide.Copy(), tok.TextMuted) },
					OnClick: func() {
						state.mobileStatus.Set("Duplicated protocol")
						state.mobileSheetOpen.Set(false)
					},
				},
				{
					Title:    "Export CSV Summary",
					Subtitle: "Share plate matrix",
					Leading:  func() { craft.IconBox(tok, lucide.Download(), tok.TextMuted) },
					OnClick: func() {
						state.mobileStatus.Set("Exported CSV summary")
						state.mobileSheetOpen.Set(false)
					},
				},
			})
			ui.Box().Style(s.Width(s.Fill), s.Padding(0, float32(tok.Spacing16))).Children(func() {
				ui.ButtonBase().Label("Close Sheet").OnClick(func() {
					state.mobileSheetOpen.Set(false)
				}).Style(
					motion.TactilePress(),
					s.Width(s.Fill),
					s.MinHeight(48),
					s.Radius(float32(tok.PanelRadius)),
					s.Background(tok.Elevated),
					s.BorderWidth(1),
					s.BorderColor(tok.HairlineDivider),
					s.Align(s.Center),
					s.Justify(s.Center),
				).Children(func() {
					ui.Text("Close Sheet").Style(
						s.FontSize(float32(tok.TextBody)),
						s.FontWeight(s.Semibold),
						s.TextColor(tok.Text),
					)
				})
			})
		})
	})
}
