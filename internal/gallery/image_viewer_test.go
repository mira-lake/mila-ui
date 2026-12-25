package gallery

import (
	"image"
	"image/color"
	"math"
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
		"Image Pan Bounds",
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
				want := "Last inspected: " + title + " · Opened 1× · Pinned 1×"
				if locale == "zh-Hans" {
					want = "最近查看：" + title + " · 已展开 1 次 · 工具栏标记 1 次"
				}
				if _, ok := tt.AccessByRole(ui.RoleStatus, want); !ok {
					t.Fatalf("missing pin receipt %q", want)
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
					renderImageViewerStage(0, &d, "standard", actions, false)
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
			renderImageViewerStage(1, &d, "bounds", nil, false)
			d.feedback(false)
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
		receipt := imageViewerCopy("en", "FeedbackOpens", map[string]any{"target": item.Title, "opens": n + 1})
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

func maxColorDelta(a, b color.RGBA) int {
	dr := int(a.R) - int(b.R)
	if dr < 0 {
		dr = -dr
	}
	dg := int(a.G) - int(b.G)
	if dg < 0 {
		dg = -dg
	}
	db := int(a.B) - int(b.B)
	if db < 0 {
		db = -db
	}
	return max(dr, max(dg, db))
}

func assertCompactPreviewPixels(t *testing.T, tt *ui.Tester, mode theme.AppearanceMode, label string) (ui.Rect, int, int, int, int, image.Rectangle) {
	t.Helper()
	trigger, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok {
		t.Fatalf("missing compact preview trigger %q", label)
	}
	if trigger.Bounds.H != 72 || trigger.Bounds.W < 200 {
		t.Fatalf("unexpected compact trigger bounds = %+v (want full-width hit target with 72 DIP height)", trigger.Bounds)
	}

	img := tt.Image()
	tx0 := int(math.Round(float64(trigger.Bounds.X)))
	ty0 := int(math.Round(float64(trigger.Bounds.Y)))
	tx1 := int(math.Round(float64(trigger.Bounds.X + trigger.Bounds.W)))
	ty1 := int(math.Round(float64(trigger.Bounds.Y + trigger.Bounds.H)))
	cy := ty0 + 35
	trayBG := img.RGBAAt(tx0+10, cy)

	// Measure exact horizontal painted span of the 72x72 emblem along y=cy (above the corner badge).
	leftX, rightX := -1, -1
	for x := tx0; x < tx1; x++ {
		if img.RGBAAt(x, cy) != trayBG {
			if leftX < 0 {
				leftX = x
			}
			rightX = x
		}
	}
	if leftX < 0 || rightX-leftX+1 != 72 {
		t.Fatalf("compact emblem painted horizontal span = [%d..%d] (width=%d), want exact 72px", leftX, rightX, rightX-leftX+1)
	}
	if img.RGBAAt(leftX-1, cy) != trayBG || img.RGBAAt(rightX+1, cy) != trayBG {
		t.Fatalf("compact emblem horizontal edge bled past 72px: left-1=%v right+1=%v tray=%v", img.RGBAAt(leftX-1, cy), img.RGBAAt(rightX+1, cy), trayBG)
	}

	// Measure exact vertical painted span along the emblem's horizontal center.
	midX := (leftX + rightX) / 2
	topY, bottomY := -1, -1
	for y := ty0 - 4; y < ty1+4; y++ {
		if img.RGBAAt(midX, y) != trayBG {
			if topY < 0 {
				topY = y
			}
			bottomY = y
		}
	}
	if topY < 0 || bottomY-topY+1 != 72 {
		t.Fatalf("compact emblem painted vertical span = [%d..%d] (height=%d), want exact 72px", topY, bottomY, bottomY-topY+1)
	}
	if img.RGBAAt(midX, topY-1) != trayBG || img.RGBAAt(midX, bottomY+1) != trayBG {
		t.Fatalf("compact emblem vertical edge bled past 72px: top-1=%v bottom+1=%v tray=%v", img.RGBAAt(midX, topY-1), img.RGBAAt(midX, bottomY+1), trayBG)
	}

	// Verify actual 1:1 outer border pixels (blue border rgb(94,168,250)) on all four edges.
	wantEdge := color.RGBA{R: 94, G: 168, B: 250, A: 255}
	for name, got := range map[string]color.RGBA{
		"left":   img.RGBAAt(leftX, cy),
		"right":  img.RGBAAt(rightX, cy),
		"top":    img.RGBAAt(midX, topY),
		"bottom": img.RGBAAt(midX, bottomY),
	} {
		if maxColorDelta(got, wantEdge) > 12 {
			t.Fatalf("compact emblem %s edge pixel = %v, want close to %v", name, got, wantEdge)
		}
	}

	// Bottom-right interior corner of the emblem matches symmetrical top-left (unobstructed by corner badge).
	topLeftEmblem := img.RGBAAt(leftX+12, topY+12)
	bottomRightEmblem := img.RGBAAt(rightX-12, bottomY-12)
	if topLeftEmblem == trayBG || bottomRightEmblem != topLeftEmblem {
		t.Fatalf("compact emblem corner appears obstructed: topLeft=%v bottomRight=%v tray=%v", topLeftEmblem, bottomRightEmblem, trayBG)
	}

	// Corner badge (26x26 inset 8 from end/bottom) must sit strictly outside the 72x72 emblem and render visible foreground.
	badgeRect := image.Rect(tx1-34, ty1-34, tx1-8, ty1-8)
	if badgeRect.Min.X <= rightX {
		t.Fatalf("corner badge %v overlaps 72px emblem right edge %d", badgeRect, rightX)
	}
	badgeFill := img.RGBAAt(badgeRect.Min.X+13, badgeRect.Min.Y+3)
	if mode == theme.AppearanceLight && maxColorDelta(badgeFill, trayBG) < 120 {
		t.Fatalf("light-mode corner badge fill %v did not separate from tray %v", badgeFill, trayBG)
	}
	fgPixels := 0
	for y := badgeRect.Min.Y + 6; y < badgeRect.Max.Y-6; y++ {
		for x := badgeRect.Min.X + 6; x < badgeRect.Max.X-6; x++ {
			px := img.RGBAAt(x, y)
			if maxColorDelta(px, badgeFill) >= 100 && (mode == theme.AppearanceLight || maxColorDelta(px, trayBG) >= 100) {
				fgPixels++
			}
		}
	}
	if fgPixels < 8 {
		t.Fatalf("corner badge foreground icon had only %d contrasting pixels over badge fill %v in %v", fgPixels, badgeFill, badgeRect)
	}
	return trigger.Bounds, leftX, rightX, topY, bottomY, badgeRect
}

func TestImageViewerCompactSpecimenActualSizeAndAccessibility(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			var d imageViewerDemo
			defer d.Viewer.Dismiss()
			d.ensureSeeded()
			d.Specimen.Set("compact")
			disabled := ui.NewSignal(false)
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tt := newGalleryTester(t, func() {
				theme.AdoptAppearance(app)
				ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Background), style.Padding(16)).Disabled(disabled).Children(func() {
					renderImageViewerStage(1, &d, "bounds", nil, false)
				})
			}, 760, 720, ui.TesterOptions{ReduceMotion: true})
			tt.SetLocale("en")
			tt.MoveTo(ui.Point{X: 1, Y: 1})
			tt.Frame()

			item, wantW, wantH := d.specimenItem(1, "en", "bounds")
			if wantW != 72 || wantH != 72 {
				t.Fatalf("compact specimen dimensions = %vx%v, want 72x72", wantW, wantH)
			}
			label := "Inspect image: " + item.Title

			// Verify wide and narrow actual-size 72x72 edges and corner badge foreground outside emblem.
			bounds, leftX, rightX, topY, bottomY, badgeRect := assertCompactPreviewPixels(t, tt, mode, label)
			tt.Resize(390, 720)
			tt.MoveTo(ui.Point{X: 1, Y: 1})
			tt.Frame()
			assertCompactPreviewPixels(t, tt, mode, label)
			tt.Resize(760, 720)
			tt.MoveTo(ui.Point{X: 1, Y: 1})
			tt.Frame()

			// Secondary/middle-button capture steal from elsewhere onto the compact trigger must not open the viewer.
			for _, secBtn := range []int{1, 2} {
				tt.Press(ui.Point{X: 4, Y: 4}, 0)
				tt.PressButton(bounds.Center(), secBtn, 0)
				tt.Release(bounds.Center())
				tt.ReleaseButton(bounds.Center(), secBtn)
				if d.Viewer.IsOpen() || d.OpenCount.Peek() != 0 {
					t.Fatalf("button=%d capture steal opened compact viewer: open=%v opens=%d", secBtn, d.Viewer.IsOpen(), d.OpenCount.Peek())
				}
			}

			// Disabled subtree hides corner badge and blocks activation.
			disabled.Set(true)
			tt.MoveTo(ui.Point{X: 1, Y: 1})
			tt.Frame()
			tt.Frame()
			disTrigger, ok := tt.AccessByRole(ui.RoleButton, label)
			if !ok || !disTrigger.Disabled {
				t.Fatalf("disabled compact trigger semantics: ok=%v node=%+v", ok, disTrigger)
			}
			disImg := tt.Image()
			disTray := disImg.RGBAAt(int(bounds.X)+10, int(bounds.Y)+35)
			for y := badgeRect.Min.Y; y < badgeRect.Max.Y; y++ {
				for x := badgeRect.Min.X; x < badgeRect.Max.X; x++ {
					if disImg.RGBAAt(x, y) != disTray {
						t.Fatalf("disabled compact trigger kept corner badge visible at (%d,%d): got=%v tray=%v", x, y, disImg.RGBAAt(x, y), disTray)
					}
				}
			}
			tt.ClickAt(bounds.Center())
			if d.Viewer.IsOpen() || d.OpenCount.Peek() != 0 {
				t.Fatalf("disabled compact trigger opened viewer: open=%v opens=%d", d.Viewer.IsOpen(), d.OpenCount.Peek())
			}
			disabled.Set(false)
			tt.MoveTo(ui.Point{X: 1, Y: 1})
			tt.Frame()
			tt.Frame()

			// Clicking the generous preview hit area outside the 72x72 bitmap opens the viewer at 1:1
			// and lifts the in-place emblem and corner badge out of the resting trigger slot.
			tt.ClickAt(ui.Point{X: bounds.X + 20, Y: bounds.Center().Y})
			tt.Advance(time.Second)
			if !d.Viewer.IsOpen() || d.Viewer.Current().Origin.Item != "compact-emblem" || d.OpenCount.Peek() != 1 {
				t.Fatalf("clicking preview tray did not open compact viewer: open=%v origin=%+v opens=%d", d.Viewer.IsOpen(), d.Viewer.Current().Origin, d.OpenCount.Peek())
			}
			if scale := d.Viewer.EffectiveScale(); scale != 1 {
				t.Fatalf("compact viewer opened at scale=%v, want 1.0 (1:1)", scale)
			}
			if trig := d.Viewer.Current().Trigger; trig == nil || !trig.Valid() || trig.Bounds() != bounds {
				t.Fatalf("opened compact viewer lost live trigger bounds: trig=%v want=%+v", trig, bounds)
			}
			openImg := tt.Image()
			scrimmedTray := openImg.RGBAAt(int(bounds.X)+10, int(bounds.Y)+35)
			midX, midY := (leftX+rightX)/2, (topY+bottomY)/2
			for name, pt := range map[string]image.Point{
				"emblem-left":   {X: leftX, Y: midY},
				"emblem-center": {X: midX, Y: midY},
				"badge-center":  {X: (badgeRect.Min.X + badgeRect.Max.X) / 2, Y: (badgeRect.Min.Y + badgeRect.Max.Y) / 2},
			} {
				if got := openImg.RGBAAt(pt.X, pt.Y); got != scrimmedTray {
					t.Fatalf("lifted trigger kept %s painted while viewer open: got=%v scrimmedTray=%v", name, got, scrimmedTray)
				}
			}

			// Escape closes and returns keyboard focus to the preview trigger; Enter reopens.
			tt.Key(0, ui.KeyEscape)
			tt.Advance(time.Second)
			if d.Viewer.IsOpen() || !tt.Focused(label) || mediaFramePending(tt) {
				t.Fatalf("Escape close/focus failed: open=%v focused=%v pending=%v", d.Viewer.IsOpen(), tt.Focused(label), mediaFramePending(tt))
			}
			tt.Key(0, ui.KeyEnter)
			tt.Advance(time.Second)
			if !d.Viewer.IsOpen() || d.OpenCount.Peek() != 2 {
				t.Fatalf("Enter on focused compact preview did not reopen viewer: open=%v opens=%d", d.Viewer.IsOpen(), d.OpenCount.Peek())
			}

			// Switching specimens closes the compact viewer and keeps tall specimen reachable.
			d.Specimen.Set("tall")
			tt.Advance(time.Second)
			if d.Viewer.IsOpen() {
				t.Fatal("switching specimen left compact viewer open")
			}
			tallItem, _, _ := d.specimenItem(1, "en", "bounds")
			mustClick(t, tt, "Inspect image: "+tallItem.Title)
			tt.Advance(time.Second)
			if !d.Viewer.IsOpen() || d.Viewer.Current().Origin.Item != "tall-trace" {
				t.Fatalf("failed to open tall specimen after compact: open=%v origin=%+v", d.Viewer.IsOpen(), d.Viewer.Current().Origin)
			}
		})
	}
}

func TestImageViewerCompactSameRouteReentryPreservesTriggerAndFlight(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	route := "#components/ImageViewer-02"
	s.RestoreBrowserLocation(route)
	d := &s.ImageViewers.Forms[1]
	d.ensureSeeded()
	d.Specimen.Set("compact")
	tt := newGalleryTester(t, s.View, 1280, 900)
	tt.SetLocale("en")
	tt.Advance(time.Second)

	item, _, _ := d.specimenItem(1, "en", "form-1")
	label := "Inspect image: " + item.Title
	before, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok {
		t.Fatalf("missing compact trigger %q before same-route reentry", label)
	}

	// Re-entering the same detail route runs leaveCurrentView without unmounting the trigger.
	s.RestoreBrowserLocation(route)
	tt.Frame()
	tt.Advance(time.Second)

	if err := tt.Click(label); err != nil {
		t.Fatalf("click compact trigger after same-route reentry: %v", err)
	}
	trig := d.Viewer.Current().Trigger
	if !d.Viewer.IsOpen() || trig == nil || !trig.Valid() || trig.Bounds() != before.Bounds {
		t.Fatalf("same-route reentry lost live trigger for flight/focus: open=%v trigValid=%v gotBounds=%+v want=%+v",
			d.Viewer.IsOpen(), trig != nil && trig.Valid(), func() ui.Rect {
				if trig == nil {
					return ui.Rect{}
				}
				return trig.Bounds()
			}(), before.Bounds)
	}
	tt.Advance(time.Second)
	if d.Viewer.EffectiveScale() != 1 || mediaFramePending(tt) {
		t.Fatalf("compact viewer after same-route reentry: scale=%v pending=%v", d.Viewer.EffectiveScale(), mediaFramePending(tt))
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if d.Viewer.IsOpen() || !tt.Focused(label) || mediaFramePending(tt) {
		t.Fatalf("Escape after same-route reentry failed: open=%v focused=%v pending=%v", d.Viewer.IsOpen(), tt.Focused(label), mediaFramePending(tt))
	}
}
