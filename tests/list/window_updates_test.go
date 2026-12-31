package list_test

import (
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/list"
)

func TestActionReorders(t *testing.T) {
	for _, n := range []int{512, 513, 10000} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			var st list.State
			items := numberedItems(n)
			hit := ""
			for i := range 4 {
				id := items[i].ID
				items[i].Actions = func() {
					button.Button("Act "+id, button.Options{Style: button.Style{Size: button.Compact}}).OnClick(func() { hit = id })
				}
			}
			src := ui.NewSignalFunc(items, nil)
			h := testkit.New(t, func() { list.List(&st, src, list.Options{ActionsWidth: 90}).Style(s.Size(320, 140)) }, testkit.WithSize(340, 160))
			h.MustClick("Act 0")
			for i := 1; i <= 3; i++ {
				next := slices.Clone(src.Peek())
				next[i-1], next[i] = next[i], next[i-1]
				src.Set(next)
				if i == 2 {
					ui.Flush()
					continue
				}
				h.SettleFrames(3)
				hit = ""
				h.Key(0, ui.KeySpace)
				if hit != "0" || !h.Focused("Act 0") {
					t.Fatalf("move to %d activated %q, want 0", i, hit)
				}
			}
		})
	}
}

func TestEmbeddedNavigation(t *testing.T) {
	for _, n := range []int{8, 2048, 2049, 10000} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			var st list.State
			items := numberedItems(n)
			selected := ui.NewSignal("0")
			scroll := ui.NewScrollState()
			activated := ""
			accept := false
			items[0].Actions = func() { button.Button("Act", button.Options{}) }
			h := testkit.New(t, func() {
				ui.ScrollView().Style(s.Size(320, 200)).TrackScroll(scroll).Children(func() {
					list.List(&st, items, list.Options{ActionsWidth: 72, SelectedID: selected.Get, OnSelect: func(id string) {
						if accept {
							selected.Set(id)
						}
					}, OnActivate: func(id string) { activated = id }})
				})
			}, testkit.WithSize(340, 220))
			st.Focus()
			h.SettleFrames(3)
			h.Key(0, ui.KeyEnd)
			h.SettleFrames(3)
			if scroll.Y() != 0 || selected.Peek() != "0" {
				t.Fatal("rejected navigation moved viewport or selection")
			}
			accept = true
			check := func(k ui.Key, i int) {
				t.Helper()
				h.Key(0, k)
				h.SettleFrames(3)
				activated = ""
				h.Key(0, ui.KeyEnter)
				row, ok := h.AccessByRole(ui.RoleListItem, items[i].Title)
				if selected.Peek() != items[i].ID || activated != items[i].ID || !ok || row.Offscreen || row.Bounds.Y < 0 || row.Bounds.Y+row.Bounds.H > 200 {
					t.Fatalf("key %v want %d selected=%s activated=%s scroll=%v row=%v", k, i, selected.Peek(), activated, scroll.Y(), row.Bounds)
				}
			}
			h.Key(0, ui.KeyTab)
			if !h.MustAccessByRole(ui.RoleButton, items[0].Title).Focused {
				t.Fatal("Tab did not focus the title")
			}
			check(ui.KeyEnd, n-1)
			check(ui.KeyUp, n-2)
			check(ui.KeyHome, 0)
			check(ui.KeyPageDown, 7)
			check(ui.KeyPageUp, 0)
			if n > 100 {
				check(ui.KeyPageDown, 7)
				check(ui.KeyPageDown, 14)
				check(ui.KeyPageDown, 21)
				check(ui.KeyPageUp, 14)
				check(ui.KeyPageUp, 6)
				for _, key := range []ui.Key{ui.KeyPageDown, ui.KeyPageUp, ui.KeyDown} {
					selected.Set("")
					h.Frame()
					check(key, 0)
				}
				selected.Set("60")
				h.SettleFrames(2)
				if scroll.Y() != 0 {
					t.Fatal("host selection scrolled")
				}
				check(ui.KeyDown, 61)
				check(ui.KeyHome, 0)
			}
			h.MustClick("Act")
			h.Key(0, ui.KeyEnd)
			if selected.Peek() != "0" {
				t.Fatal("child key selected row")
			}
		})
	}
}

func TestWindowRefresh(t *testing.T) {
	var st list.State
	items := numberedItems(10)
	reads, mounts := 0, 0
	items[0].Actions = func() { mounts++ }
	expanded := ui.NewSignal(false)
	limit := ui.NewSignal(2)
	h := testkit.New(t, func() {
		list.List(&st, func() []list.Item { reads++; return items }, list.Options{Limit: limit.Get, Expanded: expanded.Get})
	})
	if reads != 1 {
		t.Errorf("initial reads=%d", reads)
	}
	limit.Set(3)
	h.Frame()
	expanded.Set(true)
	h.Frame()
	if mounts != 1 || reads != 1 {
		t.Fatalf("retained action mounts=%d data reads=%d", mounts, reads)
	}
}

func TestEmptyReveal(t *testing.T) {
	var st list.State
	items := ui.NewSignalFunc([]list.Item(nil), nil)
	h := testkit.New(t, func() { list.List(&st, items, list.Options{}).Style(s.Size(320, 84)) })
	st.Reveal("25")
	h.Frame()
	items.Set(numberedItems(40))
	h.SettleFrames(3)
	if r, ok := h.AccessByRole(ui.RoleListItem, "Record 0"); !ok || r.Offscreen {
		t.Fatal("empty reveal survived reload")
	}
}

func TestTimelineRemovalDuringSelection(t *testing.T) {
	var st list.State
	items := ui.NewSignalFunc(numberedItems(3), nil)
	h := testkit.New(t, func() {
		list.List(&st, items, list.Options{Timeline: true,
			OnSelect:   func(string) { items.Set(items.Peek()[1:]); ui.Flush() },
			OnActivate: func(id string) { t.Errorf("activated removed item %s", id) },
		})
	})
	h.ClickAt(h.MustAccessByRole(ui.RoleButton, "Record 0").Bounds.Center())
	if len(items.Peek()) != 2 {
		t.Fatal("missing selection")
	}
}

func BenchmarkWindowMount(b *testing.B) {
	for _, n := range []int{512, 513, 2048, 2049, 10000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			items := numberedItems(n)
			b.ReportAllocs()
			for b.Loop() {
				var st list.State
				tt := ui.NewTester(func() { list.List(&st, items, list.Options{}).Style(s.Size(320, 112)) }, 340, 140)
				tt.Close()
			}
		})
	}
}

func TestEmbeddedRevealClip(t *testing.T) {
	var st list.State
	scroll := ui.NewScrollState()
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Size(320, 200)).TrackScroll(scroll).Children(func() {
			list.List(&st, numberedItems(8), list.Options{})
		})
	}, testkit.WithSize(340, 220))
	st.Reveal("7")
	h.SettleFrames(3)
	if scroll.Y() != 24 {
		t.Fatalf("scroll=%v want 24", scroll.Y())
	}
}

func TestInactiveWindowListInput(t *testing.T) {
	var st list.State
	var hits []string
	selected := ui.NewSignal("")
	expanded := ui.NewSignal(false)
	h := testkit.New(t, func() {
		list.List(&st, numberedItems(3), list.Options{
			SelectedID: selected.Get, OnSelect: func(id string) { selected.Set(id) },
			OnActivate: func(id string) { hits = append(hits, id) },
			Limit:      func() int { return 2 }, Expanded: expanded.Get, MoreLabel: func() string { return "More" },
			OnExpandedChange: func(open bool) { expanded.Set(open) },
		}).Style(s.Width(300))
		list.Row(list.Item{ID: "s", Title: "Single"}, list.RowOptions{OnActivate: func() { hits = append(hits, "s") }})
	}, testkit.WithSize(320, 180))
	h.SetWindowActive(false)
	h.ClickAt(h.MustAccessByRole(ui.RoleButton, "Record 0").Bounds.Center())
	h.ClickAt(h.MustAccessByRole(ui.RoleButton, "Single").Bounds.Center())
	if !slices.Equal(hits, []string{"0", "s"}) {
		t.Errorf("title activations %v", hits)
	}
	h.ClickAt(h.MustAccessByRole(ui.RoleListItem, "Record 1").Bounds.Center())
	if selected.Peek() != "1" {
		t.Errorf("selected %q", selected.Peek())
	}
	h.MustClick("More")
	if !expanded.Peek() {
		t.Error("expand ignored")
	}
}

func TestListReturnToViewport(t *testing.T) {
	var st list.State
	scroll := ui.NewScrollState()
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Size(320, 100)).TrackScroll(scroll).Children(func() {
			list.List(&st, numberedItems(2), list.Options{SelectedID: func() string { return "0" }})
			list.Row(list.Item{ID: "s", Title: "Single"}, list.RowOptions{})
			ui.Text("Footer").Style(s.Height(240))
		})
	}, testkit.WithSize(340, 120))
	h.SettleFrames(2)
	before := h.Image()
	scroll.ScrollTo(0, 180)
	h.SettleFrames(2)
	if scroll.Y() < 84 {
		t.Fatalf("scroll did not hide rows: %v", scroll.Y())
	}
	scroll.ScrollTo(0, 0)
	h.Frame()
	after := h.Image()
	for y := 0; y < 84; y++ {
		for x := 0; x < 180; x++ {
			if before.RGBAAt(x, y) != after.RGBAAt(x, y) {
				t.Fatalf("return frame changed at %d,%d: %v -> %v", x, y, before.RGBAAt(x, y), after.RGBAAt(x, y))
			}
		}
	}
}

func TestRevealPartialRowDuringUpdate(t *testing.T) {
	for _, target := range []string{"0", "7"} {
		t.Run(target, func(t *testing.T) {
			var st list.State
			scroll := ui.NewScrollState()
			data := ui.NewSignalFunc(numberedItems(8), nil)
			h := testkit.New(t, func() {
				ui.ScrollView().Style(s.Size(320, 200)).TrackScroll(scroll).Children(func() {
					list.List(&st, data, list.Options{})
				})
			}, testkit.WithSize(340, 220))
			want := float32(24)
			if target == "0" {
				scroll.ScrollTo(0, 24)
				h.Frame()
				want = 0
			}
			st.Reveal(target)
			ui.Flush()
			data.Set(numberedItems(8))
			ui.Flush()
			h.SettleFrames(3)
			if scroll.Y() != want {
				t.Fatalf("scroll=%v want %v", scroll.Y(), want)
			}
		})
	}
}

func TestEmbeddedRounding(t *testing.T) {
	var st list.State
	scroll := ui.NewScrollState()
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Size(320, 223.75)).TrackScroll(scroll).Children(func() {
			list.List(&st, numberedItems(8), list.Options{})
		})
	}, testkit.WithSize(340, 250))
	st.Reveal("7")
	h.SettleFrames(3)
	if scroll.Y() != 0 {
		t.Fatalf("subpixel clipping caused scroll %v", scroll.Y())
	}
}

func TestPendingActionReorder(t *testing.T) {
	var st list.State
	items := numberedItems(4)
	hits := ""
	mounts := 0
	for i := range items {
		id := items[i].ID
		items[i].Actions = func() {
			if id == "0" {
				mounts++
			}
			button.Button("Act "+id, button.Options{Style: button.Style{Size: button.Compact}}).OnClick(func() { hits = id })
		}
	}
	src := ui.NewSignalFunc(items, nil)
	swap := func(i, j int) { next := slices.Clone(src.Peek()); next[i], next[j] = next[j], next[i]; src.Set(next) }
	again := false
	var status ui.Element
	h := testkit.New(t, func() {
		c := ui.Current()
		status = ui.Text("Status").Draw(func(*ui.Painter, ui.Rect) {
			if again {
				again = false
				c.Post(func() { swap(1, 2); ui.Flush() })
			}
		})
		list.List(&st, src, list.Options{ActionsWidth: 90})
	})
	h.MustClick("Act 0")
	mounts = 0
	again = true
	status.Repaint()
	swap(0, 1)
	h.SettleFrames(5)
	h.Key(0, ui.KeySpace)
	if again || src.Peek()[2].ID != "0" || hits != "0" || mounts != 1 {
		t.Fatalf("pending=%t activated=%s mounts=%d", again, hits, mounts)
	}
}

func TestRevealInShortViewport(t *testing.T) {
	var st list.State
	scroll := ui.NewScrollState()
	items := ui.NewSignalFunc(numberedItems(8), nil)
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Size(300, 16)).TrackScroll(scroll).Children(func() {
			list.List(&st, items, list.Options{})
		})
	}, testkit.WithSize(320, 120))
	scroll.ScrollTo(0, 18)
	h.Frame()
	st.Reveal("1")
	ui.Flush()
	items.Set(numberedItems(8))
	h.SettleFrames(3)
	if scroll.Y() != 28 {
		t.Fatalf("partial row scroll=%v want 28", scroll.Y())
	}
	scroll.ScrollTo(0, 0)
	h.Frame()
	items.Set(numberedItems(8))
	h.SettleFrames(3)
	if scroll.Y() != 0 {
		t.Fatalf("completed reveal scrolled again to %v", scroll.Y())
	}
}

func TestRevealBelowHeader(t *testing.T) {
	var st list.State
	scroll := ui.NewScrollState()
	items := ui.NewSignalFunc(numberedItems(8), nil)
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Size(320, 200)).TrackScroll(scroll).Children(func() {
			ui.Text("Header").Style(s.Height(196))
			list.List(&st, items, list.Options{})
		})
	}, testkit.WithSize(340, 220))
	st.Reveal("0")
	ui.Flush()
	items.Set(numberedItems(8))
	h.SettleFrames(3)
	if scroll.Y() != 24 {
		t.Fatalf("row revealed below header at scroll %v, want 24", scroll.Y())
	}
}

func TestRevealOnBoundedReload(t *testing.T) {
	var st list.State
	scroll := ui.NewScrollState()
	items := ui.NewSignalFunc(numberedItems(40), nil)
	height := ui.NewSignal(float32(1120))
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Size(320, 200)).TrackScroll(scroll).Children(func() {
			list.List(&st, items, list.Options{}).Style(s.Height(height.Get))
			ui.Text("Footer").Style(s.Height(900))
		})
	}, testkit.WithSize(340, 220))
	items.Set(nil)
	h.Frame()
	height.Set(84)
	items.Set(numberedItems(40))
	ui.Flush()
	st.Reveal("25")
	h.Frame()
	if scroll.Y() != 0 {
		t.Errorf("parent scrolled %v", scroll.Y())
	}
	if row, ok := h.AccessByRole(ui.RoleListItem, "Record 25"); !ok || row.Offscreen || row.Bounds.Y < 0 || row.Bounds.Y+row.Bounds.H > 84 {
		t.Fatalf("row after reload: present=%t bounds=%v", ok, row.Bounds)
	}
}
