package gallery

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
)

func compactReorderControl(t *testing.T, tt *ui.Tester, role ui.AccessRole, name string) ui.AccessInfo {
	t.Helper()
	a, ok := tt.AccessByRole(role, name)
	if !ok || a.Bounds.Empty() {
		t.Fatalf("missing visible %q: %+v", name, a)
	}
	return a
}

func checkCompactAnnouncements(t *testing.T, tt *ui.Tester, want ...string) {
	t.Helper()
	// A commit and a live region update can land in different frames.
	got := tt.Announcements()
	for range 64 {
		tt.Frame()
		got = append(got, tt.Announcements()...)
		if !galleryPending(tt) {
			break
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("announcements = %q, want %q", got, want)
	}
}

func compactMoved(locale, titleKey string, position int) string {
	return i18n.TextFor(locale, "reorderListMoved", map[string]any{
		"title": reorderListCopy(locale, titleKey), "position": position, "total": 5,
	})
}

func TestCompactReorderKeyboardAnnouncements(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/ReorderableList-03")
			tt := newGalleryTester(t, s.View, 1440, 1150)
			tt.SetLocale(locale)
			tt.UseScreenReader()
			list := &s.ReorderLists.Forms[2]
			list.State.FocusHandle("cmd-diff")
			tt.Frame()
			tt.Announcements()
			for _, move := range []struct {
				key      ui.Key
				from, to int
			}{{ui.KeyHome, 2, 1}, {ui.KeyEnd, 1, 5}, {ui.KeyUp, 5, 4}} {
				tt.Key(0, move.key)
				checkCompactAnnouncements(t, tt, compactMoved(locale, "Cmd1Title", move.to))
				want := reorderListCopy(locale, "MovedReceipt", map[string]any{"id": "cmd-diff", "from": move.from, "to": move.to})
				if (*list.Order.Peek())[move.to-1] != 1 || list.LastReceipt.Peek() != want || !tt.HasExactText(want) {
					t.Fatalf("move to %d: order %v, receipt %q, want %q", move.to, *list.Order.Peek(), list.LastReceipt.Peek(), want)
				}
				if a := compactReorderControl(t, tt, ui.RoleText, want); a.Description != want {
					t.Fatalf("receipt tooltip = %q, want %q", a.Description, want)
				}
			}

			s.RestoreBrowserLocation("#components/ReorderableList-04")
			tt.Frame()
			grouped := &s.ReorderLists.Forms[3]
			decline := reorderListCopy(locale, "DeclineMoves")
			declined := reorderListCopy(locale, "GroupDeclined")
			mustClick(t, tt, decline)
			grouped.State.FocusHandle("cmd-simplify")
			tt.Frame()
			tt.Announcements()
			initial := grouped.Groups.Peek()
			for range 2 {
				tt.Key(0, ui.KeyEnd)
				checkCompactAnnouncements(t, tt, declined)
				if grouped.Groups.Peek() != initial || grouped.LastReceipt.Peek() != declined || !tt.HasExactText(declined) {
					t.Fatal("keyboard decline changed membership or lost feedback")
				}
				if a := compactReorderControl(t, tt, ui.RoleText, declined); a.Description != declined {
					t.Fatalf("decline tooltip = %q, want %q", a.Description, declined)
				}
			}
			mustClick(t, tt, decline)
			grouped.State.FocusHandle("cmd-simplify")
			tt.Frame()
			tt.Key(0, ui.KeyEnd)
			checkCompactAnnouncements(t, tt, compactMoved(locale, "Cmd4Title", 5))
			later := (*grouped.Groups.Peek())[2].Items
			if len(later) != 1 || later[0].ID != "cmd-simplify" || grouped.LastReceipt.Peek() != reorderListCopy(locale, "GroupMoved") {
				t.Fatal("keyboard acceptance did not replace the decline")
			}
		})
	}
}

func TestCompactReorderSurfaceKeepsSettingsTargets(t *testing.T) {
	for _, tc := range []struct {
		locale string
		width  float32
	}{{"en", 1440}, {"zh-Hans", 960}} {
		t.Run(tc.locale, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/ReorderableList-03")
			tt := newGalleryTester(t, s.View, tc.width, 900)
			tt.SetLocale(tc.locale)
			d := &s.ReorderLists.Forms[2]
			control := func(role ui.AccessRole, key string) ui.AccessInfo {
				return compactReorderControl(t, tt, role, reorderListCopy(tc.locale, key))
			}
			row := control(ui.RoleCheckBox, "RowDrag").Bounds
			narrow := control(ui.RoleCheckBox, "Narrow").Bounds
			cards := control(ui.RoleList, "Section2").Bounds
			for i, surface := range []string{"SurfaceInset", "SurfaceFlush", "SurfaceCards"} {
				tt.ClickAt(control(ui.RoleRadio, surface).Bounds.Center())
				tt.ClickAt(row.Center())
				if a := control(ui.RoleCheckBox, "RowDrag"); !a.Focused || a.Bounds != row || a.Checked != (i%2 == 0) {
					t.Fatalf("%s changed the row drag target or focus: %+v, initial bounds %v", surface, a, row)
				}
				if d.Narrow.Peek() || control(ui.RoleCheckBox, "Narrow").Bounds != narrow {
					t.Fatalf("%s moved or toggled narrow parent", surface)
				}
				if !control(ui.RoleRadio, surface).Checked {
					t.Fatalf("%s not selected", surface)
				}
				if i < 2 && control(ui.RoleList, "Section2").Bounds.H >= cards.H {
					t.Fatalf("%s lost its compact list height", surface)
				}
			}
			tt.Key(ui.Shift, ui.KeyTab)
			tt.Key(0, ui.KeyRight)
			if a := control(ui.RoleRadio, "SurfaceInset"); !a.Focused || !a.Checked {
				t.Fatalf("keyboard surface change lost focus: %+v", a)
			}
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeySpace)
			if a := control(ui.RoleCheckBox, "RowDrag"); !a.Focused || a.Checked || a.Bounds != row {
				t.Fatalf("keyboard did not return to row drag: %+v", a)
			}
		})
	}
}

func TestCompactReorderRowReceipts(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ReorderableList-03")
	tt := newGalleryTester(t, s.View, 1280, 1000)
	tt.SetLocale("en")
	d := &s.ReorderLists.Forms[2]
	mustClick(t, tt, reorderListCopy("en", "SurfaceInset"))
	mustClick(t, tt, reorderListCopy("en", "RowDrag"))
	title := reorderListCopy("en", "Cmd1Title")
	toggle := reorderListCopy("en", "ToggleAction", map[string]any{"name": title})
	mustClick(t, tt, toggle)
	tt.UseScreenReader()
	tt.Frame()
	tt.Announcements()
	second := compactReorderControl(t, tt, ui.RoleText, title).Bounds.Center()
	fourth := compactReorderControl(t, tt, ui.RoleText, reorderListCopy("en", "Cmd3Title")).Bounds.Center()
	check := func(order []int, receipt string) {
		t.Helper()
		if receipt == "" {
			checkCompactAnnouncements(t, tt)
		} else {
			checkCompactAnnouncements(t, tt, compactMoved("en", "Cmd1Title", slices.Index(order, 1)+1))
		}
		if got := *d.Order.Peek(); !slices.Equal(got, order) || d.LastReceipt.Peek() != receipt || receipt != "" && !tt.HasExactText(receipt) {
			t.Fatalf("got %v, receipt %q, want %v and %q", got, d.LastReceipt.Peek(), order, receipt)
		}
		if compactReorderControl(t, tt, ui.RoleSwitch, toggle).Checked || !d.Enabled[3].Peek() {
			t.Fatal("switch state did not follow command identity")
		}
	}
	tt.Press(second, 0)
	tt.MoveTo(fourth)
	tt.Release(fourth)
	check([]int{0, 2, 3, 1, 4}, "cmd-diff moved from #2 to #4")

	// At the end of the page, removing a line of feedback can scroll
	// the document and change the destination under the pointer.
	settings := func() ui.Rect {
		return compactReorderControl(t, tt, ui.RoleCheckBox, reorderListCopy("en", "RowDrag")).Bounds
	}
	scroll := s.documentState().Scroll
	start := scroll.Y()
	tt.Scroll(settings().Center(), 0, scroll.MaxY())
	checkCompactAnnouncements(t, tt)
	if scroll.Y() <= start || scroll.Y() != scroll.MaxY() {
		t.Fatalf("expected scroll to bottom, start=%v now=%v max=%v", start, scroll.Y(), scroll.MaxY())
	}
	before := settings()
	second = compactReorderControl(t, tt, ui.RoleText, reorderListCopy("en", "Cmd2Title")).Bounds.Center()
	fourth = compactReorderControl(t, tt, ui.RoleText, title).Bounds.Center()
	tt.Press(fourth, 0)
	tt.MoveTo(second)
	if !d.State.Dragging() || d.LastReceipt.Peek() != "" || tt.HasExactText("cmd-diff moved from #2 to #4") {
		t.Fatal("reverse drag did not lift and clear feedback")
	}
	if after := settings(); after != before {
		t.Fatalf("clearing feedback moved the document during drag: %v -> %v", before, after)
	}
	tt.Release(second)
	check([]int{0, 1, 2, 3, 4}, "cmd-diff moved from #4 to #2")
	tt.Press(second, 0)
	tt.MoveTo(fourth)
	tt.Key(0, ui.KeyEscape)
	tt.Release(fourth)
	check([]int{0, 1, 2, 3, 4}, "")
	tt.Press(second, 0)
	tt.MoveTo(fourth)
	tt.Release(fourth)
	check([]int{0, 2, 3, 1, 4}, "cmd-diff moved from #2 to #4")
	tt.Press(fourth, 0)
	tt.MoveTo(second)
	if !d.State.Dragging() || d.LastReceipt.Peek() != "" {
		t.Fatal("return-to-source drag did not lift and clear feedback")
	}
	tt.MoveTo(fourth)
	tt.Release(fourth)
	check([]int{0, 2, 3, 1, 4}, "")
	d.State.FocusHandle("cmd-review")
	tt.Frame()
	tt.Key(0, ui.KeyHome)
	check([]int{0, 2, 3, 1, 4}, "")
	d.State.FocusHandle("cmd-diff")
	tt.Frame()
	tt.Key(0, ui.KeyHome)
	check([]int{1, 0, 2, 3, 4}, "cmd-diff moved from #4 to #1")
}

func TestCompactReorderGroupDropFeedback(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ReorderableList-04")
	tt := newGalleryTester(t, s.View, 1440, 1150)
	tt.SetLocale("en")
	tt.UseScreenReader()
	tt.Frame()
	tt.Announcements()
	d := &s.ReorderLists.Forms[3]
	grip := func(name string) ui.Point {
		return compactReorderControl(t, tt, ui.RoleButton, name).Bounds.Center()
	}
	later := compactReorderControl(t, tt, ui.RoleText, reorderListCopy("en", "LaterEmpty")).Bounds.Center()
	tt.Press(grip("Simplify redundant branches, item 5 of 5"), 0)
	tt.MoveTo(later)
	tt.Release(later)
	checkCompactAnnouncements(t, tt, compactMoved("en", "Cmd4Title", 5))
	moved := reorderListCopy("en", "GroupMoved")
	if d.LastReceipt.Peek() != moved || !tt.HasExactText(moved) {
		t.Fatal("successful transfer missing receipt")
	}
	mustClick(t, tt, reorderListCopy("en", "RejectIncoming"))
	source := grip("Add targeted black-box tests, item 4 of 5")
	transferred := d.Groups.Peek()
	tt.Press(source, 0)
	tt.Release(source)
	checkCompactAnnouncements(t, tt)
	if d.Groups.Peek() != transferred || d.LastReceipt.Peek() != moved {
		t.Fatal("press and release without dragging changed the transfer")
	}

	mustClick(t, tt, reorderListCopy("en", "SurfaceInset"))
	if d.SurfaceKey.Peek() != "inset" {
		t.Fatal("surface did not change before disallowed drop")
	}
	source = grip("Add targeted black-box tests, item 4 of 5")
	blocked := grip("Summarize semantic diff, item 2 of 5")
	allowed := grip("Simplify redundant branches, item 5 of 5")
	tt.Press(source, 0)
	if d.LastReceipt.Peek() != moved {
		t.Fatal("a press alone cleared the previous receipt")
	}
	tt.MoveTo(blocked)
	if !d.State.TargetDisallowed() || d.LastReceipt.Peek() != "" || tt.HasExactText(moved) {
		t.Fatal("disallowed preview must clear the previous success")
	}
	tt.Release(blocked)
	checkCompactAnnouncements(t, tt)
	groups := *d.Groups.Peek()
	if len(groups[0].Items) != 3 || len(groups[1].Items) != 1 || groups[1].Items[0].ID != "cmd-test" ||
		len(groups[2].Items) != 1 || groups[2].Items[0].ID != "cmd-simplify" || d.LastReceipt.Peek() != "" {
		t.Fatalf("disallowed drop changed groups or showed a receipt: %+v, %q", groups, d.LastReceipt.Peek())
	}
	decline := reorderListCopy("en", "DeclineMoves")
	declined := reorderListCopy("en", "GroupDeclined")
	mustClick(t, tt, decline)
	for range 2 {
		tt.Press(source, 0)
		tt.MoveTo(allowed)
		if !d.State.Dragging() || d.State.TargetDisallowed() || d.LastReceipt.Peek() != "" {
			t.Fatal("host decision must wait for the drop")
		}
		tt.Release(allowed)
		checkCompactAnnouncements(t, tt, declined)
		if d.Groups.Peek() != transferred || d.LastReceipt.Peek() != declined || !tt.HasExactText(declined) {
			t.Fatal("host decline changed groups or lost the receipt")
		}
	}
	mustClick(t, tt, decline)
	tt.Press(source, 0)
	tt.MoveTo(allowed)
	if !d.State.Dragging() || d.LastReceipt.Peek() != "" {
		t.Fatal("lifting the item must clear the last decline")
	}
	tt.MoveTo(source)
	tt.Release(source)
	checkCompactAnnouncements(t, tt)
	if d.Groups.Peek() != transferred || d.LastReceipt.Peek() != "" {
		t.Fatal("return to source changed groups or left a receipt")
	}

	tt.Press(source, 0)
	tt.MoveTo(blocked)
	tt.MoveTo(allowed)
	if !d.State.Dragging() || d.State.TargetDisallowed() || d.LastReceipt.Peek() != "" {
		t.Fatal("passing over a disallowed group affected a legal preview")
	}
	tt.Release(allowed)
	checkCompactAnnouncements(t, tt, compactMoved("en", "Cmd3Title", 5))
	if len((*d.Groups.Peek())[2].Items) != 2 || d.LastReceipt.Peek() != moved {
		t.Fatal("legal drop after leaving a disallowed group failed")
	}
	accepted := d.Groups.Peek()
	tt.Press(grip("Add targeted black-box tests, item 5 of 5"), 0)
	tt.MoveTo(source)
	tt.Key(0, ui.KeyEscape)
	tt.Release(source)
	checkCompactAnnouncements(t, tt)
	if d.Groups.Peek() != accepted || d.LastReceipt.Peek() != "" {
		t.Fatal("escape changed membership or left a receipt")
	}
}
