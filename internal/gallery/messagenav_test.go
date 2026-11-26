package gallery

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestMessageNavOriginalChapterScrollAndTotal(t *testing.T) {
	d := &messageNavDemo{}
	tt := ui.NewTester(func(c *ui.Context) { d.render(c, 760, 1) }, 760, 520)
	tt.SetLocale("en")
	if err := tt.Click(galleryText("en", "messageNavChapter3")); err != nil {
		t.Fatal(err)
	}
	tt.Advance(120 * time.Millisecond)
	middle := d.scroll.Y
	tt.Advance(time.Second)
	if d.active != "chapter-3" || middle <= 0 || d.scroll.Y <= middle {
		t.Fatalf("chapter jump active=%s intermediate=%g settled=%g", d.active, middle, d.scroll.Y)
	}
	if !tt.HasText("Reading turn 4 / 8") {
		t.Fatal("read position changed total turn count")
	}
	before := d.scroll.Y
	tt.Scroll(500, 220, 0, -180)
	tt.Advance(time.Second)
	if d.selected != "" || d.scroll.Y >= before {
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
	tt := ui.NewTester(func(c *ui.Context) { d.render(c, 420, 1) }, 420, 800)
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
	if d.selected != "" || d.scroll.Y != 0 {
		t.Fatal("query edit moved the reader")
	}
	tt.Key(0, ui.KeyDown)
	tt.Advance(time.Second)
	if d.selected == "" || d.scroll.Y <= 0 {
		t.Fatal("keyboard did not locate a filtered original anchor")
	}
	tt.Key(0, ui.KeyEscape)
	if d.nav.Open {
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
			tt := ui.NewTester(func(c *ui.Context) { d.render(c, 420, 1) }, 420, 800)
			tt.SetLocale("en")
			for _, label := range []string{"Open turn directory", "Pin directory", "Include reverted history", "Search conversation"} {
				if err := tt.Click(label); err != nil {
					t.Fatal(err)
				}
			}
			tt.Type(galleryText("en", "messageNavRevertedPrompt"))
			tt.Key(0, ui.KeyEnter)
			tt.Advance(tc.elapsed)
			if d.active != "reverted-5" || d.scroll.Y <= 0 || d.scroll.Scrolling() != tc.moving {
				t.Fatalf("history jump: active=%q scroll=%g moving=%v", d.active, d.scroll.Y, d.scroll.Scrolling())
			}
			if err := tt.Click("Include reverted history"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if d.selected != "" || d.active == "reverted-5" || !d.nav.Open || d.scroll.Scrolling() {
				t.Fatalf("hiding history: selected=%q active=%q open=%v moving=%v", d.selected, d.active, d.nav.Open, d.scroll.Scrolling())
			}
			if tc.moving && d.active == "turn-5" {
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
	for _, locator := range []string{"MessageNavigation-02", "message-chapter-rail", "737"} {
		entry, ok := catalogLocator(locator)
		if !ok || entry.Code != "MessageNavigation-02" {
			t.Fatalf("directory locator %s resolved to %+v", locator, entry)
		}
	}
}

func TestIntegratedNumericLocatorsKeepTheirOwners(t *testing.T) {
	for page, code := range map[int]string{
		632: "SpeechBubble-04", 720: "TaskCard-01", 721: "TaskCard-02",
		722: "Divider-01", 723: "Divider-02", 735: "SendButton-01",
		736: "MessageNavigation-01", 737: "MessageNavigation-02",
	} {
		entry, ok := LookupCatalogPage(page)
		if !ok || entry.Code != code {
			t.Fatalf("page %d resolved to %q, want %q", page, entry.Code, code)
		}
	}
}

func TestMessageNavLiveScrollTracking(t *testing.T) {
	d := &messageNavDemo{}
	var readerBounds ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		d.render(c, 760, 1)
		readerBounds = d.scroll.Bounds(c)
	}, 760, 520)
	tt.SetLocale("en")
	if !tt.HasText("Reading turn 1 / 8") || d.active != "turn-1" {
		t.Fatalf("initial turn state: active=%q", d.active)
	}
	if readerBounds.W <= 0 || readerBounds.H <= 0 {
		t.Fatalf("missing conversation scroll bounds: %+v", readerBounds)
	}
	cx, cy := readerBounds.X+readerBounds.W/2, readerBounds.Y+readerBounds.H/2

	// Mouse wheel scrolling updates the reading indicator and active rail anchor live without opening the directory.
	tt.Wheel(cx, cy, 0, 520)
	tt.Advance(250 * time.Millisecond)
	if d.active == "turn-1" || tt.HasText("Reading turn 1 / 8") {
		t.Fatalf("wheel scroll left reading indicator stuck at turn 1: active=%q scrollY=%g", d.active, d.scroll.Y)
	}
	if d.nav.Open {
		t.Fatal("directory unexpectedly opened")
	}
	midActive := d.active

	// Scroll to the end with wheel notches and confirm turn 8 is reported live.
	for range 8 {
		tt.Wheel(cx, cy, 0, 480)
		tt.Advance(200 * time.Millisecond)
	}
	if !tt.HasText("Reading turn 8 / 8") || d.active != "turn-8" || d.active == midActive {
		t.Fatalf("wheel scroll to bottom did not reach turn 8: active=%q scrollY=%g maxY=%g", d.active, d.scroll.Y, d.scroll.MaxY)
	}

	// Programmatic scroll back to top updates immediately.
	d.scroll.Y = 0
	tt.Frame()
	if !tt.HasText("Reading turn 1 / 8") || d.active != "turn-1" {
		t.Fatalf("programmatic scroll to top did not update active turn: active=%q", d.active)
	}
}

func TestMessageNavProgrammaticScrollToAfterDirectoryJumpReleasesSelection(t *testing.T) {
	d := &messageNavDemo{}
	tt := ui.NewTester(func(c *ui.Context) { d.render(c, 760, 1) }, 760, 520)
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
			tt.ClickAt(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
			clicked = true
			break
		}
	}
	if !clicked {
		t.Fatal("missing turn 1 row inside directory popup")
	}
	tt.Advance(time.Second)
	if d.active != "turn-1" {
		t.Fatalf("after navigating to turn 1: active=%q", d.active)
	}

	// A subsequent programmatic ScrollTo to the end must release the old selected pin and track to turn 8.
	d.scroll.ScrollTo(0, math.MaxFloat32, ui.Smooth)
	tt.Frame()
	tt.Advance(time.Second)
	if d.selected != "" || d.active != "turn-8" || !tt.HasText("Reading turn 8 / 8") {
		t.Fatalf("programmatic ScrollTo after settled directory jump stayed pinned: selected=%q active=%q y=%g maxY=%g", d.selected, d.active, d.scroll.Y, d.scroll.MaxY)
	}
}
