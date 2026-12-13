package gallery

import (
	"bytes"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
)

func TestMorphIconGalleryCoversAllPublicVariants(t *testing.T) {
	pub := icons.MorphVariants()
	if len(morphIconItems) != len(pub) {
		t.Fatalf("morphIconItems has %d entries, icons.MorphVariants() has %d", len(morphIconItems), len(pub))
	}
	got := make([]icons.MorphVariant, len(morphIconItems))
	for i, item := range morphIconItems {
		got[i] = item.variant
	}
	if !slices.Equal(got, pub) {
		t.Fatalf("morphIconItems variants = %v, want %v", got, pub)
	}
}

func morphStates(d *morphIconDemo) (result [morphIconCount]bool) {
	for i, on := range d.Active {
		result[i] = on.Peek()
	}
	return result
}

func TestMorphIconGalleryFormAndIsolation(t *testing.T) {
	e, ok := LookupCatalogCode("MorphIcon-01")
	if !ok || e.Legacy || e.Index != morphIconPage || e.ID != morphIconID ||
		e.EnglishName != "Morphing Icons" || e.NavigationGroup != "视觉与动效" ||
		e.NavigationModule != "双态变形图标" || e.Topic != "morph-icon" || e.sections == nil {
		t.Fatalf("unexpected MorphIcon-01 catalog metadata: %+v ok=%v", e, ok)
	}

	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.locale = "en"
	s.RestoreBrowserLocation("#components/MorphIcon-01")
	tt := newGalleryTester(t, s.View, 1280, 1400)
	tt.SetLocale("en")
	tt.Advance(time.Second)

	// Once initial gallery layout settles, MorphIcon-01 schedules zero idle frames at rest.
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("MorphIcon-01 scheduled idle frames at rest")
	}

	// Clicking Toggle all flips all detail tiles, isolates preview state, and visibly animates pixels.
	beforePreview := morphStates(&s.MorphIcons.Previews[0])
	mustClick(t, tt, "Toggle all")
	wantAll := [morphIconCount]bool{true, true, true, true, true, true, true, true}
	if morphStates(&s.MorphIcons.Forms[0]) != wantAll {
		t.Fatalf("Toggle all state = %v, want all true", morphStates(&s.MorphIcons.Forms[0]))
	}
	if morphStates(&s.MorphIcons.Previews[0]) != beforePreview {
		t.Fatal("Toggle all mutated overview preview state")
	}
	if !(tt.FrameRequested() || tt.Timers() != 0) {
		t.Fatal("expected morph animation frames after Toggle all")
	}
	frameAtStart := append([]byte(nil), tt.Image().Pix...)
	tt.Advance(150 * time.Millisecond)
	frameAtMid := append([]byte(nil), tt.Image().Pix...)
	if bytes.Equal(frameAtStart, frameAtMid) {
		t.Fatal("MorphIcon-01 did not visibly morph between 0ms and 150ms")
	}

	// Reverse mid-flight and settle cleanly to 0 idle frames (waiting past button spring too).
	mustClick(t, tt, "Toggle all")
	if morphStates(&s.MorphIcons.Forms[0]) != ([morphIconCount]bool{}) {
		t.Fatalf("second Toggle all state = %v, want all false", morphStates(&s.MorphIcons.Forms[0]))
	}
	if !(tt.FrameRequested() || tt.Timers() != 0) {
		t.Fatal("expected reverse animation frames after mid-flight Toggle all")
	}
	tt.Advance(600 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("MorphIcon-01 kept scheduling frames after settling")
	}

	// Clicking an individual tile toggles only that icon across the entire array.
	mustClick(t, tt, "Sidebar: Left")
	wantFirst := [morphIconCount]bool{true}
	if morphStates(&s.MorphIcons.Forms[0]) != wantFirst {
		t.Fatalf("individual tile click state = %v, want %v", morphStates(&s.MorphIcons.Forms[0]), wantFirst)
	}
	tt.Advance(600 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("MorphIcon-01 kept scheduling frames after individual tile settled")
	}

	// Enable Reduce motion: subsequent toggles settle immediately with zero frames
	// (buttons also inherit d.Reduced, so neither icon nor button schedules frames).
	mustClick(t, tt, "Reduce motion")
	if !s.MorphIcons.Forms[0].Reduced.Peek() {
		t.Fatal("Reduce motion checkbox did not update form state")
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("MorphIcon-01 kept scheduling frames after enabling Reduce motion")
	}
	mustClick(t, tt, "Toggle all")
	tt.Frame()
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("MorphIcon-01 scheduled animation frames while Reduce motion was active")
	}

	src := s.MorphIcons.Forms[0].source()
	for _, want := range []string{"icons.Morph", "icons.MorphMenu", "icons.MorphPlay", "button.StyleButton"} {
		if !strings.Contains(src, want) {
			t.Fatalf("generated snippet missing %q:\n%s", want, src)
		}
	}
}

func TestMorphIconGalleryNarrowBilingualAndImmediateHiddenStop(t *testing.T) {
	for _, tc := range []struct {
		name       string
		locale     string
		width      int
		toggleBtn  string
		wantLabels []string
	}{
		{
			name:       "zh-narrow",
			locale:     "zh-Hans",
			width:      390,
			toggleBtn:  "全部切换",
			wantLabels: []string{"双态几何变形图标", "全部 8 组双态几何配方", "全部切换", "左栏", "常规", "宿主按钮组合"},
		},
		{
			name:       "en-wide",
			locale:     "en",
			width:      1280,
			toggleBtn:  "Toggle all",
			wantLabels: []string{"Two-State Morphing Icons", "All 8 Two-State Recipes", "Toggle all", "Left", "Standard", "Host Button Composition"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.locale = tc.locale
			s.RestoreBrowserLocation("#components/MorphIcon-01")
			tt := newGalleryTester(t, s.View, float32(tc.width), 1400)
			tt.SetLocale(tc.locale)
			tt.Advance(time.Second)

			for _, label := range tc.wantLabels {
				if !tt.HasText(label) {
					t.Fatalf("%s: missing localized text %q", tc.name, label)
				}
			}
			for _, item := range morphIconItems {
				if !tt.HasText(item.title) {
					t.Fatalf("%s: missing morph variant tile %q", tc.name, item.title)
				}
			}

			// Trigger an in-flight morph directly via tile state (no button spring)
			// and immediately navigate away: hidden detail must stop frames right away
			// when no desktop sidebar transition is running, and settle cleanly on
			// wide layouts once the sidebar's finite disclosure/reveal finishes.
			s.MorphIcons.Forms[0].Active[0].Set(true)
			tt.Frame()
			if !(tt.FrameRequested() || tt.Timers() != 0) {
				t.Fatalf("%s: expected in-flight morph before leaving detail", tc.name)
			}
			s.browserNavigate(-1, "~")
			tt.Frame()
			if tc.width >= int(browserNarrowWidth) {
				tt.Advance(time.Second)
			}
			if tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatalf("%s: hidden MorphIcon-01 detail kept scheduling frames after leaving", tc.name)
			}
		})
	}
}

func TestMorphIconUsageSourceReducedToggleAndCache(t *testing.T) {
	d := newMorphIconFamily().Forms[0]
	normal := d.source()
	if strings.Contains(normal, "reduceMotion") {
		t.Fatalf("MorphIcon-01 snippet still references undefined reduceMotion identifier:\n%s", normal)
	}
	if !strings.Contains(normal, "ReduceMotion: false") || !strings.Contains(normal, "theme.WithReducedMotion(ui.NewSignal(false), func() {") || !strings.Contains(normal, "button.Style{Variant: button.Primary, Size: button.Medium}") {
		t.Fatalf("MorphIcon-01 default snippet missing literal reduced-motion settings:\n%s", normal)
	}
	if allocs := testing.AllocsPerRun(50, func() { _ = d.source() }); allocs != 0 {
		t.Fatalf("morphIconDemo.source allocated when unchanged: %g", allocs)
	}

	d.Reduced.Set(true)
	reduced := d.source()
	if reduced == normal || !strings.Contains(reduced, "ReduceMotion: true") || !strings.Contains(reduced, "theme.WithReducedMotion(ui.NewSignal(true), func() {") || !strings.Contains(reduced, "button.Style{Variant: button.Primary, Size: button.Medium}") {
		t.Fatalf("MorphIcon-01 snippet did not invalidate on Reduced toggle:\n%s", reduced)
	}
}

func TestMorphIconCopiedUsage(t *testing.T) {
	normal := newMorphIconFamily().Forms[0]
	reduced := newMorphIconFamily().Forms[0]
	reduced.Size.Set("20")
	reduced.Reduced.Set(true)

	source := `package input_test
import (
	"testing"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)
func TestCopiedMorphIconUsage(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		open, playing := ui.NewSignal(false), ui.NewSignal(false)
		tt := ui.NewTester(func() {
` + normal.source() + `
		}, 400, 200)
		defer tt.Close()
		tt.Frame()
	})
	t.Run("reduced", func(t *testing.T) {
		open, playing := ui.NewSignal(true), ui.NewSignal(true)
		tt := ui.NewTester(func() {
` + reduced.source() + `
		}, 400, 200)
		defer tt.Close()
		tt.Frame()
	})
}
`
	testCopiedUsage(t, source, "TestCopiedMorphIconUsage")
}

func TestMotionMorphTileBindingAndHide(t *testing.T) {
	d := newMorphIconFamily().Forms[0]
	visible := ui.NewSignal(true)
	tt := newGalleryTester(t, func() { ui.Show(visible, func() { renderMorphIcon(&d, func() float32 { return 980 }) }) }, 980, 1150)
	tt.SetLocale("en")
	before := tt.Stats().Made
	mustClick(t, tt, "Sidebar: Left")
	if !d.Active[0].Peek() || !tt.HasText(morphIconCopy("en", morphIconItems[0].onKey)) || tt.Stats().Made != before {
		t.Fatalf("tile did not update in place: %v, made=%d -> %d", tt.Texts(), before, tt.Stats().Made)
	}
	tt.Advance(70 * time.Millisecond)
	d.Size.Set("20")
	tt.Frame()
	if tt.Stats().Made != before || !galleryPending(tt) {
		t.Fatalf("size change rebuilt or stopped a morph: made=%d -> %d", before, tt.Stats().Made)
	}
	d.Active[0].Set(false)
	tt.Frame()
	if tt.Stats().Made != before || !galleryPending(tt) {
		t.Fatal("reversing the resized morph lost its transition")
	}
	visible.Set(false)
	tt.Frame()
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Errorf("hidden icon scheduled work: %d timers", tt.Timers())
	}
}

func TestMorphIconGridFollowsPreviewWidth(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/MorphIcon-01")
	tt := newGalleryTester(t, s.View, 1440, 1100)
	tt.SetLocale("en")
	for _, w := range []float32{1440, 480, 1440} {
		tt.Resize(w, 1100)
		first, ok := tt.AccessNamed("Sidebar: Left")
		third, found := tt.AccessNamed("Grid: " + morphIconCopy("en", morphIconItems[2].offKey))
		if !ok || first.Offscreen || !found || third.Offscreen || (first.Bounds.Y == third.Bounds.Y) != (w == 1440) {
			t.Fatalf("grid at %.0f: first=%+v third=%+v", w, first.Bounds, third.Bounds)
		}
	}
}
