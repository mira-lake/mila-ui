package gallery

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/skeleton"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSkeletonGalleryFormsAndReplacement(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, width := range []int{390, 1280} {
			for index := range skeletonIDs {
				s := New()
				s.ComponentsOnly, s.Dark = true, dark
				s.RestoreBrowserLocation(fmt.Sprintf("#components/Skeleton-%02d", index+1))
				tt := newGalleryTester(t, s.View, float32(width), 1100)
				tt.Advance(200 * time.Millisecond)
				status, ok := tt.AccessByRole(ui.RoleStatus, skeletonCopy("zh-Hans", "Loading"))
				if !ok || status.Bounds.W < 150 || status.Bounds.H < 60 || status.Bounds.X < 0 || status.Bounds.X+status.Bounds.W > float32(width) {
					t.Fatalf("skeleton %d/%d lost its preview: %+v", index, width, status)
				}
				shot(t, tt, fmt.Sprintf("skeleton-%02d-dark-%t-%d", index+1, dark, width))
				if index == 7 {
					mustClick(t, tt, skeletonCopy("zh-Hans", "Loaded"))
					if !s.Skeletons.Forms[index].loaded.Peek() || s.Skeletons.Modules[index].loaded != nil && s.Skeletons.Modules[index].loaded.Peek() || !tt.HasText(skeletonCopy("zh-Hans", "ContentTitle")) {
						t.Fatal("replacement changed another example or omitted content")
					}
					if _, ok := tt.AccessByRole(ui.RoleStatus, skeletonCopy("zh-Hans", "Loading")); ok {
						t.Fatal("loading status survived accepted content")
					}
					if !strings.Contains(s.Skeletons.Forms[index].source(index, "zh-Hans"), "loaded := ui.NewSignal(true)") {
						t.Fatal("usage did not follow replacement")
					}
				}
				tt.Close()
				s.Close()
			}
		}
	}
}

func TestSkeletonSettingsAndModuleIsolation(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Skeleton-01")
	tt := newGalleryTester(t, s.View, 1280, 1000)
	mustClick(t, tt, skeletonCopy("zh-Hans", "Animation2"))
	mustClick(t, tt, skeletonCopy("zh-Hans", "Reduced"))
	d := &s.Skeletons.Forms[0]
	if skeleton.Animation(d.animation.Peek()) != skeleton.Shimmer || !d.reduced.Peek() || !strings.Contains(d.source(0, "en"), "Animation: skeleton.Shimmer") || !strings.Contains(d.source(0, "en"), "theme.WithReducedMotion(ui.NewSignal(true)") {
		t.Fatal("settings and usage disagree")
	}
	if s.Skeletons.Forms[1].Style.Animation != skeleton.Static || s.Skeletons.Modules[0].reduced != nil && s.Skeletons.Modules[0].reduced.Peek() {
		t.Fatal("settings escaped their example")
	}
	s.RestoreBrowserLocation("#components/module/skeleton")
	tt.Frame()
	shot(t, tt, "skeleton-module")
	if !tt.HasText("Paragraph Skeleton") {
		t.Fatal("missing skeleton module")
	}
	if _, ok := tt.AccessByRole(ui.RoleCheckBox, skeletonCopy("zh-Hans", "Reduced")); ok {
		t.Fatal("module stage acquired demo settings")
	}
	if !strings.Contains(d.source(0, "en"), "skeleton.Shimmer") {
		t.Fatal("module changed detail settings")
	}
	for _, locale := range []string{"zh-Hans", "en"} {
		tt.SetLocale(locale)
		for i := range s.Skeletons.Modules {
			if s.Skeletons.Modules[i].code.ready {
				t.Fatalf("module %d generated unused code for %s", i, locale)
			}
		}
	}
}

func TestSkeletonCopiedUsageMatchesNativeComposition(t *testing.T) {
	// Match the font registry in both processes so earlier visual tests cannot
	// alter fallback glyphs on only one side of the image comparison.
	if !withGalleryTypeface(t) {
		return
	}
	var b strings.Builder
	b.WriteString(`package input_test
import (
    "crypto/sha256"
    "fmt"
    "testing"
    "github.com/egoist/mygo/ui"
    s "github.com/egoist/mygo/style"
    "github.com/mira-lake/mila-ui/internal/galleryfont"
)
func TestCopiedSkeletons(t *testing.T) {
    if err := galleryfont.Register(); err != nil {
        t.Fatal(err)
    }
`)
	for _, locale := range []string{"zh-Hans", "en"} {
		for index := range skeletonIDs {
			for animation := range 3 {
				for _, loaded := range []bool{false, true} {
					if loaded && index != 7 {
						continue
					}
					d := skeletonDemo{Style: skeleton.Style{Animation: skeleton.Animation(animation)}, Reduced: true}
					d.init()
					d.loaded.Set(loaded)
					tt := newGalleryTester(t, func() {
						c := ui.Current()
						c.SetTheme(theme.Theme(false))
						renderSkeleton(index, &d, false)
					}, 320, 500)
					tt.SetLocale(locale)
					expected := fmt.Sprintf("%x", sha256.Sum256(tt.Image().Pix))
					tt.Close()
					fmt.Fprintf(&b, "{\ntt := ui.NewTester(func() {\nui.Current().SetTheme(theme.Theme(false))\n%s\n}, 320, 500)\ndefer tt.Close()\ntt.SetLocale(%q)\nif got := fmt.Sprintf(\"%%x\", sha256.Sum256(tt.Image().Pix)); got != %q { t.Fatalf(\"copied skeleton %d/%d/%s/%t differs: %%s\", got) }\n}\n", d.source(index, locale), locale, expected, index, animation, locale, loaded)
				}
			}
		}
	}
	b.WriteString("}\n")
	testCopiedUsage(t, b.String(), "TestCopiedSkeletons")
}

func TestSkeletonNativeSpecimens(t *testing.T) {
	if os.Getenv("MILA_EVIDENCE") == "" {
		t.Skip("explicit screenshot capture only")
	}
	for _, dark := range []bool{false, true} {
		for page := range 2 {
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				c.SetTheme(theme.Theme(dark))
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(24), style.Gap(24)).Children(func() {
					ui.Text("Skeleton").Style(style.FontSize(28), style.FontWeight(600))
					for row := range 2 {
						ui.Row().Style(style.Width(style.Fill), style.Gap(28), style.Align(style.Start)).Children(func() {
							for col := range 2 {
								index := page*4 + row*2 + col

								ui.Column().Style(style.Width(0), style.Grow(1), style.MinWidth(0), style.Gap(16)).Children(func() {
									ui.Textf("%02d  %s", index+1, skeletonCatalogCopy("zh-Hans", index, "name")).Style(style.FontSize(16), style.FontWeight(600))
									renderSkeleton(index, &skeletonDemo{Style: skeleton.Style{Animation: skeleton.Static}}, false)
								})
							}
						})
					}
				})
			}, 860, 850)
			shot(t, tt, fmt.Sprintf("skeleton-specimens-%d-dark-%t", page, dark))
		}
	}
}

func TestSkeletonDirectoryExcerptsFitAndStayStill(t *testing.T) {
	for index := range skeletonIDs {
		s := New()
		builds := 0
		tt := newGalleryTester(t, func() {
			builds++
			ui.Column().Style(style.Width(260)).Children(func() { s.browserPreview(skeletonCatalogEntry(index)) })
		}, 280, 180)
		status, ok := tt.AccessByRole(ui.RoleStatus, skeletonCopy("zh-Hans", "Loading"))
		if !ok || status.Bounds.H > 152 || status.Bounds.W != 260 {
			t.Fatalf("directory excerpt %d exceeds its slot: %+v", index, status.Bounds)
		}
		before := builds
		stats := tt.Stats()
		tt.Advance(time.Second)
		if tt.Stats().Made != stats.Made || tt.Stats().Painted != stats.Painted || builds != before || (tt.FrameRequested() || tt.Timers() != 0) {
			t.Fatal("directory excerpt kept animating")
		}
		tt.Close()
		s.Close()
	}
}

func TestSkeletonGalleryAnimationOnlyPaintsAndHiddenStops(t *testing.T) {
	for _, route := range []string{"#components/Skeleton-03", "#components/module/skeleton"} {
		t.Run(route, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation(route)
			builds := 0
			tt := newGalleryTester(t, func() { builds++; s.View() }, 1280, 900)
			assertMoving := func() {
				t.Helper()
				before, pixels := builds, bytes.Clone(tt.Image().Pix)
				stats := tt.Stats()
				changed := false
				for range 5 {
					tt.Advance(100 * time.Millisecond)
					changed = changed || !bytes.Equal(pixels, tt.Image().Pix)
				}
				if !changed || builds != before || tt.Stats().Made != stats.Made || tt.Stats().Arranged != stats.Arranged || tt.Stats().Measured != stats.Measured {
					t.Fatal("active gallery did not animate only its paint")
				}
			}
			assertMoving()
			s.browserNavigate(-1, "~")
			tt.Frame()
			tt.Advance(time.Second)
			before := builds
			tt.Advance(time.Second)
			if builds != before || (tt.FrameRequested() || tt.Timers() != 0) {
				t.Fatal("hidden skeleton kept the directory active")
			}
			s.RestoreBrowserLocation(route)
			tt.Frame()
			// Let finite sidebar disclosure and reveal animations settle before
			// asserting steady-state paint-only skeleton animation.
			tt.Advance(time.Second)
			assertMoving()
		})
	}
}

func TestMotionSkeletonReplacementAndHide(t *testing.T) {
	d := newSkeletonFamily().Forms[7]
	visible := ui.NewSignal(true)
	tt := newGalleryTester(t, func() { ui.Show(visible, func() { renderSkeleton(7, &d, false) }) }, 320, 200)
	tt.SetLocale("en")
	for _, animation := range []skeleton.Animation{skeleton.Pulse, skeleton.Shimmer} {
		d.animation.Set(uint8(animation))
		tt.Frame()
		before := bytes.Clone(tt.Image().Pix)
		stats := tt.Stats()
		tt.Advance(200 * time.Millisecond)
		if bytes.Equal(before, tt.Image().Pix) || tt.Stats().Made != stats.Made || tt.Stats().Arranged != stats.Arranged {
			t.Fatalf("skeleton %v did not animate by paint alone", animation)
		}
		d.loaded.Set(true)
		tt.Frame()
		if !tt.HasText(skeletonCopy("en", "ContentTitle")) || tt.Timers() != 0 || tt.FrameRequested() {
			t.Errorf("loaded skeleton %v did not settle: %v, %d timers", animation, tt.Texts(), tt.Timers())
		}
		d.loaded.Set(false)
		tt.Frame()
		tt.Advance(100 * time.Millisecond)
		visible.Set(false)
		tt.Frame()
		if tt.Timers() != 0 || tt.FrameRequested() {
			t.Errorf("hidden skeleton %v scheduled work: %d timers", animation, tt.Timers())
		}
		visible.Set(true)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleStatus, skeletonCopy("en", "Loading")); !ok {
			t.Fatal("loading status did not return")
		}
	}
}
