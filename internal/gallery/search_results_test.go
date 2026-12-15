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
	tt := newGalleryTester(t, func() { c := ui.Current(); c.SetTheme(theme.Theme(true)); renderSearchResults(d, 900, false) }, 920, 650)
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
	if d.Opened.Get() != last.Document() || r.Source.SelectedText() != "AnimateTo" || !tt.Focused("Original source") {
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
	if d.Palette.Open.Get() || d.Search.Query() != "定位" || len(d.Search.Results()) != 3 {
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
	d.Narrow.Set(true)
	tt.Frame()
	mustClick(t, tt, "Search files")
	if row, valid := d.Search.Selected(); !valid {
		t.Fatalf("before Down rows=%d loading=%v selected=%v", len(d.Search.Results()), d.Search.Loading(), row)
	}
	tt.Key(0, ui.KeyDown)
	selectedHit, selectedOK := d.Search.Selected()
	if !tt.Focused("Text matches") {
		t.Fatalf("down focus input=%v selected=%s/%v query=%q ran=%q", tt.Focused("Search files"), selectedHit.ID(), selectedOK, d.Search.Query(), d.Search.RanQuery())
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
	d.Narrow.Set(false)
	tt.Frame()
	tt.Advance(2 * time.Second)
	if tt.FrameRequested() {
		t.Fatal("host did not settle")
	}
}
func TestSearchResultsCatalogOwnersAndDisposal(t *testing.T) {
	e, ok := LookupCatalogCode("SearchResults-01")
	if !ok || e.Index != 451 || e.Topic != "search-results" {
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
	s := New()
	defer s.Close()
	detail := s.searchResultsSections()
	want := compiledExample("SearchResults-01")
	if detail.BuildCode != nil || detail.resolveCode() != want {
		t.Fatalf("SearchResults-01 code mismatch (dynamic=%v)", detail.BuildCode != nil)
	}
	if !strings.Contains(want, "model.Reader.Select(at.Start, at.End)") || !strings.Contains(want, "request.Query()") || !strings.Contains(want, "fmt.Sprintf") {
		t.Fatalf("usage drift:\n%s", want)
	}
}

func TestSearchResultsSuspendAndReplaceRequest(t *testing.T) {
	var family searchResultsFamily
	defer family.close()
	mounted := ui.NewSignal(true)
	tt := newGalleryTester(t, func() {
		ui.Show(mounted.Get, func() { renderSearchResults(family.demo(false), 900, false) })
	}, 920, 650)
	tt.SetLocale("en")
	d := family.demo(false)
	submit := func(q string) {
		mustClick(t, tt, "Search files")
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Type(q)
		tt.Key(0, ui.KeyEnter)
		if d.Pending.Peek() == nil || !d.Search.Loading() {
			t.Fatal("missing search request")
		}
	}
	submit("定位")
	first := d.Pending.Peek()
	// Release the native query caret before measuring the search and spinner timers.
	tt.SetFocused(false)
	tt.SetWindowHidden(true)
	if tt.Timers() != 0 {
		t.Fatalf("hidden search retained %d timers", tt.Timers())
	}
	tt.Advance(time.Second)
	if d.Pending.Peek() != first {
		t.Fatal("hidden search applied a reply")
	}
	tt.SetWindowHidden(false)
	tt.SetFocused(true)
	tt.Advance(300 * time.Millisecond)
	if d.Pending.Peek() != nil || len(d.Search.Results()) != 3 {
		t.Fatal("pending search failed to resume")
	}
	submit("AnimateTo")
	old := d.Pending.Peek()
	submit("no-such-match")
	if d.Search.Apply(old.request, old.batch) {
		t.Fatal("superseded request changed results")
	}
	tt.SetFocused(false)
	mounted.Set(false)
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatalf("unmounted search retained %d timers", tt.Timers())
	}
	tt.Advance(time.Second)
	mounted.Set(true)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if d.Search.Loading() || d.Search.RanQuery() != "no-such-match" || len(d.Search.Results()) != 0 {
		t.Fatal("return lost latest search owner")
	}
}
