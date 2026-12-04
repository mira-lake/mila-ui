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

func TestMorphIconGalleryFormAndIsolation(t *testing.T) {
	e, ok := LookupCatalogCode("MorphIcon-01")
	if !ok || e.Legacy || e.Index != morphIconPage || e.ID != morphIconID ||
		e.EnglishName != "Morphing Icons" || e.NavigationGroup != "视觉与动效" ||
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

	// Clicking Toggle all flips all detail tiles, isolates preview state, and visibly animates pixels.
	beforePreview := s.MorphIcons.Previews[0].Active
	mustClick(t, tt, "Toggle all")
	wantAll := [morphIconCount]bool{true, true, true, true, true, true, true, true}
	if s.MorphIcons.Forms[0].Active != wantAll {
		t.Fatalf("Toggle all state = %v, want all true", s.MorphIcons.Forms[0].Active)
	}
	if s.MorphIcons.Previews[0].Active != beforePreview {
		t.Fatal("Toggle all mutated overview preview state")
	}
	if !tt.FramePending() {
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
	if s.MorphIcons.Forms[0].Active != ([morphIconCount]bool{}) {
		t.Fatalf("second Toggle all state = %v, want all false", s.MorphIcons.Forms[0].Active)
	}
	if !tt.FramePending() {
		t.Fatal("expected reverse animation frames after mid-flight Toggle all")
	}
	tt.Advance(600 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("MorphIcon-01 kept scheduling frames after settling")
	}

	// Clicking an individual tile toggles only that icon across the entire array.
	mustClick(t, tt, "Sidebar: Left")
	wantFirst := [morphIconCount]bool{true}
	if s.MorphIcons.Forms[0].Active != wantFirst {
		t.Fatalf("individual tile click state = %v, want %v", s.MorphIcons.Forms[0].Active, wantFirst)
	}
	tt.Advance(600 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("MorphIcon-01 kept scheduling frames after individual tile settled")
	}

	// Enable Reduce motion: subsequent toggles settle immediately with zero frames
	// (buttons also inherit d.Reduced, so neither icon nor button schedules frames).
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
			defer s.Close()
			s.ComponentsOnly = true
			s.locale = tc.locale
			s.RestoreBrowserLocation("#components/MorphIcon-01")
			tt := ui.NewTester(s.View, tc.width, 1400)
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
			s.MorphIcons.Forms[0].Active[0] = true
			tt.Frame()
			if !tt.FramePending() {
				t.Fatalf("%s: expected in-flight morph before leaving detail", tc.name)
			}
			s.browserNavigate(-1, "~")
			tt.Frame()
			if tc.width >= int(browserNarrowWidth) {
				tt.Advance(time.Second)
			}
			if tt.FramePending() {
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
	if !strings.Contains(normal, "ReduceMotion: false") || !strings.Contains(normal, "button.Style{Variant: button.Primary, Size: button.Medium, ReduceMotion: false}") {
		t.Fatalf("MorphIcon-01 default snippet missing literal ReduceMotion: false:\n%s", normal)
	}
	if allocs := testing.AllocsPerRun(50, func() { _ = d.source() }); allocs != 0 {
		t.Fatalf("morphIconDemo.source allocated when unchanged: %g", allocs)
	}

	d.Reduced = true
	reduced := d.source()
	if reduced == normal || !strings.Contains(reduced, "ReduceMotion: true") || !strings.Contains(reduced, "button.Style{Variant: button.Primary, Size: button.Medium, ReduceMotion: true}") {
		t.Fatalf("MorphIcon-01 snippet did not invalidate on Reduced toggle:\n%s", reduced)
	}
}

func TestMorphIconCopiedUsage(t *testing.T) {
	normal := newMorphIconFamily().Forms[0]
	reduced := newMorphIconFamily().Forms[0]
	reduced.Size = "20"
	reduced.Reduced = true

	source := `package input_test
import (
	"testing"
	"github.com/egoist/mygo/ui"
)
func TestCopiedMorphIconUsage(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		open, playing := false, false
		label := "Play"
		tt := ui.NewTester(func(c *ui.Context) {
			tok := theme.TokensFor(c.Theme())
` + normal.source() + `
		}, 400, 200)
		tt.Frame()
	})
	t.Run("reduced", func(t *testing.T) {
		open, playing := true, true
		label := "Stop"
		tt := ui.NewTester(func(c *ui.Context) {
			tok := theme.TokensFor(c.Theme())
` + reduced.source() + `
		}, 400, 200)
		tt.Frame()
	})
}
`
	testCopiedUsage(t, source, "TestCopiedMorphIconUsage")
}
