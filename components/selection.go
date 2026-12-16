package components

import (
	"github.com/LLLin000/AsterUI/icons/lucide"
	"github.com/LLLin000/AsterUI/motion"
	"github.com/LLLin000/AsterUI/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Checkbox builds an accessible checkbox backed by ui.CheckboxBase.
func Checkbox(checked *ui.Signal[bool], label string) ui.Element {
	el := ui.CheckboxBase(checked).Group().BaseStyle(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Cursor(s.CursorPointer),
		s.NoShrink(true),
	).Style(
		motion.TactilePress(),
		themeStyle(func(tok tokens.Tokens) s.Attr {
			return s.Of(
				s.Gap(float32(tok.Spacing8)),
				s.FontSize(float32(tok.TextData)),
				s.FontWeight(s.Medium),
				s.TextColor(tok.Text),
				s.Disabled(s.TextColor(tok.TextDisabled), s.Cursor(s.CursorDefault)),
			)
		}),
	)
	if label != "" {
		el.Label(label)
	}
	el.Children(func() {
		ui.Box().Style(
			s.Width(16),
			s.Height(16),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.NoShrink(true),
			ui.Animate(&ui.Transition{Animation: motion.Effective(motion.Instant), Colors: true}),
			s.Dynamic(func() s.Attr {
				tok := Tokens()
				r := tok.InnerControlRadius(tok.Spacing4 / 2)
				if checked.Get() {
					return s.Of(
						s.Radius(r),
						s.Background(tok.Accent),
						s.BorderWidth(1),
						s.BorderColor(tok.Accent),
						s.GroupHover(s.Background(tok.AccentHover), s.BorderColor(tok.AccentHover)),
						s.Disabled(s.Background(tok.ElementDisabled), s.BorderColor(tok.BorderDisabled)),
					)
				}
				return s.Of(
					s.Radius(r),
					s.Background(tok.Surface),
					s.BorderWidth(1),
					s.BorderColor(tok.BorderStrong),
					s.GroupHover(s.BorderColor(tok.Accent), s.Background(tok.ElementBg)),
					s.Disabled(s.Background(tok.ElementDisabled), s.BorderColor(tok.BorderDisabled)),
				)
			}),
		).Children(func() {
			ui.Show(checked, func() {
				ui.Icon(lucide.Check()).Style(
					s.Width(12),
					s.Height(12),
					themeStyle(func(tok tokens.Tokens) s.Attr {
						return s.TextColor(tok.AccentText)
					}),
				)
			})
		})
		if label != "" {
			ui.Text(label).Style(s.SingleLine(true))
		}
	})
	return el
}

// Switch builds a pill toggle switch backed by ui.SwitchBase with Snappy spring motion.
func Switch(on *ui.Signal[bool], label string) ui.Element {
	el := ui.SwitchBase(on).BaseStyle(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Cursor(s.CursorPointer),
		s.NoShrink(true),
	).Style(
		motion.TactilePress(),
		themeStyle(func(tok tokens.Tokens) s.Attr {
			return s.Of(
				s.Gap(float32(tok.Spacing8)),
				s.FontSize(float32(tok.TextData)),
				s.FontWeight(s.Medium),
				s.TextColor(tok.Text),
				s.Disabled(s.TextColor(tok.TextDisabled), s.Cursor(s.CursorDefault)),
			)
		}),
	)
	if label != "" {
		el.Label(label)
	}
	el.Children(func() {
		ui.Box().Style(
			s.Width(36),
			s.Height(20),
			s.Justify(s.Center),
			s.NoShrink(true),
			ui.Animate(&ui.Transition{Animation: motion.Effective(motion.Snappy), Colors: true}),
			s.Dynamic(func() s.Attr {
				tok := Tokens()
				trackPad := float32(tok.Spacing4) * 0.5
				if on.Get() {
					return s.Of(
						s.Padding(trackPad),
						s.Radius(float32(tok.PillRadius)),
						s.Background(tok.Accent),
						s.Hover(s.Background(tok.AccentHover)),
						s.Disabled(s.Background(tok.ElementDisabled)),
					)
				}
				return s.Of(
					s.Padding(trackPad),
					s.Radius(float32(tok.PillRadius)),
					s.Background(tok.BorderStrong),
					s.Hover(s.Background(tok.TextMuted)),
					s.Disabled(s.Background(tok.ElementDisabled)),
				)
			}),
		).Children(func() {
			ui.Box().Style(
				s.Width(16),
				s.Height(16),
				ui.Animate(&ui.Transition{Animation: motion.Effective(motion.Snappy), Pose: true, Colors: true}),
				themeStyle(func(tok tokens.Tokens) s.Attr {
					knobColor := tok.Surface
					if tok.Dark && on.Peek() {
						knobColor = tok.AccentText
					}
					return s.Of(
						s.Radius(float32(tok.PillRadius)),
						s.Background(knobColor),
						s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: tok.ShadowAmbient}),
					)
				}),
				s.When(on, s.X(16)),
			)
		})
		if label != "" {
			ui.Text(label).Style(s.SingleLine(true))
		}
	})
	return el
}

// Slider builds a horizontal or vertical slider backed by ui.SliderBase.
func Slider(value *ui.Signal[float64], lo, hi float64, opts ...ui.SliderOptions) ui.Element {
	var opt ui.SliderOptions
	if len(opts) > 0 {
		opt = opts[0]
	}
	vertical := opt.Orientation == ui.Vertical

	var sl ui.Element
	if vertical {
		sl = ui.SliderBase(value, lo, hi, opts...).BaseStyle(
			s.Width(20),
			s.MinHeight(120),
			s.Cursor(s.CursorPointer),
		)
	} else {
		sl = ui.SliderBase(value, lo, hi, opts...).BaseStyle(
			s.Height(20),
			s.MinWidth(120),
			s.Width(s.Fill),
			s.Cursor(s.CursorPointer),
		)
	}

	sl.Draw(func(p *ui.Painter, r ui.Rect) {
		tok := Tokens()
		var frac float32
		if hi > lo {
			frac = float32((value.Peek() - lo) / (hi - lo))
		}
		if frac < 0 {
			frac = 0
		}
		if frac > 1 {
			frac = 1
		}

		trackBg := tok.RecessedWell
		fillCol := tok.Accent
		thumbBorder := tok.Accent
		if p.Disabled() {
			fillCol = tok.TextDisabled
			thumbBorder = tok.BorderDisabled
		} else if p.Hovered() || p.Pressed() {
			thumbBorder = tok.BorderFocused
		}

		const trackThick = float32(4)
		const thumbSize = float32(16)

		if vertical {
			tx := r.X + (r.W-trackThick)/2
			usableH := r.H - thumbSize
			if usableH < 0 {
				usableH = 0
			}
			trackTop := r.Y + thumbSize/2
			p.Fill(ui.Rect{X: tx, Y: trackTop, W: trackThick, H: usableH}, trackBg, trackThick/2)
			filledH := usableH * frac
			p.Fill(ui.Rect{X: tx, Y: trackTop + usableH - filledH, W: trackThick, H: filledH}, fillCol, trackThick/2)

			cy := trackTop + usableH - filledH
			thumbR := ui.Rect{X: r.X + (r.W-thumbSize)/2, Y: cy - thumbSize/2, W: thumbSize, H: thumbSize}
			p.Shadow(thumbR, thumbSize/2, 0, 1, 3, 0, tok.ShadowAmbient)
			p.Fill(thumbR, tok.Surface, thumbSize/2)
			p.Border(thumbR, thumbBorder, 1.5, thumbSize/2)
			if sl.FocusVisible() {
				p.FocusRing(thumbR, thumbSize/2)
			}
			return
		}

		ty := r.Y + (r.H-trackThick)/2
		usableW := r.W - thumbSize
		if usableW < 0 {
			usableW = 0
		}
		trackLeft := r.X + thumbSize/2
		p.Fill(ui.Rect{X: trackLeft, Y: ty, W: usableW, H: trackThick}, trackBg, trackThick/2)
		filledW := usableW * frac
		p.Fill(ui.Rect{X: trackLeft, Y: ty, W: filledW, H: trackThick}, fillCol, trackThick/2)

		cx := trackLeft + filledW
		thumbR := ui.Rect{X: cx - thumbSize/2, Y: r.Y + (r.H-thumbSize)/2, W: thumbSize, H: thumbSize}
		p.Shadow(thumbR, thumbSize/2, 0, 1, 3, 0, tok.ShadowAmbient)
		p.Fill(thumbR, tok.Surface, thumbSize/2)
		p.Border(thumbR, thumbBorder, 1.5, thumbSize/2)
		if sl.FocusVisible() {
			p.FocusRing(thumbR, thumbSize/2)
		}
	})

	ui.Effect(func() {
		value.Get()
		sl.Repaint()
	})
	return sl
}
