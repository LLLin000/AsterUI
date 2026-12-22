package interact

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/tokens"
)

type inlineExactConfig struct {
	id         string
	label      string
	unit       string
	constraint Constraint
	hooks      DragHooks[float64]
	display    func(float64) string
	minWidth   float32
}

// InlineExactOption configures InlineExact.
type InlineExactOption func(*inlineExactConfig)

// WithInlineLabel sets an accessible label for InlineExact.
func WithInlineLabel(label string) InlineExactOption {
	return func(c *inlineExactConfig) { c.label = label }
}

// WithInlineUnit sets the default unit appended/accepted by InlineExact.
func WithInlineUnit(unit string) InlineExactOption {
	return func(c *inlineExactConfig) {
		c.unit = unit
		if c.constraint.Unit == "" {
			c.constraint.Unit = unit
		}
	}
}

// WithInlineConstraint applies bounds and lock validation.
func WithInlineConstraint(constraint Constraint) InlineExactOption {
	return func(c *inlineExactConfig) {
		c.constraint = constraint
		if c.unit == "" && constraint.Unit != "" {
			c.unit = constraint.Unit
		}
	}
}

// WithInlineHooks wires coalesced begin/preview/commit/cancel callbacks.
func WithInlineHooks(hooks DragHooks[float64]) InlineExactOption {
	return func(c *inlineExactConfig) { c.hooks = hooks }
}

// WithInlineFormatter customizes the quiet resting numeric text.
func WithInlineFormatter(fn func(float64) string) InlineExactOption {
	return func(c *inlineExactConfig) { c.display = fn }
}

// InlineExact renders a calm tabular-numeral readout at rest (zero permanent <input> chrome)
// and swaps in-place into a compact validated text popover on click or Enter.
// Enter commits via OnCommit; Esc reverts via OnCancel.
func InlineExact(tok tokens.Tokens, value *ui.Signal[float64], opts ...InlineExactOption) ui.Element {
	cfg := inlineExactConfig{
		id:       autoHandleID("inline"),
		label:    "Exact Value",
		minWidth: 40,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	editing := ui.NewSignal(false)
	rawBuf := ui.NewSignal("")
	errText := ui.NewSignal("")
	startVal := ui.NewSignal(0.0)
	hovered := ui.NewSignal(false)

	currentVal := func() float64 {
		if value == nil {
			return 0
		}
		return value.Peek()
	}

	formatVal := func(v float64) string {
		if cfg.display != nil {
			return cfg.display(v)
		}
		return formatValueWithUnit(v, cfg.unit)
	}

	openEditor := func() {
		if cfg.constraint.Locked {
			EmitHaptic(HapticError)
			return
		}
		sv := currentVal()
		startVal.Set(sv)
		rawBuf.Set(formatCompactNumber(sv))
		errText.Set("")
		editing.Set(true)
		cfg.hooks.emitBegin(sv)
	}

	cancelEditor := func() {
		sv := startVal.Peek()
		if value != nil {
			value.Set(sv)
		}
		errText.Set("")
		editing.Set(false)
		cfg.hooks.emitCancel(sv)
	}

	commitEditor := func() {
		st := ValidateExactInput(rawBuf.Peek(), cfg.constraint, startVal.Peek(), cfg.id)
		if !st.Valid {
			errText.Set(st.ErrText)
			EmitHaptic(HapticError)
			return
		}
		if value != nil {
			value.Set(st.ParsedValue)
		}
		errText.Set("")
		editing.Set(false)
		if st.ParsedValue != startVal.Peek() {
			cfg.hooks.emitCommit(startVal.Peek(), st.ParsedValue)
			EmitHaptic(HapticSuccess)
		} else {
			cfg.hooks.emitCancel(startVal.Peek())
		}
	}

	return ui.Box().
		Style(s.MinWidth(cfg.minWidth), s.NoShrink(true)).
		Children(func() {
			ui.Show(editing.Get, func() {
				ui.Column().Style(s.Gap(float32(tok.Spacing4) * 0.5)).Children(func() {
					ui.Row().
						Style(
							s.Align(s.Center),
							s.Gap(float32(tok.Spacing4)),
							s.Padding(0, float32(tok.Spacing4)),
							s.Radius(float32(tok.ControlRadius)),
							s.Background(tok.Surface),
							s.BorderWidth(1),
							s.BorderColor(func() s.Color {
								if errText.Get() != "" {
									return tok.Danger
								}
								return tok.BorderFocused
							}),
						).
						Children(func() {
							inp := ui.TextInput(rawBuf).
								Placeholder(formatCompactNumber(startVal.Peek())).
								OnChange(func() {
									st := ValidateExactInput(rawBuf.Peek(), cfg.constraint, startVal.Peek(), cfg.id)
									if st.Valid {
										errText.Set("")
										cfg.hooks.emitPreview(st.ParsedValue)
									} else {
										errText.Set(st.ErrText)
									}
								}).
								OnSubmit(commitEditor).
								OnTextKey(func(k ui.TextKey) bool {
									if k.Key == ui.KeyEscape {
										cancelEditor()
										return true
									}
									return false
								})
							inp.Label(cfg.label).
								AutoFocus().
								Style(
									s.MinWidth(48),
									s.Width(68),
									s.Padding(float32(tok.Spacing4)*0.5, float32(tok.Spacing4)),
									s.FontSize(float32(tok.TextData)),
									s.FontFeatures("tnum"),
									s.TextColor(tok.Text),
								)
							if cfg.unit != "" {
								ui.Text(cfg.unit).Style(
									s.FontSize(float32(tok.TextMeta)),
									s.TextColor(tok.TextMuted),
									s.SingleLine(true),
									s.NoShrink(true),
								)
							}
						})

					ui.Show(func() bool { return errText.Get() != "" }, func() {
						ui.Text(errText.Get).Style(
							s.FontSize(float32(tok.TextMeta)),
							s.FontFeatures("tnum"),
							s.TextColor(tok.Danger),
							s.SingleLine(true),
						)
					})
				})
			}, func() {
				ui.ButtonBase().
					Label(func() string {
						v := 0.0
						if value != nil {
							v = value.Get()
						}
						return cfg.label + " " + formatVal(v)
					}).
					OnHover(func(in bool) { hovered.Set(in) }).
					OnClick(openEditor).
					OnKey(func(k ui.KeyEvent) bool {
						if k.Key == ui.KeyEnter {
							openEditor()
							return true
						}
						return false
					}).
					Style(
						s.Padding(float32(tok.Spacing4)*0.5, float32(tok.Spacing4)),
						s.Radius(float32(tok.ControlRadius)),
						s.Cursor(func() s.CursorShape {
							if cfg.constraint.Locked {
								return s.CursorNotAllowed
							}
							return s.CursorText
						}),
						s.BorderWidth(1),
						s.BorderColor(func() s.Color {
							if hovered.Get() && !cfg.constraint.Locked {
								return tok.Line2
							}
							return s.Transparent
						}),
						s.Background(func() s.Color {
							if hovered.Get() && !cfg.constraint.Locked {
								return tok.GhostHover
							}
							return s.Transparent
						}),
					).
					Children(func() {
						ui.Text(func() string {
							v := 0.0
							if value != nil {
								v = value.Get()
							}
							return formatVal(v)
						}).Style(
							s.FontSize(float32(tok.TextData)),
							s.FontFeatures("tnum"),
							s.TextColor(func() s.Color {
								if cfg.constraint.Locked {
									return tok.TextMuted
								}
								return tok.Text
							}),
							s.SingleLine(true),
						)
					})
			})
		})
}
