package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSelectionToolbarHostActionsAndIsolation(t *testing.T) {
	var family selectionToolbarFamily
	embedded := family.demo(0, false, false)
	floating := family.demo(1, false, false)
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Children(func() {
			renderSelectionToolbar(c, embedded, false, embedded.Reduced)
		})
	}, 900, 500)
	tt.SetLocale("en")
	mustClick(t, tt, "Select Aurora redesign")
	mustClick(t, tt, "Select Billing migration")
	if embedded.Selected.Len() != 2 {
		t.Fatal("checkboxes did not select the host rows")
	}
	mustClick(t, tt, "Mark reviewed")
	if !embedded.allReviewed() || embedded.Selected.Len() != 2 || embedded.Result.Count != 2 {
		t.Fatal("review must update selected rows without clearing selection")
	}
	mustClick(t, tt, "Archive")
	tt.Advance(time.Second)
	if len(embedded.Rows) != 3 || embedded.Selected.Len() != 0 || embedded.Result.Kind != "archived" {
		t.Fatal("archive did not remove selected host rows and clear selection")
	}
	if len(floating.Rows) != 5 || floating.Selected.Len() != 0 || family.demo(0, true, false).Selected.Len() != 2 {
		t.Fatal("detail action changed another presentation's records")
	}
	embedded.Reduced = true
	if floating.Reduced || family.demo(0, false, true).Reduced {
		t.Fatal("motion setting escaped its own example")
	}
	embedded.reset()
	embedded.Selected.Add("mobile")
	embedded.delete()
	if len(embedded.Rows) != 4 || embedded.Result.Kind != "deleted" || embedded.Result.Count != 1 {
		t.Fatal("delete did not report the actual removed rows")
	}
}

func TestSelectionToolbarUsageMatchesMotionAndPlacement(t *testing.T) {
	for _, floating := range []bool{false, true} {
		before := selectionToolbarCode(floating, false, "en")
		after := selectionToolbarCode(floating, true, "en")
		if before == after || !strings.Contains(after, "ReduceMotion: true") || !strings.Contains(before, "ReduceMotion: false") {
			t.Fatal("usage does not reflect the example's motion setting")
		}
		if !strings.Contains(after, "Disabled: allReviewed()") {
			t.Fatal("usage omits the demonstrated review availability")
		}
		if floating && !strings.Contains(after, "Bottom(12).AlignItems(ui.Center)") {
			t.Fatal("floating usage does not center the bar in its bounded host")
		}
	}
}

func TestSelectionToolbarSourceReusesUnchangedConfiguration(t *testing.T) {
	d := newSelectionToolbarDemo(0)
	before := d.usage(false, "en")
	d.Selected.Add("aurora")
	d.review()
	if allocations := testing.AllocsPerRun(20, func() { d.usage(false, "en") }); allocations != 0 {
		t.Fatalf("selection and feedback rebuilt unchanged usage: %v allocations", allocations)
	}
	if d.usage(false, "en") != before {
		t.Fatal("selection changed configuration source")
	}
	d.Reduced = true
	if d.usage(false, "en") == before {
		t.Fatal("motion change failed to invalidate source")
	}
	if d.usage(true, "zh-Hans") == d.usage(false, "en") {
		t.Fatal("locale and placement failed to invalidate source")
	}
}

func BenchmarkSelectionToolbarUsageWhileSelecting(b *testing.B) {
	d := newSelectionToolbarDemo(0)
	d.usage(false, "en")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if i%2 == 0 {
			d.Selected.Add("aurora")
		} else {
			d.Selected.Remove("aurora")
		}
		d.usage(false, "en")
	}
}

func TestSelectionToolbarFloatingClearanceAndEmbeddedPeek(t *testing.T) {
	t.Run("floating-bottom-row-clears-toolbar", func(t *testing.T) {
		d := newSelectionToolbarDemo(1)
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Fill().Padding(16).Children(func() {
				renderSelectionToolbar(c, d, true, true)
			})
		}, 900, 500)
		tt.SetLocale("en")
		tt.Frame()
		if d.Scroll.MaxY <= 0 {
			t.Fatalf("expected scrollable floating container, MaxY=%v", d.Scroll.MaxY)
		}
		d.Scroll.Y = d.Scroll.MaxY
		tt.Frame()

		bar, ok := tt.AccessByRole(ui.RoleToolbar, "Selection actions")
		if !ok {
			t.Fatal("missing floating selection toolbar")
		}
		lastCheck, ok := tt.AccessByRole(ui.RoleCheckBox, "Select Docs refresh")
		if !ok {
			t.Fatal("missing last row checkbox after scrolling to bottom")
		}
		lastText, ok := tt.Find("Docs refresh")
		if !ok {
			t.Fatal("missing last row text after scrolling to bottom")
		}
		if lastCheck.Bounds.Y+lastCheck.Bounds.H >= bar.Bounds.Y {
			t.Fatalf("last row checkbox %+v overlaps or touches floating toolbar %+v", lastCheck.Bounds, bar.Bounds)
		}
		if lastText.Y+lastText.H >= bar.Bounds.Y {
			t.Fatalf("last row text %+v overlaps or touches floating toolbar %+v", lastText, bar.Bounds)
		}
		mustClick(t, tt, "Select Docs refresh")
		if !d.Selected.Has("docs") {
			t.Fatal("clicking bottom row checkbox above floating toolbar did not select Docs refresh")
		}
	})

	t.Run("embedded-reveals-partial-fifth-row", func(t *testing.T) {
		d := newSelectionToolbarDemo(0)
		var tableBox ui.Rect
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Fill().Padding(16).Children(func() {
				renderSelectionToolbar(c, d, false, true)
			})
			tableBox = d.Focus.Bounds(c)
		}, 900, 500)
		tt.SetLocale("en")
		tt.Frame()
		fifth, ok := tt.AccessByRole(ui.RoleCheckBox, "Select Docs refresh")
		if !ok {
			t.Fatal("fifth row missing from embedded table")
		}
		tableBottom := tableBox.Y + tableBox.H
		if fifth.Bounds.Y >= tableBottom || fifth.Bounds.Y+fifth.Bounds.H <= tableBottom {
			t.Fatalf("fifth row %+v does not partially peek across table bottom %v (table=%+v)", fifth.Bounds, tableBottom, tableBox)
		}
	})
}
