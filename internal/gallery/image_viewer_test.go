package gallery

import (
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

			detail := s.imageViewerSections(index)
			want := compiledExample(imageViewerCodes[index])
			if detail.BuildCode != nil || detail.resolveCode() != want {
				t.Fatalf("locale=%s %s expected static compiled example, dynamic=%v", locale, imageViewerCodes[index], detail.BuildCode != nil)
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
				t.Cleanup(d.Viewer.Dismiss)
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
						d.Viewer.Dismiss()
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

func TestImageViewerCompiledExamplesStayStaticAcrossSettings(t *testing.T) {
	s := New()
	defer s.Close()
	for index, code := range imageViewerCodes {
		want := compiledExample(code)
		d := &s.ImageViewers.Forms[index]
		d.ensureSeeded()
		d.Specimen.Set("wide")
		d.ShowCaption.Set(false)
		d.Reduced.Set(true)
		for _, locale := range []string{"en", "zh-Hans"} {
			s.locale = locale
			detail := s.imageViewerSections(index)
			if detail.BuildCode != nil || detail.resolveCode() != want {
				t.Fatalf("%s (%s) expected static compiled example, dynamic=%v", code, locale, detail.BuildCode != nil)
			}
			if !strings.Contains(want, "imageviewer.Thumbnail(") || !strings.Contains(want, "imageviewer.Viewer(") {
				t.Fatalf("%s missing Thumbnail/Viewer calls:\n%s", code, want)
			}
		}
	}
}

func TestImageViewerLiveSpecimenAndCaption(t *testing.T) {
	var d imageViewerDemo
	defer d.Viewer.Dismiss()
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
