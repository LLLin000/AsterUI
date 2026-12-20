package components

import (
	"github.com/LLLin000/AsterUI/motion"
	"github.com/LLLin000/AsterUI/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ButtonVariant selects the visual emphasis of a Button or IconButton.
type ButtonVariant uint8

const (
	ButtonSecondary ButtonVariant = iota // Subtle bordered elevated surface (default)
	ButtonPrimary                        // High-contrast 10% Accent CTA
	ButtonOutline                        // Transparent fill with BorderStrong outline
	ButtonGhost                          // Transparent resting, GhostHover on pointer hover
	ButtonDanger                         // Destructive semantic action
)

// ButtonOptions configures ButtonWith.
type ButtonOptions struct {
	Variant      ButtonVariant
	LeadingIcon  *ui.SVG
	TrailingIcon *ui.SVG
}

func buttonVariantStyle(tok tokens.Tokens, v ButtonVariant) s.Attr {
	switch v {
	case ButtonPrimary:
		pressedBg := tok.AccentHover.Mix(tok.Text, 0.08)
		return s.Of(
			s.Padding(float32(tok.Spacing4), float32(tok.Spacing16)),
			s.Background(tok.Accent),
			s.TextColor(tok.AccentText),
			s.BorderWidth(1),
			s.BorderColor(tok.Accent),
			s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: tok.ShadowAmbient}),
			s.Hover(s.Background(tok.AccentHover), s.BorderColor(tok.AccentHover)),
			s.Pressed(s.Background(pressedBg), s.BorderColor(pressedBg), s.Opacity(0.92)),
			s.FocusVisible(s.BorderColor(tok.BorderFocused)),
			s.Disabled(s.Background(tok.ElementDisabled), s.TextColor(tok.TextDisabled), s.BorderColor(tok.BorderDisabled)),
		)
	case ButtonOutline:
		return s.Of(
			s.Background(s.Transparent),
			s.TextColor(tok.Text),
			s.BorderWidth(1),
			s.BorderColor(tok.BorderStrong),
			s.Hover(s.Background(tok.GhostHover), s.BorderColor(tok.TextMuted)),
			s.Pressed(s.Background(tok.GhostActive), s.BorderColor(tok.TextMuted)),
			s.FocusVisible(s.BorderColor(tok.BorderFocused)),
			s.Disabled(s.TextColor(tok.TextDisabled), s.BorderColor(tok.BorderDisabled)),
		)
	case ButtonGhost:
		return s.Of(
			s.Background(s.Transparent),
			s.TextColor(tok.TextMuted),
			s.BorderWidth(0),
			s.Hover(s.Background(tok.GhostHover), s.TextColor(tok.Text)),
			s.Pressed(s.Background(tok.GhostActive), s.TextColor(tok.Text)),
			s.FocusVisible(s.Background(tok.GhostHover), s.TextColor(tok.Text)),
			s.Disabled(s.TextColor(tok.TextDisabled)),
		)
	case ButtonDanger:
		fg := tok.AccentText
		hoverBg := tok.Danger.Mix(tok.Text, 0.12)
		return s.Of(
			s.Background(tok.Danger),
			s.TextColor(fg),
			s.BorderWidth(1),
			s.BorderColor(tok.Danger),
			s.Hover(s.Background(hoverBg), s.BorderColor(hoverBg)),
			s.Pressed(s.Background(hoverBg), s.BorderColor(hoverBg)),
			s.FocusVisible(s.BorderColor(tok.BorderFocused)),
			s.Disabled(s.Background(tok.ElementDisabled), s.TextColor(tok.TextDisabled), s.BorderColor(tok.BorderDisabled)),
		)
	default: // ButtonSecondary
		bg := tok.Surface
		shadow := s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: tok.ShadowAmbient})
		if tok.Dark {
			bg = tok.Elevated
			shadow = s.Shadow(
				s.BoxShadow{Y: 1, Color: tok.SpecularRimTop, Inset: true},
				s.BoxShadow{Y: 1, Blur: 2, Color: tok.ShadowAmbient},
			)
		}
		return s.Of(
			s.Background(bg),
			s.TextColor(tok.Text),
			s.BorderWidth(1),
			s.BorderColor(tok.Border),
			shadow,
			s.Hover(s.Background(tok.ElementHover), s.BorderColor(tok.BorderStrong)),
			s.Pressed(s.Background(tok.ElementActive), s.BorderColor(tok.BorderStrong)),
			s.FocusVisible(s.BorderColor(tok.BorderFocused)),
			s.Disabled(s.Background(tok.ElementDisabled), s.TextColor(tok.TextDisabled), s.BorderColor(tok.BorderDisabled)),
		)
	}
}

func buttonBaseMetrics(tok tokens.Tokens) s.Attr {
	pressAttr := s.Of()
	if !motion.ReducedMotionEnabled() {
		pressAttr = s.Pressed(s.Scale(0.97))
	}
	return s.Of(
		s.MinHeight(float32(tok.ButtonHeight)),
		s.Padding(float32(tok.Spacing4), float32(tok.Spacing12)),
		s.Radius(float32(tok.ControlRadius)),
		s.Gap(float32(tok.Spacing8)),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.FontSize(float32(tok.TextData)),
		s.FontWeight(s.Medium),
		s.Cursor(s.CursorPointer),
		s.NoShrink(true),
		s.NoWrap(true),
		ui.Animate(&ui.Transition{Animation: motion.Effective(motion.Micro), Colors: true, Pose: true, Shadow: true}),
		pressAttr,
	)
}

// Button builds a styled button using MyGo's ButtonBase, defaulting to ButtonSecondary.
func Button[V ui.StringValue](label V, variant ...ButtonVariant) ui.Element {
	return ButtonWith(label, ButtonOptions{Variant: firstOr(variant, ButtonSecondary)})
}

// ButtonWith builds a styled button with optional leading/trailing icons.
func ButtonWith[V ui.StringValue](label V, opts ButtonOptions) ui.Element {
	el := ui.ButtonBase().Style(
		themeStyle(func(tok tokens.Tokens) s.Attr {
			return s.Of(buttonBaseMetrics(tok), buttonVariantStyle(tok, opts.Variant))
		}),
	)
	el.Children(func() {
		if opts.LeadingIcon != nil {
			IconBoxSized(opts.LeadingIcon, peekTokens().IconSm)
		}
		ui.Text(label).Style(s.SingleLine(true))
		if opts.TrailingIcon != nil {
			IconBoxSized(opts.TrailingIcon, peekTokens().IconSm)
		}
	})
	return el
}

// IconButton builds a square icon-only button with an accessible Label, defaulting to ButtonGhost.
// Compact 24-28px desktop icon buttons automatically receive a 4px HitSlop so
// controls stay Obsidian-sharp visually while remaining effortless to click.
func IconButton(icon *ui.SVG, label string, variant ...ButtonVariant) ui.Element {
	v := firstOr(variant, ButtonGhost)
	el := ui.ButtonBase().Label(label).Style(
		themeStyle(func(tok tokens.Tokens) s.Attr {
			sz := float32(tok.ButtonHeight)
			slop := s.Of()
			if tok.ButtonHeight <= 28 {
				slop = s.HitSlop(4)
			}
			return s.Of(
				buttonBaseMetrics(tok),
				s.Width(sz),
				s.Height(sz),
				s.MinHeight(sz),
				buttonVariantStyle(tok, v),
				s.Padding(0),
				slop,
			)
		}),
	)
	el.Children(func() {
		IconBoxSized(icon, peekTokens().IconMd)
	})
	return el
}

// BadgeVariant selects the semantic tone of a Badge.
type BadgeVariant uint8

const (
	BadgeNeutral BadgeVariant = iota
	BadgeAccent
	BadgeSuccess
	BadgeWarning
	BadgeDanger
)

// Badge builds a compact pill badge with semantic token colors and optical
// vertical centering in horizontal bars.
func Badge[V ui.StringValue](text V, variant ...BadgeVariant) ui.Element {
	v := firstOr(variant, BadgeNeutral)
	el := ui.Box().BaseStyle(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.AlignSelf(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
		s.NoWrap(true),
	).Style(
		themeStyle(func(tok tokens.Tokens) s.Attr {
			bg, fg := tok.Elevated, tok.TextMuted
			switch v {
			case BadgeAccent:
				bg, fg = tok.AccentSoftBg, tok.Accent
			case BadgeSuccess:
				bg, fg = tok.Success.Alpha(0.11), tok.Success
			case BadgeWarning:
				bg, fg = tok.Warning.Alpha(0.13), tok.Warning
			case BadgeDanger:
				bg, fg = tok.Danger.Alpha(0.11), tok.Danger
			}
			return s.Of(
				s.MinHeight(float32(tok.Spacing24)),
				s.Padding(0, float32(tok.Spacing8)),
				s.Radius(float32(tok.PillRadius)),
				s.Background(bg),
				s.TextColor(fg),
				s.BorderWidth(0),
				s.FontSize(float32(tok.TextMeta)),
				s.FontWeight(s.Medium),
			)
		}),
	)
	el.Children(func() {
		ui.Text(text).Style(s.SingleLine(true))
	})
	return el
}
