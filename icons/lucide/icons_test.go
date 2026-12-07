package lucide

import (
	"fmt"
	"sync"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestAllIcons(t *testing.T) {
	if len(allIcons) == 0 {
		t.Fatal("empty icon collection")
	}
	for _, icon := range allIcons {
		t.Run(icon.name, func(t *testing.T) {
			t.Parallel()
			var wg sync.WaitGroup
			results := make([]*ui.SVG, 8)
			for i := range results {
				wg.Go(func() { results[i] = icon.get() })
			}
			wg.Wait()
			first := results[0]
			if first == nil {
				t.Fatal("nil SVG")
			}
			for _, result := range results {
				if result != first {
					t.Fatal("accessor did not reuse SVG")
				}
			}
			if w, h := first.Size(); w != 24 || h != 24 {
				t.Fatalf("size = %gx%g", w, h)
			}
		})
	}
}

func TestLazyIcon(t *testing.T) {
	var cache lazyIcon
	if cache.svg != nil {
		t.Fatal("initialized before use")
	}
	first := cache.get(`<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="8"/></svg>`)
	if cache.get("not parsed again") != first {
		t.Fatal("not cached")
	}
}

func TestMyGoIconIntegration(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, scale := range []float32{1, 2} {
			for _, size := range []float32{16, 24, 32} {
				t.Run(fmt.Sprintf("dark=%t/scale=%g/size=%g", dark, scale, size), func(t *testing.T) {
					tt := ui.NewTesterWith(func() {
						ui.Row().Style(s.TextColor(s.RGB(240, 20, 80)), s.FontSize(size)).Children(func() {
							ui.Icon(Search()).Label("Search")
						})
					}, 100, 100, ui.TesterOptions{Dark: dark})
					tt.SetScale(scale)
					rect, ok := tt.Find("Search")
					if !ok || rect.W != size || rect.H != size {
						t.Fatalf("icon bounds: %+v, found=%t", rect, ok)
					}
					img := tt.Image()
					colored := 0
					for y := int(rect.Y * scale); y < int((rect.Y+rect.H)*scale); y++ {
						for x := int(rect.X * scale); x < int((rect.X+rect.W)*scale); x++ {
							p := img.RGBAAt(x, y)
							if p.R > 200 && p.G < 50 && p.B > 50 && p.B < 110 {
								colored++
							}
						}
					}
					if colored == 0 {
						t.Fatal("no icon pixels in inherited text color")
					}
				})
			}
		}
	}
}
