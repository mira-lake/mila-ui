package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/codeblock"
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
	if !tt.Focused("Text matches") {
		t.Fatal("return did not restore list focus")
	}
	mustClick(t, tt, "Search and commands…")
	if !tt.Focused("Command palette") {
		t.Fatal("palette input focus")
	}
	if !tt.HasText(paletteCopy("en", "SearchEmpty")) {
		t.Error("empty palette omitted workspace search")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("定位")
	tt.Key(0, ui.KeyTab)
	tt.Advance(300 * time.Millisecond)
	if d.Palette.Open.Get() || d.Search.Query() != "定位" || len(d.Search.Results()) != 3 || !tt.Focused("Search files") {
		t.Fatal("palette did not hand same query to local search")
	}
	for _, row := range d.Search.Results() {
		at := row.Match()
		if row.Document().Text()[at.Start:at.End] != "定位" {
			t.Fatal("Unicode match not tied to source")
		}
	}
	mustClick(t, tt, "Search files")
	previous := d.reader(d.Search.Results()[0].Document()).State
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("no-such-match")
	tt.Key(0, ui.KeyEnter)
	tt.Advance(300 * time.Millisecond)
	if len(d.Search.Results()) != 0 || d.Search.Loading() {
		t.Fatal("direct query did not complete empty")
	}
	if len(previous.TextBackgrounds) != 0 || !tt.Focused("Search files") {
		t.Fatal("empty results retained marks or moved query focus")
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

func TestSearchResultsPreviewMarksAcceptedHits(t *testing.T) {
	d := newSearchResultsDemo()
	doc := searchresults.NewDocument("notes", "v1", "notes.md", "notes.md", "🧭定位定位")
	d.Documents = []*searchresults.Document{doc}
	tt := newGalleryTester(t, func() { renderSearchResults(d, 900, true) }, 920, 650)
	rows := d.query("定位")
	req := d.Search.Begin("定位")
	if len(rows) != 2 || !d.Search.Apply(req, searchresults.Batch{Results: rows[:1]}) {
		t.Fatal("missing partial batch")
	}
	tt.Frame()
	reader := d.reader(doc).State
	if len(reader.TextBackgrounds) != 1 || reader.SelectedText() != "定位" {
		t.Fatalf("partial preview marks = %+v, selection = %q", reader.TextBackgrounds, reader.SelectedText())
	}
	reader.Select(0, len("🧭"))
	if !d.Search.Apply(req, searchresults.Batch{Results: rows, Complete: true}) {
		t.Fatal("final batch rejected")
	}
	tt.Frame()
	marks := reader.TextBackgrounds
	if len(marks) != 2 || marks[0].Color == marks[1].Color || reader.SelectedText() != "🧭" {
		t.Fatalf("marks = %+v, manual selection = %q", marks, reader.SelectedText())
	}
	for i, hit := range rows {
		if at := hit.Match(); marks[i].Start != at.Start || marks[i].End != at.End {
			t.Fatalf("mark %d = %+v, want range %+v", i, marks[i], at)
		}
	}
	first, second := marks[0].Color, marks[1].Color
	d.Search.Select(rows[1].ID())
	tt.Frame()
	sel, at := reader.Selection(), rows[1].Match()
	if got := reader.TextBackgrounds; len(got) != 2 || got[0].Color != second || got[1].Color != first || sel.Anchor != at.Start || sel.Head != at.End {
		t.Fatalf("second hit marks = %+v, selection = %+v", got, reader.Selection())
	}
}

func TestSearchResultsPreviewMarkLifetime(t *testing.T) {
	d := newSearchResultsDemo()
	shown, dark := ui.NewSignal(true), ui.NewSignal(false)
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		ui.Watch(dark.Get, func(on, _ bool) { c.SetTheme(theme.Theme(on)) })
		ui.Show(shown.Get, func() { renderSearchResults(d, 900, true) })
	}, 920, 650)
	tt.Frame()
	rows := d.Search.Results()
	if len(rows) < 4 {
		t.Fatal("missing sample hits")
	}
	first := d.reader(rows[0].Document()).State
	if len(first.TextBackgrounds) == 0 || !d.Search.Select(rows[3].ID()) {
		t.Fatal("missing initial preview or second document")
	}
	tt.Frame()
	notes := d.reader(rows[3].Document()).State
	if len(first.TextBackgrounds) != 0 || len(notes.TextBackgrounds) == 0 {
		t.Error("marks did not follow the active document")
	}
	req := d.Search.Begin("CopyOffset")
	tt.Frame()
	if len(notes.TextBackgrounds) != 0 {
		t.Error("Begin left marks on the retired document")
	}
	if !d.Search.Apply(req, searchresults.Batch{Results: d.query(req.Query()), Complete: true}) {
		t.Fatal("replacement batch rejected")
	}
	tt.Frame()
	if len(first.TextBackgrounds) == 0 {
		t.Fatal("missing replacement marks")
	}
	first.Select(len("package"), 0)
	light := first.TextBackgrounds[0].Color
	dark.Set(true)
	tt.Frame()
	if len(first.TextBackgrounds) == 0 || first.TextBackgrounds[0].Color == light {
		t.Error("theme change lost or failed to recolor marks")
	}
	shown.Set(false)
	tt.Frame()
	if len(first.TextBackgrounds) != 0 {
		t.Error("unmount retained preview marks")
	}
	shown.Set(true)
	tt.Frame()
	d.IconTint.Set(theme.TintAmount(.8))
	tt.Frame()
	if sel := first.Selection(); len(first.TextBackgrounds) == 0 || sel.Anchor != len("package") || sel.Head != 0 {
		t.Fatalf("remounted marks = %+v, selection = %+v", first.TextBackgrounds, sel)
	}
	d.Search.Reset()
	tt.Frame()
	if len(first.TextBackgrounds) != 0 {
		t.Error("reset retained preview marks")
	}
}

func TestSearchResultsCatalogOwnersAndDisposal(t *testing.T) {
	e, ok := LookupCatalogCode("SearchResults-01")
	if !ok || e.Topic != "search-results" {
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

func TestSearchResultsPaletteShortcutScopedToSpecimen(t *testing.T) {
	t.Run("navigating from catalog does not hijack global toolbar shortcut", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components")
		tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		s.RestoreBrowserLocation("#components/SearchResults-01")
		tt.Frame()

		if btn, ok := tt.AccessByRole(ui.RoleButton, "Dark"); ok {
			tt.ClickAt(btn.Bounds.Center())
			tt.Frame()
		}
		tt.Key(ui.Ctrl, ui.KeyK)
		tt.Frame()
		srOpen := s.SearchResults.Form != nil && s.SearchResults.Form.Palette.Open != nil && s.SearchResults.Form.Palette.Open.Peek()
		if !s.Browser.Palette.Open.Peek() || srOpen {
			t.Fatalf("Ctrl+K from global chrome: browserPalette=%v searchResultsPalette=%v, want true/false",
				s.Browser.Palette.Open.Peek(), srOpen)
		}
	})

	t.Run("direct specimen route opens local palette when focused inside and blocks stacking", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/SearchResults-01")
		tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		s.SearchResults.Form.Search.FocusQuery()
		tt.Frame()
		tt.Key(ui.Ctrl, ui.KeyK)
		tt.Frame()
		srOpen := s.SearchResults.Form != nil && s.SearchResults.Form.Palette.Open != nil && s.SearchResults.Form.Palette.Open.Peek()
		if !srOpen || s.Browser.Palette.Open.Peek() {
			t.Fatalf("Ctrl+K focused inside SearchResults: browserPalette=%v searchResultsPalette=%v, want false/true",
				s.Browser.Palette.Open.Peek(), srOpen)
		}

		s.openBrowserPalette()
		tt.Frame()
		if s.Browser.Palette.Open.Peek() {
			t.Fatal("openBrowserPalette stacked the global palette over an open SearchResults palette")
		}
	})
}

func renderSearchResults(d *searchResultsDemo, width float32, reduced bool) {
	var policy ui.Reader[bool]
	if reduced {
		policy = ui.NewSignal(true)
	}
	renderSearchResultsWithStyle(d, width, policy, codeblock.CodeStyleAuto, nil)
}

func TestSearchResultsSourceReturnAdvances(t *testing.T) {
	for _, narrow := range []bool{false, true} {
		d := newSearchResultsDemo()
		d.Narrow.Set(narrow)
		tt := newGalleryTester(t, func() { renderSearchResults(d, 900, true) }, 920, 650)
		tt.SetLocale("en")
		tt.Frame()
		rows := d.Search.Results()
		mustClick(t, tt, "Search files")
		tt.Key(0, ui.KeyDown)
		if narrow {
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
		}
		mustClick(t, tt, "Open source ↗")
		mustClick(t, tt, "← Search results")
		tt.Key(0, ui.KeyDown)
		if got, ok := d.Search.Selected(); !ok || got.ID() != rows[1].ID() {
			t.Errorf("narrow=%t: first Down after return selected %q", narrow, got.ID())
		}
		tt.Close()
	}
}

func TestSearchPreviewUsesHitContext(t *testing.T) {
	d := newSearchResultsDemo()
	tt := newGalleryTester(t, func() { renderSearchResults(d, 900, true) }, 920, 650)
	tt.Frame()
	doc := d.Documents[0]
	reader := d.reader(doc)
	first, _ := reader.State.VisibleLines()
	if y, top := reader.State.ScrollY(), reader.State.LineTop(first); y != top {
		t.Errorf("clipped first line %d: scroll %v, line top %v", first, y, top)
	}
	if !reader.State.NoStickyScroll || reader.Source.NoStickyScroll {
		t.Fatal("only the compact preview should omit pinned headers")
	}
}
