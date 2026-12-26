package list_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestLargeInputBuildsOnlyViewportRows(t *testing.T) {
	items := make([]list.Item, 100_000)
	rowBuilds := 0
	for i := range items {
		items[i] = list.Item{ID: fmt.Sprint(i), Title: fmt.Sprintf("Record %d", i), Trailing: func() { rowBuilds++ }}
	}
	var state list.State
	expanded := ui.NewSignal(false)
	h := testkit.New(t, func() {
		list.List(&state, items, list.Options{Limit: func() int { return 5 }, Expanded: expanded.Get}).
			Style(s.Width(300), s.Height(112))
	}, testkit.WithSize(320, 120))
	if rowBuilds < 1 || rowBuilds > 5 {
		t.Fatalf("collapsed window built %d rows", rowBuilds)
	}
	expanded.Set(true)
	rowBuilds = 0
	state.Reveal(items[len(items)-1].ID)
	h.Frame()
	target, ok := h.AccessByRole(ui.RoleListItem, items[len(items)-1].Title)
	if !ok || target.Offscreen || rowBuilds > 32 {
		t.Fatalf("bounded reveal: target found=%t offscreen=%t row builds=%d", ok, target.Offscreen, rowBuilds)
	}
	t.Logf("expanded reveal built %d rows across all passes", rowBuilds)
}

// BenchmarkCollapsedWindowFrame measures warm frame layout and software paint
// of five visible rows and the expansion control. Input data creation is untimed.
func BenchmarkCollapsedWindowFrame(b *testing.B) {
	for _, n := range []int{100, 100000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			items := make([]list.Item, n)
			for i := range items {
				items[i] = list.Item{ID: fmt.Sprint(i), Title: "Record", Context: "Documents"}
			}
			var state list.State
			selected := ui.NewSignal("0")
			tt := ui.NewTester(func() {
				theme.Adopt(ui.NewSignal(theme.AppearanceLight))
				list.List(&state, items, list.Options{
					Limit:            func() int { return 5 },
					SelectedID:       selected.Get,
					OnExpandedChange: func(bool) {},
				}).Style(s.Width(300))
			}, 320, 180)
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				if i%2 == 0 {
					selected.Set("0")
				} else {
					selected.Set("1")
				}
				tt.Frame()
			}
			b.StopTimer()
			if tt.Image().Bounds().Dy() != 180 {
				b.Fatal("benchmark did not paint")
			}
		})
	}
}

func BenchmarkTimelineSelection(b *testing.B) {
	items := numberedItems(10000)
	var st list.State
	sel := ui.NewSignal("0")
	tt := ui.NewTester(func() {
		list.List(&st, items, list.Options{Timeline: true, SelectedID: sel.Get}).Style(s.Size(320, 140))
	}, 340, 160)
	defer tt.Close()
	b.ReportAllocs()
	for b.Loop() {
		if sel.Peek() == "0" {
			sel.Set("1")
		} else {
			sel.Set("0")
		}
		ui.Flush()
	}
}

func BenchmarkPendingRevealResize(b *testing.B) {
	items := numberedItems(100000)
	var st list.State
	tt := ui.NewTester(func() {
		list.List(&st, items, list.Options{Limit: func() int { return 3 }})
	}, 320, 160)
	defer tt.Close()
	st.Reveal("99999")
	tt.Frame()
	width := float32(320)
	b.ReportAllocs()
	for b.Loop() {
		width = 641 - width
		tt.Resize(width, 160)
		tt.Frame()
	}
}

func BenchmarkCollapsedPublication(b *testing.B) {
	items := numberedItems(100000)
	var st list.State
	revision := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		list.List(&st, func() []list.Item {
			_ = revision.Get()
			return items
		}, list.Options{Limit: func() int { return 3 }})
	}, 320, 160)
	defer tt.Close()
	b.ReportAllocs()
	for b.Loop() {
		revision.Set(revision.Peek() + 1)
		ui.Flush()
	}
}
