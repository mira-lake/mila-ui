package gallery

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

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
				tt := ui.NewTester(s.View, width, 1100)
				tt.Advance(200 * time.Millisecond)
				status, ok := tt.AccessByRole(ui.RoleStatus, skeletonCopy("zh-Hans", "Loading"))
				if !ok || status.Bounds.W < 150 || status.Bounds.H < 60 || status.Bounds.X < 0 || status.Bounds.X+status.Bounds.W > float32(width) {
					t.Fatalf("skeleton %d/%d lost its preview: %+v", index, width, status)
				}
				shot(t, tt, fmt.Sprintf("skeleton-%02d-dark-%t-%d", index+1, dark, width))
				if index == 7 {
					mustClick(t, tt, skeletonCopy("zh-Hans", "Loaded"))
					if !s.Skeletons.Forms[index].Loaded || s.Skeletons.Modules[index].Loaded || !tt.HasText(skeletonCopy("zh-Hans", "ContentTitle")) {
						t.Fatal("replacement changed another example or omitted content")
					}
					if _, ok := tt.AccessByRole(ui.RoleStatus, skeletonCopy("zh-Hans", "Loading")); ok {
						t.Fatal("loading status survived accepted content")
					}
					if !strings.Contains(s.Skeletons.Forms[index].source(index, "zh-Hans"), "loaded := true") {
						t.Fatal("usage did not follow replacement")
					}
				}
				s.Close()
			}
		}
	}
}

func TestSkeletonSettingsAndModuleIsolation(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Skeleton-01")
	tt := ui.NewTester(s.View, 1280, 1000)
	mustClick(t, tt, skeletonCopy("zh-Hans", "Animation2"))
	mustClick(t, tt, skeletonCopy("zh-Hans", "Reduced"))
	d := &s.Skeletons.Forms[0]
	if d.Style.Animation != skeleton.Shimmer || !d.Style.ReduceMotion || !strings.Contains(d.source(0, "en"), "Animation: skeleton.Shimmer, ReduceMotion: true") {
		t.Fatal("settings and usage disagree")
	}
	if s.Skeletons.Forms[1].Style.Animation != skeleton.Static || s.Skeletons.Modules[0].Style.ReduceMotion {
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
					d := skeletonDemo{Style: skeleton.Style{Animation: skeleton.Animation(animation), ReduceMotion: true}, Loaded: loaded}
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(theme.Theme(false))
						renderSkeleton(c, index, &d, false)
					}, 320, 500)
					tt.SetLocale(locale)
					expected := fmt.Sprintf("%x", sha256.Sum256(tt.Image().Pix))
					fmt.Fprintf(&b, "{\ntt := ui.NewTester(func(c *ui.Context) {\nc.SetTheme(theme.Theme(false))\n%s\n}, 320, 500)\ntt.SetLocale(%q)\nif got := fmt.Sprintf(\"%%x\", sha256.Sum256(tt.Image().Pix)); got != %q { t.Fatalf(\"copied skeleton %d/%d/%s/%t differs: %%s\", got) }\n}\n", d.source(index, locale), locale, expected, index, animation, locale, loaded)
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
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).Fill().Padding(24).Gap(24).Children(func() {
					ui.Text(c, "Skeleton").FontSize(28).FontWeight(600)
					for row := range 2 {
						ui.Row(c).FillWidth().Gap(28).AlignItems(ui.Start).Children(func() {
							for col := range 2 {
								index := page*4 + row*2 + col
								c.Key(index)
								ui.Column(c).Width(0).Grow(1).MinWidth(0).Gap(16).Children(func() {
									ui.Text(c, fmt.Sprintf("%02d  %s", index+1, skeletonCatalogCopy("zh-Hans", index, "name"))).FontSize(16).FontWeight(600)
									renderSkeleton(c, index, &skeletonDemo{Style: skeleton.Style{Animation: skeleton.Static}}, false)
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
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			ui.Column(c).Width(260).Children(func() { s.browserPreview(c, skeletonCatalogEntry(index)) })
		}, 280, 180)
		status, ok := tt.AccessByRole(ui.RoleStatus, skeletonCopy("zh-Hans", "Loading"))
		if !ok || status.Bounds.H > 152 || status.Bounds.W != 260 {
			t.Fatalf("directory excerpt %d exceeds its slot: %+v", index, status.Bounds)
		}
		before := builds
		tt.Advance(time.Second)
		if builds != before || tt.FramePending() {
			t.Fatal("directory excerpt kept animating")
		}
		s.Close()
	}
}

func TestSkeletonGalleryAnimationOnlyPaintsAndHiddenStops(t *testing.T) {
	for _, route := range []string{"#components/Skeleton-03", "#components/module/skeleton"} {
		t.Run(route, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation(route)
			builds := 0
			tt := ui.NewTester(func(c *ui.Context) { builds++; s.View(c) }, 1280, 900)
			assertMoving := func() {
				t.Helper()
				before, pixels := builds, bytes.Clone(tt.Image().Pix)
				changed := false
				for range 5 {
					tt.Advance(100 * time.Millisecond)
					changed = changed || !bytes.Equal(pixels, tt.Image().Pix)
				}
				if !changed || builds != before {
					t.Fatal("active gallery did not animate only its paint")
				}
			}
			assertMoving()
			s.browserNavigate(-1, "~")
			tt.Frame()
			tt.Advance(time.Second)
			before := builds
			tt.Advance(time.Second)
			if builds != before || tt.FramePending() {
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
