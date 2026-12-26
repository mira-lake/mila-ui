package breadcrumb_test

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/breadcrumb"
)

func breadcrumbPath(n int) []breadcrumb.Item {
	items := make([]breadcrumb.Item, n)
	for i := range items {
		items[i] = breadcrumb.Item{ID: fmt.Sprint(i), Label: fmt.Sprintf("Location %d", i), URL: "https://example.com/location"}
	}
	return items
}

func TestBreadcrumbClosedFoldBuildBytesBoundedByVisiblePath(t *testing.T) {
	items := breadcrumbPath(4096)
	h := testkit.New(t, func() {
		breadcrumb.Breadcrumb(items, breadcrumb.Options{MaxItems: 3})
	}, testkit.WithSize(390, 240))
	h.Frame()
	const frames = 16
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for range frames {
		h.Frame()
	}
	runtime.ReadMemStats(&after)
	bytesPerFrame := (after.TotalAlloc - before.TotalAlloc) / frames
	if bytesPerFrame > 64*1024 {
		t.Fatalf("closed folded path allocated %d bytes per warm frame; want at most 65536", bytesPerFrame)
	}
}

func BenchmarkBreadcrumbFrame(b *testing.B) {
	for _, name := range []string{"plain", "folded-8", "folded-4096", "closed-tree-4096", "open-menu-8"} {
		b.Run(name, func(b *testing.B) {
			items := breadcrumbPath(3)
			options := breadcrumb.Options{}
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
			h := testkit.New(b, func() {
				breadcrumb.Breadcrumb(items, options)
			}, testkit.WithSize(390, 400), testkit.WithReduceMotion(true))
			if name == "open-menu-8" {
				if err := h.Click(items[1].Label); err != nil {
					b.Fatal(err)
				}
			}
			h.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				h.Frame()
			}
		})
	}
}

func BenchmarkBreadcrumbFoldUpdate(b *testing.B) {
	b.Run("closed-4096", func(b *testing.B) {
		items := breadcrumbPath(4096)
		rev := ui.NewSignal(0)
		h := testkit.New(b, func() {
			breadcrumb.Breadcrumb(func() []breadcrumb.Item {
				rev.Get()
				return items
			}, breadcrumb.Options{MaxItems: 3})
		}, testkit.WithSize(420, 300), testkit.WithReduceMotion(true))
		h.Frame()
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; b.Loop(); i++ {
			items[len(items)-1].Label = fmt.Sprintf("Current %d", i)
			rev.Set(rev.Peek() + 1)
			h.Frame()
		}
	})

	b.Run("open-unrelated-4096", func(b *testing.B) {
		items := breadcrumbPath(4096)
		rev := ui.NewSignal(0)
		h := testkit.New(b, func() {
			breadcrumb.Breadcrumb(func() []breadcrumb.Item {
				rev.Get()
				return items
			}, breadcrumb.Options{MaxItems: 3})
		}, testkit.WithSize(420, 300), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()
		tr := h.MustAccessByRole(ui.RoleMenuButton, "More ancestors")
		h.ClickAt(tr.Bounds.Center())
		h.Frame()
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; b.Loop(); i++ {
			items[len(items)-1].Label = fmt.Sprintf("Current %d", i)
			rev.Set(rev.Peek() + 1)
			h.Frame()
		}
	})

	for _, count := range []int{128, 512} {
		b.Run(fmt.Sprintf("cold-open-%d", count), func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				b.StopTimer()
				items := breadcrumbPath(count)
				h := testkit.New(b, func() {
					breadcrumb.Breadcrumb(items, breadcrumb.Options{MaxItems: 3})
				}, testkit.WithSize(420, 300), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()
				tr := h.MustAccessByRole(ui.RoleMenuButton, "More ancestors").Bounds.Center()
				b.StartTimer()
				h.ClickAt(tr)
				h.Frame()
				b.StopTimer()
				h.Close()
				b.StartTimer()
			}
		})

		b.Run(fmt.Sprintf("reopen-%d", count), func(b *testing.B) {
			items := breadcrumbPath(count)
			h := testkit.New(b, func() {
				breadcrumb.Breadcrumb(items, breadcrumb.Options{MaxItems: 3})
			}, testkit.WithSize(420, 300), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()
			tr := h.MustAccessByRole(ui.RoleMenuButton, "More ancestors").Bounds.Center()
			h.ClickAt(tr)
			h.Frame()
			h.Key(0, ui.KeyEscape)
			h.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				h.ClickAt(tr)
				h.Frame()
				b.StopTimer()
				h.Key(0, ui.KeyEscape)
				h.Frame()
				b.StartTimer()
			}
		})
	}
}

func BenchmarkBreadcrumbFoldPress(b *testing.B) {
	items := breadcrumbPath(4096)
	h := testkit.New(b, func() {
		breadcrumb.Breadcrumb(items, breadcrumb.Options{MaxItems: 3})
	}, testkit.WithSize(420, 300), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.ClickAt(h.MustAccessByRole(ui.RoleMenuButton, "More ancestors").Bounds.Center())
	pt := h.MustAccessByRole(ui.RoleMenuItem, "Location 1").Bounds.Center()
	h.Press(pt, 0)
	h.CancelPress()
	b.ReportAllocs()
	for b.Loop() {
		h.Press(pt, 0)
		b.StopTimer()
		h.CancelPress()
		b.StartTimer()
	}
}
