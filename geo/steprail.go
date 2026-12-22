package geo

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/tokens"
)

// StepRailAxis selects the orientation of StepRail.
type StepRailAxis uint8

const (
	AxisHorizontal StepRailAxis = iota // Equal-column QC gate chain (●─●─◌ → ⊠)
	AxisVertical                       // Vertical step/outline connector rail
)

// StepRailNode defines one milestone/step inside StepRail.
type StepRailNode struct {
	Index    string
	Label    string
	Meta     string
	State    StatusState
	Progress float32
	Active   bool
}

type stepRailConfig struct {
	axis       StepRailAxis
	signalDone bool
	label      string
	onClick    func(idx int, node StepRailNode)
}

// StepRailOption configures StepRail.
type StepRailOption func(*stepRailConfig)

// WithStepAxis switches between AxisHorizontal (default) and AxisVertical.
func WithStepAxis(axis StepRailAxis) StepRailOption {
	return func(c *stepRailConfig) {
		c.axis = axis
	}
}

// WithSignalDoneNodes opts completed nodes into tok.Success (active QC pass).
func WithSignalDoneNodes() StepRailOption {
	return func(c *stepRailConfig) {
		c.signalDone = true
	}
}

// WithStepRailLabel sets an accessible label for the step rail container.
func WithStepRailLabel(label string) StepRailOption {
	return func(c *stepRailConfig) {
		c.label = label
	}
}

// WithStepNodeClick enables clicking any step node.
func WithStepNodeClick(fn func(idx int, node StepRailNode)) StepRailOption {
	return func(c *stepRailConfig) {
		c.onClick = fn
	}
}

// StepRail renders an aligned progression chain horizontally (QC gate decision
// chain) or vertically (step/outline connector lines).
func StepRail(tok tokens.Tokens, nodes []StepRailNode, opts ...StepRailOption) ui.Element {
	cfg := stepRailConfig{
		axis:  AxisHorizontal,
		label: "Step Rail",
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	items := make([]StepRailNode, len(nodes))
	copy(items, nodes)

	if cfg.axis == AxisVertical {
		return renderVerticalStepRail(tok, items, cfg)
	}
	return renderHorizontalStepRail(tok, items, cfg)
}

func renderHorizontalStepRail(tok tokens.Tokens, items []StepRailNode, cfg stepRailConfig) ui.Element {
	return ui.Row().
		Label(cfg.label).
		Style(s.Width(s.Fill), s.Align(s.Start)).
		Children(func() {
			for i, nd := range items {
				i, nd := i, nd
				isFirst := i == 0
				isLast := i == len(items)-1

				col := ui.Column().Style(
					s.Grow(1),
					s.Basis(0),
					s.MinWidth(0),
					s.Align(s.Center),
					s.Gap(float32(tok.Spacing4)),
				)
				if cfg.onClick != nil {
					col = ui.ButtonBase().Label(nd.Label).OnClick(func() {
						cfg.onClick(i, nd)
					}).Style(
						s.Direction(s.Vertical),
						s.Grow(1),
						s.Basis(0),
						s.MinWidth(0),
						s.Align(s.Center),
						s.Gap(float32(tok.Spacing4)),
					)
				}

				col.Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(18)).Draw(func(p *ui.Painter, r ui.Rect) {
						cx, cy := r.X+r.W/2, r.Y+r.H/2
						railCol := tok.Line2
						if !isFirst {
							p.Line(r.X, cy, cx-9, cy, 1.25, railCol)
						}
						if !isLast {
							p.Line(cx+9, cy, r.X+r.W, cy, 1.25, railCol)
						}
						gCfg := statusConfig{
							size:       13.5,
							progress:   nd.Progress,
							signalDone: cfg.signalDone,
						}
						if nd.State == StatusActive && gCfg.progress <= 0 {
							gCfg.progress = 0.5
						}
						drawStatusGlyph(p, tok, nd.State, cx, cy, gCfg.size, gCfg)
					})
					if nd.Label != "" {
						txtCol := tok.TextMuted
						fw := s.Regular
						if nd.Active || nd.State == StatusActive {
							txtCol = tok.Text
							fw = s.Semibold
						} else if nd.State == StatusBlocked || nd.State == StatusOverdue {
							txtCol = tok.Warning
							fw = s.Medium
						} else if nd.State == StatusDanger {
							txtCol = tok.Danger
							fw = s.Medium
						}
						ui.Text(nd.Label).Style(
							s.FontSize(float32(tok.TextMeta)),
							s.FontWeight(fw),
							s.TextColor(txtCol),
							s.SingleLine(true),
							s.Ellipsis("…"),
						)
					}
					if nd.Meta != "" {
						ui.Text(nd.Meta).Style(
							s.FontSize(float32(tok.TextMeta)-1),
							s.FontFeatures("tnum"),
							s.TextColor(tok.TextPlaceholder),
							s.SingleLine(true),
						)
					}
				})
			}
		})
}

func renderVerticalStepRail(tok tokens.Tokens, items []StepRailNode, cfg stepRailConfig) ui.Element {
	return ui.Column().
		Label(cfg.label).
		Style(s.Width(s.Fill), s.Gap(2)).
		Children(func() {
			for i, nd := range items {
				i, nd := i, nd
				isFirst := i == 0
				isLast := i == len(items)-1

				rowStyle := s.Of(
					s.Radius(float32(tok.ControlRadius)+2),
					s.BorderWidth(1),
					s.BorderColor(s.Transparent),
				)
				if nd.Active {
					bg := tok.Surface
					shadow := s.Shadow(
						s.BoxShadow{Y: 1, Color: tok.SpecularRimTop, Inset: true},
						s.BoxShadow{Y: 1, Blur: 3, Color: tok.ShadowAmbient},
					)
					if tok.Dark {
						bg = tok.Elevated
					}
					rowStyle = s.Of(
						s.Background(bg),
						s.BorderWidth(1),
						s.BorderColor(tok.Line2),
						s.Radius(float32(tok.ControlRadius)+2),
						shadow,
					)
				}

				row := ui.Row().Style(
					rowStyle,
					s.Width(s.Fill),
					s.MinHeight(40),
					s.Padding(0, 10, 0, 5),
					s.Gap(8),
					s.Align(s.Center),
				)
				if cfg.onClick != nil {
					row = ui.ButtonBase().Label(nd.Label).OnClick(func() {
						cfg.onClick(i, nd)
					}).Style(
						s.Direction(s.Horizontal),
						rowStyle,
						s.Width(s.Fill),
						s.MinHeight(40),
						s.Padding(0, 10, 0, 5),
						s.Gap(8),
						s.Align(s.Center),
					)
				}

				row.Children(func() {
					ui.Box().Style(s.Width(22), s.Height(40), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
						cx, cy := r.X+r.W/2, r.Y+r.H/2
						railCol := tok.Line2
						if !isFirst {
							p.Line(cx, r.Y-1, cx, cy-8.5, 1.25, railCol)
						}
						if !isLast {
							p.Line(cx, cy+8.5, cx, r.Y+r.H+1, 1.25, railCol)
						}
						gCfg := statusConfig{
							size:       13.5,
							progress:   nd.Progress,
							signalDone: cfg.signalDone,
						}
						if nd.State == StatusActive && gCfg.progress <= 0 {
							gCfg.progress = 0.5
						}
						drawStatusGlyph(p, tok, nd.State, cx, cy, gCfg.size, gCfg)
					})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
						title := nd.Label
						if nd.Index != "" {
							title = nd.Index + " " + title
						}
						txtCol := tok.Text
						fw := s.Medium
						if nd.State == StatusDone {
							txtCol = tok.TextMuted
							fw = s.Regular
						} else if nd.Active {
							fw = s.Semibold
						}
						ui.Text(title).Style(
							s.FontSize(float32(tok.TextData)),
							s.FontWeight(fw),
							s.TextColor(txtCol),
							s.SingleLine(true),
							s.Ellipsis("…"),
						)
						if nd.Meta != "" {
							ui.Text(nd.Meta).Style(
								s.FontSize(float32(tok.TextMeta)-1),
								s.FontFeatures("tnum"),
								s.TextColor(tok.TextPlaceholder),
								s.SingleLine(true),
							)
						}
					})
				})
			}
		})
}
