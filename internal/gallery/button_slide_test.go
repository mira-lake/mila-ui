package gallery

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestSlideConfirmCatalogRegistrationAndBilingualDetail(t *testing.T) {
	entry, ok := LookupCatalogPage(slideConfirmPage)
	if !ok || entry.Code != "Button-19" || entry.ID != slideConfirmID || entry.NavigationGroup != "操作与导航" || entry.NavigationModule != "按钮" || entry.Topic != "button" {
		t.Fatalf("unexpected slide confirm registration: %+v ok=%v", entry, ok)
	}
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			s := New()
			s.ComponentsOnly = true
			s.Dark = dark
			s.RestoreBrowserLocation("#components/Button-19")
			tt := ui.NewTester(s.View, width, 844)
			if !tt.HasText("Button-19") || !tt.HasText(slideConfirmCopy("zh-Hans", "DangerLabel")) {
				t.Fatalf("missing zh-Hans copy at width=%d dark=%v", width, dark)
			}
			tt.SetLocale("en")
			if !tt.HasText("Slide to Confirm Button") || !tt.HasText(slideConfirmCopy("en", "DangerLabel")) {
				t.Fatalf("missing English copy at width=%d dark=%v", width, dark)
			}
			s.Close()
		}
	}
}

func TestSlideConfirmGalleryHostCycleResetAndHiddenStageParity(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Button-19")
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		s.View(c)
	}, 1280, 900)
	tt.SetLocale("en")

	info, ok := tt.AccessByRole(ui.RoleSlider, slideConfirmCopy("en", "DangerLabel"))
	if !ok {
		t.Fatal("missing primary Danger SlideConfirm in gallery")
	}
	r := info.Bounds
	tt.Press(r.X+28, r.Y+r.H/2)
	tt.Move(r.X+r.W-16, r.Y+r.H/2)
	tt.Release(r.X+r.W-16, r.Y+r.H/2)

	d := &s.SlideConfirms.Form
	if !d.Confirmed || !d.Busy || d.Count != 1 {
		t.Fatalf("gallery confirm did not enter host Busy cycle: confirmed=%v busy=%v count=%d", d.Confirmed, d.Busy, d.Count)
	}
	if s.SlideConfirms.Preview.Confirmed {
		t.Fatal("detail state leaked into directory card preview")
	}

	// Navigating away stops waking the hidden detail page; returning reconciles deadline.
	mustClick(t, tt, galleryText("en", "shellBack"))
	tt.Advance(time.Second) // settle navigation and shared press feedback
	before := builds
	tt.Advance(2 * time.Second)
	if builds != before || tt.FramePending() {
		t.Fatalf("hidden Button-19 rebuilt %d times (pending=%v)", builds-before, tt.FramePending())
	}

	s.RestoreBrowserLocation("#components/Button-19")
	tt.Frame()
	if d.Busy || !d.Confirmed {
		t.Fatalf("returning did not reconcile elapsed host Busy deadline: busy=%v confirmed=%v", d.Busy, d.Confirmed)
	}

	// Explicit Reset button rearms the control.
	mustClick(t, tt, slideConfirmCopy("en", "Reset"))
	if d.Confirmed || d.Busy {
		t.Fatal("Reset did not rearm SlideConfirm")
	}

	// Keyboard arming on Gallery's Danger control keeps keyboard Enter/Space copy
	// instead of being overwritten by the pointer-drag ArmedLabel.
	readyInfo, ok := tt.AccessByRole(ui.RoleSlider, slideConfirmCopy("en", "DangerLabel"))
	if !ok {
		t.Fatal("missing rearmed Danger SlideConfirm")
	}
	tt.ClickAt(readyInfo.Bounds.X+readyInfo.Bounds.W-20, readyInfo.Bounds.Y+readyInfo.Bounds.H/2)
	tt.Key(0, ui.KeyEnd)
	if !tt.HasText("Press Enter or Space to confirm") || tt.HasText(slideConfirmCopy("en", "DangerArmed")) {
		t.Fatal("gallery Danger SlideConfirm overwrote keyboard armed prompt with pointer ArmedLabel")
	}
	tt.Key(0, ui.KeyEscape)

	// Generated code snippet parses cleanly and updates with settings.
	d.Disabled, d.ReduceMotion, d.Large = true, true, true
	src := d.source("en")
	if !strings.Contains(src, "button.Large") || !strings.Contains(src, "Disabled:       true") {
		t.Fatalf("generated source missing settings: %s", src)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "slide.go", "package example\nfunc view(c *ui.Context) {\n"+src+"\n}", 0); err != nil {
		t.Fatalf("generated source failed to parse: %v\n%s", err, src)
	}
}
