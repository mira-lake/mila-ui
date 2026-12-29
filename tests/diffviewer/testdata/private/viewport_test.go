package diffviewer

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestLongGutterLineResizeAllocations(t *testing.T) {
	ui.TakeTurn(t)
	buf := editor.NewBuffer(strings.Repeat("x", 8192))
	var cache gutterWrapSideCache
	var measured bool
	tt := ui.NewTester(func() {
		ui.Box().Style(style.Size(100)).Draw(func(p *ui.Painter, _ ui.Rect) {
			width := float32(100)
			allocs := testing.AllocsPerRun(3, func() {
				width++
				cache.wrappedRows(p, buf, 0, style.FontSize(14), width, 16)
			})
			if allocs > 4 {
				t.Errorf("reshaping long gutter line on resize: %g allocations", allocs)
			}
			measured = true
		})
	}, 120, 120)
	defer tt.Close()
	tt.Frame()
	if !measured {
		t.Fatal("gutter measurement did not run")
	}
}
