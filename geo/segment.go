package geo

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/components"
	"github.com/LLLin000/AsterUI/motion"
	"github.com/LLLin000/AsterUI/tokens"
)

// SegmentBarMode controls label visibility in SegmentIconBar.
type SegmentBarMode uint8

const (
	// ModeActiveExpanded displays icon + short label for the active item and
	// icon-only + hover tooltip for inactive items (Decision 1.A default).
	ModeActiveExpanded SegmentBarMode = iota
	// ModeIconOnly hides all text labels and attaches hover tooltips (e.g. semantic zoom).
	ModeIconOnly
	// ModeAlwaysLabel always displays labels alongside icons (mobile <680dp fallback).
	ModeAlwaysLabel
)

// SegmentIconOption defines a single selectable item in SegmentIconBar.
type SegmentIconOption[T comparable] struct {
	Value    T
	Icon     *ui.SVG
	Label    string
	Short    string // Optional short 2-char label; defaults to Label when empty
	Disabled bool
}

type segmentBarMatchKey struct {
	id *byte
}

type segmentBarConfig struct {
	mode      SegmentBarMode
	matchKey  any
	label     string
	fillWidth bool
}

// SegmentBarOption configures SegmentIconBar.
type SegmentBarOption func(*segmentBarConfig)

// WithSegmentMode selects ModeActiveExpanded, ModeIconOnly, or ModeAlwaysLabel.
func WithSegmentMode(mode SegmentBarMode) SegmentBarOption {
	return func(c *segmentBarConfig) {
		c.mode = mode
	}
}

// WithSegmentMatchKey sets a custom shared-element transition match key.
func WithSegmentMatchKey(key any) SegmentBarOption {
	return func(c *segmentBarConfig) {
		c.matchKey = key
	}
}

// WithSegmentLabel sets an accessible label for the radio group.
func WithSegmentLabel(label string) SegmentBarOption {
	return func(c *segmentBarConfig) {
		c.label = label
	}
}

// WithSegmentFillWidth expands the capsule to fill its parent horizontally.
func WithSegmentFillWidth(fill bool) SegmentBarOption {
	return func(c *segmentBarConfig) {
		c.fillWidth = fill
	}
}

// SegmentIconBar renders a floating porcelain/glass PillRadius segmented capsule
// using motion.SharedPillTransition for the elevated active pill.
// Inactive items attach components.Tooltip strictly when their text label is hidden.
func SegmentIconBar[T comparable](tok tokens.Tokens, selected *ui.Signal[T], opts []SegmentIconOption[T], cfg ...SegmentBarOption) ui.Element {
	c := segmentBarConfig{
		mode: ModeActiveExpanded,
	}
	for _, fn := range cfg {
		if fn != nil {
			fn(&c)
		}
	}
	if c.matchKey == nil {
		c.matchKey = segmentBarMatchKey{id: new(byte)}
	}

	trackBg := tok.Elevated
	if tok.Dark {
		trackBg = tok.Surface
	}
	trackAttrs := []s.Attr{
		s.Direction(s.Horizontal),
		s.Height(float32(tok.Spacing24) + float32(tok.Spacing4)),
		s.AlignSelf(s.Center),
		s.Background(trackBg),
		s.BorderWidth(1),
		s.BorderColor(tok.Line2),
		s.Radius(float32(tok.PillRadius)),
		s.Padding(2),
		s.Gap(1),
		s.Align(s.Center),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 4, Color: tok.ShadowAmbient}),
	}
	if c.fillWidth {
		trackAttrs = append(trackAttrs, s.Width(s.Fill))
	} else {
		trackAttrs = append(trackAttrs, s.NoShrink(true))
	}

	track := ui.Row().Role(ui.RoleRadioGroup).BaseStyle(trackAttrs...)
	if c.label != "" {
		track.Label(c.label)
	}

	pillBg := tok.Surface
	pillRim := tok.Line2
	pillShadow := s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: tok.ShadowAmbient})
	if tok.Dark {
		pillBg = tok.Elevated
		pillRim = tok.Line2
		pillShadow = s.Shadow(
			s.BoxShadow{Y: 1, Color: tok.SpecularRimTop, Inset: true},
			s.BoxShadow{Y: 1, Blur: 4, Color: tok.ShadowAmbient},
		)
	} else {
		pillShadow = s.Shadow(
			s.BoxShadow{Y: 1, Color: tok.SpecularRimTop, Inset: true},
			s.BoxShadow{Y: 1, Blur: 3, Color: tok.ShadowAmbient},
		)
	}

	track.Children(func() {
		for _, opt := range opts {
			opt := opt
			displayLabel := opt.Short
			if displayLabel == "" {
				displayLabel = opt.Label
			}
			isSelected := func() bool {
				return selected != nil && selected.Get() == opt.Value
			}
			showLabel := func() bool {
				switch c.mode {
				case ModeAlwaysLabel:
					return true
				case ModeIconOnly:
					return false
				default:
					return isSelected()
				}
			}

			btnAttrs := []s.Attr{
				motion.TactilePress(),
				s.Height(float32(tok.Spacing24) - 2),
				s.Padding(0, 7),
				s.Radius(float32(tok.PillRadius)),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Disabled(s.Opacity(0.45)),
			}
			if !opt.Disabled {
				btnAttrs = append(btnAttrs, s.Hover(s.Background(tok.GhostHover)))
			}
			if c.fillWidth {
				btnAttrs = append(btnAttrs, s.Grow(1), s.MinWidth(0))
			} else {
				btnAttrs = append(btnAttrs, s.NoShrink(true))
			}

			btn := ui.ButtonBase().
				Role(ui.RoleRadio).
				Label(opt.Label).
				Checked(isSelected).
				Disabled(opt.Disabled).
				BaseStyle(btnAttrs...).
				Style(s.When(showLabel, s.Padding(0, 10))).
				OnClick(func() {
					if selected != nil && !opt.Disabled {
						selected.Set(opt.Value)
					}
				})

			btn.Children(func() {
				// Dedicated background layer before content so Show swaps never reorder above icon/text.
				ui.Box().IgnoreInput(true).Style(
					s.Position(s.Absolute),
					s.Top(0), s.Right(0), s.Bottom(0), s.Left(0),
				).Children(func() {
					ui.Show(isSelected, func() {
						ui.Box().IgnoreInput(true).Style(
							s.Position(s.Absolute),
							s.Top(0), s.Right(0), s.Bottom(0), s.Left(0),
							s.Radius(float32(tok.PillRadius)),
							s.Background(pillBg),
							s.BorderWidth(1),
							s.BorderColor(pillRim),
							pillShadow,
							motion.SharedPillTransition(c.matchKey),
						)
					})
				})

				fgCol := func() s.Color {
					if opt.Disabled {
						return tok.TextDisabled
					}
					if isSelected() {
						return tok.Text
					}
					return tok.TextMuted
				}

				ui.Row().Style(
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Gap(4),
				).Children(func() {
					if opt.Icon != nil {
						ui.Icon(opt.Icon).Style(
							s.Width(float32(tok.IconMd)),
							s.Height(float32(tok.IconMd)),
							s.TextColor(fgCol),
							s.NoShrink(true),
						)
					}
					ui.Show(showLabel, func() {
						ui.Text(displayLabel).Style(
							s.FontSize(float32(tok.TextMeta)),
							s.FontWeight(s.Semibold),
							s.TextColor(fgCol),
							s.SingleLine(true),
						)
					})
				})
			})

			// Per Tern discipline: attach tooltip strictly when label is hidden.
			if c.mode != ModeAlwaysLabel {
				components.Tooltip(btn, func() string {
					if showLabel() {
						return ""
					}
					return opt.Label
				})
			}
		}
	})
	return track
}
