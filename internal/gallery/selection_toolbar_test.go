package gallery

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSelectionToolbarHostActionsAndIsolation(t *testing.T) {
	var family selectionToolbarFamily
	embedded := family.demo(0, false, false)
	floating := family.demo(1, false, false)
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(false))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			renderSelectionToolbar(embedded, false)
		})
	}, 900, 500)
	tt.SetLocale("en")
	mustClick(t, tt, "Select Aurora redesign")
	mustClick(t, tt, "Select Billing migration")
	if embedded.Selected.Len() != 2 {
		t.Fatal("checkboxes did not select the host rows")
	}
	mustClick(t, tt, "Mark reviewed")
	if !embedded.allReviewed() || embedded.Selected.Len() != 2 || embedded.Result.Peek().Count != 2 {
		t.Fatal("review must update selected rows without clearing selection")
	}
	mustClick(t, tt, "Archive")
	tt.Advance(time.Second)
	if len(*embedded.Rows.Peek()) != 3 || embedded.Selected.Len() != 0 || embedded.Result.Peek().Kind != "archived" {
		t.Fatal("archive did not remove selected host rows and clear selection")
	}
	if len(*floating.Rows.Peek()) != 5 || floating.Selected.Len() != 0 || family.demo(0, true, false).Selected.Len() != 2 {
		t.Fatal("detail action changed another presentation's records")
	}
	embedded.Reduced.Set(true)
	if floating.Reduced.Peek() || family.demo(0, false, true).Reduced.Peek() {
		t.Fatal("motion setting escaped its own example")
	}
	embedded.reset()
	embedded.Selected.Add("mobile")
	embedded.delete()
	if len(*embedded.Rows.Peek()) != 4 || embedded.Result.Peek().Kind != "deleted" || embedded.Result.Peek().Count != 1 {
		t.Fatal("delete did not report the actual removed rows")
	}
}

func TestSelectionToolbarUsageMatchesMotionAndPlacement(t *testing.T) {
	for _, floating := range []bool{false, true} {
		before := selectionToolbarCode(floating, false, "en")
		after := selectionToolbarCode(floating, true, "en")
		if before == after || !strings.Contains(after, "theme.WithReducedMotion") || strings.Contains(before, "theme.WithReducedMotion") {
			t.Fatal("usage does not reflect the example's motion setting")
		}
		if !strings.Contains(after, "Disabled: allReviewed()") {
			t.Fatal("usage omits the demonstrated review availability")
		}
		if floating && !strings.Contains(after, "style.Bottom(12), style.Align(style.Center)") {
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
	d.Reduced.Set(true)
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
			d.Selected.Delete("aurora")
		}
		d.usage(false, "en")
	}
}

func TestSelectionToolbarFloatingClearanceAndEmbeddedPeek(t *testing.T) {
	t.Run("floating-bottom-row-clears-toolbar", func(t *testing.T) {
		d := newSelectionToolbarDemo(1)
		d.Reduced.Set(true)
		tt := newGalleryTester(t, func() {
			c := ui.Current()
			c.SetTheme(theme.Theme(false))
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				renderSelectionToolbar(d, true)
			})
		}, 900, 500)
		tt.SetLocale("en")
		tt.Frame()
		if d.Scroll.MaxY() <= 0 {
			t.Fatalf("expected scrollable floating container, MaxY=%v", d.Scroll.MaxY())
		}
		d.Scroll.ScrollTo(0, d.Scroll.MaxY())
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

	t.Run("floating-narrow-wrap-and-exit-fade-stability", func(t *testing.T) {
		d := newSelectionToolbarDemo(2)
		width := ui.NewSignal(float32(840))
		tt := newGalleryTester(t, func() {
			c := ui.Current()
			c.SetTheme(theme.Theme(false))
			ui.Column().Style(s.Width(width), s.Padding(16)).Children(func() {
				renderSelectionToolbar(d, true)
			})
		}, 900, 500)
		tt.SetLocale("en")
		tt.Advance(400 * time.Millisecond)

		wideBar, ok := tt.AccessByRole(ui.RoleToolbar, "Selection actions")
		if !ok {
			t.Fatal("missing floating bar at wide width")
		}
		wideMaxY := d.Scroll.MaxY()

		// Narrow the host so the floating bar wraps onto multiple lines.
		width.Set(340)
		tt.Frame()
		tt.Frame()
		narrowBar, ok := tt.AccessByRole(ui.RoleToolbar, "Selection actions")
		if !ok {
			t.Fatal("missing floating bar at narrow width")
		}
		if narrowBar.Bounds.H <= wideBar.Bounds.H+10 {
			t.Fatalf("expected narrow floating bar to wrap taller: wide=%+v narrow=%+v", wideBar.Bounds, narrowBar.Bounds)
		}
		if d.Scroll.MaxY() <= wideMaxY+10 {
			t.Fatalf("scroll clearance did not grow after bar wrapped: wideMaxY=%v narrowMaxY=%v", wideMaxY, d.Scroll.MaxY())
		}

		// Scroll to bottom: last row must stay completely above the wrapped bar.
		d.Scroll.ScrollTo(0, d.Scroll.MaxY())
		tt.Frame()
		lastCheck, ok := tt.AccessByRole(ui.RoleCheckBox, "Select Docs refresh")
		if !ok {
			t.Fatal("missing last row checkbox at narrow bottom scroll")
		}
		if lastCheck.Bounds.Y+lastCheck.Bounds.H >= narrowBar.Bounds.Y {
			t.Fatalf("last row %+v overlaps wrapped floating bar %+v", lastCheck.Bounds, narrowBar.Bounds)
		}

		// Clearing selection keeps bottom clearance stable during the exit fade,
		// then shrinks cleanly once the exit transition finishes.
		beforeClearMaxY := d.Scroll.MaxY()
		beforeClearY := d.Scroll.Y()
		d.clear()
		tt.Frame()
		tt.Advance(40 * time.Millisecond)
		if d.Scroll.MaxY() != beforeClearMaxY || d.Scroll.Y() != beforeClearY {
			t.Fatalf("scroll geometry jumped during floating bar exit fade: maxY %v->%v, y %v->%v",
				beforeClearMaxY, d.Scroll.MaxY(), beforeClearY, d.Scroll.Y())
		}
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		if d.Scroll.MaxY() >= beforeClearMaxY-10 {
			t.Fatalf("scroll clearance did not release after floating bar finished exiting: before=%v after=%v",
				beforeClearMaxY, d.Scroll.MaxY())
		}
	})

	t.Run("embedded-fits-complete-fifth-row", func(t *testing.T) {
		d := newSelectionToolbarDemo(0)
		d.Reduced.Set(true)
		tt := newGalleryTester(t, func() {
			c := ui.Current()
			c.SetTheme(theme.Theme(false))
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				renderSelectionToolbar(d, false)
			})
		}, 900, 500)
		tt.SetLocale("en")
		tt.Frame()
		fifth, ok := tt.AccessByRole(ui.RoleCheckBox, "Select Docs refresh")
		if !ok {
			t.Fatal("fifth row missing from embedded table")
		}
		tableBox := d.Focus.Bounds()
		tableBottom := tableBox.Y + tableBox.H
		if fifth.Bounds.Y < tableBox.Y || fifth.Bounds.Y+fifth.Bounds.H > tableBottom {
			t.Fatalf("fifth row %+v is clipped against table bottom %v (table=%+v)", fifth.Bounds, tableBottom, tableBox)
		}
	})
}

func TestSelectionToolbarReturnsKeyboardToRows(t *testing.T) {
	d := newSelectionToolbarDemo(1)
	tt := newGalleryTester(t, func() { renderSelectionToolbar(d, false) }, 900, 540)
	tt.SetLocale("en")
	if err := tt.Focus("Archive"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeySpace)
	tt.Advance(time.Second)
	if d.Selected.Len() != 0 || d.Result.Peek().Kind != "archived" || !d.Focus.FocusWithin() {
		t.Fatal("archiving from the keyboard did not return focus to the table")
	}
	tt.Key(0, ui.KeyDown)
	if d.Selected.Len() != 1 || d.Selected.Has("aurora") {
		t.Fatal("focus did not return to the surviving keyboard rows")
	}
}
