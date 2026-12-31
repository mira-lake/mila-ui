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
	if embedded.Selected.Len() != 2 {
		t.Fatal("embedded presentation did not start with two rows selected")
	}
	mustClick(t, tt, "Select Billing migration")
	if embedded.Selected.Len() != 1 {
		t.Fatal("checkbox did not deselect a preselected row")
	}
	mustClick(t, tt, "Select Mobile onboarding")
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
	if len(*floating.Rows.Peek()) != len(selectionToolbarFloatingRows()) || floating.Selected.Len() != 0 || family.demo(0, true, false).Selected.Len() != 2 {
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

func TestSelectionToolbarDeletionAndReset(t *testing.T) {
	d := newSelectionToolbarDemo(1)
	tt := newGalleryTester(t, func() { renderSelectionToolbar(d, false) }, 600, 500)
	tt.SetLocale("en")
	mustClick(t, tt, "Mark reviewed")
	if tt.HasText("In review") {
		t.Fatal("the row still showed the status from before review")
	}
	mustClick(t, tt, "Billing migration")
	if d.Selected.Len() != 1 || d.Result.Peek().Kind != "" {
		t.Fatal("moving the selection retained the previous review")
	}
	mustClick(t, tt, "Select Aurora redesign")
	before, ok := tt.AccessByRole(ui.RoleButton, "Reset all projects")
	if !ok {
		t.Fatal("missing table reset")
	}
	mustClick(t, tt, "Delete")
	tt.Advance(time.Second)
	status, ok := tt.AccessByRole(ui.RoleStatus, "Deleted 2 projects")
	reset, found := tt.AccessByRole(ui.RoleButton, "Reset all projects")
	if !ok || !found || reset.Disabled || status.Offscreen || reset.Offscreen || status.Bounds.Center().Y != reset.Bounds.Center().Y {
		t.Fatalf("deletion count and table reset should be together: status=%+v reset=%+v", status, reset)
	}
	if before.Bounds != reset.Bounds {
		t.Fatalf("reset moved as the toolbar exited: %v to %v", before.Bounds, reset.Bounds)
	}
	mustClick(t, tt, "Select Mobile onboarding")
	if tt.HasText("Deleted 2 projects") {
		t.Fatal("previous deletion remained visible for a new selection")
	}
	tt.Resize(336, 500)
	archive, ok := tt.AccessByRole(ui.RoleButton, "Archive")
	remove, found := tt.AccessByRole(ui.RoleButton, "Delete")
	if !ok || !found || archive.Bounds.Y >= remove.Bounds.Y {
		t.Fatal("expected Delete on the next line of the toolbar")
	}
	before, ok = tt.AccessByRole(ui.RoleButton, "Reset all projects")
	mustClick(t, tt, "Delete")
	tt.Advance(time.Second)
	if reset, found := tt.AccessByRole(ui.RoleButton, "Reset all projects"); !ok || !found || reset.Bounds != before.Bounds {
		t.Fatalf("reset moved as the wrapped toolbar exited: %v to %v", before.Bounds, reset.Bounds)
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, "Deleted 1 project"); !ok {
		t.Fatal("second deletion did not report its own count")
	}
	mustClick(t, tt, "Reset all projects")
	if !selectionToolbarRowsEqual(*d.Rows.Peek(), d.Source) || d.Selected.Len() != 0 || tt.HasText("Deleted 1 project") || !tt.HasText("In review") {
		t.Fatal("reset did not restore the whole table and clear its receipt")
	}
}

func TestSelectionToolbarUsesCompiledExample(t *testing.T) {
	s := New()
	defer s.Close()
	want := compiledExample("SelectionBar-01")
	for _, wantSub := range []string{
		"Disabled: allReviewed()",
		"floatingOptions.Floating = true",
		"style.Align(style.Center)",
		".Children(renderTable)",
		`.Key("floating-selection-bar")`,
	} {
		if !strings.Contains(want, wantSub) {
			t.Fatalf("compiled SelectionBar-01 missing %q:\n%s", wantSub, want)
		}
	}
	for _, lang := range []string{"zh-Hans", "en"} {
		s.locale = lang
		s.SelectionToolbars.demo(0, false, false).Reduced.Set(true)
		detail := s.selectionToolbarDetail()
		if detail.BuildCode != nil || detail.resolveCode() != want {
			t.Fatalf("SelectionBar-01 (%s): expected static compiled example", lang)
		}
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
		rows := *d.Rows.Peek()
		assertFloatingRowVisible(t, tt, d.Focus.Bounds(), rows[len(rows)-1], &bar)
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
		rows := *d.Rows.Peek()
		assertFloatingRowVisible(t, tt, d.Focus.Bounds(), rows[len(rows)-1], &narrowBar)

		// The table keeps its scroll range through the entire exit.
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
		if d.Scroll.MaxY() != beforeClearMaxY || d.Scroll.Y() != beforeClearY {
			t.Fatalf("scroll geometry changed after exit: maxY %v->%v, y %v->%v",
				beforeClearMaxY, d.Scroll.MaxY(), beforeClearY, d.Scroll.Y())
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

func TestSelectionToolbarInitialStatesAndFloatingScrollDistance(t *testing.T) {
	t.Run("embedded-preselects-two-real-rows", func(t *testing.T) {
		var family selectionToolbarFamily
		embedded := family.demo(0, false, false)
		embedded.Reduced.Set(true)
		if embedded.Selected.Len() != 2 || !embedded.Selected.Has("aurora") || !embedded.Selected.Has("billing") {
			t.Fatalf("embedded demo initial selection = %v, want first two rows (aurora, billing)", embedded.Selected.Keys())
		}
		tt := newGalleryTester(t, func() {
			c := ui.Current()
			c.SetTheme(theme.Theme(false))
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				renderSelectionToolbar(embedded, false)
			})
		}, 900, 540)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		bar, ok := tt.AccessByRole(ui.RoleToolbar, "Selection actions")
		if !ok {
			t.Fatal("embedded toolbar was not immediately visible with preselected rows")
		}
		if bar.Description != "2 projects selected" || !tt.HasText("projects") {
			t.Fatalf("embedded toolbar description = %q, want 2 projects selected", bar.Description)
		}
		for _, label := range []string{"Select Aurora redesign", "Select Billing migration"} {
			cb, ok := tt.AccessByRole(ui.RoleCheckBox, label)
			if !ok || !cb.Checked {
				t.Fatalf("preselected row checkbox %q checked=%v, want true", label, cb.Checked)
			}
		}
	})

	t.Run("floating-starts-empty-and-scrolls-substantially", func(t *testing.T) {
		var family selectionToolbarFamily
		floating := family.demo(1, false, false)
		floating.Reduced.Set(true)
		if floating.Selected.Len() != 0 {
			t.Fatalf("floating demo must start unselected, got %v", floating.Selected.Keys())
		}
		tt := newGalleryTester(t, func() {
			c := ui.Current()
			c.SetTheme(theme.Theme(false))
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				renderSelectionToolbar(floating, true)
			})
		}, 900, 540)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if _, ok := tt.AccessByRole(ui.RoleToolbar, "Selection actions"); ok {
			t.Fatal("floating toolbar must stay hidden before any row is selected")
		}
		if floating.Scroll.MaxY() < 100 {
			t.Fatalf("floating container scroll travel before selection is too shallow: MaxY=%.1f, want >= 100", floating.Scroll.MaxY())
		}

		mustClick(t, tt, "Select Aurora redesign")
		tt.Frame()
		barBefore, ok := tt.AccessByRole(ui.RoleToolbar, "Selection actions")
		if !ok {
			t.Fatal("floating toolbar did not appear after selecting a row")
		}
		if floating.Scroll.MaxY() < 160 {
			t.Fatalf("floating container scroll travel with toolbar is too shallow: MaxY=%.1f, want >= 160", floating.Scroll.MaxY())
		}

		floating.Scroll.ScrollTo(0, floating.Scroll.MaxY())
		tt.Frame()
		barAfter, ok := tt.AccessByRole(ui.RoleToolbar, "Selection actions")
		if !ok {
			t.Fatal("floating toolbar disappeared after scrolling")
		}
		if dy := barAfter.Bounds.Y - barBefore.Bounds.Y; dy < -0.5 || dy > 0.5 {
			t.Fatalf("floating toolbar did not stay docked while table scrolled: before=%+v after=%+v", barBefore.Bounds, barAfter.Bounds)
		}
		rows := *floating.Rows.Peek()
		lastRow := rows[len(rows)-1]
		assertFloatingRowVisible(t, tt, floating.Focus.Bounds(), lastRow, &barAfter)
		mustClick(t, tt, "Select "+lastRow.Name)
		if !floating.Selected.Has(lastRow.ID) {
			t.Fatalf("clicking last row %q above docked floating toolbar did not select it", lastRow.Name)
		}
		mustClick(t, tt, "Clear selection")
		tt.Frame()
		if floating.Selected.Len() != 0 || len(*floating.Rows.Peek()) != len(floating.Source) || floating.Result.Peek().Kind != "cleared" {
			t.Fatalf("clear selection altered records or result: selected=%d rows=%d/%d result=%+v",
				floating.Selected.Len(), len(*floating.Rows.Peek()), len(floating.Source), *floating.Result.Peek())
		}
	})

	t.Run("floating-keyboard-home-end-and-boundaries", func(t *testing.T) {
		var family selectionToolbarFamily
		floating := family.demo(1, false, false)
		floating.Reduced.Set(true)
		tt := newGalleryTester(t, func() {
			c := ui.Current()
			c.SetTheme(theme.Theme(false))
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				renderSelectionToolbar(floating, true)
			})
		}, 900, 540)
		tt.SetLocale("en")
		tt.Frame()

		rows := *floating.Rows.Peek()
		firstRow, lastRow := rows[0], rows[len(rows)-1]
		if floating.Scroll.Y() != 0 || floating.Scroll.MaxY() < 100 {
			t.Fatalf("unexpected initial floating scroll state: y=%.1f maxY=%.1f", floating.Scroll.Y(), floating.Scroll.MaxY())
		}
		assertFloatingRowVisible(t, tt, floating.Focus.Bounds(), firstRow, nil)

		// Click first row body text at the top to focus the table rows, then jump with End.
		mustClick(t, tt, firstRow.Name)
		tt.Frame()
		if floating.Selected.Len() != 1 || !floating.Selected.Has(firstRow.ID) || !floating.Focus.FocusWithin() {
			t.Fatalf("clicking first row body did not select and focus table: selected=%v focusWithin=%v",
				floating.Selected.Keys(), floating.Focus.FocusWithin())
		}
		barStart, ok := tt.AccessByRole(ui.RoleToolbar, "Selection actions")
		if !ok {
			t.Fatal("floating toolbar did not appear after clicking first row")
		}
		assertFloatingRowVisible(t, tt, floating.Focus.Bounds(), firstRow, &barStart)

		tt.Key(0, ui.KeyEnd)
		tt.Frame()
		if floating.Selected.Len() != 1 || !floating.Selected.Has(lastRow.ID) {
			t.Fatalf("End did not select last row %q: selected=%v", lastRow.ID, floating.Selected.Keys())
		}
		if floating.Scroll.Y() <= 0 || floating.Scroll.Y() < floating.Scroll.MaxY()-1 {
			t.Fatalf("End did not scroll table to reveal last row: y=%.1f maxY=%.1f", floating.Scroll.Y(), floating.Scroll.MaxY())
		}
		barAtEnd, ok := tt.AccessByRole(ui.RoleToolbar, "Selection actions")
		if !ok {
			t.Fatal("floating toolbar disappeared after pressing End")
		}
		if dy := barAtEnd.Bounds.Y - barStart.Bounds.Y; dy < -0.5 || dy > 0.5 {
			t.Fatalf("floating toolbar shifted after End: start=%+v end=%+v", barStart.Bounds, barAtEnd.Bounds)
		}
		assertFloatingRowVisible(t, tt, floating.Focus.Bounds(), lastRow, &barAtEnd)

		// Pressing Down at the bottom boundary keeps the last row selected and unobstructed.
		endY := floating.Scroll.Y()
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if floating.Selected.Len() != 1 || !floating.Selected.Has(lastRow.ID) {
			t.Fatalf("Down at bottom boundary changed selection: %v", floating.Selected.Keys())
		}
		if dy := floating.Scroll.Y() - endY; dy < -0.5 || dy > 0.5 {
			t.Fatalf("Down at bottom boundary shifted scroll offset: before=%.1f after=%.1f", endY, floating.Scroll.Y())
		}
		assertFloatingRowVisible(t, tt, floating.Focus.Bounds(), lastRow, &barAtEnd)

		// Home scrolls back to the top and keeps the first row completely visible.
		tt.Key(0, ui.KeyHome)
		tt.Frame()
		if floating.Selected.Len() != 1 || !floating.Selected.Has(firstRow.ID) {
			t.Fatalf("Home did not select first row %q: selected=%v", firstRow.ID, floating.Selected.Keys())
		}
		if floating.Scroll.Y() > 0.5 {
			t.Fatalf("Home did not scroll table back to top: y=%.1f", floating.Scroll.Y())
		}
		barAtHome, ok := tt.AccessByRole(ui.RoleToolbar, "Selection actions")
		if !ok {
			t.Fatal("floating toolbar disappeared after pressing Home")
		}
		if dy := barAtHome.Bounds.Y - barStart.Bounds.Y; dy < -0.5 || dy > 0.5 {
			t.Fatalf("floating toolbar shifted after Home: start=%+v home=%+v", barStart.Bounds, barAtHome.Bounds)
		}
		assertFloatingRowVisible(t, tt, floating.Focus.Bounds(), firstRow, &barAtHome)

		// Pressing Up at the top boundary keeps the first row selected at y=0.
		tt.Key(0, ui.KeyUp)
		tt.Frame()
		if floating.Selected.Len() != 1 || !floating.Selected.Has(firstRow.ID) || floating.Scroll.Y() > 0.5 {
			t.Fatalf("Up at top boundary altered state: selected=%v y=%.1f", floating.Selected.Keys(), floating.Scroll.Y())
		}
		assertFloatingRowVisible(t, tt, floating.Focus.Bounds(), firstRow, &barAtHome)

		// Stepping down across the fold keeps every active row fully visible above the toolbar.
		for i := 1; i < len(rows); i++ {
			tt.Key(0, ui.KeyDown)
			tt.Frame()
			if floating.Selected.Len() != 1 || !floating.Selected.Has(rows[i].ID) {
				t.Fatalf("Down step %d selected %v, want %q", i, floating.Selected.Keys(), rows[i].ID)
			}
			barStep, ok := tt.AccessByRole(ui.RoleToolbar, "Selection actions")
			if !ok {
				t.Fatalf("floating toolbar disappeared at Down step %d", i)
			}
			assertFloatingRowVisible(t, tt, floating.Focus.Bounds(), rows[i], &barStep)
		}
		if floating.Scroll.Y() <= 0 {
			t.Fatalf("stepping down to last row did not scroll table: y=%.1f maxY=%.1f", floating.Scroll.Y(), floating.Scroll.MaxY())
		}

		maxYWithBar := floating.Scroll.MaxY()
		mustClick(t, tt, "Clear selection")
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		if floating.Selected.Len() != 0 || len(*floating.Rows.Peek()) != len(floating.Source) || floating.Result.Peek().Kind != "cleared" {
			t.Fatalf("clear selection at bottom altered records or result: selected=%d rows=%d/%d result=%+v",
				floating.Selected.Len(), len(*floating.Rows.Peek()), len(floating.Source), *floating.Result.Peek())
		}
		if floating.Scroll.MaxY() != maxYWithBar {
			t.Fatalf("scroll range changed after clearing selection: before=%.1f after=%.1f", maxYWithBar, floating.Scroll.MaxY())
		}
		assertFloatingRowVisible(t, tt, floating.Focus.Bounds(), lastRow, nil)
	})
}

func assertFloatingRowVisible(t *testing.T, tt *ui.Tester, rowsBox ui.Rect, row selectionToolbarRow, bar *ui.AccessInfo) {
	t.Helper()
	rowFull, ok := tt.Find(row.Name)
	if !ok || rowFull.W <= 0 || rowFull.H <= 0 {
		t.Fatalf("missing full row box for %q: box=%+v ok=%v", row.Name, rowFull, ok)
	}
	rowAcc, ok := tt.AccessByRole(ui.RoleRow, row.Name)
	if !ok {
		t.Fatalf("missing accessible row %q", row.Name)
	}
	if rowAcc.Offscreen || rowAcc.Bounds.H < rowFull.H-0.5 {
		t.Fatalf("row %q clipped or offscreen: full=%+v visible=%+v offscreen=%v", row.Name, rowFull, rowAcc.Bounds, rowAcc.Offscreen)
	}
	checkLabel := "Select " + row.Name
	checkFull, ok := tt.Find(checkLabel)
	if !ok || checkFull.W <= 0 || checkFull.H <= 0 {
		t.Fatalf("missing full checkbox box for %q: box=%+v ok=%v", checkLabel, checkFull, ok)
	}
	checkAcc, ok := tt.AccessByRole(ui.RoleCheckBox, checkLabel)
	if !ok {
		t.Fatalf("missing accessible checkbox %q", checkLabel)
	}
	// The table confines each centered checkbox's taller touch target to its row.
	target := checkFull.Intersect(rowFull)
	if target.H < min(rowFull.H, checkFull.H)-0.5 || checkAcc.Offscreen || checkAcc.Bounds.H < target.H-0.5 || checkAcc.Bounds.W < checkFull.W-0.5 {
		t.Fatalf("checkbox %q clipped or offscreen: full=%+v visible=%+v offscreen=%v", checkLabel, checkFull, checkAcc.Bounds, checkAcc.Offscreen)
	}
	if rowFull.Y < rowsBox.Y-0.5 || rowFull.Y+rowFull.H > rowsBox.Y+rowsBox.H+0.5 {
		t.Fatalf("row %q full box %+v falls outside rows viewport %+v", row.Name, rowFull, rowsBox)
	}
	if bar != nil {
		barFull, ok := tt.Find("Selection actions")
		if !ok || barFull.H <= 0 {
			t.Fatalf("missing full floating toolbar box: box=%+v ok=%v", barFull, ok)
		}
		if bar.Offscreen || bar.Bounds.H < barFull.H-0.5 {
			t.Fatalf("floating toolbar clipped or offscreen: full=%+v visible=%+v offscreen=%v", barFull, bar.Bounds, bar.Offscreen)
		}
		barTop := min(barFull.Y, bar.Bounds.Y)
		if rowFull.Y+rowFull.H >= barTop {
			t.Fatalf("row %q full box %+v overlaps or touches floating toolbar %+v (visible=%+v)", row.Name, rowFull, barFull, bar.Bounds)
		}
	}
}

func TestFloatingActionsStayOutsideRowTargets(t *testing.T) {
	for _, w := range []float32{800, 340} {
		d := newSelectionToolbarDemoWithRows(selectionToolbarFloatingRows(), 0)
		d.Reduced.Set(true)
		tt := newGalleryTester(t, func() {
			ui.Column().Style(s.Size(s.Fill)).Children(func() { renderSelectionToolbar(d, true) })
		}, w, 500)
		tt.SetLocale("en")
		tt.Frame()
		d.Scroll.ScrollTo(0, d.Scroll.MaxY())
		tt.Frame()
		rows := *d.Rows.Peek()
		last := rows[len(rows)-1]
		before := d.Focus.Bounds()
		reset, ok := tt.Find("Reset all projects")
		if !ok {
			t.Fatal("missing reset button")
		}
		check, ok := tt.Find("Select " + last.Name)
		if !ok {
			t.Fatal("missing last checkbox")
		}
		tt.ClickAt(check.Center())
		tt.Frame()
		bar, ok := tt.AccessByRole(ui.RoleToolbar, "Selection actions")
		if !ok {
			t.Fatal("missing floating actions")
		}
		if bar.Bounds.Y < before.Y+before.H || bar.Bounds.Y < d.Focus.Bounds().Y+d.Focus.Bounds().H {
			t.Errorf("width %.0f: toolbar %v took over a row target in %v", w, bar.Bounds, before)
		}
		assertFloatingRowVisible(t, tt, d.Focus.Bounds(), last, &bar)
		if after, ok := tt.Find("Reset all projects"); !ok || after.Y != reset.Y {
			t.Errorf("width %.0f: reset moved from %v to %v", w, reset, after)
		}
		tt.ClickAt(check.Center())
		if d.Selected.PeekLen() != 0 || len(*d.Rows.Peek()) != len(d.Source) {
			t.Errorf("width %.0f: repeat click left %v selected and %d rows", w, d.Selected.PeekKeys(), len(*d.Rows.Peek()))
		}
		tt.Close()
	}
}

func TestSelectionCheckboxArrowAndSpaceShareTarget(t *testing.T) {
	d := newSelectionToolbarDemo(0)
	tt := newGalleryTester(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() { renderSelectionToolbar(d, false) })
	}, 800, 500)
	tt.SetLocale("en")
	tt.Frame()
	mustClick(t, tt, "Aurora redesign")
	mustClick(t, tt, "Select Mobile onboarding")
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("Select Cinder analytics") || d.Selected.PeekLen() != 2 {
		t.Errorf("Down from third checkbox: selection %v, fourth focused %v", d.Selected.PeekKeys(), tt.Focused("Select Cinder analytics"))
	}
	tt.Key(0, ui.KeySpace)
	if d.Selected.PeekLen() != 3 || !d.Selected.PeekHas("aurora") || !d.Selected.PeekHas("mobile") || !d.Selected.PeekHas("cinder") {
		t.Fatalf("Space changed the wrong selection: %v", d.Selected.PeekKeys())
	}
}

func TestRowCheckArrowShowsKeyboardFocusAfterClick(t *testing.T) {
	d := newSelectionToolbarDemo(0)
	ids := []string{"aurora", "mobile"}
	var target ui.Element
	tt := newGalleryTester(t, func() {
		focus := ui.NewSignal("")
		ui.Column().Children(func() {
			for _, id := range ids {
				target = d.rowCheck(id, id, false)
				bindRowCheck(target, id, focus, func() []string { return ids }, func(int) {})
			}
		})
	}, 300, 200)
	mustClick(t, tt, "aurora")
	tt.Key(0, ui.KeyDown)
	if !ui.Untrack(target.FocusVisible) {
		t.Fatal("Down did not show keyboard focus on the next checkbox")
	}
}

func TestRowCheckPreservesSelectionDuringListNavigation(t *testing.T) {
	embedded := newSelectionToolbarDemo(0)
	sortable := newTableDemo()
	managed := (&tableFamily{}).columnsDemo(false, false)
	for _, page := range []struct {
		name     string
		selected *ui.Set[string]
		render   func()
	}{
		{"embedded", embedded.Selected, func() { renderSelectionToolbar(embedded, false) }},
		{"sortable", sortable.Selected, func() { renderTable(sortable, false) }},
		{"managed", managed.Selected, func() { renderTable(managed, false) }},
	} {
		t.Run(page.name, func(t *testing.T) {
			selected := page.selected
			tt := newGalleryTester(t, func() {
				ui.Column().Style(s.Size(s.Fill)).Children(page.render)
			}, 940, 550)
			tt.SetLocale("en")
			tt.Frame()
			mustClick(t, tt, "Aurora redesign")
			mustClick(t, tt, "Select Mobile onboarding")
			for _, k := range []ui.KeyEvent{
				{Key: ui.KeyHome}, {Key: ui.KeyEnd}, {Key: ui.KeyPageUp}, {Key: ui.KeyPageDown},
				{Key: ui.KeyDown, Mods: ui.Shift}, {Key: ui.KeyD},
			} {
				tt.Key(k.Mods, k.Key)
				if !tt.Focused("Select Mobile onboarding") || selected.PeekLen() != 2 || !selected.PeekHas("aurora") || !selected.PeekHas("mobile") {
					t.Fatalf("after %v: focus or selection changed: %v", k, selected.PeekKeys())
				}
			}
			tt.Key(0, ui.KeySpace)
			if selected.PeekLen() != 1 || !selected.PeekHas("aurora") {
				t.Fatalf("Space toggled the wrong row: %v", selected.PeekKeys())
			}
		})
	}
}
