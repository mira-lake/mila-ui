package breadcrumb_test

import (
	"bytes"
	"fmt"
	"runtime"
	"slices"
	"testing"
	"time"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/breadcrumb"
	"github.com/mira-lake/mila-ui/ui/icons"
)

func destinationPath(n int) []breadcrumb.Item {
	return []breadcrumb.Item{
		{ID: "home", Label: "Home", URL: "/"},
		{ID: "locations", Label: "Locations", Children: []breadcrumb.Item{
			{ID: "recent", Label: "Recent", Children: []breadcrumb.Item{
				{ID: "first", Label: "First", URL: "/first"},
				{ID: "second", Label: "Second", URL: "/second"},
			}},
			{ID: "archive", Label: "Archive", Children: breadcrumbPath(n)},
		}},
		{ID: "current", Label: "Current"},
	}
}

func openDestinations(t testing.TB, items []breadcrumb.Item, rev *ui.Signal[int]) *testkit.Harness {
	t.Helper()
	h := testkit.New(t, func() {
		breadcrumb.Breadcrumb(func() []breadcrumb.Item {
			if rev != nil {
				rev.Get()
			}
			return items
		}, breadcrumb.Options{})
	}, testkit.WithSize(600, 280), testkit.WithReduceMotion(true))
	if err := h.Click("Locations"); err != nil {
		t.Fatal(err)
	}
	h.MoveTo(ui.Point{X: 575, Y: 260})
	h.Advance(2 * time.Second)
	h.Frame()
	if !h.HasText("Archive") || h.HasText("Location 0") {
		t.Fatal("expected the root destination menu with Archive collapsed")
	}
	return h
}

func TestBreadcrumbUpdatesSubmenuOnSameSlice(t *testing.T) {
	items := destinationPath(128)
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }
	h := openDestinations(t, items, rev)
	recent := items[1].Children[0].Children
	recent[0], recent[1] = recent[1], recent[0]
	recent[1].Label, recent[1].URL = "Revised", "https://example.com/updated"
	recent[0].Disabled = true
	bump()
	h.Frame()
	h.Key(0, ui.KeyHome)
	h.Key(0, ui.KeyRight)
	disabled := h.MustAccessByRole(ui.RoleMenuItem, "Second")
	revised := h.MustAccessByRole(ui.RoleMenuItem, "Revised")
	if !disabled.Disabled || !revised.Focused || disabled.Bounds.Y >= revised.Bounds.Y || h.HasText("First") {
		t.Fatal("submenu did not focus the first enabled destination in its current order")
	}
	parents := items[1].Children
	parents[0], parents[1] = parents[1], parents[0]
	bump()
	h.Frame()
	if !h.Focused("Revised") || h.HasText("Location 0") {
		t.Fatal("reordering the parent rows changed the open branch")
	}
	before := h.Image()
	recent[1].Icon = icons.BookOpen()
	bump()
	h.Frame()
	after := h.Image()
	row := h.MustAccessByRole(ui.RoleMenuItem, "Revised")
	if !row.Focused {
		t.Fatal("updating the visible icon lost the focused row")
	}
	changed := false
	for y := int(row.Bounds.Y); y < int(row.Bounds.Y+row.Bounds.H); y++ {
		start := before.PixOffset(int(row.Bounds.X), y)
		end := before.PixOffset(int(row.Bounds.X+row.Bounds.W), y)
		if !bytes.Equal(before.Pix[start:end], after.Pix[start:end]) {
			changed = true
			break
		}
	}
	if !changed {
		t.Fatal("updating the visible icon did not change the destination row")
	}
	recent[1].URL = "https://example.com/published"
	bump()
	h.Key(0, ui.KeyEnter)
	if got := h.OpenedURLs(); len(got) != 1 || got[0] != recent[1].URL {
		t.Fatalf("Enter opened %v, want only %q", got, recent[1].URL)
	}
}

func TestBreadcrumbCollapsedDestinationBytes(t *testing.T) {
	open := func(count int) (*testkit.Harness, uint64) {
		items := destinationPath(count)
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		h := openDestinations(t, items, nil)
		runtime.ReadMemStats(&after)
		return h, after.TotalAlloc - before.TotalAlloc
	}
	_, small := open(1)
	h, large := open(4096)
	if large > small+256*1024 {
		t.Fatalf("mounting and opening the same two rows allocated %d bytes with one hidden destination, %d with 4096", small, large)
	}
	const frames = 16
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for range frames {
		h.Frame()
	}
	runtime.ReadMemStats(&after)
	if b := (after.TotalAlloc - before.TotalAlloc) / frames; b > 64*1024 {
		t.Fatalf("two visible submenu rows allocated %d bytes per warm frame", b)
	}
}

func TestBreadcrumbRetiresDestinationSource(t *testing.T) {
	for _, change := range []string{"close", "replace", "replace-open-branch", "unmount"} {
		t.Run(change, func(t *testing.T) {
			items := destinationPath(128)
			oldBranches := weak.Make(&items[1].Children[0])
			oldLeaves := weak.Make(&items[1].Children[0].Children[0])
			mounted := ui.NewSignal(true)
			rev := ui.NewSignal(0)
			bump := func() { rev.Set(rev.Peek() + 1) }

			h := testkit.New(t, func() {
				ui.Show(mounted, func() {
					breadcrumb.Breadcrumb(func() []breadcrumb.Item {
						rev.Get()
						return items
					}, breadcrumb.Options{})
				})
			}, testkit.WithSize(600, 280))
			if err := h.Click("Locations"); err != nil {
				t.Fatal(err)
			}
			h.Key(0, ui.KeyHome)
			h.Key(0, ui.KeyRight)
			if !h.Focused("First") {
				t.Fatal("first destination did not take focus in Recent")
			}
			leaf := breadcrumb.Item{ID: "first", Label: "Replacement", URL: "/replacement"}
			switch change {
			case "close":
				h.Key(0, ui.KeyEscape)
				h.Key(0, ui.KeyEscape)
				if !h.Focused("Locations") {
					t.Fatal("closing nested destinations lost opener focus")
				}
				items[1].Children = []breadcrumb.Item{leaf}
				bump()
			case "replace":
				items[1].Children = []breadcrumb.Item{leaf}
				bump()
			case "replace-open-branch":
				items[1].Children = []breadcrumb.Item{{ID: "recent", Label: "Recent", Children: []breadcrumb.Item{leaf}}}
				bump()
			case "unmount":
				items = nil
				mounted.Set(false)
			}
			h.Frame()
			replaced := change == "replace" || change == "replace-open-branch"
			if h.HasText("First") || h.HasText("Replacement") != replaced {
				t.Fatal("unexpected menu after retiring the old destinations")
			}
			for range 4 {
				runtime.GC()
			}
			if oldBranches.Value() != nil || oldLeaves.Value() != nil {
				t.Fatal("mounted window retained the old destination slices")
			}
			if change == "replace-open-branch" && !h.Focused("Replacement") {
				t.Fatal("same-key replacement lost current leaf focus")
			}
			var want []string
			if replaced {
				h.Key(0, ui.KeyHome)
				want = []string{leaf.URL}
			}
			h.Key(0, ui.KeyEnter)
			if got := h.OpenedURLs(); !slices.Equal(got, want) {
				t.Fatalf("Enter opened %v, want %v", got, want)
			}
		})
	}
}

func TestBreadcrumbFoldedDestinationSubmenus(t *testing.T) {
	items := append(destinationPath(128), breadcrumb.Item{ID: "last", Label: "Last"})
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }
	h := testkit.New(t, func() {
		breadcrumb.Breadcrumb(func() []breadcrumb.Item { rev.Get(); return items }, breadcrumb.Options{MaxItems: 3})
	}, testkit.WithSize(800, 320))
	h.SetDirection(ui.RightToLeft)
	for _, label := range []string{"更多层级", "Locations", "Recent"} {
		if err := h.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	items[1].Children[0].Children[0].URL = "/revised"
	bump()
	if err := h.Click("First"); err != nil {
		t.Fatal(err)
	}
	if got := h.OpenedURLs(); !slices.Equal(got, []string{"/revised"}) || h.HasText("Recent") {
		t.Fatalf("clicking the nested folded destination left Recent visible=%t, opened %v", h.HasText("Recent"), got)
	}
	if err := h.Click("更多层级"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyHome)
	h.Key(0, ui.KeyLeft)
	h.Key(0, ui.KeyLeft)
	if !h.Focused("First") {
		t.Fatal("RTL navigation did not enter the nested folded destination")
	}
	items[1].Children[0].Disabled = true
	bump()
	h.Frame()
	if row, ok := h.AccessByRole(ui.RoleMenuItem, "Recent"); !ok || !row.Disabled || h.HasText("First") {
		t.Fatal("disabling the intermediate row did not retire its child panel")
	}
	h.Key(0, ui.KeyEscape)
	if h.HasText("Recent") || !h.HasText("Locations") {
		t.Fatal("Escape did not return to the folded menu")
	}
	h.Key(0, ui.KeyEscape)
	if !h.Focused("更多层级") || !slices.Equal(h.OpenedURLs(), []string{"/revised"}) {
		t.Fatal("closing the folded menu lost focus or activated a destination")
	}
}

func BenchmarkBreadcrumbDestinationMenu(b *testing.B) {
	for _, count := range []int{1, 128, 4096} {
		b.Run(fmt.Sprintf("hidden-%d", count), func(b *testing.B) {
			h := openDestinations(b, destinationPath(count), nil)
			b.ReportAllocs()
			for b.Loop() {
				h.Frame()
			}
		})
	}
	b.Run("changing-open-branch", func(b *testing.B) {
		items := destinationPath(128)
		rev := ui.NewSignal(0)
		h := openDestinations(b, items, rev)
		h.Key(0, ui.KeyHome)
		h.Key(0, ui.KeyRight)
		if !h.HasText("First") {
			b.Fatal("Recent did not open")
		}
		recent := items[1].Children[0].Children
		b.ReportAllocs()
		for b.Loop() {
			recent[0], recent[1] = recent[1], recent[0]
			rev.Set(rev.Peek() + 1)
			h.Frame()
		}
	})
}
