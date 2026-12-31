package gallery

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestMessageNavOriginalChapterScrollAndTotal(t *testing.T) {
	d := &messageNavDemo{}
	tt := newGalleryTester(t, func() { d.render(760, 1) }, 760, 520)
	tt.SetLocale("en")
	if err := tt.Click(galleryText("en", "messageNavChapter3")); err != nil {
		t.Fatal(err)
	}
	tt.Advance(120 * time.Millisecond)
	middle := d.scroll.Y()
	tt.Advance(time.Second)
	if d.active.Peek() != "chapter-3" || middle <= 0 || d.scroll.Y() <= middle {
		t.Fatalf("chapter jump active=%s intermediate=%g settled=%g", d.active.Peek(), middle, d.scroll.Y())
	}
	if !tt.HasText("Reading turn 4 / 8") {
		t.Fatal("read position changed total turn count")
	}
	before := d.scroll.Y()
	tt.Scroll(ui.Point{X: 500, Y: 220}, 0, -180)
	tt.Advance(time.Second)
	if d.selected != "" || d.scroll.Y() >= before {
		t.Fatal("manual scrolling did not release navigation pin")
	}
	if err := tt.Click("Open turn directory"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Return to latest"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !tt.HasText("Reading turn 8 / 8") {
		t.Fatal("latest did not preserve full total")
	}
}

func TestMessageNavSearchAndCompactComposition(t *testing.T) {
	d := &messageNavDemo{}
	tt := newGalleryTester(t, func() { d.render(420, 1) }, 420, 800)
	tt.SetLocale("en")
	if err := tt.Click("Open turn directory"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Pin directory"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Search conversation"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Paper")
	if d.selected != "" || d.scroll.Y() != 0 {
		t.Fatal("query edit moved the reader")
	}
	tt.Key(0, ui.KeyDown)
	tt.Advance(time.Second)
	if d.selected == "" || d.scroll.Y() <= 0 {
		t.Fatal("keyboard did not locate a filtered original anchor")
	}
	tt.Key(0, ui.KeyEscape)
	if d.nav.Open() {
		t.Fatal("Escape did not close directory")
	}
}

func TestMessageNavHidingLocatedHistoryReleasesReadingSource(t *testing.T) {
	for _, tc := range []struct {
		name    string
		elapsed time.Duration
		moving  bool
	}{
		{"during jump", 100 * time.Millisecond, true},
		{"after jump", 3 * time.Second, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := &messageNavDemo{}
			tt := newGalleryTester(t, func() { d.render(420, 1) }, 420, 800)
			tt.SetLocale("en")
			for _, label := range []string{"Open turn directory", "Pin directory", "Include reverted history", "Search conversation"} {
				if err := tt.Click(label); err != nil {
					t.Fatal(err)
				}
			}
			tt.Type(galleryText("en", "messageNavRevertedPrompt"))
			tt.Key(0, ui.KeyEnter)
			tt.Advance(tc.elapsed)
			if d.active.Peek() != "reverted-5" || d.scroll.Y() <= 0 || d.scroll.Scrolling() != tc.moving {
				t.Fatalf("history jump: active=%q scroll=%g moving=%v", d.active.Peek(), d.scroll.Y(), d.scroll.Scrolling())
			}
			if err := tt.Click("Include reverted history"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if d.selected != "" || d.active.Peek() == "reverted-5" || !d.nav.Open() || d.scroll.Scrolling() {
				t.Fatalf("hiding history: selected=%q active=%q open=%v moving=%v", d.selected, d.active.Peek(), d.nav.Open(), d.scroll.Scrolling())
			}
			if tc.moving && d.active.Peek() == "turn-5" {
				t.Fatal("interrupted jump continued to the removed source's location")
			}
		})
	}
}

func TestMessageNavDirectoryDirectLocators(t *testing.T) {
	for _, entry := range Catalog() {
		if entry.Code == "MessageNavigation-03" || entry.Code == "MessageNavigation-04" {
			t.Fatal("withdrawn form remains active")
		}
	}
	if entry, ok := LookupCatalogCode("MessageNav-02"); !ok || entry.Code != "MessageNav-02" {
		t.Fatalf("directory locator MessageNav-02 resolved to %+v", entry)
	}
	for _, retired := range []string{"message-chapter-rail", "737"} {
		if _, ok := LookupCatalogCode(retired); ok {
			t.Fatalf("retired locator %q unexpectedly resolved", retired)
		}
	}
	s := New()
	defer s.Close()
	for variant, code := range []string{"MessageNav-01", "MessageNav-02"} {
		want := compiledExample(code)
		for _, lang := range []string{"zh-Hans", "en"} {
			s.locale = lang
			detail := messageNavSections(s, variant)
			if detail.BuildCode != nil || detail.resolveCode() != want {
				t.Fatalf("%s (%s): expected static compiled example, dynamic=%v", code, lang, detail.BuildCode != nil)
			}
		}
	}
}

func TestIntegratedFormCodesKeepTheirOwners(t *testing.T) {
	for _, code := range []string{
		"SpeechBubble-04", "TaskCard-01", "TaskCard-02",
		"Divider-01", "Divider-02", "SendButton-01",
		"MessageNav-01", "MessageNav-02",
	} {
		entry, ok := LookupCatalogCode(code)
		if !ok || entry.Code != code {
			t.Fatalf("code %q resolved to %q", code, entry.Code)
		}
	}
}

func TestMessageNavLiveScrollTracking(t *testing.T) {
	d := &messageNavDemo{}

	tt := newGalleryTester(t, func() {
		d.render(760, 1)

	}, 760, 520)
	tt.SetLocale("en")
	if !tt.HasText("Reading turn 1 / 8") || d.active.Peek() != "turn-1" {
		t.Fatalf("initial turn state: active=%q", d.active.Peek())
	}
	reader, found := tt.AccessByRole(ui.RoleLog, galleryText("en", "messageNavConversation"))
	readerBounds := reader.Bounds
	if !found || readerBounds.W <= 0 || readerBounds.H <= 0 {
		t.Fatalf("missing conversation scroll bounds: %+v", readerBounds)
	}
	cx, cy := readerBounds.X+readerBounds.W/2, readerBounds.Y+readerBounds.H/2

	// Mouse wheel scrolling updates the reading indicator and active rail anchor live without opening the directory.
	tt.Wheel(ui.Point{X: cx, Y: cy}, 0, 520, false, 0)
	tt.Advance(250 * time.Millisecond)
	if d.active.Peek() == "turn-1" || tt.HasText("Reading turn 1 / 8") {
		t.Fatalf("wheel scroll left reading indicator stuck at turn 1: active=%q scrollY=%g", d.active.Peek(), d.scroll.Y())
	}
	if d.nav.Open() {
		t.Fatal("directory unexpectedly opened")
	}
	midActive := d.active.Peek()

	// Scroll to the end with wheel notches and confirm turn 8 is reported live.
	for range 8 {
		tt.Wheel(ui.Point{X: cx, Y: cy}, 0, 480, false, 0)
		tt.Advance(200 * time.Millisecond)
	}
	if !tt.HasText("Reading turn 8 / 8") || d.active.Peek() != "turn-8" || d.active.Peek() == midActive {
		t.Fatalf("wheel scroll to bottom did not reach turn 8: active=%q scrollY=%g maxY=%g", d.active.Peek(), d.scroll.Y(), d.scroll.MaxY())
	}

	// Programmatic scroll back to top updates immediately.
	d.scroll.ScrollTo(0, 0)
	tt.Frame()
	if !tt.HasText("Reading turn 1 / 8") || d.active.Peek() != "turn-1" {
		t.Fatalf("programmatic scroll to top did not update active turn: active=%q", d.active.Peek())
	}
}

func TestMessageNavProgrammaticScrollToAfterDirectoryJumpReleasesSelection(t *testing.T) {
	d := &messageNavDemo{}
	tt := newGalleryTester(t, func() { d.render(760, 1) }, 760, 520)
	tt.SetLocale("en")
	// Navigate to turn 1 through the directory and let it settle.
	if err := tt.Click("Open turn directory"); err != nil {
		t.Fatal(err)
	}
	popup, ok := tt.AccessByRole(ui.RolePopup, galleryText("en", "messageNavLabel"))
	if !ok {
		t.Fatal("missing directory popup")
	}
	turn1Label := galleryText("en", "messageNavPrompt1")
	clicked := false
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && a.Name == turn1Label && a.Bounds.X >= popup.Bounds.X {
			tt.ClickAt(a.Bounds.Center())
			clicked = true
			break
		}
	}
	if !clicked {
		t.Fatal("missing turn 1 row inside directory popup")
	}
	tt.Advance(time.Second)
	if d.active.Peek() != "turn-1" {
		t.Fatalf("after navigating to turn 1: active=%q", d.active.Peek())
	}

	// A subsequent programmatic ScrollTo to the end must release the old selected pin and track to turn 8.
	d.scroll.ScrollTo(0, math.MaxFloat32, ui.Smooth)
	tt.Frame()
	tt.Advance(time.Second)
	if d.selected != "" || d.active.Peek() != "turn-8" || !tt.HasText("Reading turn 8 / 8") {
		t.Fatalf("programmatic ScrollTo after settled directory jump stayed pinned: selected=%q active=%q y=%g maxY=%g", d.selected, d.active.Peek(), d.scroll.Y(), d.scroll.MaxY())
	}
}

func TestMessageNavRetainsOnlyTheMountedConversation(t *testing.T) {
	var threads [2]messageNavDemo
	current := ui.NewSignal(0)
	tt := newGalleryTester(t, func() { ui.DynamicOn(current.Get, func(i int) { threads[i].render(760, 1) }) }, 760, 740)
	tt.SetLocale("en")
	mustClick(t, tt, galleryText("en", "messageNavChapter3"))
	tt.Advance(time.Second)
	mustClick(t, tt, "Open turn directory")
	tt.Advance(time.Second)
	before := threads[0].scroll.Y()
	if !threads[0].nav.Open() || before == 0 {
		t.Fatal("first conversation not positioned")
	}
	current.Set(1)
	tt.Frame()
	if threads[0].nav.Open() || threads[1].nav.Open() || threads[1].scroll.Y() != 0 {
		t.Fatal("conversation replaced its owner without retiring the old popup")
	}
	current.Set(0)
	tt.Frame()
	if threads[0].scroll.Y() != before || threads[0].nav.Open() {
		t.Fatalf("reopened y=%g want %g, popup=%t", threads[0].scroll.Y(), before, threads[0].nav.Open())
	}
}

func TestMessageNavHistoryPreservesJumpAndFollowsManualReading(t *testing.T) {
	for _, tc := range []struct {
		name   string
		moving bool
	}{{"during jump", true}, {"after jump", false}} {
		t.Run(tc.name, func(t *testing.T) {
			d := &messageNavDemo{}
			tt := newGalleryTester(t, func() { d.render(760, 1) }, 760, 800)
			tt.SetLocale("en")
			prompt := galleryText("en", "messageNavPrompt6")
			reader, ok := tt.AccessByRole(ui.RoleLog, galleryText("en", "messageNavConversation"))
			if !ok {
				t.Fatal("missing conversation")
			}
			first, ok := tt.AccessByRole(ui.RoleText, galleryText("en", "messageNavPrompt1"))
			if !ok || first.Offscreen {
				t.Fatal("missing first reading anchor")
			}
			wantOffset := first.Bounds.Y - reader.Bounds.Y
			mustClick(t, tt, prompt)
			if !tc.moving {
				for range 160 {
					if !d.scroll.Scrolling() {
						break
					}
					tt.Frame()
				}
			}
			mustClick(t, tt, "Open turn directory")
			mustClick(t, tt, "Pin directory")
			if d.selected != "turn-6" || d.scroll.Scrolling() != tc.moving {
				t.Fatalf("initial jump selected=%q moving=%t", d.selected, d.scroll.Scrolling())
			}
			mustClick(t, tt, "Include reverted history")
			for range 160 {
				if !d.scroll.Scrolling() && !tt.FrameRequested() {
					break
				}
				tt.Frame()
			}
			popup, ok := tt.AccessByRole(ui.RolePopup, galleryText("en", "messageNavLabel"))
			if !ok || !d.nav.Open() || !d.prefs.Peek().IncludeReverted {
				t.Fatal("directory did not keep the expanded history")
			}
			current := false
			for _, item := range tt.AccessAll() {
				if item.Role == ui.RoleButton && item.Name == prompt && popup.Bounds.Contains(item.Bounds.Center()) && !item.Offscreen {
					current = item.Current == ui.CurrentLocation
					break
				}
			}
			if !current {
				t.Fatal("directory does not mark the located message")
			}
			tt.Key(0, ui.KeyEscape)
			row, found := tt.AccessByRole(ui.RoleButton, prompt)
			text, shown := tt.AccessByRole(ui.RoleText, prompt)
			offset := text.Bounds.Y - reader.Bounds.Y
			if !found || row.Current != ui.CurrentLocation || !shown || text.Offscreen || math.Abs(float64(offset-wantOffset)) > 0.5 || d.active.Peek() != "turn-6" || d.scroll.Scrolling() {
				t.Fatalf("turn 6 after insertion: active=%q current=%v message=%+v offset=%g y=%g max=%g", d.active.Peek(), row.Current, text.Bounds, offset, d.scroll.Y(), d.scroll.MaxY())
			}
			// Move the reading line into the inserted message without choosing a new jump.
			pinned := d.scroll.Y()
			tt.Scroll(reader.Bounds.Center(), 0, -64)
			reverted, found := tt.AccessByRole(ui.RoleButton, galleryText("en", "messageNavRevertedPrompt"))
			if d.selected != "" || d.active.Peek() != "reverted-5" || !found || reverted.Current != ui.CurrentLocation || d.scroll.Y() != pinned-64 {
				t.Fatalf("manual scroll stayed pinned: selected=%q active=%q", d.selected, d.active.Peek())
			}
			y := d.scroll.Y()
			mustClick(t, tt, "Open turn directory")
			mustClick(t, tt, "Include reverted history")
			tt.Key(0, ui.KeyEscape)
			row, found = tt.AccessByRole(ui.RoleButton, prompt)
			if d.selected != "" || d.active.Peek() != "turn-6" || !found || row.Current != ui.CurrentLocation || d.scroll.Y() != y {
				t.Fatalf("manual position was retargeted on removal: selected=%q active=%q scroll=%g, want %g", d.selected, d.active.Peek(), d.scroll.Y(), y)
			}
		})
	}
}

func TestMessageNavStageHintsFollowLocale(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/MessageNav-01")
	tt := newGalleryTester(t, s.View, 1280, 900)
	for _, tc := range []struct{ route, hint string }{
		{"#components/MessageNav-01", "messageNavStageHint0"},
		{"#components/MessageNav-02", "messageNavStageHint1"},
	} {
		s.RestoreBrowserLocation(tc.route)
		for _, locale := range []string{"en", "zh-Hans"} {
			tt.SetLocale(locale)
			tt.Frame()
			hint := galleryText(locale, tc.hint)
			if a, ok := tt.AccessByRole(ui.RoleHeading, hint); !ok || a.Offscreen {
				t.Fatalf("%s missing visible heading %q", tc.route, hint)
			}
		}
	}
}

func TestMessageNavChapterFollowsLocaleReflow(t *testing.T) {
	d := &messageNavDemo{}
	tt := newGalleryTester(t, func() { d.render(420, 1) }, 420, 800)
	tt.SetLocale("en")
	if err := tt.Click(galleryText("en", "messageNavChapter3")); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	before := d.scroll.Y()
	tt.SetLocale("zh-Hans")
	tt.Advance(time.Second)
	if d.active.Peek() != "chapter-3" || d.scroll.Y() == before {
		t.Fatalf("after reflow active=%q offset=%g (was %g)", d.active.Peek(), d.scroll.Y(), before)
	}
}
