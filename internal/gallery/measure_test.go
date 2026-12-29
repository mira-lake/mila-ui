package gallery

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestComponentMeasures(t *testing.T) {
	if got := componentViewportWidth("Select-01", 1800, 24); got != exampleMeasure+48 {
		t.Fatalf("reading measure uncapped: %v", got)
	}
	if got := componentViewportWidth("ShellLayout-01", 1800, 24); got != 1800 {
		t.Fatalf("wide measure unexpectedly capped: %v", got)
	}
	for _, dark := range []bool{false, true} {
		for _, width := range []int{390, 900, 1280, 1440, 1920} {
			t.Run(fmt.Sprintf("dark%v-%d", dark, width), func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly, s.Dark = true, dark
				s.RestoreBrowserLocation("#components/Select-01")
				tt := newGalleryTester(t, s.View, float32(width), 900)
				trigger, ok := tt.AccessByRole(ui.RolePopUpButton, galleryText("zh-Hans", "selectLabel"))
				if !ok || trigger.Bounds.X < 0 || trigger.Bounds.W <= 0 || trigger.Bounds.X+trigger.Bounds.W > float32(width) {
					t.Fatalf("select trigger outside available width: %+v", trigger.Bounds)
				}
				if info, visible := tt.Find("本页目录"); visible && width >= 1380 && trigger.Bounds.X+trigger.Bounds.W > info.X {
					t.Fatalf("example overlaps contextual TOC: %+v vs %+v", trigger.Bounds, info)
				}
			})
		}
	}
}
