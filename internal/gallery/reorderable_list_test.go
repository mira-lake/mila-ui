package gallery

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestReorderableListRoutesIdentitiesAndIndependentOwners(t *testing.T) {
	e1, ok1 := LookupCatalogCode("ReorderableList-01")
	e2, ok2 := LookupCatalogCode("ReorderableList-02")
	if !ok1 || e1.ID != "reorderable-list-priority" || e1.Index != 600 || e1.NavigationGroup != "基础控件" || e1.NavigationModule != "拖拽排序列表" {
		t.Fatalf("unexpected ReorderableList-01 registration: %+v (ok=%t)", e1, ok1)
	}
	if !ok2 || e2.ID != "reorderable-list-actions" || e2.Index != 601 || e2.NavigationGroup != "基础控件" || e2.NavigationModule != "拖拽排序列表" {
		t.Fatalf("unexpected ReorderableList-02 registration: %+v (ok=%t)", e2, ok2)
	}
	if e1.NavigationModule == "信息列表" || e2.NavigationModule == "信息列表" {
		t.Fatal("Reorderable List must be a standalone Level-2 module separate from Information List")
	}

	for _, route := range []string{"#components/ReorderableList-01", "#components/ReorderableList-02", "#components/module/reorderable-list"} {
		for _, width := range []int{390, 1280} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation(route)
			tt := ui.NewTester(s.View, width, 960)
			tt.SetLocale("en")
			tt.Frame()

			if got := s.BrowserLocation(); got != route {
				t.Fatalf("route %q width %d canonicalized to unexpected location %q", route, width, got)
			}

			isModule := strings.Contains(route, "/module/")
			idx := 0
			if strings.HasSuffix(route, "-02") {
				idx = 1
			}
			active := &s.ReorderLists.Forms[idx]
			other := &s.ReorderLists.Modules[idx]
			if isModule {
				active, other = other, active
			}
			if !active.Ready || len(active.Order) < 5 {
				t.Fatalf("route %s width %d did not initialize active reorderable list owner: %+v", route, width, active)
			}
			// Mutate active owner's order and verify locale switch preserves it without leaking to sibling owners.
			slices.Reverse(active.Order)
			wantOrder := slices.Clone(active.Order)
			tt.SetLocale("zh-Hans")
			tt.Frame()
			if !slices.Equal(active.Order, wantOrder) {
				t.Fatalf("locale switch lost reordered order: got %v, want %v", active.Order, wantOrder)
			}
			if other.Ready && slices.Equal(other.Order, wantOrder) {
				t.Fatalf("Forms and Modules unexpectedly shared reorderable list state on %s", route)
			}
			if s.ReorderLists.Previews[idx].Ready && slices.Equal(s.ReorderLists.Previews[idx].Order, wantOrder) {
				t.Fatalf("Previews unexpectedly shared reorderable list state on %s", route)
			}
			s.Close()
		}
	}
}

func TestReorderableListGalleryGuardTopAndInlineActions(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ReorderableList-01")

	tt := ui.NewTester(s.View, 1280, 1100)
	tt.SetLocale("en")
	tt.Frame()

	d0 := &s.ReorderLists.Forms[0]
	mustClick(t, tt, reorderListCopy("en", "FocusFirst"))
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if !slices.Equal(d0.Order, []int{1, 0, 2, 3, 4}) {
		t.Fatalf("expected keyboard ArrowDown to move slot 0 -> 1, got %v", d0.Order)
	}

	// Enable GuardTop and verify slot #1 is protected while non-top moves still succeed.
	mustClick(t, tt, reorderListCopy("en", "GuardTop"))
	tt.Frame()
	if !d0.GuardTop {
		t.Fatal("expected GuardTop checkbox to toggle true")
	}
	d0.State.FocusHandle(nil, "model-opus") // currently at index 1
	tt.Frame()
	tt.Key(0, ui.KeyUp) // attempts 1 -> 0 (declined by GuardTop)
	tt.Frame()
	if !slices.Equal(d0.Order, []int{1, 0, 2, 3, 4}) {
		t.Fatalf("expected GuardTop to decline move into slot 0, got %v", d0.Order)
	}
	if !strings.Contains(d0.LastReceipt, "#1") {
		t.Fatalf("expected declined receipt mentioning #1, got %q", d0.LastReceipt)
	}
	tt.Key(0, ui.KeyDown) // 1 -> 2 (allowed even when GuardTop is true)
	tt.Frame()
	if !slices.Equal(d0.Order, []int{1, 2, 0, 3, 4}) {
		t.Fatalf("expected GuardTop to allow move 1 -> 2, got %v", d0.Order)
	}

	mustClick(t, tt, reorderListCopy("en", "Reset"))
	tt.Frame()
	if !slices.Equal(d0.Order, []int{0, 1, 2, 3, 4}) {
		t.Fatalf("expected Reset to restore initial order, got %v", d0.Order)
	}

	// Switch to ReorderableList-02 and verify independent row switch + remove + idle settling.
	s.RestoreBrowserLocation("#components/ReorderableList-02")
	tt.Frame()
	d1 := &s.ReorderLists.Forms[1]
	cmd0Title := reorderListCopy("en", "Cmd0Title")
	toggleLabel := reorderListCopy("en", "ToggleAction", map[string]any{"name": cmd0Title})
	removeLabel := reorderListCopy("en", "RemoveAction", map[string]any{"name": cmd0Title})

	if !d1.Enabled[0] {
		t.Fatal("expected Cmd0 to start enabled")
	}
	mustClick(t, tt, toggleLabel)
	tt.Frame()
	if d1.Enabled[0] {
		t.Fatal("expected clicking row switch to toggle Cmd0 off without reordering")
	}
	if !slices.Equal(d1.Order, []int{0, 1, 2, 3, 4, 5, 6, 7}) {
		t.Fatalf("toggling inline switch unexpectedly altered order: %v", d1.Order)
	}

	mustClick(t, tt, removeLabel)
	tt.Frame()
	if slices.Contains(d1.Order, 0) || len(d1.Order) != 7 {
		t.Fatalf("expected removing Cmd0 to leave 7 items without slot 0, got %v", d1.Order)
	}

	// Advance past transition springs and verify idle frame quiescence.
	tt.Advance(900 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("ReorderableList-02 continues requesting frames after settling")
	}
}

func TestCompactGroupedReorderRoutesAndHostAdoption(t *testing.T) {
	for index, code := range []string{"ReorderableList-03", "ReorderableList-04"} {
		entry, ok := LookupCatalogCode(code)
		if !ok || entry.Index != 606+index {
			t.Fatalf("missing stable form %s: %+v", code, entry)
		}
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/" + code)
		tt := ui.NewTester(s.View, 960, 1100)
		tt.SetLocale("en")
		tt.Frame()
		d := &s.ReorderLists.Forms[index+2]
		mustClick(t, tt, reorderListCopy("en", "FocusFirst"))
		tt.Frame()
		if index == 0 {
			tt.Key(0, ui.KeyDown)
			tt.Frame()
			if d.Order[1] != 0 {
				t.Fatal("compact keyboard reorder failed")
			}
		} else {
			// Last item moves into the initially empty group via End.
			d.State.FocusHandle(nil, "cmd-simplify")
			tt.Frame()
			tt.Key(0, ui.KeyEnd)
			tt.Advance(time.Second)
			if len(d.Groups[2].Items) != 1 || d.Groups[2].Items[0].ID != "cmd-simplify" {
				t.Fatal("empty group transfer failed")
			}
			mustClick(t, tt, reorderListCopy("en", "DeclineMoves"))
			tt.Frame()
			tt.Key(0, ui.KeyHome)
			tt.Advance(time.Second)
			if len(d.Groups[2].Items) != 1 {
				t.Fatal("host decline changed membership")
			}
		}
		mustClick(t, tt, reorderListCopy("en", "Narrow"))
		tt.Frame()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Advance(time.Second)
		s.Close()
	}
}
