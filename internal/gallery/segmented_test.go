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
				tt := ui.NewTester(s.View, width, 1000)
				if !tt.HasText(e.Code) || !tt.HasText(segmentedCopy("zh-Hans", "Usage")) {
					t.Fatalf("missing form %s", e.Code)
				}
				s.Close()
			}
		}
		d := &segmentedDemo{Selected: "week"}
		source := segmentedCode(i, d, "zh-Hans")
		d.Selected = "month"
		if source != segmentedCode(i, d, "zh-Hans") {
			t.Fatal("selection rebuilt static source")
		}
		d.Disabled = true
		d.BlockLast = true
		d.Reduced = true
		d.Long = true
		d.Reversed = true
		source = segmentedCode(i, d, "zh-Hans")
		wantLong := segmentedCopy("zh-Hans", "Long")
		if i == 7 {
			wantLong = segmentedCopy("zh-Hans", "MenuContainer")
		}
		if !strings.Contains(source, "Disabled: true, ReduceMotion: true") || !strings.Contains(source, wantLong) {
			t.Fatal("settings not represented in usage")
		}
		if i == 7 && (!strings.Contains(source, "parts.RadioItem") || !strings.Contains(source, "model.MenuOpen = false")) {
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
	tt := ui.NewTester(s.View, 1280, 1000)
	mustClick(t, tt, "月")
	if s.Segmented.Forms[0].Selected != "month" || s.Segmented.Previews[0].Selected != "week" || s.Segmented.Forms[3].Selected != "week" {
		t.Fatal("state crossed form/preview")
	}
	mustClick(t, tt, segmentedCopy("zh-Hans", "Reverse"))
	if s.Segmented.Forms[0].Selected != "month" {
		t.Fatal("reorder changed ID")
	}
}

func TestSegmentedRenderEvidence(t *testing.T) {
	dir := os.Getenv("MILA_SEGMENTED_EVIDENCE")
	if dir == "" {
		t.Skip("optional native render evidence")
	}
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			for i := range segmentedIDs {
				s := New()
				s.ComponentsOnly = true
				s.Dark = dark
				s.RestoreBrowserLocation(fmt.Sprintf("#components/Segmented-%02d", i+1))
				tt := ui.NewTester(s.View, width, 1000)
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
				s.Close()
			}
		}
	}
}

func TestSegmentedStateRenderEvidence(t *testing.T) {
	dir := os.Getenv("MILA_SEGMENTED_EVIDENCE")
	if dir == "" {
		t.Skip("optional native state samples")
	}
	for _, dark := range []bool{false, true} {
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			s.Dark = dark
			d := &s.Segmented.Forms[3]
			d.Long = true
			d.BlockLast = true
			s.RestoreBrowserLocation("#components/Segmented-04")
			tt := ui.NewTester(s.View, width, 1000)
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
			s.Close()
		}
	}
	for _, dark := range []bool{false, true} {
		s := New()
		s.ComponentsOnly = true
		s.Dark = dark
		s.RestoreBrowserLocation("#components/module/segmented")
		tt := ui.NewTester(s.View, 1440, 2400)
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
		s.Close()
	}
}
