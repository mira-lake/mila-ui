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

	"github.com/egoist/mygo/style"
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

			tt := newGalleryTester(t, func() {
				c := ui.Current()
				c.SetTheme(s.Appearance.Theme)
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Background)).Children(func() {
					s.componentBody(840, 24, false)
				})
			}, 920, 720)
			tt.SetLocale(locale)
			tt.Advance(time.Second)

			if mediaFramePending(tt) {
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
				if mediaFramePending(tt) {
					t.Fatalf("locale=%s open viewer kept requesting frames after settling", locale)
				}
				if err := tt.Click(imageViewerCopy(locale, "PinAction")); err != nil {
					t.Fatalf("locale=%s click toolbar action: %v", locale, err)
				}
				if s.ImageViewers.Forms[0].ActionCount.Peek() != 1 {
					t.Fatalf("locale=%s action count=%d, want 1", locale, s.ImageViewers.Forms[0].ActionCount.Peek())
				}
				tt.Key(0, ui.KeyEscape)
				tt.Advance(time.Second)
				if s.ImageViewers.Forms[0].Viewer.IsOpen() || mediaFramePending(tt) {
					t.Fatalf("locale=%s Escape did not cleanly close and settle viewer", locale)
				}
			}

			if index == 1 {
				codeTall := imageViewerSource(1, locale, imageViewerCodeKey{Specimen: "tall", ShowCaption: true})
				codeWide := imageViewerSource(1, locale, imageViewerCodeKey{Specimen: "wide", ShowCaption: false, Reduced: true})
				if !strings.Contains(codeTall, "920 × 2640") || !strings.Contains(codeWide, "2400 × 860") || !strings.Contains(codeWide, "theme.WithReducedMotion(ui.NewSignal(true), func() {") {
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
	tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{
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
	if _, ok := tt.AccessNamed("Close image viewer"); ok {
		t.Error("detail dialog still overlays the catalog")
	}
	s.RestoreBrowserLocation(route)
	tt.Frame()
	tt.Advance(time.Second)
	if viewer.IsOpen() || mediaFramePending(tt) {
		t.Fatalf("detail remounted with open=%v pending=%v", viewer.IsOpen(), mediaFramePending(tt))
	}
	if err := tt.Click(label); err != nil || !viewer.IsOpen() {
		t.Fatalf("could not reopen the image after returning to its route: %v", err)
	}
}

// Intercept the actual toolbar release before its button runs, or replace the
// host content two frames earlier while the pointer is still held.
func releaseGalleryViewerAction(t *testing.T, label string, redraw bool, actions func(), view func(func()), update func()) *ui.Tester {
	t.Helper()
	pending := false
	tt := newGalleryTester(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		view(func() {
			ui.Row().ObserveInput(func(ev ui.InputEvent) {
				if pending && ev.Kind == ui.InputPointerUp {
					pending = false
					update()
				}
			}).Children(actions)
		})
	}, 960, 1200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Advance(time.Second)
	control, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok || control.Disabled || control.Bounds.W <= 0 || control.Bounds.H <= 0 {
		t.Fatalf("expected enabled button %q, got %+v", label, control)
	}
	pt := control.Bounds.Center()
	tt.Press(pt, 0)
	if redraw {
		update()
		tt.Frame()
		tt.Frame()
	} else {
		pending = true
	}
	tt.Release(pt)
	tt.Frame()
	if pending {
		t.Fatal("release missed toolbar action")
	}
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
				tt := releaseGalleryViewerAction(t, label, timing == "after-two-frames", d.pinAction, func(actions func()) {
					renderImageViewerStage(0, &d, "standard", actions)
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
				if d.ActionCount.Peek() != want {
					t.Fatalf("pins after release = %d, want %d", d.ActionCount.Peek(), want)
				}
				if change == "close" {
					mustClick(t, tt, "Inspect image: "+item.Title)
				}
				mustClick(t, tt, label)
				if d.ActionCount.Peek() != want+1 {
					t.Fatalf("pins after fresh click = %d, want %d", d.ActionCount.Peek(), want+1)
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
	ui.TakeTurn(t)
	var viewerState imageviewer.State
	windowID := "win-1"
	bmp := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 320, 200)))
	schematicBitmap := bmp
	bitmap := bmp
	pinFigure := func() {}
	_ = schematicBitmap
	_ = bitmap
	_ = pinFigure

	tt := ui.NewTester(func() {
		ui.Current().SetTheme(theme.Theme(false))
%s
	}, 720, 520)
	tt.Frame()
	tt.Close()
	for _, issues := range [][]string{tt.Untracked(),tt.OwnedWrites(),tt.StoreWrites(),tt.StaticEffects()} {
		if len(issues)>0 { t.Fatal(issues) }
	}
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

func TestImageViewerLiveSpecimenAndCaption(t *testing.T) {
	var d imageViewerDemo
	defer d.Viewer.Close()
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(style.Fill)).Children(func() {
			renderImageViewerStage(1, &d, "bounds", nil)
			d.feedback()
		})
	}, 920, 720, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	if !tt.HasText(imageViewerCopy("en", "FeedbackIdle")) {
		t.Fatal("missing idle receipt")
	}
	for n, selection := range []string{"tall", "wide", "compact", "tall"} {
		previous := d.Viewer.Request()
		d.Specimen.Set(selection)
		tt.Frame()
		item, _, _ := d.specimenItem(1, "en", "bounds")
		if d.Viewer.IsOpen() || !tt.HasText(item.Metadata) || !tt.HasText(item.Title) || d.Viewer.Apply(previous, item) {
			t.Fatalf("stale selection after switching to %s", selection)
		}
		mustClick(t, tt, "Inspect image: "+item.Title)
		tt.Frame()
		if d.Viewer.Current().Origin != item.Origin {
			t.Fatalf("opened %v instead of %v", d.Viewer.Current().Origin, item.Origin)
		}
		receipt := imageViewerCopy("en", "FeedbackStats", map[string]any{"target": item.Origin.Item, "opens": n + 1, "actions": 0})
		if !tt.HasText(receipt) {
			t.Fatalf("missing viewer receipt %q", receipt)
		}
		opening := d.Viewer.Request()
		d.ShowCaption.Set(!d.ShowCaption.Peek())
		tt.Frame()
		captions := 0
		for _, text := range tt.Texts() {
			if text == item.Caption {
				captions++
			}
		}
		want := 1 // The source article keeps its caption.
		if d.ShowCaption.Peek() {
			want++
		}
		if captions != want || d.Viewer.Request() != opening || !d.Viewer.IsOpen() {
			t.Fatalf("caption setting changed viewer identity or visibility: got %d copies, want %d", captions, want)
		}
	}
}
