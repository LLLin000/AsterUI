package components

import (
	"strconv"
	"strings"

	"github.com/LLLin000/AsterUI/icons/lucide"
	"github.com/LLLin000/AsterUI/motion"
	"github.com/LLLin000/AsterUI/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TextBoxOptions configures TextBox.
type TextBoxOptions struct {
	Placeholder string
	Label       string
	Password    bool
}

func inputFieldStyle(tok tokens.Tokens) s.Attr {
	focusShadow := s.Shadow(
		s.BoxShadow{Spread: 2, Blur: 0, Color: tok.Accent.Alpha(0.10)},
		s.BoxShadow{Y: 1, Blur: 2, Color: tok.ShadowAmbient},
	)
	return s.Of(
		motion.LiquidSurfaceTransition(),
		s.MinHeight(float32(tok.InputHeight)),
		s.Padding(float32(tok.Spacing4), float32(tok.Spacing12)),
		s.Radius(float32(tok.ControlRadius)),
		s.FontSize(float32(tok.TextData)),
		s.Background(tok.RecessedWell),
		s.TextColor(tok.Text),
		s.PlaceholderColor(tok.TextPlaceholder),
		s.BorderWidth(1),
		s.BorderColor(s.Transparent),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: tok.InsetShadow, Inset: true}),
		s.Hover(s.BorderColor(tok.BorderSubtle)),
		s.Pressed(s.Background(tok.Surface), s.BorderColor(tok.BorderStrong)),
		s.Focused(
			s.Background(tok.Surface),
			s.BorderColor(tok.BorderStrong),
			focusShadow,
		),
		s.FocusVisible(
			s.Background(tok.Surface),
			s.BorderColor(tok.BorderStrong),
			focusShadow,
		),
		s.Invalid(s.BorderColor(tok.Danger)),
		s.Disabled(s.Background(tok.ElementDisabled), s.TextColor(tok.TextDisabled), s.BorderColor(tok.BorderDisabled)),
	)
}

// TextBox builds a single-line text input backed by ui.TextInputBase.
func TextBox(value *ui.Signal[string], opts ...TextBoxOptions) *ui.TextInputElement {
	in := ui.TextInputBase(value)
	in.Style(themeStyle(inputFieldStyle))
	if len(opts) > 0 {
		o := opts[0]
		if o.Placeholder != "" {
			in.Placeholder(o.Placeholder)
		}
		if o.Label != "" {
			in.Label(o.Label)
		}
		if o.Password {
			in.Password(true)
		}
	}
	// Preempt MyGo's built-in textEdit.editKey during active IME composition so leaked
	// raw KeyPress events (Backspace/Enter/Escape/navigation on Windows TSF / Linux IBus)
	// never delete committed prefix characters or trigger premature submit/dismiss.
	in.OnKey(func(k ui.KeyEvent) bool {
		if !ui.Untrack(in.Composing) {
			return false
		}
		if k.Mods&(ui.Cmd|ui.Ctrl|ui.Alt) != 0 {
			return false
		}
		switch k.Key {
		case ui.KeyBackspace, ui.KeyDelete, ui.KeyEnter, ui.KeyEscape, ui.KeyTab,
			ui.KeyUp, ui.KeyDown, ui.KeyLeft, ui.KeyRight,
			ui.KeyHome, ui.KeyEnd, ui.KeyPageUp, ui.KeyPageDown:
			return true
		}
		return false
	})
	return in
}

// TextArea builds a multi-line text area backed by ui.TextAreaBase.
func TextArea(value *ui.Signal[string]) *ui.TextAreaElement {
	ta := ui.TextAreaBase(value)
	ta.Style(
		s.MinHeight(80),
		themeStyle(func(tok tokens.Tokens) s.Attr {
			return s.Of(
				inputFieldStyle(tok),
				s.Padding(float32(tok.Spacing8), float32(tok.Spacing12)),
			)
		}),
	)
	return ta
}

// NumberInputElement wraps NumberInput's outer RoleGroup while forwarding Label
// to the inner numeric RoleTextField and disambiguating the stepper buttons.
type NumberInputElement struct {
	ui.Element
	input *ui.TextInputElement
	dec   ui.Element
	inc   ui.Element
}

// Key assigns a stable identity key to the outer NumberInput group and returns n
// so callers can chain .Key(...).Label(...) without losing NumberInputElement forwarding.
func (n *NumberInputElement) Key(k any) *NumberInputElement {
	if n == nil {
		return nil
	}
	n.Element.Key(k)
	return n
}

// Label sets the accessible name on the outer group, inner numeric text field,
// and localized decrement/increment stepper buttons ("减少<label>" / "增加<label>").
func (n *NumberInputElement) Label(label string) *NumberInputElement {
	if n == nil {
		return nil
	}
	trimmed := strings.TrimSpace(label)
	n.Element.Label(trimmed)
	if trimmed != "" {
		n.input.Label(trimmed)
		n.dec.Label("减少" + trimmed)
		n.inc.Label("增加" + trimmed)
	} else {
		n.input.Label("")
		n.dec.Label("减少")
		n.inc.Label("增加")
	}
	return n
}

// Style applies style attributes to the outer NumberInput group and returns n
// so callers can chain .Style(...).Label(...) or .Label(...).Style(...) freely.
func (n *NumberInputElement) Style(attrs ...s.Attr) *NumberInputElement {
	if n == nil {
		return nil
	}
	n.Element.Style(attrs...)
	return n
}

// NumberInput builds a numeric field with clamped stepping and - / + step buttons.
// Pass an optional label or chain .Label(...) so the inner RoleTextField and
// localized decrement/increment stepper buttons expose distinct Chinese names.
func NumberInput(value *ui.Signal[float64], lo, hi, step float64, label ...string) *NumberInputElement {
	if step <= 0 {
		step = 1
	}
	dec := stepDecimals(step)
	format := func(v float64) string { return strconv.FormatFloat(v, 'f', dec, 64) }

	shown := clampStep(value.Peek(), lo, hi, step)
	text := ui.NewSignal(format(shown))

	row := ui.Row().BaseStyle(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.NoShrink(true),
	).Style(
		themeStyle(func(tok tokens.Tokens) s.Attr {
			return s.Gap(float32(tok.Spacing4))
		}),
	).Role(ui.RoleGroup)

	setValue := func(v float64) {
		clamped := clampStep(v, lo, hi, step)
		shown = clamped
		value.Set(clamped)
	}
	stepBy := func(delta float64) {
		next := clampStep(value.Peek()+delta, lo, hi, step)
		shown = next
		value.Set(next)
		text.Set(format(next))
	}

	row.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		switch k.Key {
		case ui.KeyUp:
			stepBy(step)
			return true
		case ui.KeyDown:
			stepBy(-step)
			return true
		}
		return false
	})

	var in *ui.TextInputElement
	var decBtn, incBtn ui.Element
	row.Children(func() {
		in = TextBox(text)
		in.Step(step)
		in.Style(s.Width(80), s.MinWidth(0), s.FontFeatures("tnum"))
		in.OnFocus(func(focused bool) {
			if !focused {
				text.Set(format(clampStep(value.Peek(), lo, hi, step)))
			}
		})

		ui.Watch(text.Get, func(raw, _ string) {
			trimmed := strings.TrimSpace(raw)
			if v, err := strconv.ParseFloat(trimmed, 64); err == nil && v >= lo && v <= hi {
				clamped := clampStep(v, lo, hi, step)
				if clamped != value.Peek() {
					setValue(clamped)
				}
			}
		})
		ui.Watch(value.Get, func(v, _ float64) {
			clamped := clampStep(v, lo, hi, step)
			if clamped != shown {
				shown = clamped
				text.Set(format(clamped))
			}
		})

		decBtn = IconButton(lucide.Minus(), "减少", ButtonSecondary).
			Disabled(func() bool { return value.Get() <= lo }).
			OnClick(func() { stepBy(-step) })
		incBtn = IconButton(lucide.Plus(), "增加", ButtonSecondary).
			Disabled(func() bool { return value.Get() >= hi }).
			OnClick(func() { stepBy(step) })
	})
	el := &NumberInputElement{
		Element: row,
		input:   in,
		dec:     decBtn,
		inc:     incBtn,
	}
	if len(label) > 0 && strings.TrimSpace(label[0]) != "" {
		el.Label(label[0])
	}
	return el
}

// SelectOption represents a selectable item in Select.
type SelectOption[T comparable] struct {
	Value    T
	Label    string
	Disabled bool
}

func attachSelectPopup[T comparable](sel *ui.SelectParts[T], selected *ui.Signal[T], options []SelectOption[T], place ui.Placement) {
	sel.Popup(func(panel ui.Element) {
		panel.Style(
			motion.AnchoredPopoverTransition(),
			s.MaxHeight(320),
			s.Overflow(s.Scroll),
			themeStyle(func(tok tokens.Tokens) s.Attr {
				shadow := s.Shadow(
					s.BoxShadow{Y: 2, Blur: 6, Color: tok.ShadowAmbient},
					s.BoxShadow{Y: 8, Blur: 26, Color: tok.ShadowAmbient},
				)
				if tok.Dark {
					shadow = s.Shadow(s.BoxShadow{Y: 10, Blur: 30, Color: tok.ShadowColor})
				}
				return s.Of(
					s.Background(tok.Surface),
					tokens.TopLitBorder(tok, 1),
					s.Radius(float32(tok.PanelRadius)),
					s.Padding(float32(tok.Spacing4)),
					s.Gap(2),
					shadow,
				)
			}),
		)
		for _, opt := range options {
			o := opt
			item := sel.Item(o.Value).Label(o.Label).Style(
				s.Direction(s.Horizontal),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				s.Cursor(s.CursorPointer),
				s.NoShrink(true),
				themeStyle(func(tok tokens.Tokens) s.Attr {
					return s.Of(
						s.Padding(float32(tok.Spacing4), float32(tok.Spacing8)),
						s.Radius(tok.InnerPanelRadius(tok.Spacing4)),
						s.FontSize(float32(tok.TextData)),
						s.TextColor(tok.Text),
						s.Gap(float32(tok.Spacing8)),
						s.Hover(s.Background(tok.ElementHover)),
						s.Pressed(s.Background(tok.ElementActive)),
						s.Focused(s.Background(tok.ElementHover)),
						s.Checked(s.Background(tok.SelectedRow), s.FontWeight(s.Medium)),
						s.Disabled(s.TextColor(tok.TextDisabled), s.Cursor(s.CursorDefault)),
					)
				}),
			)
			if o.Disabled {
				item.Disabled(true)
			}
			item.Children(func() {
				ui.Text(o.Label).Style(s.SingleLine(true))
				ui.Show(func() bool { return selected.Get() == o.Value }, func() {
					ui.Icon(lucide.Check()).Style(
						themeStyle(func(tok tokens.Tokens) s.Attr {
							return s.Of(
								s.Width(float32(tok.IconSm)),
								s.Height(float32(tok.IconSm)),
								s.TextColor(tok.Accent),
							)
						}),
					)
				})
			})
		}
	}, place)
}

// Select builds a dropdown select control backed by ui.SelectBase.
func Select[T comparable](selected *ui.Signal[T], options []SelectOption[T], label ...string) ui.Element {
	sel := ui.SelectBase(selected)
	labelFor := func(v T) string {
		for _, opt := range options {
			if opt.Value == v {
				return opt.Label
			}
		}
		return ""
	}

	sel.Trigger.BaseStyle(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Cursor(s.CursorPointer),
		s.NoShrink(true),
	).Style(
		themeStyle(func(tok tokens.Tokens) s.Attr {
			pressAttr := s.Of()
			if !motion.ReducedMotionEnabled() {
				pressAttr = s.Scale(0.97)
			}
			return s.Of(
				inputFieldStyle(tok),
				s.MinWidth(64),
				s.Gap(float32(tok.Spacing8)),
				s.Pressed(s.Background(tok.Surface), s.BorderColor(tok.InfoText), pressAttr),
				s.Disabled(s.Background(tok.ElementDisabled), s.TextColor(tok.TextDisabled), s.BorderColor(tok.BorderDisabled), s.Cursor(s.CursorDefault)),
			)
		}),
	)
	if len(label) > 0 && label[0] != "" {
		sel.Trigger.Label(label[0])
	}

	sel.Trigger.Children(func() {
		ui.Text(func() string {
			lbl := labelFor(selected.Get())
			if lbl == "" {
				return "请选择…"
			}
			return lbl
		}).Style(
			s.SingleLine(true),
			themeStyle(func(tok tokens.Tokens) s.Attr {
				if labelFor(selected.Get()) == "" {
					return s.TextColor(tok.TextPlaceholder)
				}
				return s.TextColor(tok.Text)
			}),
		)
		ui.Box().Style(
			s.Align(s.Center),
			s.Justify(s.Center),
			s.NoShrink(true),
			ui.Animate(&ui.Transition{Animation: motion.Effective(motion.Snappy), Pose: true}),
			s.When(sel.Open, s.Rotate(180)),
			themeStyle(func(tok tokens.Tokens) s.Attr {
				sz := float32(tok.IconBoxSize)
				return s.Of(s.Width(sz), s.Height(sz))
			}),
		).Children(func() {
			ui.Icon(lucide.ChevronDown()).Style(themeStyle(func(tok tokens.Tokens) s.Attr {
				return s.Of(
					s.Width(float32(tok.IconSm)),
					s.Height(float32(tok.IconSm)),
					s.TextColor(tok.TextMuted),
				)
			}))
		})
	})

	attachSelectPopup(sel, selected, options, ui.Placement{Side: ui.SideBottom, Offset: 4, MatchWidth: true})

	return sel.Trigger
}

// SelectQuiet builds a calm borderless inline select trigger that opens the same
// elevated, top-lit popup menu as Select.
func SelectQuiet[T comparable](selected *ui.Signal[T], options []SelectOption[T], label ...string) ui.Element {
	sel := ui.SelectBase(selected)
	labelFor := func(v T) string {
		for _, opt := range options {
			if opt.Value == v {
				return opt.Label
			}
		}
		return ""
	}

	sel.Trigger.BaseStyle(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.AlignSelf(s.Center),
		s.Justify(s.SpaceBetween),
		s.Cursor(s.CursorPointer),
		s.NoShrink(true),
	).Style(
		motion.LiquidSurfaceTransition(),
		themeStyle(func(tok tokens.Tokens) s.Attr {
			bg := s.Transparent
			if sel.Open() {
				bg = tok.Text.Alpha(0.05)
			}
			pressAttr := s.Of()
			if !motion.ReducedMotionEnabled() {
				pressAttr = s.Scale(0.97)
			}
			return s.Of(
				s.Background(bg),
				s.BorderWidth(0),
				s.Radius(float32(tok.ControlRadius)),
				s.Padding(float32(tok.Spacing4), float32(tok.Spacing8)),
				s.Gap(float32(tok.Spacing4)),
				s.FontSize(float32(tok.TextData)),
				s.TextColor(tok.Text),
				s.Hover(s.Background(tok.Text.Alpha(0.05))),
				s.Focused(s.Background(tok.Text.Alpha(0.05))),
				s.FocusVisible(s.Background(tok.Text.Alpha(0.05))),
				s.Pressed(s.Background(tok.Text.Alpha(0.08)), pressAttr),
				s.Disabled(s.TextColor(tok.TextDisabled), s.Cursor(s.CursorDefault)),
			)
		}),
	)
	if len(label) > 0 && label[0] != "" {
		sel.Trigger.Label(label[0])
	}

	sel.Trigger.Children(func() {
		ui.Text(func() string {
			lbl := labelFor(selected.Get())
			if lbl == "" {
				return "请选择…"
			}
			return lbl
		}).Style(
			s.SingleLine(true),
			themeStyle(func(tok tokens.Tokens) s.Attr {
				color := tok.Text
				if labelFor(selected.Get()) == "" {
					color = tok.TextPlaceholder
				}
				return s.Of(
					s.FontSize(float32(tok.TextData)),
					s.TextColor(color),
				)
			}),
		)
		ui.Box().Style(
			s.Align(s.Center),
			s.Justify(s.Center),
			s.NoShrink(true),
			ui.Animate(&ui.Transition{Animation: motion.Effective(motion.Snappy), Pose: true}),
			s.When(sel.Open, s.Rotate(180)),
			themeStyle(func(tok tokens.Tokens) s.Attr {
				sz := float32(tok.IconSm)
				return s.Of(s.Width(sz), s.Height(sz))
			}),
		).Children(func() {
			ui.Icon(lucide.ChevronDown()).Style(themeStyle(func(tok tokens.Tokens) s.Attr {
				return s.Of(
					s.Width(float32(tok.IconSm)),
					s.Height(float32(tok.IconSm)),
					s.TextColor(tok.TextMuted),
				)
			}))
		})
	})

	attachSelectPopup(sel, selected, options, ui.Placement{Side: ui.SideBottom, Offset: 4})

	return sel.Trigger
}

// SelectQuietString is a convenience wrapper around SelectQuiet for string SelectOptions.
func SelectQuietString(selected *ui.Signal[string], options []SelectOption[string], label ...string) ui.Element {
	return SelectQuiet(selected, options, label...)
}

// SelectString is a convenience wrapper around Select for string slices.
func SelectString(selected *ui.Signal[string], options []string, label ...string) ui.Element {
	items := make([]SelectOption[string], len(options))
	for i, opt := range options {
		items[i] = SelectOption[string]{Value: opt, Label: opt}
	}
	return Select(selected, items, label...)
}

// TagInput builds a token/tag input field backed by ui.TokenField.
func TagInput(tags *ui.Signal[[]string], suggestions ...string) *ui.TokenFieldElement {
	var sugg []string
	if len(suggestions) > 0 {
		sugg = suggestions
	}
	return TagInputWith(tags, sugg)
}

// TagInputWith builds a token/tag input field with a reactive or static suggestion list.
func TagInputWith[V ui.ListValue[string]](tags *ui.Signal[[]string], suggestions V) *ui.TokenFieldElement {
	tf := ui.TokenField(tags, suggestions)
	tf.Style(themeStyle(func(tok tokens.Tokens) s.Attr {
		return s.Of(
			inputFieldStyle(tok),
			s.Padding(float32(tok.Spacing4), float32(tok.Spacing8)),
		)
	}))
	return tf
}
