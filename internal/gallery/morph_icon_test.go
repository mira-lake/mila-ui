package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestMorphIconGalleryFormAndIsolation(t *testing.T) {
	e, ok := LookupCatalogCode("MorphIcon-01")
	if !ok || e.Legacy || e.Index != morphIconPage || e.ID != morphIconID ||
		e.EnglishName != "Morphing Icons" || e.NavigationGroup != "基础控件" ||
		e.NavigationModule != "双态变形图标" || e.Topic != "morph-icon" || e.sections == nil {
		t.Fatalf("unexpected MorphIcon-01 catalog metadata: %+v ok=%v", e, ok)
	}

	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.locale = "en"
	s.RestoreBrowserLocation("#components/MorphIcon-01")
	tt := ui.NewTester(s.View, 1280, 1400)
	tt.SetLocale("en")
	tt.Advance(time.Second)

	// Once initial gallery layout settles, MorphIcon-01 schedules zero idle frames at rest.
	if tt.FramePending() {
		t.Fatal("MorphIcon-01 scheduled idle frames at rest")
	}

	// Clicking Toggle all flips all 8 detail tiles and isolates preview state.
	beforePreview := s.MorphIcons.Previews[0].Active
	mustClick(t, tt, "Toggle all")
	for i, on := range s.MorphIcons.Forms[0].Active {
		if !on {
			t.Fatalf("Toggle all left variant %d inactive", i)
		}
	}
	if s.MorphIcons.Previews[0].Active != beforePreview {
		t.Fatal("Toggle all mutated overview preview state")
	}
	if !tt.FramePending() {
		t.Fatal("expected morph animation frames after Toggle all")
	}

	// Reverse mid-flight and settle cleanly to 0 idle frames.
	tt.Advance(150 * time.Millisecond)
	mustClick(t, tt, "Toggle all")
	if !tt.FramePending() {
		t.Fatal("expected reverse animation frames after mid-flight Toggle all")
	}
	tt.Advance(400 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("MorphIcon-01 kept scheduling frames after settling")
	}

	// Clicking individual tile toggles only that icon.
	mustClick(t, tt, "Sidebar: Left")
	if !s.MorphIcons.Forms[0].Active[0] || s.MorphIcons.Forms[0].Active[1] {
		t.Fatalf("individual tile click state = %v, want only index 0 active", s.MorphIcons.Forms[0].Active)
	}
	tt.Advance(400 * time.Millisecond)

	// Enable Reduce motion: subsequent toggles settle with zero frames.
	mustClick(t, tt, "Reduce motion")
	if !s.MorphIcons.Forms[0].Reduced {
		t.Fatal("Reduce motion checkbox did not update form state")
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("MorphIcon-01 kept scheduling frames after enabling Reduce motion")
	}
	mustClick(t, tt, "Toggle all")
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("MorphIcon-01 scheduled animation frames while Reduce motion was active")
	}

	src := s.MorphIcons.Forms[0].source()
	for _, want := range []string{"icons.Morph", "icons.MorphMenu", "icons.MorphPlay", "button.StyleButton"} {
		if !strings.Contains(src, want) {
			t.Fatalf("generated snippet missing %q:\n%s", want, src)
		}
	}
}

func TestMorphIconGalleryNarrowAndBilingual(t *testing.T) {
	for _, tc := range []struct {
		name   string
		locale string
		width  int
	}{
		{"zh-narrow", "zh-Hans", 390},
		{"en-wide", "en", 1280},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.locale = tc.locale
			s.RestoreBrowserLocation("#components/MorphIcon-01")
			tt := ui.NewTester(s.View, tc.width, 1400)
			tt.SetLocale(tc.locale)
			for _, title := range []string{"Sidebar", "List", "Grid", "Compact", "Menu", "Search", "Play", "Check"} {
				if !tt.HasText(title) {
					t.Fatalf("%s: missing morph variant tile %q", tc.name, title)
				}
			}
			// Navigating away hides detail and keeps zero pending frames.
			s.browserNavigate(-1, "~")
			tt.Frame()
			tt.Advance(time.Second)
			if tt.FramePending() {
				t.Fatalf("%s: hidden MorphIcon-01 detail kept scheduling frames on overview", tc.name)
			}
		})
	}
}
