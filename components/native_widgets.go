package components

import (
	"time"

	"github.com/LLLin000/AsterUI/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FindBar renders MyGo's native in-page find bar (query input, match counter,
// prev/next steppers, Escape/Done close) while open is true, guarded with an
// explicit minimum height and padding so it never collapses or clips vertically.
func FindBar(open *ui.Signal[bool], query *ui.Signal[string], countFn func() int, match *ui.Signal[int]) {
	ui.Show(open, func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.NoShrink(true),
			s.MinHeight(34),
			s.Justify(s.Center),
			themeStyle(func(tok tokens.Tokens) s.Attr {
				return s.Of(
					s.Padding(float32(tok.Spacing4), float32(tok.Spacing8)),
					s.Background(tok.Surface),
				)
			}),
		).Children(func() {
			ui.FindBar(open, query, countFn, match)
		})
	})
}

// DateInput wraps MyGo's locale-aware native DateInput styled with AsterUI's
// Obsidian precision scale tokens.
func DateInput(dt *ui.Signal[time.Time]) ui.Element {
	return ui.DateInput(dt).Style(
		themeStyle(func(tok tokens.Tokens) s.Attr {
			return s.Of(
				s.MinHeight(float32(tok.InputHeight)),
				s.Radius(float32(tok.ControlRadius)),
				s.FontSize(float32(tok.TextData)),
				s.Background(tok.Surface),
				s.BorderColor(tok.Border),
				s.TextColor(tok.Text),
			)
		}),
	)
}

// TimeInput wraps MyGo's locale-aware native TimeInput styled with AsterUI's
// Obsidian precision scale tokens.
func TimeInput(dt *ui.Signal[time.Time]) ui.Element {
	return ui.TimeInput(dt).Style(
		themeStyle(func(tok tokens.Tokens) s.Attr {
			return s.Of(
				s.MinHeight(float32(tok.InputHeight)),
				s.Radius(float32(tok.ControlRadius)),
				s.FontSize(float32(tok.TextData)),
				s.Background(tok.Surface),
				s.BorderColor(tok.Border),
				s.TextColor(tok.Text),
			)
		}),
	)
}

// ShortcutRecorder wraps MyGo's native keyboard ShortcutRecorder styled with
// AsterUI's compact desktop control metrics.
func ShortcutRecorder(ks *ui.Signal[ui.KeyShortcut]) *ui.ShortcutRecorderElement {
	el := ui.ShortcutRecorder(ks)
	el.Style(
		themeStyle(func(tok tokens.Tokens) s.Attr {
			return s.Of(
				s.MinHeight(float32(tok.InputHeight)),
				s.FontSize(float32(tok.TextData)),
			)
		}),
	)
	return el
}

// EditableText wraps MyGo's native inline EditableText control, invoking
// onCommit (when non-nil) whenever the user commits a new value.
func EditableText(text *ui.Signal[string], onCommit func(string)) ui.Element {
	el := ui.EditableText(text).Style(
		themeStyle(func(tok tokens.Tokens) s.Attr {
			return s.Of(
				s.FontSize(float32(tok.TextData)),
				s.TextColor(tok.Text),
			)
		}),
	)
	if onCommit != nil && text != nil {
		el.OnChange(func() {
			onCommit(text.Peek())
		})
	}
	return el
}

// Meter wraps MyGo's native level indicator Meter between min and max with
// optional semantic threshold levels styled on AsterUI's recessed well track.
func Meter[V ui.FloatValue](val V, min, max float64, opts ...*ui.MeterLevels) ui.Element {
	levels := firstOr(opts, nil)
	return ui.Meter(val, min, max, levels).Style(
		themeStyle(func(tok tokens.Tokens) s.Attr {
			return s.Of(
				s.Height(6),
				s.Radius(float32(tok.PillRadius)),
				s.Background(tok.RecessedWell),
			)
		}),
	)
}

// ProgressBar wraps MyGo's native ProgressBar (0..1 determinate or <0
// indeterminate) styled with AsterUI's recessed well track and Accent fill.
func ProgressBar[V ui.FloatValue](val V) ui.Element {
	return ui.ProgressBar(val).Style(
		themeStyle(func(tok tokens.Tokens) s.Attr {
			return s.Of(
				s.Height(6),
				s.Radius(float32(tok.PillRadius)),
				s.Background(tok.RecessedWell),
				s.TextColor(tok.Accent),
			)
		}),
	)
}

// Toolbar wraps MyGo's accessible keyboard-navigable Toolbar with overflow menu
// support, labeled by label and sized to AsterUI's Obsidian chrome grid.
func Toolbar(label string, fn func()) ui.Element {
	return ui.Toolbar(fn).Label(label).Style(
		themeStyle(func(tok tokens.Tokens) s.Attr {
			return s.Of(
				s.Gap(float32(tok.Spacing4)),
				s.Padding(float32(tok.Spacing4)),
				s.MinHeight(float32(tok.ButtonHeight)+float32(tok.Spacing8)),
			)
		}),
	)
}

// TooltipTruncated attaches MyGo's native overflow-only tooltip to el so the
// full text appears automatically on hover only when el is truncated.
func TooltipTruncated(el ui.Element) ui.Element {
	return el.TooltipTruncated()
}
