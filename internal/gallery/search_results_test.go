package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/searchresults"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSearchResultsHostFlow(t *testing.T) {
	d := newSearchResultsDemo()
	tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(theme.Theme(true)); renderSearchResults(c, d, 900, false) }, 920, 650)
	tt.SetLocale("en")
	tt.Frame()
	if len(d.Search.Results()) != 8 {
		t.Fatal("default query is not real source retrieval")
	}
	last := d.Search.Results()[7]
	if last.Document().ID() != "deep-copy" || !d.Search.Select(last.ID()) {
		t.Fatal("long-path source missing")
	}
	tt.Frame()
	r := d.reader(last.Document())
	if r.State.SelectedText() != "AnimateTo" || r.State.CursorPos().Line != 95 || r.State.ScrollY() == 0 {
		t.Fatalf("distant source preview did not reveal actual match: %v", r.State.CursorPos())
	}
	r.State.SetScrollY(0)
	tt.Frame()
	if r.State.ScrollY() != 0 {
		t.Fatal("manual scroll reset")
	}
	mustClick(t, tt, "Open source ↗")
	if d.Opened != last.Document() || r.Source.SelectedText() != "AnimateTo" || !tt.Focused("Original source") {
		t.Fatal("open did not adopt original object and location")
	}
	mustClick(t, tt, "← Search results")
	if !tt.Focused("Search files") {
		t.Fatal("return did not restore search input focus")
	}
	mustClick(t, tt, "Search and commands…")
	if !tt.Focused("Command palette") {
		t.Fatal("palette input focus")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("定位")
	tt.Key(0, ui.KeyTab)
	tt.Advance(300 * time.Millisecond)
	if d.Palette.Open || d.Search.Query != "定位" || len(d.Search.Results()) != 3 {
		t.Fatal("palette did not hand same query to local search")
	}
	for _, row := range d.Search.Results() {
		at := row.Match()
		if row.Document().Text()[at.Start:at.End] != "定位" {
			t.Fatal("Unicode match not tied to source")
		}
	}
	mustClick(t, tt, "Search files")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("no-such-match")
	tt.Key(0, ui.KeyEnter)
	tt.Advance(300 * time.Millisecond)
	if len(d.Search.Results()) != 0 || d.Search.Loading() {
		t.Fatal("direct query did not complete empty")
	}
	if !d.Search.Apply(d.Search.Begin("AnimateTo"), searchresults.Batch{Results: d.query("AnimateTo"), Complete: true}) {
		t.Fatal("reset batch rejected")
	}
	d.Narrow = true
	tt.Frame()
	mustClick(t, tt, "Search files")
	if row, valid := d.Search.Selected(); !valid {
		t.Fatalf("before Down rows=%d loading=%v selected=%v", len(d.Search.Results()), d.Search.Loading(), row)
	}
	tt.Key(0, ui.KeyDown)
	selectedHit, selectedOK := d.Search.Selected()
	if !tt.Focused("Text matches") {
		t.Fatalf("down focus input=%v selected=%s/%v query=%q ran=%q", tt.Focused("Search files"), selectedHit.ID(), selectedOK, d.Search.Query, d.Search.RanQuery())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !tt.Focused("Match source preview") {
		t.Fatalf("narrow reader focus=%v input=%v results=%v selection=%v texts=%v", tt.Focused("Match source preview"), tt.Focused("Search files"), tt.Focused("Text matches"), d.Search.Results(), tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("Text matches") {
		t.Fatal("narrow preview Escape did not restore results focus")
	}
	d.Narrow = false
	tt.Frame()
	tt.Advance(2 * time.Second)
	if tt.FramePending() {
		t.Fatal("host did not settle")
	}
}
func TestSearchResultsCatalogOwnersAndDisposal(t *testing.T) {
	e, ok := LookupCatalogCode("SearchResults-01")
	if !ok || e.Index != 451 || e.Doc != "docs/components/search-results.md" {
		t.Fatal("registration")
	}
	var family searchResultsFamily
	form, module := family.demo(false), family.demo(true)
	if form == module || form.Documents[0] == module.Documents[0] {
		t.Fatal("owners shared")
	}
	request := form.Search.Begin("AnimateTo")
	family.close()
	if form.Search.Apply(request, searchresults.Batch{Complete: true}) || form.Readers != nil || module.Readers != nil {
		t.Fatal("close retained owner/receipts")
	}
	if !strings.Contains(searchResultsUsage, "m.Reader.Select(at.Start,at.End)") || !strings.Contains(searchResultsUsage, "request.Query()") || !strings.Contains(searchResultsUsage, "fmt.Sprintf") {
		t.Fatal("usage drift")
	}
}
