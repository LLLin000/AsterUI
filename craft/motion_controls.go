package craft

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/asterui/icons/lucide"
	"github.com/LLLin000/asterui/motion"
	"github.com/LLLin000/asterui/tokens"
)

type sharedPillMatchKey struct {
	id *byte
}

// SharedPillOption describes one selectable segment in SharedPill.
type SharedPillOption[T comparable] struct {
	Value    T
	Label    string
	Icon     *ui.SVG
	Disabled bool
}

// SharedPillOptions configures SharedPill layout and shared-geometry matching.
type SharedPillOptions struct {
	MatchKey  any
	FillWidth bool
	Compact   bool
	Label     string
}

// SharedPill renders an animated segmented pill selector whose active capsule
// glides magnetically across options using motion.SharedPillTransition.
func SharedPill[T comparable](tok tokens.Tokens, selected *ui.Signal[T], options []SharedPillOption[T], opts ...SharedPillOptions) ui.Element {
	var o SharedPillOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	matchKey := o.MatchKey
	if matchKey == nil {
		matchKey = sharedPillMatchKey{id: new(byte)}
	}
	pad := float32(tok.Spacing4)
	itemPadY := float32(tok.Spacing4)
	itemPadX := float32(tok.Spacing12)
	if o.Compact {
		itemPadY = float32(tok.Spacing4) * 0.5
		itemPadX = float32(tok.Spacing8)
	}

	trackBase := []s.Attr{
		s.Direction(s.Horizontal),
		RecessedWellStyle(tok),
		s.Padding(pad),
		s.Radius(float32(tok.PillRadius)),
		s.Align(s.Center),
		s.Gap(float32(tok.Spacing4)),
	}
	if o.FillWidth {
		trackBase = append(trackBase, s.Width(s.Fill))
	}
	track := ui.Row().Role(ui.RoleRadioGroup).BaseStyle(trackBase...)
	if o.Label != "" {
		track.Label(o.Label)
	}

	track.Children(func() {
		for _, opt := range options {
			opt := opt
			isSelected := func() bool {
				return selected != nil && selected.Get() == opt.Value
			}
			btnBase := []s.Attr{
				motion.TactilePress(),
				s.Padding(itemPadY, itemPadX),
				s.Radius(float32(tok.PillRadius)),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Disabled(s.Opacity(0.45)),
			}
			if !opt.Disabled {
				btnBase = append(btnBase, s.Hover(s.Background(tok.GhostHover)))
			}
			if o.FillWidth {
				btnBase = append(btnBase, s.Grow(1), s.MinWidth(0))
			}
			btn := ui.ButtonBase().
				Role(ui.RoleRadio).
				Label(opt.Label).
				Checked(isSelected).
				Disabled(opt.Disabled).
				BaseStyle(btnBase...)
			btn.OnClick(func() {
				if selected != nil && !opt.Disabled {
					selected.Set(opt.Value)
				}
			})

			btn.Children(func() {
				// Dedicated background layer before content so Show swaps never reorder above text.
				ui.Box().IgnoreInput(true).Style(
					s.Position(s.Absolute),
					s.Top(0), s.Right(0), s.Bottom(0), s.Left(0),
				).Children(func() {
					ui.Show(isSelected, func() {
						ui.Box().IgnoreInput(true).Style(
							s.Position(s.Absolute),
							s.Top(0), s.Right(0), s.Bottom(0), s.Left(0),
							s.Radius(float32(tok.PillRadius)),
							s.Background(tok.Surface),
							s.BorderWidth(1),
							s.BorderColor(tok.Border),
							s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: tok.ShadowAmbient}),
							motion.SharedPillTransition(matchKey),
						)
					})
				})

				fgColor := func() s.Color {
					if opt.Disabled {
						return tok.TextDisabled
					}
					if isSelected() {
						return tok.Text
					}
					return tok.TextMuted
				}
				fgWeight := func() s.Weight {
					if isSelected() {
						return s.Semibold
					}
					return s.Regular
				}
				ui.Row().Style(
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Gap(float32(tok.Spacing4)),
				).Children(func() {
					if opt.Icon != nil {
						ui.Icon(opt.Icon).Style(
							s.Width(float32(tok.IconSm)),
							s.Height(float32(tok.IconSm)),
							s.TextColor(fgColor),
							s.NoShrink(true),
						)
					}
					ui.Text(opt.Label).Style(
						s.FontSize(float32(tok.TextData)),
						s.FontWeight(fgWeight),
						s.TextColor(fgColor),
						s.SingleLine(true),
					)
				})
			})
		}
	})
	return track
}

// NumericRoll renders a tabular-numeral text element with AsterUI's mechanical
// digit-rolling ContentTransition so unchanged digits stay rock-solid while
// changed digits roll vertically.
func NumericRoll[V ui.StringValue](tok tokens.Tokens, value V) ui.Element {
	return ui.Text(value).
		ContentTransition(motion.NumericRoll()).
		BaseStyle(
			s.FontSize(float32(tok.TextData)),
			s.FontWeight(s.Bold),
			s.FontFeatures("tnum"),
			s.TextColor(tok.Text),
			s.SingleLine(true),
		)
}

// NumericRollInt renders an integer signal formatted with NumericRoll.
func NumericRollInt(tok tokens.Tokens, value *ui.Signal[int], format ...string) ui.Element {
	fmtStr := "%d"
	if len(format) > 0 && format[0] != "" {
		fmtStr = format[0]
	}
	return NumericRoll(tok, func() string {
		if value == nil {
			return fmt.Sprintf(fmtStr, 0)
		}
		return fmt.Sprintf(fmtStr, value.Get())
	})
}

// ScrubNumberOptions configures a Blender/Figma-style scrubbable numeric control.
type ScrubNumberOptions struct {
	Label       string
	Unit        string
	Min         float64
	Max         float64
	Step        float64
	Decimals    int
	Sensitivity float32 // DIPs per step (default 4)
	Width       float32 // 0 sizes responsively
	Disabled    bool
	OnCommit    func(from, to float64)
}

func clampScrub(v, minV, maxV float64) float64 {
	if maxV > minV {
		if v < minV {
			return minV
		}
		if v > maxV {
			return maxV
		}
	}
	return v
}

func roundScrubDecimals(v float64, decimals int) float64 {
	if decimals <= 0 {
		return math.Round(v)
	}
	pow := math.Pow(10, float64(decimals))
	return math.Round(v*pow) / pow
}

func formatScrubValue(v float64, decimals int) string {
	if decimals <= 0 {
		return strconv.FormatInt(int64(math.Round(v)), 10)
	}
	return fmt.Sprintf("%.*f", decimals, v)
}

// ScrubNumber renders a Blender/Figma-style scrubbable numeric pill built natively
// on ui.Scrub: drag horizontally to adjust live values (Shift = 10x, Alt = 0.1x),
// or click without dragging to enter inline text editing (Enter commits, Esc cancels).
func ScrubNumber(tok tokens.Tokens, value *ui.Signal[float64], opts ...ScrubNumberOptions) ui.Element {
	var o ScrubNumberOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	decimals := o.Decimals
	if decimals < 0 {
		decimals = 0
	}
	step := o.Step
	if step <= 0 {
		if decimals > 0 {
			step = math.Pow(10, -float64(decimals))
		} else {
			step = 1
		}
	}
	lo, hi := o.Min, o.Max
	if hi <= lo {
		lo, hi = -1e6, 1e6
	}
	sens := o.Sensitivity
	if sens <= 0 {
		sens = 4
	}

	editing := ui.NewSignal(false)
	scrubbing := ui.NewSignal(false)
	editBuf := ui.NewSignal("")

	commitEdit := func() {
		if value != nil {
			if parsed, err := strconv.ParseFloat(strings.TrimSpace(editBuf.Peek()), 64); err == nil {
				from := value.Peek()
				next := clampScrub(roundScrubDecimals(parsed, decimals), lo, hi)
				if next != from {
					value.Set(next)
				}
				if o.OnCommit != nil && next != from {
					o.OnCommit(from, next)
				}
			}
		}
		editing.Set(false)
	}
	cancelEdit := func() {
		editing.Set(false)
	}

	hostBase := []s.Attr{
		s.Direction(s.Horizontal),
		s.Align(s.Center),
	}
	if o.Width > 0 {
		hostBase = append(hostBase, s.Width(o.Width))
	}
	host := ui.Row().BaseStyle(hostBase...)

	host.Children(func() {
		ui.Show(editing, func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Align(s.Center),
				s.Gap(float32(tok.Spacing4)),
			).Children(func() {
				inp := ui.TextInput(editBuf).
					Keyboard(ui.KeyboardDecimal).
					OnSubmit(commitEdit).
					OnTextKey(func(k ui.TextKey) bool {
						if k.Key == ui.KeyEscape {
							cancelEdit()
							return true
						}
						return false
					})
				if o.Label != "" {
					inp.Label(o.Label)
				}
				inp.AutoFocus()
				inp.OnFocus(func(foc bool) {
					if !foc && editing.Peek() {
						commitEdit()
					}
				})
				inp.Style(
					s.Grow(1),
					s.MinWidth(0),
					s.Height(float32(tok.InputHeight)),
					s.Padding(0, float32(tok.Spacing8)),
					s.Radius(float32(tok.ControlRadius)),
					s.Background(tok.Surface),
					s.BorderWidth(1.5),
					s.BorderColor(tok.BorderFocused),
					s.FontSize(float32(tok.TextData)),
					s.FontFeatures("tnum"),
					s.TextColor(tok.Text),
				)
				if o.Unit != "" {
					ui.Text(o.Unit).Style(
						s.FontSize(float32(tok.TextMeta)),
						s.TextColor(tok.TextMuted),
						s.SingleLine(true),
						s.NoShrink(true),
					)
				}
				ui.ButtonBase().Label("确认").OnClick(commitEdit).Style(
					motion.TactilePress(),
					s.Width(float32(tok.InputHeight)),
					s.Height(float32(tok.InputHeight)),
					s.Radius(float32(tok.ControlRadius)),
					s.Background(tok.AccentSoftBg),
					s.BorderWidth(1),
					s.BorderColor(tok.BorderSelected),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.NoShrink(true),
				).Children(func() {
					ui.Icon(lucide.Check()).Style(
						s.Width(float32(tok.IconSm)),
						s.Height(float32(tok.IconSm)),
						s.TextColor(tok.Accent),
					)
				})
			})
		}, func() {
			lblPrefix := o.Label
			if lblPrefix == "" {
				lblPrefix = "数值"
			}
			pill := ui.ButtonBase().
				Disabled(o.Disabled).
				Label(func() string {
					v := 0.0
					if value != nil {
						v = value.Get()
					}
					if o.Unit != "" {
						return fmt.Sprintf("%s %s %s", lblPrefix, formatScrubValue(v, decimals), o.Unit)
					}
					return fmt.Sprintf("%s %s", lblPrefix, formatScrubValue(v, decimals))
				}).
				BaseStyle(
					s.Width(s.Fill),
					s.Height(float32(tok.InputHeight)),
					s.Padding(0, float32(tok.Spacing8)),
					s.Radius(float32(tok.ControlRadius)),
					s.Background(tok.Surface),
					s.BorderWidth(1),
					s.BorderColor(tok.Border),
					s.Justify(s.Start),
					s.Align(s.Center),
					s.Hover(s.Background(tok.ElementHover), s.BorderColor(tok.BorderStrong)),
					s.Disabled(s.Opacity(0.5)),
				).
				Style(
					s.When(scrubbing, s.Background(tok.AccentSoftBg), s.BorderWidth(1.5), s.BorderColor(tok.BorderFocused)),
				).
				OnClick(func() {
					if o.Disabled {
						return
					}
					cur := 0.0
					if value != nil {
						cur = value.Peek()
					}
					editBuf.Set(formatScrubValue(cur, decimals))
					editing.Set(true)
				})
			if value != nil && !o.Disabled {
				pill.Scrub(value, lo, hi, step, ui.ScrubOptions{
					Pixels:     sens,
					Scrubbing:  scrubbing,
					OnScrubEnd: o.OnCommit,
				})
			}
			pill.Children(func() {
				ui.Row().Style(
					s.Width(s.Fill),
					s.Align(s.Center),
					s.Gap(float32(tok.Spacing4)),
				).Children(func() {
					if o.Label != "" {
						ui.Text(o.Label).Style(
							s.FontSize(float32(tok.TextMeta)),
							s.TextColor(tok.TextMuted),
							s.SingleLine(true),
							s.NoShrink(true),
						)
					}
					ui.Spacer()
					ui.Icon(lucide.MoveHorizontal()).Style(
						s.Width(float32(tok.Spacing12)),
						s.Height(float32(tok.Spacing12)),
						s.TextColor(tok.TextPlaceholder),
						s.NoShrink(true),
					)
					NumericRoll(tok, func() string {
						v := 0.0
						if value != nil {
							v = value.Get()
						}
						return formatScrubValue(v, decimals)
					})
					if o.Unit != "" {
						ui.Text(o.Unit).Style(
							s.FontSize(float32(tok.TextMeta)),
							s.TextColor(tok.TextMuted),
							s.SingleLine(true),
							s.NoShrink(true),
						)
					}
				})
			})
		})
	})

	return host
}
