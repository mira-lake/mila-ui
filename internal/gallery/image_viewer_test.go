package gallery

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestImageViewerCatalogIdentitiesAndRoutes(t *testing.T) {
	codes := []string{"ImageViewer-01", "ImageViewer-02"}
	names := []string{
		"Standard Image Zoom",
		"Long Capture and Aspect Bounds",
	}
	for i, code := range codes {
		entry, ok := LookupCatalogCode(code)
		if !ok || entry.ID != imageViewerIDs[i] || entry.Index != imageViewerBasePage+i || entry.EnglishName != names[i] || entry.NavigationModule != "图片查看器" {
			t.Fatalf("unexpected catalog registration for %s: ok=%v entry=%+v", code, ok, entry)
		}
		s := New()
		for _, route := range []string{"#components/" + code, "#components/" + imageViewerIDs[i]} {
			s.RestoreBrowserLocation(route)
			if s.Page != imageViewerBasePage+i || s.Mode != "" {
				t.Fatalf("route %s resolved to page=%d mode=%q", route, s.Page, s.Mode)
			}
		}
		s.Close()
	}

	s := New()
	defer s.Close()
	s.RestoreBrowserLocation("#components/module/image-viewer")
	if s.Mode != "module" {
		t.Fatalf("expected module mode for #components/module/image-viewer, got %q", s.Mode)
	}
}

func TestImageViewerGalleryFormsBilingualAndIdleLifecycle(t *testing.T) {
	for _, locale := range []string{"zh-Hans", "en"} {
		for index := range 2 {
			s := New()
			s.locale = locale
			s.Page = imageViewerBasePage + index
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))

			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(s.Appearance.Theme)
				ui.Column(c).Fill().Background(c.Theme().Background).Children(func() {
					s.componentBody(c, 840, 24, false)
				})
			}, 920, 720)
			tt.SetLocale(locale)
			tt.Advance(time.Second)

			if tt.FramePending() {
				t.Fatalf("locale=%s index=%d requested idle frames at rest", locale, index)
			}

			if index == 0 {
				title := imageViewerCopy(locale, "StdTitle")
				thumbLabel := "放大查看：" + title
				if locale == "en" {
					thumbLabel = "Inspect image: " + title
				}
				if err := tt.Click(thumbLabel); err != nil {
					t.Fatalf("locale=%s click thumbnail: %v", locale, err)
				}
				tt.Advance(time.Second)
				if !s.ImageViewers.Forms[0].Viewer.IsOpen() {
					t.Fatalf("locale=%s viewer did not open", locale)
				}
				if tt.FramePending() {
					t.Fatalf("locale=%s open viewer kept requesting frames after settling", locale)
				}
				if err := tt.Click(imageViewerCopy(locale, "PinAction")); err != nil {
					t.Fatalf("locale=%s click toolbar action: %v", locale, err)
				}
				if s.ImageViewers.Forms[0].ActionCount != 1 {
					t.Fatalf("locale=%s action count=%d, want 1", locale, s.ImageViewers.Forms[0].ActionCount)
				}
				tt.Key(0, ui.KeyEscape)
				tt.Advance(time.Second)
				if s.ImageViewers.Forms[0].Viewer.IsOpen() || tt.FramePending() {
					t.Fatalf("locale=%s Escape did not cleanly close and settle viewer", locale)
				}
			}

			if index == 1 {
				codeTall := imageViewerSource(1, locale, imageViewerCodeKey{Specimen: "tall", ShowCaption: true})
				codeWide := imageViewerSource(1, locale, imageViewerCodeKey{Specimen: "wide", ShowCaption: false, Reduced: true})
				if !strings.Contains(codeTall, "920 × 2640") || !strings.Contains(codeWide, "2400 × 860") || !strings.Contains(codeWide, "ReduceMotion: true") {
					t.Fatalf("locale=%s bounds snippet did not track settings:\n%s\n---\n%s", locale, codeTall, codeWide)
				}
			}

			s.Close()
		}
	}
}

func TestImageViewerHistoryNavigationClosesModal(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	route := "#components/" + imageViewerIDs[0]
	s.RestoreBrowserLocation(route)
	tt := ui.NewTesterWith(s.View, 1280, 900, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	tt.SetLocale("en")
	label := "Inspect image: " + imageViewerCopy("en", "StdTitle")
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	viewer := &s.ImageViewers.Forms[0].Viewer
	if !viewer.IsOpen() {
		t.Fatal("image viewer did not open on its detail route")
	}
	s.RestoreBrowserLocation("#components?q=image")
	tt.Frame()
	tt.Advance(time.Second)
	if viewer.IsOpen() {
		t.Error("history navigation left the detail viewer open")
	}
	if _, ok := tt.Access("Close image viewer"); ok {
		t.Error("detail dialog still overlays the catalog")
	}
	s.RestoreBrowserLocation(route)
	tt.Frame()
	tt.Advance(time.Second)
	if viewer.IsOpen() || tt.FramePending() {
		t.Fatalf("detail remounted with open=%v pending=%v", viewer.IsOpen(), tt.FramePending())
	}
	if err := tt.Click(label); err != nil || !viewer.IsOpen() {
		t.Fatalf("could not reopen the image after returning to its route: %v", err)
	}
}

// Update after the viewer is built, either in the release frame before
// OnClick runs or while the button is still held across a toolbar rebuild.
func releaseGalleryViewerAction(t *testing.T, label string, redraw bool, view func(*ui.Context), update func()) *ui.Tester {
	t.Helper()
	var afterBuild func()
	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		view(c)
		if afterBuild != nil {
			afterBuild()
			afterBuild = nil
		}
	}, 960, 1200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Advance(time.Second)
	control, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok || control.Disabled || control.Bounds.W <= 0 || control.Bounds.H <= 0 {
		t.Fatalf("expected enabled button %q, got %+v", label, control)
	}
	r := control.Bounds
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(x, y)
	afterBuild = update
	if redraw {
		tt.Frame() // Apply the host update.
		tt.Frame() // Build the updated toolbar before release.
	}
	tt.Release(x, y)
	tt.Frame()
	return tt
}

func TestImageViewerPinDuringHostUpdate(t *testing.T) {
	for _, change := range []string{"apply", "replace", "reopen", "close"} {
		for _, timing := range []string{"at-release", "after-two-frames"} {
			t.Run(change+"/"+timing, func(t *testing.T) {
				var d imageViewerDemo
				t.Cleanup(d.Viewer.Close)
				item, _, _ := d.specimenItem(0, "en", "standard")
				req := d.Viewer.Open(item)
				label := imageViewerCopy("en", "PinAction")
				tt := releaseGalleryViewerAction(t, label, timing == "after-two-frames", func(c *ui.Context) {
					renderImageViewerStage(c, 0, &d, nil, "standard")
				}, func() {
					switch change {
					case "apply":
						item.Image = sharedImageViewerAssets().wide
						if !d.Viewer.Apply(req, item) {
							t.Fatal("current request rejected the updated image")
						}
					case "replace":
						other, _, _ := d.specimenItem(1, "en", "standard")
						d.Viewer.Open(other)
					case "reopen":
						d.Viewer.Open(item)
					case "close":
						d.Viewer.Close()
					}
				})
				want := 0
				if change == "apply" {
					want = 1
				}
				if d.ActionCount != want {
					t.Fatalf("pins after release = %d, want %d", d.ActionCount, want)
				}
				if change == "close" {
					mustClick(t, tt, "Inspect image: "+item.Title)
				}
				mustClick(t, tt, label)
				if d.ActionCount != want+1 {
					t.Fatalf("pins after fresh click = %d, want %d", d.ActionCount, want+1)
				}
			})
		}
	}
}

func TestImageViewerCopiedSnippetsCompileAndRun(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	replacements := map[string]string{}
	for _, locale := range []string{"en", "zh-Hans"} {
		for index := range 2 {
			num := len(replacements)
			snippet := imageViewerSource(index, locale, imageViewerCodeKey{
				Locale:      locale,
				Specimen:    "wide",
				ShowCaption: true,
				Reduced:     true,
			})
			var buttonImport string
			if index == 0 {
				buttonImport = "\t\"github.com/mira-lake/mila-ui/ui/button\"\n"
			}
			src := fmt.Sprintf(`package imageviewer_test

import (
	"image"
	"testing"

	"github.com/egoist/mygo/ui"
%s	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCopiedImageViewerSnippet%d(t *testing.T) {
	var viewerState imageviewer.State
	var app *theme.Appearance
	windowID := "win-1"
	bmp := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 320, 200)))
	schematicBitmap := bmp
	bitmap := bmp
	pinFigure := func() {}
	_ = schematicBitmap
	_ = bitmap
	_ = pinFigure

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
%s
	}, 720, 520)
	tt.Frame()
}
`, buttonImport, num, snippet)
			file := filepath.Join(dir, fmt.Sprintf("copied_imageviewer_%d_test.go", num))
			if err := os.WriteFile(file, []byte(src), 0600); err != nil {
				t.Fatal(err)
			}
			replacements[filepath.Join(root, "tests", "imageviewer", filepath.Base(file))] = file
		}
	}
	overlay, err := json.Marshal(map[string]any{"Replace": replacements})
	if err != nil {
		t.Fatal(err)
	}
	overlayPath := filepath.Join(dir, "overlay.json")
	if err := os.WriteFile(overlayPath, overlay, 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "test", "-overlay="+overlayPath, "./tests/imageviewer", "-run", "^TestCopiedImageViewerSnippet", "-count=1")
	cmd.Dir = root
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("copied imageviewer snippets failed: %v\n%s", err, output)
	}
}
