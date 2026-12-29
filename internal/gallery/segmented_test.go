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
		e := catalogEntry(fmt.Sprintf("Segmented-%02d", i+1))
		if e.key != id || e.Legacy || e.sections == nil || navigationGroup(e) == pendingGroup {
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
		s := New()
		d := &s.Segmented.Forms[i]
		want := compiledExample(segmentedCodes[i])
		detail := s.segmentedSections(i)
		if detail.BuildCode != nil || detail.resolveCode() != want {
			t.Fatalf("%s expected static compiled example, dynamic=%v", segmentedCodes[i], detail.BuildCode != nil)
		}
		d.Selected.Set("month")
		d.Disabled.Set(true)
		d.BlockLast.Set(true)
		d.Reduced.Set(true)
		d.Long.Set(true)
		d.Reversed.Set(true)
		if got := s.segmentedSections(i).resolveCode(); got != want {
			t.Fatalf("%s compiled snippet changed after settings toggle", segmentedCodes[i])
		}
		s.locale = "en"
		if got := s.segmentedSections(i).resolveCode(); got != want {
			t.Fatalf("%s compiled snippet changed under English locale", segmentedCodes[i])
		}
		if i == 7 && (!strings.Contains(want, "parts.RadioItem") || !strings.Contains(want, "model.MenuOpen.Set(false)")) {
			t.Fatalf("Segmented-08 source must include selectable menu items and close action:\n%s", want)
		}
		s.Close()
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
	mustClick(t, tt, segmentedCopy("zh-Hans", "BlockMonth"))
	month, ok := tt.AccessByRole(ui.RoleRadio, segmentedCopy("zh-Hans", "Month"))
	if !ok || !month.Disabled || !month.Checked {
		t.Fatalf("reordered month should remain selected and be disabled: %+v", month)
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
			d := &s.Segmented.ensure().Forms[3]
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
	tt := newGalleryTester(t, func() {
		renderSegmented(7, &d)
	}, 580, 360)
	trigger := segmentedCopy("zh-Hans", "MenuTrigger")
	shell := segmentedMenuLabel("shell", "zh-Hans")
	mustClick(t, tt, trigger)
	if !d.MenuOpen.Peek() || d.Selected.Peek() != "chat" {
		t.Fatal("menu trigger changed the selected segment")
	}
	full := segmentedMenuLabel("container", "zh-Hans")
	mustClick(t, tt, full)
	short := segmentedCopy("zh-Hans", "MenuContainerShort")
	if item, ok := tt.AccessByRole(ui.RoleRadio, short); !ok || !item.Checked || d.MenuOpen.Peek() || short == full {
		t.Fatalf("expected a compact container label after selection, got %+v", item)
	}
	mustClick(t, tt, trigger)
	if !tt.HasText(full) {
		t.Fatal("container lost its full name in the open menu")
	}
	mustClick(t, tt, shell)
	radio, ok := tt.AccessByRole(ui.RoleRadio, shell)
	if !ok || !radio.Checked || d.MenuOpen.Peek() || d.Selected.Peek() != "terminal" || d.MenuKind.Peek() != "shell" {
		t.Fatalf("menu failed to update the label and selection: %+v", radio)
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
	s.RestoreBrowserLocation("#components/Checkbox-01")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleMenuItemRadio, shell); ok || d.MenuOpen.Peek() || !tt.HasText(galleryText("zh-Hans", "checkUsage")) {
		t.Fatal("menu remained over the next route")
	}
	s.RestoreBrowserLocation(route)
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
