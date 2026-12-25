package gallery

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestImageViewerDetailSpecimenPositions(t *testing.T) {
	for _, tc := range []struct {
		name, locale        string
		width, height, base float32
	}{
		{"wide", "en", 1440, 900, 0},
		{"wide-small", "zh-Hans", 1440, 900, theme.BaseSizeMin},
		{"narrow-large", "en", 900, 680, theme.BaseSizeMax},
		{"narrow-large-zh", "zh-Hans", 900, 680, theme.BaseSizeMax},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: tc.base}}))
			s.RestoreBrowserLocation("#components/ImageViewer-02")
			tt := newGalleryTester(t, s.View, tc.width, tc.height)
			tt.SetLocale(tc.locale)
			d := &s.ImageViewers.Forms[1]
			scroll := s.documentState().Scroll
			control := func(role ui.AccessRole, key string) ui.AccessInfo {
				t.Helper()
				label := imageViewerCopy(tc.locale, key)
				node, ok := tt.AccessByRole(role, label)
				if !ok || node.Offscreen || node.Bounds.Empty() {
					t.Fatalf("missing visible %q: %+v", label, node)
				}
				return node
			}
			positions := func() [6]ui.Rect {
				t.Helper()
				status, ok := tt.AccessByRole(ui.RoleStatus, "")
				if !ok || status.Offscreen {
					t.Fatalf("missing feedback: %+v", status)
				}
				return [6]ui.Rect{
					control(ui.RoleRadio, "SpecTall").Bounds, control(ui.RoleRadio, "SpecWide").Bounds,
					control(ui.RoleRadio, "SpecCompact").Bounds, control(ui.RoleCheckBox, "ShowCaption").Bounds,
					control(ui.RoleCheckBox, "Reduced").Bounds, status.Bounds,
				}
			}
			tt.Scroll(ui.Point{X: tc.width / 2, Y: tc.height / 2}, 0, scroll.MaxY())
			tt.Advance(time.Second)
			y := scroll.Y()
			if y == 0 || y != scroll.MaxY() {
				t.Fatalf("did not reach document end: %g of %g", y, scroll.MaxY())
			}
			start := positions()
			for _, index := range []int{1, 2, 0, 1} {
				tt.ClickAt(start[index].Center())
				tt.Advance(time.Second)
				key := []string{"SpecTall", "SpecWide", "SpecCompact"}[index]
				if radio := control(ui.RoleRadio, key); !radio.Checked || !radio.Focused {
					t.Fatalf("click at original bounds missed %s: %+v", key, radio)
				}
				if got := positions(); got != start || scroll.Y() != y || scroll.MaxY() != y {
					t.Fatalf("%s moved controls from %v to %v, scroll %g => %g of %g", key, start, got, y, scroll.Y(), scroll.MaxY())
				}
			}
			tt.Key(0, ui.KeyRight)
			tt.Advance(time.Second)
			if radio := control(ui.RoleRadio, "SpecCompact"); !radio.Checked || !radio.Focused || d.Specimen.Peek() != "compact" || positions() != start {
				t.Fatalf("keyboard switch lost position or focus: %+v", radio)
			}
		})
	}
}

func TestImageViewerThumbnailFitsTray(t *testing.T) {
	for i, spec := range []imageViewerSpecimen{standardImageSpecimen, boundsImageSpecimens["wide"]} {
		t.Run(imageViewerCodes[i], func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + imageViewerCodes[i])
			tt := newGalleryTester(t, s.View, 455, 1120, ui.TesterOptions{ReduceMotion: true})
			tt.SetLocale("en")
			if i == 1 {
				mustClick(t, tt, imageViewerCopy("en", "SpecWide"))
			}
			title := imageViewerCopy("en", spec.title)
			label := "Inspect image: " + title
			if err := tt.Focus(label); err != nil {
				t.Fatal(err)
			}
			var narrow, wide ui.Rect
			for _, width := range []float32{455, 560, 760, 455} {
				tt.Resize(width, 1120)
				tt.Advance(time.Second)
				button, thumb := requireControlInViewport(t, tt, ui.RoleButton, label, width, 1120)
				_, caption := requireControlInViewport(t, tt, ui.RoleText, imageViewerCopy("en", spec.caption), width, 1120)
				inner := caption.W - 2*(theme.SpaceControl+theme.BorderWidthBase)
				wantW := min(inner, float32(spec.width))
				wantH := max(132, wantW*float32(spec.height)/float32(spec.width))
				if !button.Focused || math.Abs(float64(thumb.Center().X-caption.Center().X)) > 0.5 ||
					math.Abs(float64(thumb.W-wantW)) > 0.5 || math.Abs(float64(thumb.H-wantH)) > 0.5 {
					t.Fatalf("at width %g, thumbnail %v focused=%t, want %gx%g centered above %v with focus", width, thumb, button.Focused, wantW, wantH, caption)
				}
				switch width {
				case 455:
					narrow = thumb
				case 760:
					wide = thumb
				}
			}
			viewer := &s.ImageViewers.Forms[i].Viewer
			tt.Key(0, ui.KeyEnter)
			trigger := viewer.Current().Trigger
			checkOpen := func(want ui.Rect) {
				t.Helper()
				if _, ok := tt.AccessByRole(ui.RoleDialog, title); !ok || !viewer.IsOpen() {
					t.Fatal("expected open viewer")
				}
				if viewer.Current().Trigger != trigger || !trigger.Valid() || trigger.Bounds() != want {
					t.Fatalf("expected original trigger at %v, got %v", want, trigger.Bounds())
				}
			}
			checkOpen(narrow)
			tt.Resize(760, 1120)
			tt.Advance(time.Second)
			checkOpen(wide)
			tt.Key(0, ui.KeyEscape)
			if _, ok := tt.AccessByRole(ui.RoleDialog, title); ok || viewer.IsOpen() {
				t.Fatal("viewer remained open after Escape")
			}
			if !tt.Focused(label) || !trigger.Valid() || trigger.Bounds() != wide {
				t.Fatal("closing the viewer did not restore focus to the original thumbnail at its new position")
			}
		})
	}
}

func TestImageViewerDetailCaptionReflow(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.ConfigureTypeface(galleryfont.Family)
	s.RestoreBrowserLocation("#components/ImageViewer-02")
	tt := newGalleryTester(t, s.View, 455, 1120)
	tt.SetLocale("en")
	measure := func(locale string, width float32) (tall, wide, gap float32) {
		t.Helper()
		tt.Resize(width, 1120)
		tt.Advance(time.Second)
		group, _ := requireControlInViewport(t, tt, ui.RoleRadioGroup, imageViewerCopy(locale, "SpecLabel"), width, 1120)
		origins := make(map[string]ui.Point)
		for _, key := range []string{"Tall", "Wide", "Compact"} {
			radio, _ := requireControlInViewport(t, tt, ui.RoleRadio, imageViewerCopy(locale, "Spec"+key), width, 1120)
			origins[key] = radio.Bounds.Center()
		}
		var tallest, top float32
		for _, key := range []string{"Tall", "Wide", "Compact", "Tall"} {
			tt.ClickAt(origins[key])
			tt.Advance(time.Second)
			if radio, ok := tt.AccessByRole(ui.RoleRadio, imageViewerCopy(locale, "Spec"+key)); !ok || !radio.Checked || !radio.Focused {
				t.Fatalf("failed to select %s at %v", key, origins[key])
			}
			caption, _ := requireControlInViewport(t, tt, ui.RoleText, imageViewerCopy(locale, key+"Caption"), width, 1120)
			for _, spec := range boundsImageSpecimens {
				if _, ok := tt.AccessByRole(ui.RoleText, imageViewerCopy(locale, spec.caption)); ok != (spec.caption == key+"Caption") {
					t.Fatalf("unexpected caption visibility for %s while showing %s", spec.caption, key)
				}
			}
			if key == "Tall" && tall == 0 {
				tall, top = caption.Bounds.H, caption.Bounds.Y
			} else if key == "Wide" {
				wide = caption.Bounds.H
			}
			tallest = max(tallest, caption.Bounds.H)
			if now, ok := tt.AccessByRole(ui.RoleRadioGroup, group.Name); !ok || now.Bounds != group.Bounds || caption.Bounds.Y != top {
				t.Fatalf("at width %g, %s caption %v moved selector from %v to %v", width, key, caption.Bounds, group.Bounds, now.Bounds)
			}
			if mediaFramePending(tt) {
				t.Fatalf("viewer kept scheduling frames after selecting %s", key)
			}
		}
		return tall, wide, group.Bounds.Y - top - tallest
	}
	tall, wide, gap := measure("en", 455)
	if wide <= tall {
		t.Fatalf("expected the wide caption to wrap at 455: tall=%g wide=%g", tall, wide)
	}
	// Widen within the same stage padding so only caption wrapping changes the gap.
	if a, b, space := measure("en", 560); a != tall || b != tall || space != gap {
		t.Fatalf("caption space did not shrink after widening: heights %g, %g gap %g, want %g, %g gap %g", a, b, space, tall, tall, gap)
	}
	if a, b, space := measure("en", 455); a != tall || b != wide || space != gap {
		t.Fatalf("caption space did not grow after narrowing: heights %g, %g gap %g", a, b, space)
	}
	tt.SetLocale("zh-Hans")
	zhTall, zhWide, _ := measure("zh-Hans", 455)
	s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: theme.BaseSizeMax}}))
	if a, b, _ := measure("zh-Hans", 455); a <= zhTall || b <= zhWide {
		t.Fatalf("larger type did not reflow the captions: heights %g, %g were %g, %g", a, b, zhTall, zhWide)
	}
}

func requireImageTitleScrolledAway(t *testing.T, tt *ui.Tester, title string, y float32) {
	t.Helper()
	if heading, ok := tt.AccessByRole(ui.RoleText, title); y <= 0 || !ok || !heading.Offscreen {
		t.Fatalf("expected the image title above the viewport at scroll %g: %+v", y, heading)
	}
}

func TestImageViewerScrolledStandardThumbnail(t *testing.T) {
	for _, tc := range []struct{ name, route string }{
		{"detail", "#components/ImageViewer-01"},
		{"module", "#components/module/image-viewer"},
		{"catalog", "#components?q=image"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation(tc.route)
			tt := newGalleryTester(t, s.View, 1440, 900)
			tt.SetLocale("en")
			tt.Advance(time.Second)
			title := imageViewerCopy("en", "StdTitle")
			label := "Inspect image: " + title
			d := &s.ImageViewers.Forms[0]
			scroll := s.Browser.CatalogScroll
			delta := float32(210)
			if tc.name != "catalog" {
				scroll = s.activeContentsState().Scroll
				delta = 250
				if tc.name == "module" {
					d = &s.ImageViewers.Modules[0]
				}
			} else {
				d = &s.ImageViewers.Previews[0]
			}
			at := ui.Point{X: 744, Y: 268}
			tt.Scroll(at, 0, delta)
			tt.Advance(time.Second)
			thumb, ok := tt.AccessByRole(ui.RoleButton, label)
			full, found := tt.Find(label)
			if !ok || !found || thumb.Offscreen || thumb.Bounds.Empty() {
				t.Fatalf("missing visible thumbnail %q", label)
			}
			if tc.name == "catalog" {
				// The preview starts with its thumbnail. Leave only the lower part in view.
				if scroll.Y() <= 0 || thumb.Bounds.Y <= full.Y || thumb.Bounds.H >= full.H {
					t.Fatalf("expected a clipped preview at %g: full=%v visible=%v", scroll.Y(), full, thumb.Bounds)
				}
			} else {
				requireImageTitleScrolledAway(t, tt, title, scroll.Y())
				requireControlInViewport(t, tt, ui.RoleButton, label, 1440, 900)
			}
			tt.ClickAt(thumb.Bounds.Center())
			if dialog, ok := tt.AccessByRole(ui.RoleDialog, title); !ok || dialog.Offscreen || !d.Viewer.IsOpen() {
				t.Fatalf("no dialog after clicking %v at scroll %g", thumb.Bounds, scroll.Y())
			}
			tt.Advance(time.Second)
			if got := d.Viewer.Current().Trigger.Bounds(); got != full {
				t.Fatalf("flight origin = %v, want thumbnail %v", got, full)
			}
			pin := imageViewerCopy("en", "PinAction")
			if tc.name == "catalog" {
				if _, ok := tt.AccessNamed(pin); ok {
					t.Fatal("catalog preview exposed a pin action")
				}
			} else {
				mustClick(t, tt, pin)
				if d.ActionCount.Peek() != 1 {
					t.Fatal("pin did not count once")
				}
			}
			tt.Key(0, ui.KeyEscape)
			tt.Advance(time.Second)
			if _, ok := tt.AccessByRole(ui.RoleDialog, title); ok || d.Viewer.IsOpen() || !tt.Focused(label) {
				t.Fatal("Escape did not dismiss the dialog and focus its trigger")
			}
			if tc.name == "detail" {
				if _, ok := tt.AccessByRole(ui.RoleStatus, "Last inspected: "+title+" · Opened 1× · Pinned 1×"); !ok {
					t.Fatal("missing pin count in detail feedback")
				}
			}
			tt.Scroll(at, 0, -scroll.Y())
			tt.Advance(time.Second)
			if _, ok := tt.AccessByRole(ui.RoleDialog, title); ok || d.Viewer.IsOpen() || scroll.Y() != 0 {
				t.Fatalf("unexpected dialog or scroll position on return to top: %g", scroll.Y())
			}
		})
	}
}

func TestImageViewerAnchorIgnoresInput(t *testing.T) {
	var d imageViewerDemo
	d.ensureSeeded()
	var wheel, secondary, clicks int
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Size(style.Fill)).Children(func() {
			// Keep the target a sibling so events bubbling up the anchor cannot reach it.
			ui.Row().Style(style.Size(style.Fill)).
				OnScroll(func(ui.ScrollEvent) bool { wheel++; return true }).
				OnPointer(func(e ui.PointerEvent) {
					if e.Kind == ui.PointerPress && e.Button == 1 {
						secondary++
					}
				}).
				OnClick(func() { clicks++ })
			d.mountViewer(nil)
		})
	}, 300, 200)
	at := ui.Point{X: 0.5, Y: 100}
	tt.Scroll(at, 0, 24)
	tt.PressButton(at, 1, 1)
	tt.ReleaseButton(at, 1)
	tt.ClickAt(at)
	if wheel != 1 || secondary != 1 || clicks != 1 {
		t.Fatalf("input beneath the viewer anchor: wheel=%d secondary=%d clicks=%d", wheel, secondary, clicks)
	}
}

func TestImageViewerDetailScrolledTrigger(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ImageViewer-02")
	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.SetLocale("en")
	d := &s.ImageViewers.Forms[1]
	tt.Scroll(ui.Point{X: 970, Y: 610}, 0, 250)
	tt.Advance(time.Second)

	checkOpen := func(label string, trigger ui.Rect, caption bool) {
		t.Helper()
		item := d.Viewer.Current()
		if dialog, ok := tt.AccessByRole(ui.RoleDialog, item.Title); !ok || dialog.Offscreen || !d.Viewer.IsOpen() {
			t.Fatalf("missing dialog for visible thumbnail %q", label)
		}
		tt.Advance(time.Second)
		if got := item.Trigger.Bounds(); got != trigger {
			t.Fatalf("flight origin = %v, want thumbnail %v", got, trigger)
		}
		if _, ok := tt.AccessByRole(ui.RoleText, item.Caption); ok != caption {
			t.Fatalf("modal caption visible = %t, want %t", ok, caption)
		}
		if _, ok := tt.AccessNamed(imageViewerCopy("en", "PinAction")); ok {
			t.Fatal("bounds demo exposed a pin action")
		}
		tt.Key(0, ui.KeyEscape)
		tt.Advance(time.Second)
		if _, ok := tt.AccessByRole(ui.RoleDialog, item.Title); ok || d.Viewer.IsOpen() || !tt.Focused(label) || !tt.HasExactText(item.Caption) {
			t.Fatalf("lost focus or article caption after dismissing %q", label)
		}
	}
	title := imageViewerCopy("en", "TallTitle")
	requireImageTitleScrolledAway(t, tt, title, s.documentState().Scroll.Y())
	label := "Inspect image: " + title
	tall, _ := requireControlInViewport(t, tt, ui.RoleButton, label, 1440, 900)
	tt.ClickAt(tall.Bounds.Center())
	checkOpen(label, tall.Bounds, true)
	mustClick(t, tt, imageViewerCopy("en", "SpecCompact"))
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleStatus, "Last inspected: "+title+" · Opened 1×"); !ok {
		t.Fatal("selection changed the last inspected image or added a pin count")
	}
	label = "Inspect image: " + imageViewerCopy("en", "CompactTitle")
	compact, _, _, _, _, _ := assertCompactPreviewPixels(t, tt, s.Appearance.Options.Mode, label)
	if compact.Center() != tall.Bounds.Center() {
		t.Fatalf("compact trigger %+v not centered within tall slot %+v", compact, tall.Bounds)
	}
	tt.ClickAt(ui.Point{X: tall.Bounds.Center().X, Y: tall.Bounds.Y + 10})
	if d.OpenCount.Peek() != 1 || d.Viewer.IsOpen() {
		t.Fatal("reserved space opened the viewer")
	}
	mustClick(t, tt, imageViewerCopy("en", "ShowCaption"))
	mustClick(t, tt, imageViewerCopy("en", "Reduced"))
	tt.ClickAt(compact.Center())
	checkOpen(label, compact, false)
	tt.Key(0, ui.KeyEnter)
	checkOpen(label, compact, false)
	tt.SetLocale("zh-Hans")
	target := imageViewerCopy("zh-Hans", "CompactTitle")
	if _, ok := tt.AccessByRole(ui.RoleStatus, "最近查看："+target+" · 已展开 3 次"); !ok {
		t.Fatal("missing localized history after changing language")
	}
}
