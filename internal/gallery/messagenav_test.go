package gallery

import (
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

func TestMessageNavWithdrawnFormsResolveToIntegratedDirectory(t *testing.T) {
	for _, entry := range Catalog() {
		if entry.Code == "MessageNavigation-03" || entry.Code == "MessageNavigation-04" {
			t.Fatal("withdrawn form remains active")
		}
	}
	for _, locator := range []string{"MessageNavigation-03", "MessageNavigation-04", "message-search", "message-chapter-directory"} {
		entry, ok := catalogLocator(locator)
		if !ok || entry.Code != "MessageNavigation-02" {
			t.Fatalf("withdrawn locator %s resolved to %+v", locator, entry)
		}
	}
}

func TestIntegratedNumericLocatorsKeepTheirOwners(t *testing.T) {
	for page, code := range map[int]string{
		711: "SpeechBubble-04", 720: "TaskCard-01", 721: "TaskCard-02",
		722: "Divider-01", 723: "Divider-02", 735: "Button-19",
		736: "MessageNavigation-01", 737: "MessageNavigation-02",
	} {
		entry, ok := LookupCatalogPage(page)
		if !ok || entry.Code != code {
			t.Fatalf("page %d resolved to %q, want %q", page, entry.Code, code)
		}
	}
}
