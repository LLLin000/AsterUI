package components

import (
	"strings"
	"sync"

	"github.com/LLLin000/AsterUI/icons/lucide"
	"github.com/LLLin000/AsterUI/motion"
	"github.com/LLLin000/AsterUI/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const maxVisibleToasts = 2

type activeToastEntry struct {
	id      string
	normKey string
	dismiss func()
	hidden  *ui.Signal[bool]
}

type contextOverlayState struct {
	mu                sync.Mutex
	openSignals       map[*ui.Signal[bool]]int
	extSuppressedVal  bool
	extSuppressed     *ui.Signal[bool]
	tooltipStyleArmed bool
	toasts            []activeToastEntry
	pushedOrder       []string
	pushedNormByID    map[string]string
}

var (
	overlayStatesMu sync.Mutex
	overlayStates   = map[*ui.Context]*contextOverlayState{}
)

func getContextOverlayState(c *ui.Context) *contextOverlayState {
	if c == nil {
		return nil
	}
	overlayStatesMu.Lock()
	defer overlayStatesMu.Unlock()
	st, ok := overlayStates[c]
	if !ok {
		st = &contextOverlayState{
			openSignals:    map[*ui.Signal[bool]]int{},
			extSuppressed:  ui.NewSignal(false),
			pushedNormByID: map[string]string{},
		}
		overlayStates[c] = st
	}
	return st
}

func trackOverlayOpenSignal(c *ui.Context, open *ui.Signal[bool]) {
	if c == nil || open == nil {
		return
	}
	st := getContextOverlayState(c)
	st.mu.Lock()
	st.openSignals[open]++
	st.mu.Unlock()
	ui.OnCleanup(func() {
		st.mu.Lock()
		if cnt := st.openSignals[open]; cnt <= 1 {
			delete(st.openSignals, open)
		} else {
			st.openSignals[open] = cnt - 1
		}
		st.mu.Unlock()
	})
}

// SyncTooltipSuppression lets host shells inform AsterUI when a custom modal or
// overlay is open so all hover tooltips suppress immediately and stay below overlays.
func SyncTooltipSuppression(suppressed bool) {
	c := ui.Current()
	if c == nil {
		return
	}
	st := getContextOverlayState(c)
	st.mu.Lock()
	changed := st.extSuppressedVal != suppressed
	st.extSuppressedVal = suppressed
	st.mu.Unlock()
	if changed {
		c.Post(func() {
			st.mu.Lock()
			want := st.extSuppressedVal
			st.mu.Unlock()
			if st.extSuppressed.Peek() != want {
				st.extSuppressed.Set(want)
			}
		})
	}
	installTooltipSuppressionStyle(c)
}

func isTooltipSuppressed(c *ui.Context) bool {
	if c == nil {
		return false
	}
	if c.PopoverMenuOpen() {
		return true
	}
	st := getContextOverlayState(c)
	if st != nil {
		extSig := st.extSuppressed.Get()
		st.mu.Lock()
		extNow := st.extSuppressedVal
		var sigs []*ui.Signal[bool]
		if len(st.openSignals) > 0 {
			sigs = make([]*ui.Signal[bool], 0, len(st.openSignals))
			for sig := range st.openSignals {
				sigs = append(sigs, sig)
			}
		}
		st.mu.Unlock()
		anyOpen := false
		for _, sig := range sigs {
			if sig.Get() {
				anyOpen = true
			}
		}
		if extSig || extNow || anyOpen {
			return true
		}
	}
	return c.FocusInOverlay()
}

func installTooltipSuppressionStyle(c *ui.Context) {
	if c == nil {
		return
	}
	st := getContextOverlayState(c)
	st.mu.Lock()
	already := st.tooltipStyleArmed
	st.tooltipStyleArmed = true
	st.mu.Unlock()
	if already {
		return
	}
	c.SetTooltipStyle(s.Dynamic(func() s.Attr {
		if isTooltipSuppressed(c) {
			return s.Of(
				s.Opacity(0),
				s.Width(0),
				s.Height(0),
				s.Padding(0),
				s.BorderWidth(0),
				s.Overflow(s.Clip),
			)
		}
		return s.Of()
	}))
}

func singleLineToastText(raw string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(raw)), " ")
}

func normalizeToastKey(title, desc string) string {
	t := strings.ToLower(singleLineToastText(title))
	d := strings.ToLower(singleLineToastText(desc))
	if d == "" {
		return t
	}
	return t + "\x00" + d
}

// DialogOptions configures DialogWith.
type DialogOptions struct {
	Title     string
	Subtitle  string
	MaxWidth  float32
	ShowClose bool
	Footer    func()
}

// Dialog displays a modal dialog backed by ui.DialogBase while open is true.
func Dialog(open *ui.Signal[bool], fn func(panel ui.Element)) {
	c := ui.Current()
	trackOverlayOpenSignal(c, open)
	installTooltipSuppressionStyle(c)
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(
			motion.MobileOverlayFadeTransition(),
			themeStyle(func(tok tokens.Tokens) s.Attr {
				return s.Of(
					s.Background(tok.Scrim),
					s.Padding(float32(tok.Spacing24)),
				)
			}),
		)
		panel.Style(
			motion.ModalDialogTransition(),
			themeStyle(func(tok tokens.Tokens) s.Attr {
				borderAttr := s.Of(s.BorderWidth(1), s.BorderColor(tok.BorderStrong))
				shadow := s.Shadow(s.BoxShadow{Y: 16, Blur: 44, Color: tok.ShadowColor})
				if tok.Dark {
					borderAttr = tokens.TopLitBorder(tok, 1)
					shadow = s.Shadow(s.BoxShadow{Y: 18, Blur: 48, Color: tok.ShadowColor})
				}
				return s.Of(
					s.Background(tok.Surface),
					borderAttr,
					s.Radius(float32(tok.DialogRadius)),
					s.Padding(float32(tok.Spacing20)),
					s.Gap(float32(tok.Spacing16)),
					s.MinWidth(320),
					s.MaxWidth(s.Percent(92)),
					shadow,
				)
			}),
		)
		if fn != nil {
			fn(panel)
		}
	})
}

// DialogWith displays a structured modal dialog with optional header, close button, and footer.
func DialogWith(open *ui.Signal[bool], opts DialogOptions, content func()) {
	Dialog(open, func(panel ui.Element) {
		maxW := opts.MaxWidth
		if maxW <= 0 {
			maxW = 520
		}
		panel.Style(s.MaxWidth(maxW))
		if opts.Title != "" {
			panel.Label(opts.Title)
			ui.Row().Style(
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				themeStyle(func(tok tokens.Tokens) s.Attr {
					return s.Gap(float32(tok.Spacing12))
				}),
			).Children(func() {
				ui.Column().Style(s.Gap(2), s.Grow(1)).Children(func() {
					ui.Text(opts.Title).Style(themeStyle(func(tok tokens.Tokens) s.Attr {
						return s.Of(
							s.FontSize(float32(tok.TextSection)),
							s.FontWeight(s.Semibold),
							s.TextColor(tok.Text),
						)
					}))
					if opts.Subtitle != "" {
						ui.Text(opts.Subtitle).Style(themeStyle(func(tok tokens.Tokens) s.Attr {
							return s.Of(
								s.FontSize(float32(tok.TextData)),
								s.TextColor(tok.TextMuted),
							)
						}))
					}
				})
				if opts.ShowClose {
					IconButton(lucide.X(), "关闭", ButtonGhost).OnClick(func() { open.Set(false) })
				}
			})
		}
		if content != nil {
			content()
		}
		if opts.Footer != nil {
			ui.Row().Style(
				s.Justify(s.End),
				s.Align(s.Center),
				themeStyle(func(tok tokens.Tokens) s.Attr {
					return s.Gap(float32(tok.Spacing8))
				}),
			).Children(opts.Footer)
		}
	})
}

// AlertButton re-exports ui.AlertButton for AlertDialog.
type AlertButton = ui.AlertButton

// AlertDialog displays a modal confirmation alert using MyGo's native AlertDialog.
func AlertDialog[T, M ui.StringValue](open *ui.Signal[bool], title T, message M, buttons ...AlertButton) {
	c := ui.Current()
	trackOverlayOpenSignal(c, open)
	installTooltipSuppressionStyle(c)
	ui.AlertDialog(open, title, message, buttons...)
}

// Popover shows an anchored popover panel while open is true, backed by ui.PopoverBase.
func Popover(anchor ui.Element, open *ui.Signal[bool], fn func(panel ui.Element), place ...ui.Placement) {
	c := ui.Current()
	trackOverlayOpenSignal(c, open)
	installTooltipSuppressionStyle(c)
	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		panel.Style(
			motion.AnchoredPopoverTransition(),
			themeStyle(func(tok tokens.Tokens) s.Attr {
				borderAttr := s.Of(s.BorderWidth(1), s.BorderColor(tok.Border))
				shadow := s.Shadow(
					s.BoxShadow{Y: 2, Blur: 6, Color: tok.ShadowAmbient},
					s.BoxShadow{Y: 8, Blur: 26, Color: tok.ShadowAmbient},
				)
				if tok.Dark {
					borderAttr = tokens.TopLitBorder(tok, 1)
					shadow = s.Shadow(s.BoxShadow{Y: 10, Blur: 30, Color: tok.ShadowColor})
				}
				return s.Of(
					s.Background(tok.Surface),
					borderAttr,
					s.Radius(float32(tok.DialogRadius)),
					s.Padding(float32(tok.Spacing12)),
					s.Gap(float32(tok.Spacing8)),
					shadow,
				)
			}),
		)
		if fn != nil {
			fn(panel)
		}
	}, place...)
}

// Tooltip attaches an AsterUI-styled tooltip to anchor and returns anchor for chaining.
// Tooltips automatically suppress whenever a context menu, popover, or modal dialog is open.
func Tooltip[V ui.StringValue](anchor ui.Element, text V, shortcut ...string) ui.Element {
	sc := ""
	if len(shortcut) > 0 {
		sc = shortcut[0]
	}
	installTooltipSuppressionStyle(ui.Current())
	ui.TooltipBase(anchor, text, func(tip ui.Element) {
		c := ui.Current()
		tip.Hidden(func() bool {
			return isTooltipSuppressed(c)
		})
		tip.Style(
			motion.TooltipTransition(),
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			themeStyle(func(tok tokens.Tokens) s.Attr {
				return s.Of(
					s.Gap(float32(tok.Spacing8)),
					s.Padding(float32(tok.Spacing4), float32(tok.Spacing8)),
					s.Radius(float32(tok.ControlRadius)),
					s.Background(tok.Text),
					s.TextColor(tok.Canvas),
					s.Shadow(s.BoxShadow{Y: 4, Blur: 12, Color: tok.ShadowAmbient}),
				)
			}),
		)
		ui.Text(text).Style(themeStyle(func(tok tokens.Tokens) s.Attr {
			return s.Of(
				s.FontSize(float32(tok.TextMeta)),
				s.TextColor(tok.Canvas),
			)
		}))
		if sc != "" {
			ui.Text(sc).Style(themeStyle(func(tok tokens.Tokens) s.Attr {
				return s.Of(
					s.FontSize(float32(tok.TextMeta)),
					s.TextColor(tok.Canvas.Alpha(0.72)),
				)
			}))
		}
	})
	return anchor
}

// Toasts installs AsterUI's unified top-right Obsidian-style floating notice viewport.
// Notices adapt across light, dark, and OLED darkroom themes using tokens only;
// passive notices are click-through so they never swallow clicks on underlying CTAs,
// while explicit action buttons remain interactive.
// Trigger non-blocking toasts via PushToast, ToastMessage, or ui.Current().AddToast.
func Toasts() {
	ToastsWithRightInset(0)
}

// ToastsWithRightInset installs AsterUI's floating notice viewport shifted left
// by extraRight pixels on desktop (e.g. when a right-side inspector or chat drawer is open).
// The viewport is anchored safely below desktop page header and Run CTA toolbars,
// passes pointer events through passive notice bodies so underlying controls stay
// immediately clickable, enforces deduplication, caps visible stack to 2 notices,
// and truncates each notice cleanly to a single line.
func ToastsWithRightInset(extraRight float32) {
	c := ui.Current()
	installTooltipSuppressionStyle(c)
	st := getContextOverlayState(c)
	ui.ToastViewportBase(func(v ui.Element) {
		v.PassThrough(true).Style(
			s.Position(s.Absolute),
			themeStyle(func(tok tokens.Tokens) s.Attr {
				right := float32(tok.Spacing16)
				top := float32(tok.Spacing48) + float32(tok.Spacing12)
				if c != nil {
					if c.Size().Get().Width >= 680 {
						right = float32(tok.Spacing48) + float32(tok.Spacing8)
						if extraRight > 0 {
							right += extraRight
						}
						// Clear top title/tab bar (~44px) + doc header CTA bar (~44px) + Run CTA strip (~40px).
						top = float32(tok.Spacing48)*2 + float32(tok.Spacing32) + float32(tok.Spacing8)
					} else {
						top = c.SafeArea().Peek().Top + float32(tok.Spacing48) + float32(tok.Spacing12)
					}
				}
				return s.Of(
					s.Top(top),
					s.Right(right),
					s.Gap(float32(tok.Spacing8)),
					s.Align(s.End),
					ui.Animate(&ui.Transition{
						Position:  true,
						Opacity:   true,
						Animation: motion.Effective(motion.PopSpring(3, 14)),
					}),
				)
			}),
		)
	}, func(t ui.ToastParts) {
		title := singleLineToastText(t.Title)
		desc := singleLineToastText(t.Description)
		normKey := normalizeToastKey(title, desc)
		hiddenSig := ui.NewSignal(false)

		if st != nil && c != nil {
			var toDismiss []func()
			st.mu.Lock()
			// Deduplicate any earlier mounted toast with identical normalized message text.
			kept := st.toasts[:0]
			for _, ex := range st.toasts {
				if ex.id == t.ID {
					continue
				}
				if normKey != "" && ex.normKey == normKey {
					if ex.hidden != nil {
						h := ex.hidden
						toDismiss = append(toDismiss, func() { h.Set(true) })
					}
					if ex.dismiss != nil {
						toDismiss = append(toDismiss, ex.dismiss)
					}
					continue
				}
				kept = append(kept, ex)
			}
			kept = append(kept, activeToastEntry{
				id:      t.ID,
				normKey: normKey,
				dismiss: t.Dismiss,
				hidden:  hiddenSig,
			})
			// Cap visible toast stack strictly to 2 notices.
			for len(kept) > maxVisibleToasts {
				oldest := kept[0]
				kept = kept[1:]
				if oldest.hidden != nil {
					h := oldest.hidden
					toDismiss = append(toDismiss, func() { h.Set(true) })
				}
				if oldest.dismiss != nil {
					toDismiss = append(toDismiss, oldest.dismiss)
				}
			}
			st.toasts = kept
			st.mu.Unlock()
			for _, fn := range toDismiss {
				dismissFn := fn
				c.Post(dismissFn)
			}
			toastID := t.ID
			ui.OnCleanup(func() {
				st.mu.Lock()
				next := st.toasts[:0]
				for _, ex := range st.toasts {
					if ex.id != toastID {
						next = append(next, ex)
					}
				}
				st.toasts = next
				delete(st.pushedNormByID, toastID)
				nextOrder := st.pushedOrder[:0]
				for _, pid := range st.pushedOrder {
					if pid != toastID {
						nextOrder = append(nextOrder, pid)
					}
				}
				st.pushedOrder = nextOrder
				st.mu.Unlock()
			})
		}

		hasAction := strings.TrimSpace(t.Action) != ""
		root := t.Root.Hidden(hiddenSig)
		if hasAction {
			// Let clicks on the passive card body fall through to underlying controls
			// while keeping the explicit ActionButton interactive.
			root.PassThrough(true)
		} else {
			// Passive Obsidian-style notice: fully click-through (left/right/scroll)
			// while remaining visible to assistive technology (RoleStatus).
			root.IgnoreInput(true)
		}
		root.Style(
			motion.FloatingBarTransition(),
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			themeStyle(func(tok tokens.Tokens) s.Attr {
				bg := tok.Surface.Alpha(0.96)
				borderCol := tok.Line1
				shadowAttr := s.Shadow(s.BoxShadow{Y: 4, Blur: 16, Color: tok.ShadowColor})
				if tok.Dark {
					bg = tok.Elevated
					borderCol = tok.Line2
					shadowAttr = s.Shadow(
						s.BoxShadow{Y: 1, Color: tok.SpecularRimTop, Inset: true},
						s.BoxShadow{Y: 4, Blur: 16, Color: tok.ShadowColor},
					)
				}
				return s.Of(
					s.Gap(float32(tok.Spacing8)),
					s.Padding(float32(tok.Spacing8), float32(tok.Spacing12)),
					s.Radius(float32(tok.ControlRadius)),
					s.Background(bg),
					s.BorderWidth(1),
					s.BorderColor(borderCol),
					s.MaxWidth(340),
					s.Overflow(s.Clip),
					shadowAttr,
				)
			}),
		)

		// Minimal 5px semantic status dot (Obsidian Notice style — no heavy SVG icons).
		ui.Box().IgnoreInput(true).Style(
			s.Width(5),
			s.Height(5),
			s.NoShrink(true),
			themeStyle(func(tok tokens.Tokens) s.Attr {
				var dotCol s.Color
				switch t.Type {
				case "error":
					dotCol = tok.Danger.Alpha(0.85)
				case "warning":
					dotCol = tok.Warning.Alpha(0.85)
				case "success":
					dotCol = tok.Success.Alpha(0.85)
				default:
					dotCol = tok.TextPlaceholder
				}
				return s.Of(
					s.Radius(float32(tok.PillRadius)),
					s.Background(dotCol),
				)
			}),
		)

		ui.Row().IgnoreInput(true).Style(
			s.Align(s.Center),
			s.Grow(1),
			s.MinWidth(0),
			themeStyle(func(tok tokens.Tokens) s.Attr {
				return s.Gap(float32(tok.Spacing8))
			}),
		).Children(func() {
			titleStyle := themeStyle(func(tok tokens.Tokens) s.Attr {
				return s.Of(
					s.FontSize(float32(tok.TextData)),
					s.FontWeight(s.Medium),
					s.TextColor(tok.Text),
					s.SingleLine(true),
					s.MaxLines(1),
					s.Ellipsis("…"),
					s.MinWidth(0),
					s.Shrink(1),
				)
			})
			ui.Text(title).Style(titleStyle)
			if desc != "" {
				ui.Text(desc).Style(themeStyle(func(tok tokens.Tokens) s.Attr {
					return s.Of(
						s.FontSize(float32(tok.TextMeta)),
						s.TextColor(tok.TextMuted),
						s.SingleLine(true),
						s.MaxLines(1),
						s.Ellipsis("…"),
						s.MinWidth(0),
						s.Shrink(1),
					)
				}))
			}
		})

		if hasAction {
			t.ActionButton().Label(t.Action).Style(
				motion.TactilePress(),
				s.NoShrink(true),
				themeStyle(func(tok tokens.Tokens) s.Attr {
					return s.Of(
						s.Padding(float32(tok.Spacing4), float32(tok.Spacing8)),
						s.Radius(float32(tok.ControlRadius)),
						s.FontSize(float32(tok.TextMeta)),
						s.FontWeight(s.Semibold),
						s.TextColor(tok.Text),
						s.Cursor(s.CursorPointer),
						s.Hover(s.Background(tok.GhostHover)),
					)
				}),
			).Children(func() {
				ui.Text(t.Action).Style(s.SingleLine(true), s.MaxLines(1))
			})
		}
	})
}

// PushToast posts a deduplicated single-line Toast to the current window context,
// replacing identical normalized messages in-place and capping visible notices to 2.
func PushToast(t ui.Toast) string {
	c := ui.Current()
	if c == nil {
		return ""
	}
	t.Title = singleLineToastText(t.Title)
	t.Description = singleLineToastText(t.Description)
	normKey := normalizeToastKey(t.Title, t.Description)
	if strings.TrimSpace(t.ID) == "" && normKey != "" {
		t.ID = "toast:" + normKey
	}
	st := getContextOverlayState(c)
	var closeIDs []string
	if st != nil {
		st.mu.Lock()
		// Close any existing toast with the same normalized message under a different ID.
		if normKey != "" {
			nextOrder := st.pushedOrder[:0]
			for _, pid := range st.pushedOrder {
				if pid != t.ID && st.pushedNormByID[pid] == normKey {
					closeIDs = append(closeIDs, pid)
					delete(st.pushedNormByID, pid)
					continue
				}
				nextOrder = append(nextOrder, pid)
			}
			st.pushedOrder = nextOrder
		}
		// Refresh position of existing ID or evict oldest beyond maxVisibleToasts.
		existingIdx := -1
		for i, pid := range st.pushedOrder {
			if pid == t.ID {
				existingIdx = i
				break
			}
		}
		if existingIdx >= 0 {
			st.pushedOrder = append(st.pushedOrder[:existingIdx], st.pushedOrder[existingIdx+1:]...)
		}
		for len(st.pushedOrder) >= maxVisibleToasts {
			evict := st.pushedOrder[0]
			st.pushedOrder = st.pushedOrder[1:]
			delete(st.pushedNormByID, evict)
			closeIDs = append(closeIDs, evict)
		}
		st.mu.Unlock()
	}
	for _, cid := range closeIDs {
		c.CloseToast(cid)
	}
	id := c.AddToast(t)
	if st != nil && id != "" {
		st.mu.Lock()
		st.pushedOrder = append(st.pushedOrder, id)
		st.pushedNormByID[id] = normKey
		st.mu.Unlock()
	}
	return id
}

// ToastMessage posts a short deduplicated informational toast message to the current window context.
func ToastMessage(message string) {
	PushToast(ui.Toast{Title: message, Type: "info"})
}
