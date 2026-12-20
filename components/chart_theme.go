package components

import (
	"github.com/LLLin000/AsterUI/tokens"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
)

// ChartTheme holds AsterUI's 90/10 monochrome paper chrome colors and
// scientific categorical series palette for MyGo's native ui/chart package.
type ChartTheme struct {
	Dark           bool
	Background     s.Color
	PlotBackground s.Color
	Border         s.Color
	Grid           s.Color
	Axis           s.Color
	TickText       s.Color
	TitleText      s.Color
	Crosshair      s.Color
	Series         []s.Color
}

// ChartThemeFor returns the ChartTheme derived from tok.
func ChartThemeFor(tok tokens.Tokens) ChartTheme {
	return ChartTheme{
		Dark:           tok.Dark,
		Background:     tok.Surface,
		PlotBackground: tok.Canvas,
		Border:         tok.BorderSubtle,
		Grid:           tok.BorderSubtle,
		Axis:           tok.BorderStrong,
		TickText:       tok.TextMuted,
		TitleText:      tok.Text,
		Crosshair:      tok.TextMuted,
		Series:         tokens.CategoricalPalette(tok.Dark),
	}
}

// CurrentChartTheme returns the ChartTheme for the active window's tokens.
func CurrentChartTheme() ChartTheme {
	return ChartThemeFor(peekTokens())
}

// SeriesColor returns the i-th categorical series color, wrapping cleanly.
func (ct ChartTheme) SeriesColor(i int) s.Color {
	if len(ct.Series) == 0 {
		return ct.TitleText
	}
	idx := i % len(ct.Series)
	if idx < 0 {
		idx += len(ct.Series)
	}
	return ct.Series[idx]
}

// SeriesByKey maps a series key deterministically onto the scientific categorical palette.
func (ct ChartTheme) SeriesByKey(key string) s.Color {
	return tokens.CategoricalColor(key, ct.Dark)
}

// ChartPlotStyle returns the 90/10 monochrome paper container style for a chart.Plot.
func ChartPlotStyle(tok tokens.Tokens) s.Attr {
	return s.Of(
		s.Background(tok.Surface),
		s.BorderWidth(1),
		s.BorderColor(tok.BorderSubtle),
		s.Radius(float32(tok.PanelRadius)),
		s.Padding(float32(tok.Spacing12)),
	)
}

// ChartAxisLabel renders an axis tick label styled with TextMeta and TextMuted.
func ChartAxisLabel(_ chart.Side, t chart.Tick) {
	ui.Text(t.Label).Style(
		s.NoWrap(true),
		themeStyle(func(tok tokens.Tokens) s.Attr {
			return s.Of(
				s.FontSize(float32(tok.TextMeta)),
				s.TextColor(tok.TextMuted),
			)
		}),
	)
}

// ChartGridDraw draws subtle 1px hairline grid lines inside r for the given ticks.
func ChartGridDraw(p *ui.Painter, r ui.Rect, xTicks, yTicks []chart.Tick) {
	grid := tokens.GetTokens(p.Theme()).BorderSubtle
	for _, tk := range yTicks {
		y := chart.Y(r, tk.At)
		p.Line(r.X, y, r.X+r.W, y, 1, grid)
	}
	for _, tk := range xTicks {
		x := chart.X(r, tk.At)
		p.Line(x, r.Y, x, r.Y+r.H, 1, grid)
	}
}

// ChartPlot builds a MyGo native chart.Plot styled with AsterUI's 90/10 monochrome
// paper container and muted tick labels (when axes.Label is nil).
func ChartPlot(axes chart.Axes, build func(area ui.Element)) ui.Element {
	if axes.Label == nil {
		axes.Label = ChartAxisLabel
	}
	plot := chart.Plot(axes, build)
	plot.Style(themeStyle(ChartPlotStyle))
	return plot
}
