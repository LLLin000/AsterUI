package craft

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/icons/lucide"
	"github.com/LLLin000/AsterUI/motion"
	"github.com/LLLin000/AsterUI/tokens"
)

// ListItemOptions configures a standardized Zed-style selectable row with StartSlot,
// main labels, persistent EndSlot, and progressive-disclosure HoverEndSlot.
type ListItemOptions struct {
	Label        string
	Title        string
	Subtitle     string
	IndentLevel  int
	Selected     bool
	SelectedWhen func() bool
	Active       bool
	Disabled     bool
	Compact      bool
	StartSlot    func()
	EndSlot      func()
	HoverEndSlot func()
	OnClick      func()
}

// ListItem renders a unified selectable row with smooth hover color snaps,
// focus ring, tactile press, and progressive-disclosure HoverEndSlot swap.
func ListItem(tok tokens.Tokens, opts ListItemOptions) ui.Element {
	hovered := ui.NewSignal(false)
	isSelected := func() bool {
		if opts.Selected || opts.Active {
			return true
		}
		if opts.SelectedWhen != nil {
			return opts.SelectedWhen()
		}
		return false
	}

	padY := float32(tok.Spacing4)
	if opts.Compact {
		padY = float32(tok.Spacing4) * 0.5
	}
	padX := float32(tok.Spacing8)

	rowBase := []s.Attr{
		motion.TactilePress(),
		ui.Animate(&ui.Transition{
			Animation: motion.Effective(motion.Instant),
			Colors:    true,
		}),
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Padding(padY, padX),
		s.Radius(float32(tok.ControlRadius)),
		s.Justify(s.Start),
		s.Align(s.Center),
		s.Background(s.Transparent),
		s.FocusVisible(s.BorderWidth(2), s.BorderColor(tok.BorderFocused)),
		s.Disabled(s.Opacity(0.5)),
	}
	if !opts.Disabled {
		rowBase = append(rowBase,
			s.Hover(s.Background(tok.GhostHover)),
			s.Pressed(s.Background(tok.GhostActive)),
		)
	}

	rowBtn := ui.ButtonBase().
		Role(ui.RoleListItem).
		Selected(isSelected).
		Disabled(opts.Disabled).
		OnHover(func(in bool) { hovered.Set(in) }).
		BaseStyle(rowBase...).
		Style(
			s.When(isSelected, s.Background(tok.GhostSelected)),
		)

	if opts.Label != "" {
		rowBtn.Label(opts.Label)
	} else if opts.Title != "" {
		rowBtn.Label(opts.Title)
	}
	if !opts.Disabled && opts.OnClick != nil {
		rowBtn.OnClick(opts.OnClick)
	}

	indentPx := float32(opts.IndentLevel) * float32(tok.Spacing12)
	rowBtn.Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Align(s.Center),
			s.Padding(0, 0, 0, indentPx),
			s.Gap(float32(tok.Spacing8)),
		).Children(func() {
			ui.Show(isSelected, func() {
				ui.Box().Style(
					s.Width(2),
					s.Height(float32(tok.Spacing16)-2),
					s.Radius(float32(tok.PillRadius)),
					s.Background(tok.Accent),
					s.NoShrink(true),
				)
			})
			if opts.StartSlot != nil {
				ui.Row().Style(s.NoShrink(true), s.Align(s.Center)).Children(opts.StartSlot)
			}
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
				titleColor := func() s.Color {
					if opts.Disabled {
						return tok.TextDisabled
					}
					if isSelected() {
						return tok.Accent
					}
					return tok.Text
				}
				titleWeight := func() s.Weight {
					if isSelected() {
						return s.Bold
					}
					return s.Regular
				}
				ui.Text(opts.Title).Style(
					s.FontSize(float32(tok.TextData)),
					s.FontWeight(titleWeight),
					s.TextColor(titleColor),
					s.SingleLine(true),
					s.Ellipsis("…"),
				)
				if opts.Subtitle != "" {
					ui.Text(opts.Subtitle).Style(
						s.FontSize(float32(tok.TextMeta)),
						s.TextColor(tok.TextMuted),
						s.SingleLine(true),
						s.Ellipsis("…"),
					)
				}
			})

			switch {
			case opts.HoverEndSlot != nil && opts.EndSlot != nil:
				ui.Show(func() bool { return hovered.Get() && !opts.Disabled }, func() {
					ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(float32(tok.Spacing4))).Children(opts.HoverEndSlot)
				}, func() {
					ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(float32(tok.Spacing4))).Children(opts.EndSlot)
				})
			case opts.HoverEndSlot != nil:
				ui.Show(func() bool { return hovered.Get() && !opts.Disabled }, func() {
					ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(float32(tok.Spacing4))).Children(opts.HoverEndSlot)
				})
			case opts.EndSlot != nil:
				ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(float32(tok.Spacing4))).Children(opts.EndSlot)
			}
		})
	})

	return rowBtn
}

// FilterOption defines one selectable option within a FilterField.
type FilterOption struct {
	Value string
	Label string
}

// FilterField defines a filterable dimension in FilterBar.
type FilterField struct {
	Key     string
	Label   string
	Options []FilterOption
}

// ActiveFilter represents one active Field=Value pill filter.
type ActiveFilter struct {
	FieldKey string
	Value    string
}

// SavedFilterView defines a reusable quick-view preset.
type SavedFilterView struct {
	ID      string
	Label   string
	Filters []ActiveFilter
}

// FilterBarState holds reactive signals for search query, active condition pills,
// saved view selection, and filter picker popover state.
type FilterBarState struct {
	Query       *ui.Signal[string]
	Active      *ui.Signal[[]ActiveFilter]
	SavedViewID *ui.Signal[string]
	PickerOpen  *ui.Signal[bool]
	PickerField *ui.Signal[string]
}

// NewFilterBarState constructs an initialized reactive FilterBarState.
func NewFilterBarState() *FilterBarState {
	return &FilterBarState{
		Query: ui.NewSignal(""),
		Active: ui.NewSignalFunc([]ActiveFilter(nil), func(a, b []ActiveFilter) bool {
			if len(a) != len(b) {
				return false
			}
			for i := range a {
				if a[i] != b[i] {
					return false
				}
			}
			return true
		}),
		SavedViewID: ui.NewSignal(""),
		PickerOpen:  ui.NewSignal(false),
		PickerField: ui.NewSignal(""),
	}
}

// HasFilter reports whether fieldKey=value is currently active (subscribing when called inside a binding).
func (st *FilterBarState) HasFilter(fieldKey, value string) bool {
	if st == nil || st.Active == nil {
		return false
	}
	for _, f := range st.Active.Get() {
		if f.FieldKey == fieldKey && f.Value == value {
			return true
		}
	}
	return false
}

// ToggleFilter adds or removes a Field=Value condition pill (clearing active SavedViewID).
func (st *FilterBarState) ToggleFilter(fieldKey, value string) {
	if st == nil || st.Active == nil {
		return
	}
	if st.SavedViewID != nil {
		st.SavedViewID.Set("")
	}
	st.Active.Update(func(cur []ActiveFilter) []ActiveFilter {
		out := make([]ActiveFilter, 0, len(cur)+1)
		removed := false
		for _, f := range cur {
			if f.FieldKey == fieldKey && f.Value == value {
				removed = true
				continue
			}
			out = append(out, f)
		}
		if !removed {
			out = append(out, ActiveFilter{FieldKey: fieldKey, Value: value})
		}
		return out
	})
}

// ClearFilters removes all active condition pills and saved view selection.
func (st *FilterBarState) ClearFilters() {
	if st == nil {
		return
	}
	if st.Active != nil {
		st.Active.Set(nil)
	}
	if st.SavedViewID != nil {
		st.SavedViewID.Set("")
	}
}

// ApplySavedView installs a saved quick view's filter list onto FilterBarState.
func (st *FilterBarState) ApplySavedView(v SavedFilterView) {
	if st == nil {
		return
	}
	if st.SavedViewID != nil {
		st.SavedViewID.Set(v.ID)
	}
	if st.Active != nil {
		if len(v.Filters) == 0 {
			st.Active.Set(nil)
			return
		}
		cp := make([]ActiveFilter, len(v.Filters))
		copy(cp, v.Filters)
		st.Active.Set(cp)
	}
}

func resolveFilterLabels(fields []FilterField, f ActiveFilter) (fieldLbl, optLbl string) {
	fieldLbl, optLbl = f.FieldKey, f.Value
	for _, fd := range fields {
		if fd.Key != f.FieldKey {
			continue
		}
		fieldLbl = fd.Label
		for _, opt := range fd.Options {
			if opt.Value == f.Value {
				optLbl = opt.Label
				break
			}
		}
		break
	}
	return fieldLbl, optLbl
}

// FilterBar renders a composable Twenty/Plane-style search field, saved quick-view
// buttons, multi-condition filter picker popover, and removable condition pills.
func FilterBar(tok tokens.Tokens, st *FilterBarState, fields []FilterField, savedViews []SavedFilterView, searchPlaceholder string) ui.Element {
	if st == nil {
		st = NewFilterBarState()
	}
	c := ui.Current()
	isNarrow := func() bool {
		return isMobileViewport(c, defaultMobileBreakpoint)
	}
	hasAnyFilter := func() bool {
		return len(st.Active.Get()) > 0 || st.Query.Get() != ""
	}

	root := ui.Column().BaseStyle(
		s.Width(s.Fill),
		s.Gap(float32(tok.Spacing8)),
	)

	root.Children(func() {
		// Top toolbar strip
		ui.Row().Style(
			s.Width(s.Fill),
			s.Wrap(true),
			s.Padding(float32(tok.Spacing8), float32(tok.Spacing12)),
			s.Radius(float32(tok.PanelRadius)),
			s.Background(tok.Elevated),
			s.BorderWidth(1),
			s.BorderColor(tok.Border),
			s.Align(s.Center),
			s.Gap(float32(tok.Spacing8)),
		).Children(func() {
			// Search box
			ui.Row().Style(
				s.Dynamic(func() s.Attr {
					if isNarrow() {
						return s.Width(s.Fill)
					}
					return s.Width(float32(tok.Spacing48) * 5.2)
				}),
				s.Height(float32(tok.InputHeight)),
				s.Padding(0, float32(tok.Spacing8)),
				s.Radius(float32(tok.ControlRadius)),
				s.Background(tok.Surface),
				s.BorderWidth(1),
				s.BorderColor(tok.Border),
				s.Align(s.Center),
				s.Gap(float32(tok.Spacing8)),
			).Children(func() {
				ui.Icon(lucide.Search()).Style(
					s.Width(float32(tok.IconSm)),
					s.Height(float32(tok.IconSm)),
					s.TextColor(tok.TextMuted),
					s.NoShrink(true),
				)
				inp := ui.SearchField(st.Query).Placeholder(searchPlaceholder)
				inp.Style(
					s.Grow(1),
					s.MinWidth(0),
					s.FontSize(float32(tok.TextData)),
					s.TextColor(tok.Text),
					s.PlaceholderColor(tok.TextPlaceholder),
				)
			})

			// Saved quick views
			if len(savedViews) > 0 {
				ui.Show(func() bool { return !isNarrow() }, func() {
					ui.Box().Style(
						s.Width(1),
						s.Height(float32(tok.Spacing16)),
						s.Background(tok.BorderStrong),
					)
				})
				for _, sv := range savedViews {
					sv := sv
					active := func() bool {
						curID := st.SavedViewID.Get()
						return curID == sv.ID || (curID == "" && len(sv.Filters) == 0 && len(st.Active.Get()) == 0)
					}
					ui.ButtonBase().Label(sv.Label).OnClick(func() {
						st.ApplySavedView(sv)
					}).Style(
						motion.TactilePress(),
						s.MinHeight(float32(tok.ButtonHeight)),
						s.Padding(0, float32(tok.Spacing12)),
						s.Radius(float32(tok.ControlRadius)),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Hover(s.Background(tok.GhostHover)),
						s.When(active, s.Background(tok.SelectedRow), s.BorderWidth(1), s.BorderColor(tok.Border)),
					).Children(func() {
						ui.Text(sv.Label).Style(
							s.FontSize(float32(tok.TextData)),
							s.FontFeatures("tnum"),
							s.FontWeight(func() s.Weight {
								if active() {
									return s.Semibold
								}
								return s.Regular
							}),
							s.TextColor(func() s.Color {
								if active() {
									return tok.Text
								}
								return tok.TextMuted
							}),
							s.SingleLine(true),
						)
					})
				}
			}

			// + Filter button & Popover
			if len(fields) > 0 {
				addBtn := ui.ButtonBase().Label("+ 筛选").OnClick(func() {
					next := !st.PickerOpen.Peek()
					st.PickerOpen.Set(next)
					if next && st.PickerField.Peek() == "" {
						st.PickerField.Set(fields[0].Key)
					}
				}).Style(
					motion.TactilePress(),
					s.MinHeight(float32(tok.ButtonHeight)),
					s.Padding(0, float32(tok.Spacing12)),
					s.Radius(float32(tok.ControlRadius)),
					s.Background(tok.Surface),
					s.BorderWidth(1),
					s.BorderColor(tok.Border),
					s.Hover(s.Background(tok.ElementHover), s.BorderColor(tok.BorderStrong)),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Gap(float32(tok.Spacing4)),
				).Children(func() {
					ui.Icon(lucide.Plus()).Style(
						s.Width(float32(tok.IconSm)),
						s.Height(float32(tok.IconSm)),
						s.TextColor(tok.TextMuted),
					)
					ui.Text("筛选").Style(
						s.FontSize(float32(tok.TextData)),
						s.TextColor(tok.Text),
						s.SingleLine(true),
					)
				})

				ui.PopoverBase(addBtn, st.PickerOpen, func(panel ui.Element) {
					ApplyElevation(panel, tok, LevelFloating)
					panel.Style(
						motion.AnchoredPopoverTransition(),
						s.Dynamic(func() s.Attr {
							vw := c.Size().Get().Width
							popW := float32(tok.Spacing48) * 6.8
							if vw > 0 && popW > vw-float32(tok.Spacing32) {
								popW = max(float32(tok.Spacing48)*5, vw-float32(tok.Spacing32))
							}
							return s.Width(popW)
						}),
						s.Padding(float32(tok.Spacing8)),
						s.Gap(float32(tok.Spacing8)),
					)

					ui.Text("组合条件筛选").Style(
						s.FontSize(float32(tok.TextMeta)),
						s.FontWeight(s.Bold),
						s.TextColor(tok.TextMuted),
					)

					ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(float32(tok.Spacing4))).Children(func() {
						for _, fd := range fields {
							fd := fd
							isCur := func() bool { return st.PickerField.Get() == fd.Key }
							ui.ButtonBase().Label(fd.Label).OnClick(func() {
								st.PickerField.Set(fd.Key)
							}).Style(
								s.Padding(float32(tok.Spacing4), float32(tok.Spacing8)),
								s.Radius(float32(tok.ControlRadius)),
								s.Hover(s.Background(tok.GhostHover)),
								s.When(isCur, s.Background(tok.SelectedRow), s.BorderWidth(1), s.BorderColor(tok.Border)),
							).Children(func() {
								ui.Text(fd.Label).Style(
									s.FontSize(float32(tok.TextMeta)),
									s.TextColor(func() s.Color {
										if isCur() {
											return tok.Text
										}
										return tok.TextMuted
									}),
									s.SingleLine(true),
								)
							})
						}
					})

					ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(tok.BorderSubtle))

					ui.DynamicOn(st.PickerField.Get, func(activeFieldKey string) {
						ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
							for _, fd := range fields {
								if fd.Key != activeFieldKey {
									continue
								}
								for _, opt := range fd.Options {
									opt := opt
									on := func() bool { return st.HasFilter(fd.Key, opt.Value) }
									ListItem(tok, ListItemOptions{
										Title:        opt.Label,
										SelectedWhen: on,
										StartSlot: func() {
											ui.Icon(func() *ui.SVG {
												if on() {
													return lucide.CircleCheck()
												}
												return lucide.Circle()
											}).Style(
												s.Width(float32(tok.IconSm)),
												s.Height(float32(tok.IconSm)),
												s.TextColor(func() s.Color {
													if on() {
														return tok.Accent
													}
													return tok.TextMuted
												}),
											)
										},
										OnClick: func() {
											st.ToggleFilter(fd.Key, opt.Value)
										},
									})
								}
							}
						})
					})
				})
			}

			// Clear button
			ui.Show(hasAnyFilter, func() {
				ui.ButtonBase().Label("清空筛选").OnClick(func() {
					st.Query.Set("")
					st.ClearFilters()
				}).Style(
					motion.TactilePress(),
					s.MinHeight(float32(tok.ButtonHeight)),
					s.Padding(0, float32(tok.Spacing8)),
					s.Radius(float32(tok.ControlRadius)),
					s.Hover(s.Background(tok.GhostHover)),
					s.Align(s.Center),
					s.Justify(s.Center),
				).Children(func() {
					ui.Text("清空筛选").Style(
						s.FontSize(float32(tok.TextMeta)),
						s.TextColor(tok.TextMuted),
						s.SingleLine(true),
					)
				})
			})
		})

		// Active filter chips row
		ui.Show(func() bool { return len(st.Active.Get()) > 0 }, func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Wrap(true),
				s.Align(s.Center),
				s.Gap(float32(tok.Spacing4)),
			).Children(func() {
				ui.Text("已启用条件：").Style(
					s.FontSize(float32(tok.TextMeta)),
					s.TextColor(tok.TextMuted),
				)
				ui.For(st.Active, func(f ActiveFilter) string {
					return f.FieldKey + "=" + f.Value
				}, func(f ActiveFilter) {
					fLbl, oLbl := resolveFilterLabels(fields, f)
					ui.ButtonBase().
						Label(fmt.Sprintf("%s: %s", fLbl, oLbl)).
						OnClick(func() { st.ToggleFilter(f.FieldKey, f.Value) }).
						Style(
							motion.TactilePress(),
							s.Padding(float32(tok.Spacing4), float32(tok.Spacing8)),
							s.Radius(float32(tok.ControlRadius)),
							s.Background(tok.AccentSoftBg),
							s.BorderWidth(1),
							s.BorderColor(tok.BorderSelected),
							s.Align(s.Center),
							s.Gap(float32(tok.Spacing4)),
						).Children(func() {
						ui.Text(fLbl + ":").Style(
							s.FontSize(float32(tok.TextMeta)),
							s.TextColor(tok.TextMuted),
							s.SingleLine(true),
						)
						ui.Text(oLbl).Style(
							s.FontSize(float32(tok.TextMeta)),
							s.FontWeight(s.Bold),
							s.TextColor(tok.Text),
							s.SingleLine(true),
						)
						ui.Icon(lucide.X()).Style(
							s.Width(float32(tok.Spacing12)),
							s.Height(float32(tok.Spacing12)),
							s.TextColor(tok.TextMuted),
						)
					})
				})
			})
		})
	})

	return root
}
