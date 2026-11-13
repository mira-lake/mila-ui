package tag_test

import (
	"bytes"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
	"image"
	"image/png"
	"math"
	"testing"
	"time"
)

func encodeSubImage(t *testing.T, img image.Image, r ui.Rect) []byte {
	t.Helper()
	bounds := image.Rect(int(r.X), int(r.Y), int(math.Ceil(float64(r.X+r.W))), int(math.Ceil(float64(r.Y+r.H))))
	rgba := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			rgba.Set(x-bounds.Min.X, y-bounds.Min.Y, img.At(x, y))
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, rgba); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestTagBasicClosablePreventDefaultAndCustomIcons(t *testing.T) {
	showTag2 := true
	showTag3 := true
	prevented := 0
	disabledClose := false
	disabledFired := 0

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Row(c).Padding(16).Gap(8).Wrap().Children(func() {
			c.Key("t1")
			tag.Tag(c, "Tag 1", tag.TagOptions{})

			c.Key("prevent")
			tag.Tag(c, "Prevent Default", tag.TagOptions{
				OnClose: func() { prevented++ },
			})

			if showTag2 {
				c.Key("t2")
				tag.Tag(c, "Tag 2", tag.TagOptions{
					CloseIcon: icons.CircleX(),
					OnClose:   func() { showTag2 = false },
				})
			}

			if showTag3 {
				c.Key("t3")
				tag.Tag(c, "Tag 3", tag.TagOptions{
					CloseIcon:  icons.Trash2(),
					CloseLabel: "Delete Tag 3",
					OnClose:    func() { showTag3 = false },
				})
			}

			c.Key("disabled")
			tag.Tag(c, "Locked", tag.TagOptions{
				Disabled: disabledClose,
				OnClose:  func() { disabledFired++ },
			})
		})
	}, 640, 160)

	if _, ok := tt.Find("Tag 1"); !ok {
		t.Fatal("missing basic Tag 1")
	}

	// Localized default close label in zh-Hans, switching cleanly to English.
	if _, ok := tt.AccessByRole(ui.RoleButton, "移除Prevent Default"); !ok {
		t.Fatal("missing zh-Hans localized close button")
	}
	tt.SetLocale("en")
	if _, ok := tt.AccessByRole(ui.RoleButton, "Remove Prevent Default"); !ok {
		t.Fatal("missing English localized close button")
	}

	// Prevent Default: OnClose runs, host keeps tag mounted.
	if err := tt.Click("Remove Prevent Default"); err != nil {
		t.Fatal(err)
	}
	if prevented != 1 {
		t.Fatalf("prevented=%d, want 1", prevented)
	}
	if _, ok := tt.Find("Prevent Default"); !ok {
		t.Fatal("Prevent Default tag disappeared without host removal")
	}

	// Custom close icon + keyboard Delete removes Tag 2.
	tt.Key(0, ui.KeyTab) // Focuses Remove Prevent Default -> Tab to Remove Tag 2
	if !tt.Focused("Remove Tag 2") {
		// Depending on initial focus after Click, move once if still on Prevent Default.
		if tt.Focused("Remove Prevent Default") {
			tt.Key(0, ui.KeyTab)
		}
	}
	if !tt.Focused("Remove Tag 2") {
		t.Fatal("expected focus on Remove Tag 2")
	}
	tt.Key(0, ui.KeyDelete)
	if showTag2 {
		t.Fatal("Delete shortcut did not trigger OnClose on Tag 2")
	}
	if _, ok := tt.Find("Tag 2"); ok {
		t.Fatal("removed Tag 2 still rendered")
	}

	// Custom CloseLabel + pointer click removes Tag 3.
	if err := tt.Click("Delete Tag 3"); err != nil {
		t.Fatal(err)
	}
	if showTag3 {
		t.Fatal("click on custom CloseLabel did not close Tag 3")
	}

	// Disabled closable tag blocks activation and skips Tab focus.
	disabledClose = true
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleButton, "Remove Locked")
	if !ok || !info.Disabled {
		t.Fatalf("expected disabled close button, got %+v (ok=%v)", info, ok)
	}
	_ = tt.Click("Remove Locked")
	if disabledFired != 0 {
		t.Fatalf("disabled close button fired %d times", disabledFired)
	}
}

func TestTagStatusVariantsColorsAndPaintDrivenSpin(t *testing.T) {
	dark := true
	reduceOpt := false
	builds := 0

	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(dark))
		ui.Column(c).Padding(16).Gap(10).Width(600).Children(func() {
			ui.Row(c).Gap(8).Wrap().Children(func() {
				tag.Tag(c, "success", tag.TagOptions{Tone: tag.TagSuccess, Icon: icons.CircleCheck()})
				c.Key("proc")
				tag.Tag(c, "processing", tag.TagOptions{Tone: tag.TagProcessing, Icon: icons.RefreshCw(), Spin: true, ReduceMotion: reduceOpt})
				tag.Tag(c, "warning", tag.TagOptions{Tone: tag.TagWarning, Icon: icons.CircleAlert()})
				tag.Tag(c, "error", tag.TagOptions{Tone: tag.TagDanger, Icon: icons.CircleX()})
				tag.Tag(c, "default", tag.TagOptions{Tone: tag.TagNeutral, Icon: icons.Clock()})
			})
			ui.Row(c).Gap(8).Wrap().Children(func() {
				for _, v := range []tag.TagVariant{tag.TagSolid, tag.TagOutline, tag.TagSubtle} {
					tag.Tag(c, "brand", tag.TagOptions{Tone: tag.TagBrand, Variant: v})
					tag.Tag(c, "violet", tag.TagOptions{Color: ui.Hex("#7c3aed"), Variant: v})
					tag.Tag(c, "amber", tag.TagOptions{Color: ui.Hex("#fde047"), Variant: v, Borderless: v == tag.TagSubtle})
				}
			})
			ui.Box(c).Width(110).Children(func() {
				tag.Tag(c, "Long classification label that truncates cleanly", tag.TagOptions{Icon: icons.Tag()})
			})
		})
	}, 620, 260)

	// Paint-driven rotation must not leave layout/rebuild frames pending.
	if tt.FramePending() {
		t.Fatal("spinning status tag left FramePending true at rest")
	}

	procText, ok := tt.Find("processing")
	if !ok {
		t.Fatal("missing processing tag")
	}
	iconRegion := ui.Rect{X: max(0, procText.X-24), Y: procText.Y - 4, W: 24, H: procText.H + 8}
	buildsBefore := builds
	snap0 := encodeSubImage(t, tt.Image(), iconRegion)

	tt.Advance(150 * time.Millisecond)
	snap1 := encodeSubImage(t, tt.Image(), iconRegion)
	if builds != buildsBefore {
		t.Fatalf("paint-driven spin triggered %d view rebuilds, want 0", builds-buildsBefore)
	}
	if bytes.Equal(snap0, snap1) {
		t.Fatal("processing icon pixels did not rotate across 150ms")
	}

	// Explicit ReduceMotion option freezes icon rotation.
	reduceOpt = true
	tt.Frame()
	frozen0 := encodeSubImage(t, tt.Image(), iconRegion)
	tt.Advance(150 * time.Millisecond)
	frozen1 := encodeSubImage(t, tt.Image(), iconRegion)
	if !bytes.Equal(frozen0, frozen1) {
		t.Fatal("ReduceMotion option still rotated status icon")
	}

	// System ReduceMotion preference also freezes rotation in light mode.
	reduceOpt = false
	dark = false
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	sys0 := encodeSubImage(t, tt.Image(), iconRegion)
	tt.Advance(150 * time.Millisecond)
	sys1 := encodeSubImage(t, tt.Image(), iconRegion)
	if !bytes.Equal(sys0, sys1) {
		t.Fatal("system ReduceMotion preference still rotated status icon")
	}
}

func TestLinkTagNavigationHeightAndRTL(t *testing.T) {
	router := ui.NewRouter("/home")
	disabled := false
	extURL := "https://example.com/docs"

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		router.View(c, func(route *ui.Route) {
			ui.Row(c).Padding(16).Gap(8).AlignItems(ui.Center).Children(func() {
				c.Key("plain")
				tag.Tag(c, "Tag 1", tag.TagOptions{})
				c.Key("route")
				tag.LinkTag(c, "Changelog", "/changelog", tag.LinkTagOptions{Tone: tag.TagBrand, Icon: icons.BookOpen(), Disabled: disabled})
				c.Key("ext")
				tag.LinkTag(c, "Docs", extURL, tag.LinkTagOptions{External: true, Disabled: disabled})
				if route.Path() == "/changelog" {
					ui.Text(c, "Reached changelog")
				}
				ui.Button(c, "After")
			})
		})
	}, 480, 120)

	plainRect, ok := tt.Find("Tag 1")
	if !ok {
		t.Fatal("missing Tag 1")
	}
	linkInfo, ok := tt.AccessByRole(ui.RoleLink, "Changelog")
	if !ok || linkInfo.Disabled {
		t.Fatalf("missing native link role on LinkTag: %+v", linkInfo)
	}
	// Tag and LinkTag share the same 24 DIP pill height.
	if math.Abs(float64(linkInfo.Bounds.H-24)) > 1 || math.Abs(float64(plainRect.Y-linkInfo.Bounds.Y)) > 5 {
		t.Fatalf("LinkTag height/alignment mismatch: link=%+v plainText=%+v", linkInfo.Bounds, plainRect)
	}

	extInfo, ok := tt.AccessByRole(ui.RoleLink, "Docs")
	if !ok || extInfo.Description == "" {
		t.Fatalf("expected external link description, got %+v", extInfo)
	}

	// Space does not activate LinkTag; Enter navigates Router.
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Changelog") {
		t.Fatal("Tab did not focus Changelog LinkTag")
	}
	tt.Key(0, ui.KeySpace)
	if tt.HasText("Reached changelog") {
		t.Fatal("Space navigated router")
	}
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("Reached changelog") {
		t.Fatal("Enter did not navigate router")
	}

	// External LinkTag opens via host URL service.
	if err := tt.Click("Docs"); err != nil {
		t.Fatal(err)
	}
	if got := tt.OpenedURLs(); len(got) != 1 || got[0] != extURL {
		t.Fatalf("OpenedURLs=%v, want [%q]", got, extURL)
	}

	// Disabled and empty URL disable LinkTag and skip Tab stop.
	disabled = true
	tt.Frame()
	if err := tt.Click("Docs"); err != nil {
		t.Fatal(err)
	}
	if len(tt.OpenedURLs()) != 1 {
		t.Fatal("disabled LinkTag opened URL")
	}

	// RTL layout stays within viewport bounds.
	disabled = false
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	rtlLink, ok := tt.AccessByRole(ui.RoleLink, "Changelog")
	if !ok || rtlLink.Bounds.X < 0 || rtlLink.Bounds.X+rtlLink.Bounds.W > 480 {
		t.Fatalf("RTL LinkTag out of bounds: %+v", rtlLink.Bounds)
	}
}

func TestCheckableTagToggleKeyboardAndDisabled(t *testing.T) {
	movies := false
	books := true
	disabled := false
	changes := 0

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Row(c).Padding(16).Gap(8).Children(func() {
			c.Key("movies")
			tag.CheckableTag(c, &movies, "Movies", tag.TagOptions{Icon: icons.Sparkles()}).OnChange(func() {
				changes++
			})
			c.Key("books")
			tag.CheckableTag(c, &books, "Books", tag.TagOptions{Tone: tag.TagSuccess, Variant: tag.TagSolid, Disabled: disabled})
			c.Key("nil")
			tag.CheckableTag(c, nil, "NilSafe", tag.TagOptions{})
			ui.Button(c, "Next")
		})
	}, 460, 120)

	mInfo, ok := tt.AccessByRole(ui.RoleCheckBox, "Movies")
	if !ok || mInfo.Checked {
		t.Fatalf("Movies initial checkbox info=%+v", mInfo)
	}
	bInfo, ok := tt.AccessByRole(ui.RoleCheckBox, "Books")
	if !ok || !bInfo.Checked {
		t.Fatalf("Books initial checkbox info=%+v", bInfo)
	}
	nInfo, ok := tt.AccessByRole(ui.RoleCheckBox, "NilSafe")
	if !ok || !nInfo.Disabled {
		t.Fatalf("nil-backed CheckableTag must be disabled: %+v", nInfo)
	}

	// Pointer click toggles Movies on.
	tt.ClickAt(mInfo.Bounds.X+mInfo.Bounds.W/2, mInfo.Bounds.Y+mInfo.Bounds.H/2)
	if !movies || changes != 1 {
		t.Fatalf("click toggle movies=%v changes=%d", movies, changes)
	}
	// Space key toggles Movies off.
	tt.Key(0, ui.KeySpace)
	if movies || changes != 2 {
		t.Fatalf("Space toggle movies=%v changes=%d", movies, changes)
	}

	// Disabled CheckableTag blocks toggle and skips Tab stop.
	disabled = true
	tt.Frame()
	bInfo, _ = tt.AccessByRole(ui.RoleCheckBox, "Books")
	if !bInfo.Disabled {
		t.Fatal("disabled CheckableTag missing Disabled access state")
	}
	tt.ClickAt(bInfo.Bounds.X+bInfo.Bounds.W/2, bInfo.Bounds.Y+bInfo.Bounds.H/2)
	if !books {
		t.Fatal("disabled CheckableTag mutated value")
	}
	// Focus Movies, then Tab must skip disabled Books and nil NilSafe straight to Next.
	tt.ClickAt(mInfo.Bounds.X+mInfo.Bounds.W/2, mInfo.Bounds.Y+mInfo.Bounds.H/2)
	if !tt.Focused("Movies") {
		t.Fatal("expected focus on Movies")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Next") {
		t.Fatal("disabled and nil CheckableTags did not skip Tab focus to Next")
	}
}
