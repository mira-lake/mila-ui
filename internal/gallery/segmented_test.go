package gallery

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSegmentedGalleryFormsCodeAndIsolation(t *testing.T) {
	for i, id := range segmentedIDs {
		e := catalogEntry(segmentedPageIndex(i))
		if e.ID != id || e.Legacy || e.sections == nil || navigationGroup(e) == pendingGroup {
			t.Fatalf("incomplete registration: %+v", e)
		}
		for _, width := range []int{390, 1440} {
			for _, dark := range []bool{false, true} {
				s := New()
				s.ComponentsOnly = true
				s.Dark = dark
				s.RestoreBrowserLocation("#components/" + e.Code)
				tt := newGalleryTester(t, s.View, float32(width), 1000)
				if !tt.HasText(e.Code) || !tt.HasText(segmentedCopy("zh-Hans", "Usage")) {
					t.Fatalf("missing form %s", e.Code)
				}
				tt.Close()
				s.Close()
			}
		}
		demo := newSegmentedDemo(i)
		d := &demo
		d.Selected.Set("week")
		source := segmentedCode(i, d, "zh-Hans")
		d.Selected.Set("month")
		if source != segmentedCode(i, d, "zh-Hans") {
			t.Fatal("selection rebuilt static source")
		}
		d.Disabled.Set(true)
		d.BlockLast.Set(true)
		d.Reduced.Set(true)
		d.Long.Set(true)
		d.Reversed.Set(true)
		source = segmentedCode(i, d, "zh-Hans")
		wantLong := segmentedCopy("zh-Hans", "Long")
		if i == 7 {
			wantLong = segmentedCopy("zh-Hans", "MenuContainer")
		}
		if !strings.Contains(source, ".Disabled(true)") || !strings.Contains(source, "theme.WithReducedMotion") || !strings.Contains(source, wantLong) {
			t.Fatal("settings not represented in usage")
		}
		if i == 7 && (!strings.Contains(source, "parts.RadioItem") || !strings.Contains(source, "model.MenuOpen.Set(false)")) {
			t.Fatalf("Segmented-08 source must include selectable menu items and close action:\n%s", source)
		}
		opts := segmentedOptions(i, d, "zh-Hans")
		last := len(opts) - 1
		if strings.Index(source, fmt.Sprintf("ID: %q", opts[0].ID)) > strings.Index(source, fmt.Sprintf("ID: %q", opts[last].ID)) {
			t.Fatal("source order stale")
		}
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Segmented-01")
	tt := newGalleryTester(t, s.View, 1280, 1000)
	mustClick(t, tt, "月")
	if s.Segmented.Forms[0].Selected.Peek() != "month" || s.Segmented.Previews[0].Selected.Peek() != "week" || s.Segmented.Forms[3].Selected.Peek() != "week" {
		t.Fatal("state crossed form/preview")
	}
	mustClick(t, tt, segmentedCopy("zh-Hans", "Reverse"))
	if s.Segmented.Forms[0].Selected.Peek() != "month" {
		t.Fatal("reorder changed ID")
	}
}

func TestSegmentedRenderEvidence(t *testing.T) {
	dir := os.Getenv("MILA_SEGMENTED_EVIDENCE")
	if dir == "" {
		dir = t.TempDir()
	}
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			for i := range segmentedIDs {
				s := New()
				s.ComponentsOnly = true
				s.Dark = dark
				s.RestoreBrowserLocation(fmt.Sprintf("#components/Segmented-%02d", i+1))
				tt := newGalleryTester(t, s.View, float32(width), 1000)
				f, err := os.Create(filepath.Join(dir, fmt.Sprintf("segmented-%02d-%d-%t.png", i+1, width, dark)))
				if err != nil {
					t.Fatal(err)
				}
				err = png.Encode(f, tt.Image())
				closeErr := f.Close()
				if err != nil {
					t.Fatal(err)
				}
				if closeErr != nil {
					t.Fatal(closeErr)
				}
				tt.Close()
				s.Close()
			}
		}
	}
}

func TestSegmentedStateRenderEvidence(t *testing.T) {
	dir := os.Getenv("MILA_SEGMENTED_EVIDENCE")
	if dir == "" {
		dir = t.TempDir()
	}
	for _, dark := range []bool{false, true} {
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			s.Dark = dark
			d := &s.Segmented.Forms[3]
			d.Long.Set(true)
			d.BlockLast.Set(true)
			s.RestoreBrowserLocation("#components/Segmented-04")
			tt := newGalleryTester(t, s.View, float32(width), 1000)
			f, err := os.Create(filepath.Join(dir, fmt.Sprintf("long-block-%d-%t.png", width, dark)))
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(f, tt.Image())
			closeErr := f.Close()
			if err != nil {
				t.Fatal(err)
			}
			if closeErr != nil {
				t.Fatal(closeErr)
			}
			tt.Close()
			s.Close()
		}
	}
	for _, dark := range []bool{false, true} {
		s := New()
		s.ComponentsOnly = true
		s.Dark = dark
		s.RestoreBrowserLocation("#components/module/segmented")
		tt := newGalleryTester(t, s.View, 1440, 2400)
		f, err := os.Create(filepath.Join(dir, fmt.Sprintf("module-%t.png", dark)))
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(f, tt.Image())
		closeErr := f.Close()
		if err != nil {
			t.Fatal(err)
		}
		if closeErr != nil {
			t.Fatal(closeErr)
		}
		tt.Close()
		s.Close()
	}
}

func TestSegmentedMenuUpdatesSelectionAndRejectsDisabledInput(t *testing.T) {
	d := newSegmentedDemo(7)
	var source *ui.Memo[string]
	tt := newGalleryTester(t, func() {
		renderSegmented(7, &d)
		source = ui.NewMemo(func() string { return segmentedCode(7, &d, "zh-Hans") })
	}, 580, 360)
	trigger := segmentedCopy("zh-Hans", "MenuTrigger")
	shell := segmentedMenuLabel("shell", "zh-Hans")
	before := source.Peek()
	mustClick(t, tt, trigger)
	if !d.MenuOpen.Peek() || d.Selected.Peek() != "chat" {
		t.Fatal("menu trigger changed the selected segment")
	}
	mustClick(t, tt, shell)
	radio, ok := tt.AccessByRole(ui.RoleRadio, shell)
	if !ok || !radio.Checked || d.MenuOpen.Peek() || d.Selected.Peek() != "terminal" || d.MenuKind.Peek() != "shell" || source.Peek() == before {
		t.Fatalf("menu failed to update the label, selection and code: %+v", radio)
	}
	d.Reversed.Set(true)
	tt.Frame()
	mustClick(t, tt, segmentedCopy("zh-Hans", "MenuChat"))
	target, ok := tt.AccessByRole(ui.RoleRadio, shell)
	if !ok || target.Disabled {
		t.Fatal("reversed terminal unavailable")
	}
	p := target.Bounds.Center()
	tt.Press(p, 0)
	d.BlockLast.Set(true)
	tt.Release(p)
	target, ok = tt.AccessByRole(ui.RoleRadio, shell)
	if !ok || !target.Disabled || target.Checked || d.Selected.Peek() != "chat" || d.MenuOpen.Peek() {
		t.Fatalf("disabled terminal accepted a pending edit: %+v", target)
	}
}

func TestSegmentedMenuClosesOnBrowserHistory(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	const route = "#components/Segmented-08"
	s.RestoreBrowserLocation(route)
	tt := newGalleryTester(t, s.View, 1280, 940)
	trigger := segmentedCopy("zh-Hans", "MenuTrigger")
	shell := segmentedMenuLabel("shell", "zh-Hans")
	d := &s.Segmented.Forms[7]
	mustClick(t, tt, trigger)
	mustClick(t, tt, shell)
	mustClick(t, tt, trigger)
	if _, ok := tt.AccessByRole(ui.RoleMenuItemRadio, shell); !ok || !d.MenuOpen.Peek() || d.MenuKind.Peek() != "shell" || d.Selected.Peek() != "terminal" {
		t.Fatal("menu did not reopen with the selected choice")
	}
	s.RestoreBrowserHistory("#components/checkbox")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleMenuItemRadio, shell); ok || d.MenuOpen.Peek() || !tt.HasText(galleryText("zh-Hans", "checkUsage")) {
		t.Fatal("menu remained over the next route")
	}
	s.RestoreBrowserHistory(route)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleMenuItemRadio, shell); ok || d.MenuOpen.Peek() {
		t.Fatal("history reopened the previous menu")
	}
	if choice, ok := tt.AccessByRole(ui.RoleRadio, shell); !ok || !choice.Checked || d.Selected.Peek() != "terminal" || d.MenuKind.Peek() != "shell" {
		t.Fatalf("history discarded the selected segment or choice: %+v", choice)
	}
	mustClick(t, tt, trigger)
	if item, ok := tt.AccessByRole(ui.RoleMenuItemRadio, shell); !ok || !item.Checked {
		t.Fatalf("menu did not retain its choice: %+v", item)
	}
}
