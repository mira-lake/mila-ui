package breadcrumb_test

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/breadcrumb"
)

func breadcrumbPath(n int) []breadcrumb.BreadcrumbItem {
	items := make([]breadcrumb.BreadcrumbItem, n)
	for i := range items {
		items[i] = breadcrumb.BreadcrumbItem{ID: fmt.Sprint(i), Label: fmt.Sprintf("Location %d", i), URL: "https://example.com/location"}
	}
	return items
}

func TestBreadcrumbClosedFoldBuildBytesBoundedByVisiblePath(t *testing.T) {
	items := breadcrumbPath(4096)
	tt := ui.NewTester(func(c *ui.Context) {
		breadcrumb.Breadcrumb(c, items, breadcrumb.BreadcrumbOptions{MaxItems: 3})
	}, 390, 240)
	tt.Frame()
	const frames = 16
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for range frames {
		tt.Frame()
	}
	runtime.ReadMemStats(&after)
	bytesPerFrame := (after.TotalAlloc - before.TotalAlloc) / frames
	// Only three path positions are built; closed ancestors need no popup
	// buffers or menu-entry projection. Leave room for native software rendering.
	if bytesPerFrame > 64*1024 {
		t.Fatalf("closed folded path allocated %d bytes per warm frame; want at most 65536", bytesPerFrame)
	}
}

func BenchmarkBreadcrumbRebuild(b *testing.B) {
	for _, name := range []string{"plain", "folded-8", "folded-4096", "closed-tree-4096", "open-menu-8"} {
		b.Run(name, func(b *testing.B) {
			items := breadcrumbPath(3)
			options := breadcrumb.BreadcrumbOptions{}
			switch name {
			case "folded-8":
				items, options.MaxItems = breadcrumbPath(8), 3
			case "folded-4096":
				items, options.MaxItems = breadcrumbPath(4096), 3
			case "closed-tree-4096":
				items[1].Children = breadcrumbPath(4096)
			case "open-menu-8":
				items[1].Children = breadcrumbPath(8)
			}
			tt := ui.NewTesterWith(func(c *ui.Context) {
				breadcrumb.Breadcrumb(c, items, options)
			}, 390, 400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			if name == "open-menu-8" {
				if err := tt.Click(items[1].Label); err != nil {
					b.Fatal(err)
				}
			}
			tt.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}
