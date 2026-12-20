package craft

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/icons/lucide"
	"github.com/LLLin000/AsterUI/motion"
	"github.com/LLLin000/AsterUI/tokens"
)

// MutabilityKind describes the editing boundary of a scientific component field
// in Design / Run authoring and inspection surfaces.
type MutabilityKind string

const (
	// MutabilityScientificLocked marks scientifically protected fields that cannot
	// be overwritten directly inside ordinary authoring controls.
	MutabilityScientificLocked MutabilityKind = "scientific_locked"
	// MutabilityParamEditable marks editable numeric/text scientific parameters.
	MutabilityParamEditable MutabilityKind = "param_editable"
	// MutabilityPresentationEditable marks layout, typography, or display-only fields.
	MutabilityPresentationEditable MutabilityKind = "presentation_editable"
	// MutabilityStructureEditable marks fields that change internal step or module structure.
	MutabilityStructureEditable MutabilityKind = "structure_editable"
)

// IsLocked reports whether the field is scientifically protected against direct editing.
func (m MutabilityKind) IsLocked() bool {
	return m == MutabilityScientificLocked
}

func isCustomOrigin(origin string) bool {
	switch strings.ToLower(strings.TrimSpace(origin)) {
	case "custom", "user", "personal", "自定义", "我的", "我的组件":
		return true
	default:
		return false
	}
}

func softPill(tok tokens.Tokens, label string, bg, fg s.Color) ui.Element {
	return ui.Row().Style(
		s.Align(s.Center),
		s.Justify(s.Center),
		s.AlignSelf(s.Center),
		s.MinHeight(float32(tok.Spacing20)),
		s.Padding(0, float32(tok.Spacing8)),
		s.Radius(float32(tok.PillRadius)),
		s.Background(bg),
		s.BorderWidth(0),
		s.NoShrink(true),
	).Children(func() {
		ui.Text(label).Style(
			s.FontSize(float32(tok.TextMeta)),
			s.FontWeight(s.Medium),
			s.TextColor(fg),
			s.SingleLine(true),
		)
	})
}

func attachTooltip(tok tokens.Tokens, anchor ui.Element, text string) {
	if text == "" {
		return
	}
	ui.TooltipBase(anchor, text, func(tip ui.Element) {
		tip.Style(
			ElevationStyle(tok, LevelFloating),
			motion.TooltipTransition(),
			s.Padding(float32(tok.Spacing4), float32(tok.Spacing8)),
			s.Radius(float32(tok.ControlRadius)),
		)
		ui.Text(text).Style(
			s.FontSize(float32(tok.TextMeta)),
			s.TextColor(tok.Text),
		)
	})
}

// ComponentPickerTile renders a calm recessed tile for choosing components
// across L3/L2/L1 built-in tiers and Custom user-saved components. Custom
// origins receive a soft Instrument Cobalt tint while tier pills remain calm neutral.
func ComponentPickerTile(
	tok tokens.Tokens,
	key string,
	title string,
	subtitle string,
	tierLabel string,
	originLabel string,
	icon *ui.SVG,
	selected bool,
	onSelect func(),
) ui.Element {
	custom := isCustomOrigin(originLabel)

	bg := tok.RecessedWell
	hoverBg := tok.Elevated
	borderColor := s.Transparent
	titleWeight := s.Medium
	wellBg := tok.Surface
	if tok.Dark {
		wellBg = tok.Elevated
	}
	iconColor := tok.Text
	neutralPillBg := tok.Surface
	if tok.Dark {
		neutralPillBg = tok.Elevated
	}

	if selected {
		bg = tok.Surface
		hoverBg = tok.Surface
		borderColor = tok.InfoText.Alpha(0.45)
		titleWeight = s.Semibold
		wellBg = tok.InfoBg
		iconColor = tok.InfoText
		neutralPillBg = tok.Elevated
	} else if custom {
		wellBg = tok.InfoBg
		iconColor = tok.InfoText
	}

	tile := ui.ButtonBase().
		Role(ui.RoleListItem).
		Selected(selected).
		Label(title).
		Style(
			motion.TactilePress(),
			ui.Animate(&ui.Transition{
				Animation: motion.Effective(motion.Micro),
				Colors:    true,
				Pose:      true,
				Shadow:    true,
			}),
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Padding(float32(tok.Spacing12)),
			s.Radius(float32(tok.PanelRadius)),
			s.Background(bg),
			s.BorderWidth(1),
			s.BorderColor(borderColor),
			s.Justify(s.Start),
			s.Align(s.Center),
			s.Cursor(s.CursorPointer),
			s.When(selected, s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: tok.ShadowAmbient})),
			s.When(!selected, s.Hover(s.Background(hoverBg))),
			s.FocusVisible(s.BorderColor(tok.BorderFocused)),
		)
	if key != "" {
		tile.Key(key)
	}
	if onSelect != nil {
		tile.OnClick(onSelect)
	}

	wellSize := float32(tok.Spacing32) + float32(tok.Spacing4)
	wellRadius := tok.InnerPanelRadius(tok.Spacing4)

	tile.Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Align(s.Center),
			s.Gap(float32(tok.Spacing12)),
		).Children(func() {
			if icon != nil {
				ui.Box().Style(
					s.Width(wellSize),
					s.Height(wellSize),
					s.Radius(wellRadius),
					s.Background(wellBg),
					s.BorderWidth(0),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.NoShrink(true),
				).Children(func() {
					IconBox(tok, icon, iconColor)
				})
			}

			ui.Column().Style(
				s.Grow(1),
				s.MinWidth(0),
				s.Gap(float32(tok.Spacing4)),
			).Children(func() {
				ui.Row().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Align(s.Center),
					s.Gap(float32(tok.Spacing8)),
				).Children(func() {
					ui.Text(title).Style(
						s.Grow(1),
						s.MinWidth(0),
						s.FontSize(float32(tok.TextData)),
						s.FontWeight(titleWeight),
						s.TextColor(tok.Text),
						s.SingleLine(true),
						s.Ellipsis("…"),
					)
					if tier := strings.TrimSpace(tierLabel); tier != "" {
						softPill(tok, tier, neutralPillBg, tok.TextMuted)
					}
					if origin := strings.TrimSpace(originLabel); origin != "" {
						if custom {
							softPill(tok, origin, tok.InfoBg, tok.InfoText)
						} else {
							softPill(tok, origin, neutralPillBg, tok.TextMuted)
						}
					}
				})

				if sub := strings.TrimSpace(subtitle); sub != "" {
					ui.Text(sub).Style(
						s.FontSize(float32(tok.TextMeta)),
						s.TextColor(tok.TextMuted),
						s.SingleLine(true),
						s.Ellipsis("…"),
					)
				}
			})
		})
	})

	return tile
}

// InspectorDivider renders a 1px inset tok.HairlineDivider for separating custom
// non-row items inside an InspectorSection.
func InspectorDivider(tok tokens.Tokens) ui.Element {
	return ui.Row().Style(
		s.Width(s.Fill),
		s.Padding(0, float32(tok.Spacing12)),
	).Children(func() {
		ui.Box().Style(
			s.Width(s.Fill),
			s.Height(1),
			s.Background(tok.HairlineDivider),
		)
	})
}

// InspectorSection renders an iOS inset-grouped inspector container with a crisp
// header/meta line above a single elevated surface card (zero nested card-in-card boxes).
func InspectorSection(
	tok tokens.Tokens,
	key string,
	title string,
	meta string,
	body func(),
) ui.Element {
	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(float32(tok.Spacing8)),
	)
	if key != "" {
		root.Key(key)
	}

	root.Children(func() {
		if strings.TrimSpace(title) != "" || strings.TrimSpace(meta) != "" {
			ui.Row().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Padding(0, float32(tok.Spacing4)),
				s.Align(s.Center),
				s.Gap(float32(tok.Spacing8)),
			).Children(func() {
				if t := strings.TrimSpace(title); t != "" {
					ui.Text(t).Style(
						s.Grow(1),
						s.MinWidth(0),
						s.FontSize(float32(tok.TextMeta)),
						s.FontWeight(s.Semibold),
						s.TextColor(tok.TextMuted),
						s.SingleLine(true),
						s.Ellipsis("…"),
					)
				} else {
					ui.Box().Style(s.Grow(1))
				}
				if m := strings.TrimSpace(meta); m != "" {
					ui.Text(m).Style(
						s.FontSize(float32(tok.TextMeta)),
						s.FontFeatures("tnum"),
						s.TextColor(tok.TextMuted),
						s.SingleLine(true),
						s.NoShrink(true),
					)
				}
			})
		}

		card := ApplyElevation(ui.Column(), tok, LevelCard).Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(0),
			s.Overflow(s.Clip),
		)
		card.Children(func() {
			if body != nil {
				body()
			}
		})
	})

	return root
}

// InspectorFieldRow renders a clean horizontal inspector row with a label,
// optional concise hint, subtle lucide.Lock() optical badge when mutability is
// scientific_locked, and a right-aligned control slot. Rows carry a 1px bottom
// tok.HairlineDivider so stacked rows inside InspectorSection stay crisp.
func InspectorFieldRow(
	tok tokens.Tokens,
	key string,
	label string,
	subtitle string,
	mutability MutabilityKind,
	control func(),
) ui.Element {
	locked := mutability.IsLocked()
	labelColor := tok.Text
	if locked {
		labelColor = tok.TextMuted
	}

	row := ui.Row().
		Label(label).
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.MinHeight(float32(tok.RowHeight)+float32(tok.Spacing8)),
			s.Padding(float32(tok.Spacing8), float32(tok.Spacing12)),
			s.Align(s.Center),
			s.Gap(float32(tok.Spacing12)),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(tok.HairlineDivider),
			s.When(!locked, s.Hover(s.Background(tok.GhostHover))),
		)
	if key != "" {
		row.Key(key)
	}

	row.Children(func() {
		ui.Column().Style(
			s.Grow(1),
			s.MinWidth(0),
			s.Gap(float32(tok.Spacing4)),
		).Children(func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Align(s.Center),
				s.Gap(float32(tok.Spacing8)),
			).Children(func() {
				ui.Text(label).Style(
					s.FontSize(float32(tok.TextData)),
					s.FontWeight(s.Medium),
					s.TextColor(labelColor),
					s.SingleLine(true),
					s.Ellipsis("…"),
				)
				if locked {
					badge := ui.Row().
						Label("科学参数已保护").
						Style(
							s.Align(s.Center),
							s.AlignSelf(s.Center),
							s.MinHeight(float32(tok.IconBoxSize)),
							s.Padding(0, float32(tok.Spacing8), 0, 0),
							s.Radius(float32(tok.PillRadius)),
							s.Background(tok.Elevated),
							s.BorderWidth(0),
							s.NoShrink(true),
						).Children(func() {
						IconBoxSized(tok, lucide.Lock(), float32(tok.IconBoxSize), float32(tok.IconSm), tok.TextMuted)
						ui.Text("已保护").Style(
							s.FontSize(float32(tok.TextMeta)),
							s.FontWeight(s.Medium),
							s.TextColor(tok.TextMuted),
							s.SingleLine(true),
						)
					})
					attachTooltip(tok, badge, "受科学规则保护，当前不可直接修改")
				}
			})

			if sub := strings.TrimSpace(subtitle); sub != "" {
				ui.Text(sub).Style(
					s.FontSize(float32(tok.TextMeta)),
					s.TextColor(tok.TextMuted),
					s.LineHeight(1.4),
				)
			}
		})

		if control != nil {
			ctrl := ui.Row().Style(
				s.NoShrink(true),
				s.Align(s.Center),
				s.Justify(s.End),
				s.Gap(float32(tok.Spacing8)),
				s.When(locked, s.Opacity(0.72)),
			)
			ctrl.Children(control)
		}
	})

	return row
}

// InspectorActionTone selects the visual emphasis of an action inside InspectorActionStrip.
type InspectorActionTone uint8

const (
	// InspectorActionTonal is a calm neutral filled action (default).
	InspectorActionTonal InspectorActionTone = iota
	// InspectorActionGhost is a quiet borderless action revealed on hover.
	InspectorActionGhost
	// InspectorActionPrimary is the single monochrome Accent CTA per strip.
	InspectorActionPrimary
	// InspectorActionCobalt is a soft Instrument Cobalt tinted action.
	InspectorActionCobalt
)

// InspectorAction configures one action button inside InspectorActionStrip.
type InspectorAction struct {
	Key      string
	Label    string
	Icon     *ui.SVG
	Tone     InspectorActionTone
	Primary  bool
	Disabled bool
	OnClick  func()
}

// InspectorActionStrip renders a clean horizontal, wrapping strip of authoring
// actions (e.g. "编辑参数", "编辑布局", "编辑内部结构", "让 AI 修改", "保存为我的组件").
// At most one Primary or Cobalt accent CTA is highlighted; any additional
// emphasized actions automatically demote to calm tonal buttons.
func InspectorActionStrip(tok tokens.Tokens, actions []InspectorAction) ui.Element {
	strip := ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Wrap(true),
		s.Align(s.Center),
		s.Gap(float32(tok.Spacing8)),
	)

	strip.Children(func() {
		accentUsed := false
		for _, a := range actions {
			a := a
			tone := a.Tone
			if a.Primary {
				tone = InspectorActionPrimary
			}
			if tone == InspectorActionPrimary || tone == InspectorActionCobalt {
				if accentUsed {
					tone = InspectorActionTonal
				} else {
					accentUsed = true
				}
			}

			var bg, hoverBg, fg s.Color
			weight := s.Medium
			hasShadow := false
			switch tone {
			case InspectorActionPrimary:
				bg, hoverBg, fg = tok.Accent, tok.AccentHover, tok.AccentText
				weight = s.Semibold
				hasShadow = true
			case InspectorActionCobalt:
				bg, hoverBg, fg = tok.InfoBg, tok.InfoText.Alpha(0.16), tok.InfoText
				weight = s.Semibold
			case InspectorActionGhost:
				bg, hoverBg, fg = s.Transparent, tok.GhostHover, tok.TextMuted
			default: // InspectorActionTonal
				bg, hoverBg, fg = tok.Elevated, tok.SelectedRow, tok.Text
			}

			hoverAttr := s.Hover(s.Background(hoverBg))
			if tone == InspectorActionGhost {
				hoverAttr = s.Hover(s.Background(hoverBg), s.TextColor(tok.Text))
			}

			btn := ui.ButtonBase().
				Label(a.Label).
				Disabled(a.Disabled).
				Style(
					motion.TactilePress(),
					ui.Animate(&ui.Transition{
						Animation: motion.Effective(motion.Micro),
						Colors:    true,
						Pose:      true,
						Shadow:    true,
					}),
					s.MinHeight(float32(tok.ButtonHeight)),
					s.Padding(float32(tok.Spacing4), float32(tok.Spacing12)),
					s.Radius(float32(tok.ControlRadius)),
					s.Background(bg),
					s.BorderWidth(0),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Gap(float32(tok.Spacing4)),
					s.NoShrink(true),
					s.Cursor(s.CursorPointer),
					s.When(hasShadow, s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: tok.ShadowAmbient})),
					s.When(!a.Disabled, hoverAttr),
					s.FocusVisible(s.BorderWidth(1), s.BorderColor(tok.BorderFocused)),
					s.Disabled(s.Opacity(0.45)),
				)
			if a.Key != "" {
				btn.Key(a.Key)
			}
			if !a.Disabled && a.OnClick != nil {
				btn.OnClick(a.OnClick)
			}

			btn.Children(func() {
				if a.Icon != nil {
					IconBoxSized(tok, a.Icon, float32(tok.IconBoxSize), float32(tok.IconSm), fg)
				}
				ui.Text(a.Label).Style(
					s.FontSize(float32(tok.TextData)),
					s.FontWeight(weight),
					s.TextColor(fg),
					s.SingleLine(true),
				)
			})
		}
	})

	return strip
}
