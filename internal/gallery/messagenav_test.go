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
