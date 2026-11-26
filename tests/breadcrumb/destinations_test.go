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

func openDestinations(t testing.TB, items []breadcrumb.Item) *ui.Tester {
	t.Helper()
	tt := ui.NewTesterWith(func(c *ui.Context) {
		breadcrumb.Breadcrumb(c, items, breadcrumb.Options{})
	}, 600, 280, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	if err := tt.Click("Locations"); err != nil {
		t.Fatal(err)
	}
	tt.Move(575, 260)
	tt.Advance(2 * time.Second)
	tt.Frame()
	if !tt.HasText("Archive") || tt.HasText("Location 0") {
		t.Fatal("expected the root destination menu with Archive collapsed")
	}
	return tt
}

func TestBreadcrumbUpdatesSubmenuOnSameSlice(t *testing.T) {
	items := destinationPath(128)
	tt := openDestinations(t, items)
	recent := items[1].Children[0].Children
	recent[0], recent[1] = recent[1], recent[0]
	recent[1].Label, recent[1].URL = "Revised", "https://example.com/updated"
	recent[0].Disabled = true
	tt.Frame()
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyRight)
	disabled, ok := tt.AccessByRole(ui.RoleMenuItem, "Second")
	revised, found := tt.AccessByRole(ui.RoleMenuItem, "Revised")
	if !ok || !disabled.Disabled || !found || !revised.Focused || disabled.Bounds.Y >= revised.Bounds.Y || tt.HasText("First") {
		t.Fatal("submenu did not focus the first enabled destination in its current order")
	}
	parents := items[1].Children
	parents[0], parents[1] = parents[1], parents[0]
	tt.Frame()
	if !tt.Focused("Revised") || tt.HasText("Location 0") {
		t.Fatal("reordering the parent rows changed the open branch")
	}
	before := tt.Image()
	recent[1].Icon = icons.BookOpen()
	tt.Frame()
	after := tt.Image()
	row, ok := tt.AccessByRole(ui.RoleMenuItem, "Revised")
	if !ok || !row.Focused {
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
	tt.Key(0, ui.KeyEnter)
	if got := tt.OpenedURLs(); len(got) != 1 || got[0] != recent[1].URL {
		t.Fatalf("Enter opened %v, want only %q", got, recent[1].URL)
	}
}

func TestBreadcrumbCollapsedDestinationBytes(t *testing.T) {
	open := func(count int) (*ui.Tester, uint64) {
		items := destinationPath(count)
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		tt := openDestinations(t, items)
		runtime.ReadMemStats(&after)
		return tt, after.TotalAlloc - before.TotalAlloc
	}
	_, small := open(1)
	tt, large := open(4096)
	if large > small+256*1024 {
		t.Fatalf("mounting and opening the same two rows allocated %d bytes with one hidden destination, %d with 4096", small, large)
	}
	const frames = 16
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for range frames {
		tt.Frame()
	}
	runtime.ReadMemStats(&after)
	if bytes := (after.TotalAlloc - before.TotalAlloc) / frames; bytes > 64*1024 {
		t.Fatalf("two visible submenu rows allocated %d bytes per warm frame", bytes)
	}
}

func TestBreadcrumbRetiresDestinationSource(t *testing.T) {
	for _, change := range []string{"close", "replace", "replace-open-branch", "unmount"} {
		t.Run(change, func(t *testing.T) {
			items := destinationPath(128)
			oldBranches := weak.Make(&items[1].Children[0])
			oldLeaves := weak.Make(&items[1].Children[0].Children[0])
			tt := ui.NewTester(func(c *ui.Context) {
				if items != nil {
					breadcrumb.Breadcrumb(c, items, breadcrumb.Options{})
				}
			}, 600, 280)
			if err := tt.Click("Locations"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyRight)
			if !tt.Focused("First") {
				t.Fatal("first destination did not take focus in Recent")
			}
			leaf := breadcrumb.Item{ID: "first", Label: "Replacement", URL: "/replacement"}
			switch change {
			case "close":
				tt.Key(0, ui.KeyEscape)
				tt.Key(0, ui.KeyEscape)
				if !tt.Focused("Locations") {
					t.Fatal("closing nested destinations lost opener focus")
				}
				items[1].Children = []breadcrumb.Item{leaf}
			case "replace":
				items[1].Children = []breadcrumb.Item{leaf}
			case "replace-open-branch":
				items[1].Children = []breadcrumb.Item{{ID: "recent", Label: "Recent", Children: []breadcrumb.Item{leaf}}}
			case "unmount":
				items = nil
			}
			tt.Frame()
			replaced := change == "replace" || change == "replace-open-branch"
			if tt.HasText("First") || tt.HasText("Replacement") != replaced {
				t.Fatal("unexpected menu after retiring the old destinations")
			}
			runtime.GC()
			if oldBranches.Value() != nil || oldLeaves.Value() != nil {
				t.Fatal("mounted window retained the old destination slices")
			}
			if change == "replace-open-branch" && !tt.Focused("Replacement") {
				t.Fatal("same-key replacement lost current leaf focus")
			}
			var want []string
			if replaced {
				tt.Key(0, ui.KeyHome)
				want = []string{leaf.URL}
			}
			tt.Key(0, ui.KeyEnter)
			if got := tt.OpenedURLs(); !slices.Equal(got, want) {
				t.Fatalf("Enter opened %v, want %v", got, want)
			}
		})
	}
}

func TestBreadcrumbFoldedDestinationSubmenus(t *testing.T) {
	items := append(destinationPath(128), breadcrumb.Item{ID: "last", Label: "Last"})
	tt := ui.NewTester(func(c *ui.Context) {
		breadcrumb.Breadcrumb(c, items, breadcrumb.Options{MaxItems: 3})
	}, 800, 320)
	tt.SetDirection(ui.RightToLeft)
	for _, label := range []string{"更多层级", "Locations", "Recent"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	items[1].Children[0].Children[0].URL = "/revised"
	if err := tt.Click("First"); err != nil {
		t.Fatal(err)
	}
	if got := tt.OpenedURLs(); !slices.Equal(got, []string{"/revised"}) || tt.HasText("Recent") {
		t.Fatalf("clicking the nested folded destination left Recent visible=%t, opened %v", tt.HasText("Recent"), got)
	}
	if err := tt.Click("更多层级"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)
	if !tt.Focused("First") {
		t.Fatal("RTL navigation did not enter the nested folded destination")
	}
	items[1].Children[0].Disabled = true
	tt.Frame()
	if row, ok := tt.AccessByRole(ui.RoleMenuItem, "Recent"); !ok || !row.Disabled || tt.HasText("First") {
		t.Fatal("disabling the intermediate row did not retire its child panel")
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Recent") || !tt.HasText("Locations") {
		t.Fatal("Escape did not return to the folded menu")
	}
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("更多层级") || !slices.Equal(tt.OpenedURLs(), []string{"/revised"}) {
		t.Fatal("closing the folded menu lost focus or activated a destination")
	}
}

func BenchmarkBreadcrumbDestinationMenu(b *testing.B) {
	for _, count := range []int{1, 128, 4096} {
		b.Run(fmt.Sprintf("hidden-%d", count), func(b *testing.B) {
			tt := openDestinations(b, destinationPath(count))
			b.ReportAllocs()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
	b.Run("changing-open-branch", func(b *testing.B) {
		items := destinationPath(128)
		tt := openDestinations(b, items)
		tt.Key(0, ui.KeyHome)
		tt.Key(0, ui.KeyRight)
		if !tt.HasText("First") {
			b.Fatal("Recent did not open")
		}
		recent := items[1].Children[0].Children
		b.ReportAllocs()
		for b.Loop() {
			recent[0], recent[1] = recent[1], recent[0]
			tt.Frame()
		}
	})
}
