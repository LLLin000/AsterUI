package geo

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/tokens"
)

// DotRole selects the visual encoding for DotMatrix dots.
type DotRole uint8

const (
	DotTreatment DotRole = iota // Solid beads in tok.Accent (default)
	DotControl                  // Hollow rings in tok.TextMuted
	DotBlank                    // Faint dashed/subtle hollow rings
	DotWarn                     // Alert terracotta dashed cluster pod (pseudoreplication)
)

type dotMatrixConfig struct {
	role          DotRole
	color         s.Color
	maxClusters   int
	maxPerCluster int
	label         string
}

// DotMatrixOption configures DotMatrix.
type DotMatrixOption func(*dotMatrixConfig)

// WithRole sets the dot encoding role (DotControl | DotTreatment | DotBlank | DotWarn).
func WithRole(role DotRole) DotMatrixOption {
	return func(c *dotMatrixConfig) {
		c.role = role
	}
}

// WithDotColor overrides the dot pigment color.
func WithDotColor(col s.Color) DotMatrixOption {
	return func(c *dotMatrixConfig) {
		c.color = col
	}
}

// WithMaxClusters caps the number of rendered biological cluster pods (default 6).
func WithMaxClusters(n int) DotMatrixOption {
	return func(c *dotMatrixConfig) {
		if n > 0 {
			c.maxClusters = n
		}
	}
}

// WithMaxPerCluster caps the number of rendered technical replicate dots per pod (default 9).
func WithMaxPerCluster(n int) DotMatrixOption {
	return func(c *dotMatrixConfig) {
		if n > 0 {
			c.maxPerCluster = n
		}
	}
}

// WithDotLabel sets an accessible element label.
func WithDotLabel(label string) DotMatrixOption {
	return func(c *dotMatrixConfig) {
		c.label = label
	}
}

// DotMatrix renders clusters (biological groups, n) × perCluster (technical replicates, rep)
// inside whisper-light PillRadius cluster pods. Automatically applies DotWarn styling for
// pseudoreplication (clusters == 1 && perCluster >= 4).
func DotMatrix(tok tokens.Tokens, clusters, perCluster int, opts ...DotMatrixOption) ui.Element {
	cfg := dotMatrixConfig{
		role:          DotTreatment,
		maxClusters:   6,
		maxPerCluster: 9,
		label:         "Replicate Dot Matrix",
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	if clusters <= 0 || perCluster <= 0 {
		return ui.Box().Label(cfg.label).Style(s.Width(16), s.Height(14), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
			cy := r.Y + r.H/2
			p.Line(r.X+2, cy, r.X+r.W-2, cy, 1.2, tok.Line2)
		})
	}

	pseudoWarn := cfg.role == DotWarn || (clusters == 1 && perCluster >= 4)

	visClusters := clusters
	clustersTrunc := false
	if visClusters > cfg.maxClusters {
		visClusters = cfg.maxClusters
		clustersTrunc = true
	}
	visPer := perCluster
	perTrunc := false
	if visPer > cfg.maxPerCluster {
		visPer = cfg.maxPerCluster
		perTrunc = true
	}

	const (
		dotD       float32 = 4.6
		innerGap   float32 = 2.8
		clusterGap float32 = 5.0
		podPadX    float32 = 4.5
		h          float32 = 14
	)

	ellipsisDotsW := float32(0)
	if perTrunc {
		ellipsisDotsW = 6.0
	}
	clusterW := float32(visPer)*dotD + float32(visPer-1)*innerGap + ellipsisDotsW + podPadX*2
	totalW := float32(visClusters)*clusterW + float32(visClusters-1)*clusterGap
	if clustersTrunc {
		totalW += 10
	}

	tone := tok.Accent
	switch cfg.role {
	case DotControl:
		tone = tok.TextMuted.Alpha(0.85)
	case DotBlank:
		tone = tok.TextMuted.Alpha(0.45)
	case DotWarn:
		tone = tok.Warning
	}
	if cfg.color.IsSet() {
		tone = cfg.color
	}
	if pseudoWarn && !cfg.color.IsSet() {
		tone = tok.Warning
	}

	return ui.Box().
		Label(cfg.label).
		Style(s.Width(totalW), s.Height(h), s.NoShrink(true)).
		Draw(func(p *ui.Painter, r ui.Rect) {
			cy := r.Y + r.H/2
			for cIdx := 0; cIdx < visClusters; cIdx++ {
				cx0 := r.X + float32(cIdx)*(clusterW+clusterGap)
				podR := ui.Rect{X: cx0, Y: cy - 5.5, W: clusterW, H: 11}
				if pseudoWarn {
					p.Fill(podR, tok.Warning.Alpha(0.08), float32(tok.PillRadius))
					p.StrokeDashed(podR, tok.Warning.Alpha(0.40), float32(tok.PillRadius), 1)
				} else {
					p.Fill(podR, tok.Fill1, float32(tok.PillRadius))
					p.Border(podR, tok.Line1, 0.75, float32(tok.PillRadius))
				}

				for j := 0; j < visPer; j++ {
					dx := cx0 + podPadX + float32(j)*(dotD+innerGap) + dotD/2
					switch {
					case pseudoWarn:
						fillCircle(p, dx, cy, dotD/2, tone)
					case cfg.role == DotControl:
						strokeCircle(p, dx, cy, dotD/2-0.3, 1.15, tone)
					case cfg.role == DotBlank:
						strokeCircle(p, dx, cy, dotD/2-0.35, 1.0, tone)
					default:
						fillCircle(p, dx, cy, dotD/2, tone)
					}
				}
				if perTrunc {
					ex := cx0 + podPadX + float32(visPer)*(dotD+innerGap) + 0.5
					fillCircle(p, ex, cy, 0.85, tok.TextMuted.Alpha(0.55))
					fillCircle(p, ex+2.8, cy, 0.85, tok.TextMuted.Alpha(0.55))
				}
			}
			if clustersTrunc {
				ex := r.X + float32(visClusters)*(clusterW+clusterGap) - 1.5
				fillCircle(p, ex, cy, 1.0, tok.TextMuted.Alpha(0.55))
				fillCircle(p, ex+3.6, cy, 1.0, tok.TextMuted.Alpha(0.55))
				fillCircle(p, ex+7.2, cy, 1.0, tok.TextMuted.Alpha(0.55))
			}
		})
}
