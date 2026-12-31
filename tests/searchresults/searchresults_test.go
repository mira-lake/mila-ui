package searchresults_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/searchresults"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func hits(t testing.TB, doc *searchresults.Document, q string) []searchresults.Result {
	t.Helper()
	var rows []searchresults.Result
	for _, at := range searchresults.Find(doc.Text(), q) {
		r, err := searchresults.NewResult(fmt.Sprintf("%s:%d", doc.ID(), at.Start), doc, at)
		if err != nil {
			t.Fatal(err)
		}
		rows = append(rows, r)
	}
	return rows
}
func TestCoordinatesAndExcerpts(t *testing.T) {
	doc := searchresults.NewDocument("a", "1", "copy.go", "src/中文/copy.go", "header\r\n中文 🧭 İK 定位\r\n"+strings.Repeat("长", 70)+"定位 定位\r\n")
	rows := hits(t, doc, "定位")
	if len(rows) != 3 {
		t.Fatalf("hits=%d", len(rows))
	}
	line, col := rows[0].Position()
	if line != 2 || col != 9 {
		t.Fatalf("position=%d:%d", line, col)
	}
	for _, r := range rows {
		at := r.Match()
		if doc.Text()[at.Start:at.End] != "定位" {
			t.Fatal("source range corrupted")
		}
		snippet, local := r.Snippet()
		if snippet[local.Start:local.End] != "定位" {
			t.Fatal("excerpt range corrupted")
		}
	}
	if len(searchresults.Find("K k K İ i 🧭", "k")) != 3 || len(searchresults.Find(doc.Text(), "")) != 0 || len(searchresults.Find("a.*b", ".*")) != 1 {
		t.Fatal("literal folding/empty semantics")
	}
	for _, at := range []searchresults.Range{{Start: 0, End: 0}, {Start: -1, End: 2}, {Start: 8, End: 9}, {Start: 0, End: 9999}} {
		if _, err := searchresults.NewResult("bad", doc, at); err == nil {
			t.Fatalf("accepted invalid range %+v", at)
		}
	}
}
func TestEqualDocumentValuesAcrossIndexSizes(t *testing.T) {
	for _, text := range []string{"small", strings.Repeat("字号", 1000)} {
		a := searchresults.NewDocument("id", "v", "title", "path", text)
		b := searchresults.NewDocument("id", "v", "title", "path", text)
		if *a != *b {
			t.Fatal("equal document contents compared differently")
		}
	}
}

func TestPositionsAcrossUnicodeCheckpointsAndLineBreaks(t *testing.T) {
	source := strings.Repeat("x", 1022) + "🧭K\r\n" + strings.Repeat("界", 1025) + "\rEnd"
	doc := searchresults.NewDocument("id", "v1", "title", "path", source)
	text := doc.Text()
	// A host may prepare results in any order, including a match starting on LF.
	for _, query := range []string{"End", "界", "\nE", "k\n", "🧭"} {
		matches := searchresults.Find(text, query)
		if len(matches) == 0 {
			t.Fatalf("no match for %q", query)
		}
		slices.Reverse(matches)
		for _, at := range matches {
			r, err := searchresults.NewResult("r", doc, at)
			if err != nil {
				t.Fatal(err)
			}
			line, col := r.Position()
			prefix := text[:at.Start]
			start := strings.LastIndexByte(prefix, '\n') + 1
			if line != 1+strings.Count(prefix, "\n") || col != 1+utf8.RuneCountInString(prefix[start:]) {
				t.Fatalf("%q at %d: wrong position %d:%d", query, at.Start, line, col)
			}
		}
	}
	if got := searchresults.Find("KKkKk", "kk"); !slices.Equal(got, []searchresults.Range{{Start: 0, End: 4}, {Start: 4, End: 8}}) {
		t.Fatalf("nonoverlapping folded ranges = %v", got)
	}
}

func TestRequestAdoptionAndVersionedSelection(t *testing.T) {
	a := searchresults.NewDocument("a", "v1", "same.go", "a/same.go", "hit hit")
	b := searchresults.NewDocument("b", "v1", "same.go", "b/same.go", "hit")
	rows := append(hits(t, a, "hit"), hits(t, b, "hit")...)
	var s, other searchresults.State
	old := s.Begin("hit")
	current := s.Begin("hit")
	if s.Apply(old, searchresults.Batch{Results: rows, Complete: true}) || other.Apply(current, searchresults.Batch{Results: rows}) {
		t.Fatal("stale/cross-instance accepted")
	}
	if !s.Apply(current, searchresults.Batch{Results: rows}) || !s.Loading() {
		t.Fatal("partial receipt")
	}
	s.Select(rows[1].ID())
	selected, _ := s.Selected()
	if selected.Match().Start != 4 || selected.Document() != a {
		t.Fatal("same-file hit identity")
	}
	reordered := []searchresults.Result{rows[2], rows[1]}
	if !s.Apply(current, searchresults.Batch{Results: reordered, Complete: true}) {
		t.Fatal("replace")
	}
	selected, _ = s.Selected()
	if selected.ID() != rows[1].ID() {
		t.Fatal("reorder changed selection")
	}
	if s.Apply(current, searchresults.Batch{Results: rows}) {
		t.Fatal("completed receipt overwritten")
	}
	r := s.Begin("hit")
	s.SetQuery("changed")
	if s.Apply(r, searchresults.Batch{Results: rows}) {
		t.Fatal("edited input accepted old results")
	}
	s.SetQuery(r.Query())
	if s.Apply(r, searchresults.Batch{Results: rows}) {
		t.Fatal("reverting an observed edit revived its retired receipt")
	}
	r = s.Begin("hit")
	if s.Apply(r, searchresults.Batch{Results: []searchresults.Result{rows[0], rows[0]}}) {
		t.Fatal("duplicate IDs")
	}
	newer := searchresults.NewDocument("a", "v2", "same.go", "a/same.go", "hit changed")
	if s.Apply(r, searchresults.Batch{Results: append(rows[:1:1], hits(t, newer, "hit")...)}) {
		t.Fatal("mixed document versions")
	}
	if !s.Apply(r, searchresults.Batch{Results: rows[:1], Complete: true}) {
		t.Fatal("valid batch")
	}
	r = s.Begin("hit")
	s.Apply(r, searchresults.Batch{Results: rows})
	s.Select(rows[2].ID())
	s.Apply(r, searchresults.Batch{Results: rows[:2], Complete: true})
	selected, _ = s.Selected()
	if selected.ID() != rows[1].ID() {
		t.Fatal("deleted selection did not choose nearest neighbor")
	}
	r = s.Begin("hit")
	s.Reset()
	s.Begin("hit")
	if s.Apply(r, searchresults.Batch{Results: rows}) {
		t.Fatal("retired lifetime accepted receipt")
	}
}
func TestNativeSelectionRevealScrollAndIntents(t *testing.T) {
	doc := searchresults.NewDocument("a", "v1", "copy.go", "a/long/path/copy.go", strings.Repeat("// unchanged\n", 80)+"// 中文 🧭 hit hit\n")
	rows := hits(t, doc, "hit")
	var s searchresults.State
	s.Apply(s.Begin("hit"), searchresults.Batch{Results: rows, Complete: true})
	reader := editor.State{Buffer: editor.NewBuffer(doc.Text()), ReadOnly: true, SoftWrap: true, KeepScrollbars: true}
	var searches, opens int
	width := ui.NewSignal(float32(900))
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(true))
		searchresults.Panel(&s, searchresults.Options{OnSearch: func(r searchresults.Request) { searches++ }, OnOpen: func(r searchresults.Result) { opens++ }, Preview: func(p searchresults.Preview) ui.Element {
			p.OnReveal(nil)
			p.OnReveal(func(r searchresults.Result) {
				m := r.Match()
				reader.Select(m.Start, m.End)
				reader.Refresh()
			})
			return codeeditor.CodeEditor(&reader, codeeditor.Options{Title: prop.Str(doc.Title()), Label: prop.Str("preview"), Height: 240})
		}}).Style(style.Width(width.Get))
	}, testkit.WithSize(900, 520), testkit.WithoutTheme())
	tt.SetLocale("en")
	tt.Frame()
	if reader.SelectedText() != "hit" || reader.ScrollY() == 0 {
		t.Fatal("native reader failed to reveal distant match")
	}
	reader.SetScrollY(0)
	for i := 0; i < 5; i++ {
		tt.Frame()
	}
	if reader.ScrollY() != 0 {
		t.Fatal("manual scroll pulled back")
	}
	if err := tt.Click("Search files"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	chosen, _ := s.Selected()
	if chosen.ID() != rows[1].ID() || reader.Selection().Anchor != rows[1].Match().Start || opens != 0 {
		t.Fatalf("native list selected=%s want=%s reader=%+v want=%+v opens=%d", chosen.ID(), rows[1].ID(), reader.Selection(), rows[1].Match(), opens)
	}
	tt.Key(0, ui.KeyDown)
	chosen, _ = s.Selected()
	if chosen.ID() != rows[1].ID() {
		t.Fatal("end wrapped")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !tt.Focused("preview") {
		t.Fatal("Enter did not focus native reader")
	}
	tt.Key(ui.Ctrl, ui.KeyC)
	if tt.Clipboard() != "hit" {
		t.Fatal("native readonly selection copy")
	}
	tt.Type("changed")
	if reader.Buffer.String() != doc.Text() {
		t.Fatal("readonly preview changed source")
	}
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("Text matches") || reader.SelectedText() != "hit" {
		t.Fatal("Escape did not return to results with the native selection intact")
	}
	tt.Key(ui.Alt, ui.KeyEnter)
	if opens != 1 {
		t.Fatal("explicit open intent")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Type("new query")
	tt.Key(0, ui.KeyEnter)
	if searches != 1 {
		t.Fatalf("query submit intent calls=%d input=%v list=%v reader=%v query=%q", searches, tt.Focused("Search files"), tt.Focused("Text matches"), tt.Focused("preview"), s.Query())
	}
	request := s.Begin("hit")
	s.Apply(request, searchresults.Batch{Results: rows})
	tt.Frame()
	reader.SetScrollY(0)
	s.Apply(request, searchresults.Batch{Results: rows, Complete: true})
	tt.Frame()
	if reader.ScrollY() != 0 {
		t.Fatal("unchanged final batch repeated source reveal")
	}
	request = s.Begin("hit")
	s.Apply(request, searchresults.Batch{Results: rows})
	s.Select(rows[1].ID())
	tt.Frame()
	s.Apply(request, searchresults.Batch{Results: rows[:1], Complete: true})
	tt.Frame()
	if got, ok := s.Selected(); !ok || got.ID() != rows[0].ID() {
		t.Fatal("native row deletion lost fallback selection")
	}
	s.Apply(s.Begin("hit"), searchresults.Batch{Results: rows, Complete: true})
	width.Set(420)
	tt.Frame()
	if err := tt.Click("Search files"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if reader.Buffer.String() != doc.Text() {
		t.Fatal("resize replaced original buffer")
	}
	reader.Font.Size = 18
	reader.SoftWrap = true
	reader.Refresh()
	s.Select(rows[1].ID())
	tt.Frame()
	top := reader.LineTop(reader.CursorPos().Line)
	if reader.Selection().Anchor != rows[1].Match().Start || top < reader.ScrollY() || top >= reader.ScrollY()+reader.ViewportHeight() {
		t.Fatal("font/wrap change lost measured native reveal")
	}

	tt.Key(0, ui.KeyEscape)
	width.Set(900)
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("stationary component keeps requesting frames")
	}
}

func benchmarkSearchResults(b *testing.B, n int, mode string) {
	queries := [2]string{"hit", "run"}
	var batches [2]searchresults.Batch
	for i, query := range queries {
		title := query + ".go"
		doc := searchresults.NewDocument(query, "1", title, "ui/"+title, query)
		rows := make([]searchresults.Result, n)
		for j := range rows {
			rows[j], _ = searchresults.NewResult(fmt.Sprintf("%s-%d", query, j), doc, searchresults.Range{Start: 0, End: len(query)})
		}
		batches[i] = searchresults.Batch{Results: rows, Complete: mode != "SameRequestPartial"}
	}

	var s searchresults.State
	defer s.Reset()
	req := s.Begin(queries[0])
	if !s.Apply(req, batches[0]) {
		b.Fatal("initial batch rejected")
	}
	tt := testkit.New(b, func() { searchresults.Panel(&s, searchresults.Options{Width: 900}) },
		testkit.WithSize(900, 500), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt.Advance(time.Second)
	tt.Frame()
	b.ReportAllocs()
	if !tt.HasText(queries[0] + ".go") {
		b.Fatal("initial results did not render")
	}
	if mode == "WarmFrame" {
		for b.Loop() {
			tt.Frame()
		}
		return
	}

	// Applying another partial response preserves the request. Beginning
	// even the same query creates a new search identity.
	idx := 0
	apply := func() {
		if mode == "AlternateUpdate" {
			idx ^= 1
		}
		if mode != "SameRequestPartial" {
			req = s.Begin(queries[idx])
		}
		if !s.Apply(req, batches[idx]) {
			b.Fatal("batch rejected")
		}
		tt.Frame()
	}
	check := func() {
		b.Helper()
		sel, ok := s.Selected()
		if !ok || sel.ID() != batches[idx].Results[0].ID() || s.RanQuery() != queries[idx] {
			b.Fatalf("batch did not reach active search: query=%q selection=%q", s.RanQuery(), sel.ID())
		}
		if s.Loading() != (mode == "SameRequestPartial") || !tt.HasText(queries[idx]+".go") ||
			mode == "AlternateUpdate" && tt.HasText(queries[1-idx]+".go") {
			b.Fatalf("unexpected panel for query %q, loading=%t", queries[idx], s.Loading())
		}
	}
	for range 2 {
		apply()
		check()
	}
	before := tt.Stats().Made
	for b.Loop() {
		apply()
	}
	check()
	b.ReportMetric(float64(tt.Stats().Made-before)/float64(b.N), "nodes/op")
}

func BenchmarkSearchResultsWarmFrame(b *testing.B) {
	for _, n := range []int{30, 5000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) { benchmarkSearchResults(b, n, "WarmFrame") })
	}
}

func BenchmarkSearchResultsAlternateUpdate(b *testing.B) {
	for _, n := range []int{30, 5000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) { benchmarkSearchResults(b, n, "AlternateUpdate") })
	}
}

func BenchmarkSearchResultsEqualReemit(b *testing.B) {
	for _, n := range []int{30, 5000} {
		for _, mode := range []string{"SameRequestPartial", "SameQueryBegin"} {
			b.Run(fmt.Sprintf("%d/%s", n, mode), func(b *testing.B) { benchmarkSearchResults(b, n, mode) })
		}
	}
}

func TestFadePaintsWithoutViewLoop(t *testing.T) {
	for _, mode := range []struct {
		name          string
		local, system bool
	}{
		{name: "normal"},
		{name: "instance", local: true},
		{name: "system", system: true},
	} {
		t.Run(mode.name, func(t *testing.T) {
			reveal := ui.NewSignal(uint64(0))
			builds := 0
			tt := testkit.New(t, func() {
				builds++
				buildBox := func() {
					e := ui.Box().Style(style.Size(120, 60), style.Background(style.RGB(90, 120, 150)))
					searchresults.FadePreview(e, reveal.Get)
				}
				if mode.local {
					theme.WithReducedMotion(ui.NewSignal(true), buildBox)
				} else {
					buildBox()
				}
			}, testkit.WithSize(160, 80), testkit.WithReduceMotion(mode.system))
			settled := tt.Image().RGBAAt(20, 20)
			before := builds
			reveal.Set(1)
			tt.Frame()
			if mode.local || mode.system {
				if builds != before || tt.FrameRequested() || tt.Image().RGBAAt(20, 20) != settled {
					t.Fatal("reduced reveal faded or requested an extra frame")
				}
				return
			}
			if !tt.FrameRequested() || tt.Image().RGBAAt(20, 20) == settled {
				t.Fatal("normal reveal did not start a fade")
			}
			before = builds
			tt.Advance(40 * time.Millisecond)
			if builds != before {
				t.Fatalf("pose fade rebuilt view: %d -> %d", before, builds)
			}
			tt.Advance(time.Second)
			if tt.FrameRequested() || tt.Image().RGBAAt(20, 20) != settled {
				t.Fatal("fade did not settle")
			}
		})
	}
}

func TestEscapeStaysInsideOuterDialog(t *testing.T) {
	var s searchresults.State
	doc := searchresults.NewDocument("a", "1", "copy.go", "ui/copy.go", "hit")
	s.Apply(s.Begin("hit"), searchresults.Batch{Results: hits(t, doc, "hit"), Complete: true})
	opened := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		ui.DialogBase(opened, func(_, panel ui.Element) {
			panel.Style(style.Size(740, 520))
			searchresults.Panel(&s, searchresults.Options{Width: 720})
		})
	}, testkit.WithSize(800, 600))
	tt.SetLocale("en")
	if err := tt.Click("Search files"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEscape)
	if !opened.Peek() || !tt.Focused("Search files") {
		t.Fatal("result Escape escaped its scope")
	}
}

func TestHoverDoesNotImpersonateCurrentMatch(t *testing.T) {
	for _, options := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		app := theme.NewAppearance(options)
		tok := app.Tokens()
		doc := searchresults.NewDocument("a", "1", "copy.go", "ui/copy.go", "hit\nhit")
		rows := hits(t, doc, "hit")
		var s searchresults.State
		s.Apply(s.Begin("hit"), searchresults.Batch{Results: rows, Complete: true})
		tt := testkit.New(t, func() {
			ui.Current().SetTheme(app.Theme)
			searchresults.Panel(&s, searchresults.Options{Width: 900})
		}, testkit.WithSize(900, 500), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
		first, ok := tt.Find("copy.go · ui/copy.go · 1:1")
		if !ok {
			t.Fatal("first row missing")
		}
		second, ok := tt.Find("copy.go · ui/copy.go · 2:1")
		if !ok {
			t.Fatal("second row missing")
		}
		tt.MoveTo(ui.Point{X: second.X + 5, Y: second.Y + 20})
		tt.Advance(time.Second)
		img := tt.Image()
		current := img.RGBAAt(int(first.X+5), int(first.Y+20))
		hovered := img.RGBAAt(int(second.X+5), int(second.Y+20))
		if current == hovered {
			t.Fatalf("%+v: hovered row looks identical to current match", options)
		}
		if current.R != tok.Selection.Mark.R || current.G != tok.Selection.Mark.G || current.B != tok.Selection.Mark.B {
			t.Errorf("%+v: selected marker = %v, want %v", options, current, tok.Selection.Mark)
		}
		if selected, _ := s.Selected(); selected.ID() != rows[0].ID() {
			t.Fatal("hover changed selection")
		}
	}
}

func TestStateHintsRetryAndPreviewIdentity(t *testing.T) {
	doc := searchresults.NewDocument("a", "1", "copy.go", "nested/original/copy.go", "hit\nhit")
	rows := hits(t, doc, "hit")
	var s searchresults.State
	submissions := 0
	tt := testkit.New(t, func() {
		searchresults.Panel(&s, searchresults.Options{Width: 430, OnSearch: func(searchresults.Request) { submissions++ }, OnOpen: func(searchresults.Result) {}})
	}, testkit.WithSize(450, 500), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	request := s.Begin("hit")
	tt.Frame()
	if !tt.HasText("Searching “hit”…") {
		t.Fatal("empty loading pretended to know its count")
	}
	assertNoNavigation := func() {
		t.Helper()
		text := strings.Join(tt.Texts(), " ")
		if strings.Contains(text, "Enter Preview") || strings.Contains(text, "Alt+Enter") || strings.Contains(text, "Select a match") {
			t.Fatal("unavailable navigation advertised")
		}
	}
	assertNoNavigation()
	s.Apply(request, searchresults.Batch{Error: "Source unavailable"})
	tt.Frame()
	assertNoNavigation()
	if err := tt.Click("Retry search"); err != nil {
		t.Fatal(err)
	}
	if submissions != 1 || !s.Loading() || !tt.Focused("Search files") {
		t.Fatal("retry did not emit exactly one fresh search")
	}
	s.Apply(s.Begin("hit"), searchresults.Batch{Results: rows, Complete: true})
	tt.Frame()
	if err := tt.Click("Search files"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText(doc.Path()) || !tt.HasText("1 / 2") {
		t.Fatal("narrow preview lost source identity")
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Enter Preview"); ok {
		t.Fatal("reader hints describe a hidden list")
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Esc Back to results"); !ok || !tt.HasText("Back to results") {
		t.Fatal("reader hint lost its full action label")
	}
	s.Apply(s.Begin("hit"), searchresults.Batch{Complete: true})
	tt.Frame()
	assertNoNavigation()
	if !tt.HasText("No matching text. Try another query.") {
		t.Fatal("empty replacement stayed in an unavailable reader")
	}
}

func TestNarrowPreviewKeepsPartialSearchStatus(t *testing.T) {
	doc := searchresults.NewDocument("a", "1", "copy.go", "ui/copy.go", "hit\nhit")
	rows := hits(t, doc, "hit")
	var s searchresults.State
	request := s.Begin("hit")
	if !s.Apply(request, searchresults.Batch{Results: rows[:1]}) {
		t.Fatal("partial receipt rejected")
	}
	builds := 0
	tt := testkit.New(t, func() {
		builds++
		searchresults.Panel(&s, searchresults.Options{
			Width: 430,
			Preview: func(p searchresults.Preview) ui.Element {
				return ui.Box().Style(style.Height(p.Height)).Role(ui.RoleGroup).Label("Reader").TabStop(true)
			},
		})
	}, testkit.WithSize(900, 500), testkit.WithoutTheme())
	tt.SetLocale("en")
	if err := tt.Click("Search files"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if !tt.Focused("Reader") {
		t.Fatal("narrow result did not focus the reader")
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, "1 matches · Searching “hit”…"); !ok {
		t.Fatal("partial search status disappeared while reading a result")
	}
	tt.Advance(150 * time.Millisecond)
	before, start := builds, tt.Stats()
	tt.Advance(45 * time.Millisecond)
	end := tt.Stats()
	if builds != before || start.Made != end.Made || start.Measured != end.Measured || start.Arranged != end.Arranged || !tt.FrameRequested() && tt.Timers() == 0 {
		t.Fatal("loading spinner did not stay paint-only while reading")
	}
	if !s.Apply(request, searchresults.Batch{Results: rows, Complete: true}) {
		t.Fatal("final receipt rejected")
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleStatus, "2 matches for “hit”"); !ok {
		t.Fatal("final match count disappeared while reading a result")
	}
	if r, ok := s.Selected(); !ok || r.ID() != rows[0].ID() || !tt.Focused("Reader") {
		t.Fatal("final receipt changed the active reader")
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("reader kept scheduling frames after search completion")
	}
}

func TestNarrowListKeepsAllLocalizedKeyHintsVisible(t *testing.T) {
	for _, sample := range []struct {
		locale string
		hints  []string
	}{
		{"en", []string{"↓ Results", "↑ ↓ Browse", "Enter Preview", "Alt+Enter Open"}},
		{"zh-Hans", []string{"↓ 结果", "↑ ↓ 浏览", "Enter 预览", "Alt+Enter 打开"}},
	} {
		for _, width := range []float32{320, 430} {
			t.Run(fmt.Sprintf("%s/%g", sample.locale, width), func(t *testing.T) {
				doc := searchresults.NewDocument("a", "1", "copy.go", "ui/copy.go", "hit")
				var s searchresults.State
				s.Apply(s.Begin("hit"), searchresults.Batch{Results: hits(t, doc, "hit"), Complete: true})
				tt := testkit.New(t, func() {
					searchresults.Panel(&s, searchresults.Options{
						Width: width, OnOpen: func(searchresults.Result) {},
					})
				}, testkit.WithSize(900, 500), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
				tt.SetLocale(sample.locale)
				for _, hint := range sample.hints {
					entry, ok := tt.AccessByRole(ui.RoleGroup, hint)
					if !ok || entry.Offscreen || entry.Bounds.W <= 0 || entry.Bounds.X+entry.Bounds.W > width || entry.Bounds.Y+entry.Bounds.H > 460 {
						t.Fatalf("hint %q is missing or outside the panel: %+v", hint, entry)
					}
				}
			})
		}
	}
}

func TestSnapshotCoordinatesSurviveNativeBufferNormalization(t *testing.T) {
	doc := searchresults.NewDocument("a", "1", "notes", "notes", "中文\r\r\n🧭 hit\rkept\r\n")
	buffer := editor.NewBuffer(doc.Text())
	if got, want := buffer.String(), doc.Text(); got != want {
		t.Fatalf("native buffer %q differs from snapshot %q", got, want)
	}
	rows := hits(t, doc, "\n🧭 HIT")
	if len(rows) != 1 {
		t.Fatalf("multiline matches = %d", len(rows))
	}
	reader := editor.State{Buffer: buffer, ReadOnly: true}
	at := rows[0].Match()
	reader.Select(at.Start, at.End)
	if got := reader.SelectedText(); got != "\n🧭 hit" {
		t.Fatalf("native selection = %q", got)
	}
	if got := doc.Text(); got != "中文\n\n🧭 hit\nkept\n" {
		t.Fatalf("snapshot lost a native logical line: %q", got)
	}
}

func TestNativeResultsPreserveSelectionAndScrollAcrossReceipts(t *testing.T) {
	doc := searchresults.NewDocument("a", "1", "results", "results", strings.Repeat("hit\n", 30))
	rows := hits(t, doc, "hit")
	var s searchresults.State
	req := s.Begin("hit")
	s.Apply(req, searchresults.Batch{Results: rows})
	tt := testkit.New(t, func() {
		searchresults.Panel(&s, searchresults.Options{Width: 900})
	}, testkit.WithSize(900, 500), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	// Removing the first hit keeps its numeric index but changes its identity.
	s.Apply(req, searchresults.Batch{Results: rows[1:]})
	tt.Frame()
	if got, ok := s.Selected(); !ok || got.ID() != rows[1].ID() {
		t.Fatalf("native fallback = %q, want %q", got.ID(), rows[1].ID())
	}

	list, ok := tt.Find("Text matches")
	if !ok {
		t.Fatal("results list missing")
	}
	tt.Wheel(ui.Point{X: list.X + 30, Y: list.Y + 40}, 0, 700, false, 0)
	tt.Advance(time.Second)
	const scrolled = "results · results · 11:1"
	before, ok := tt.Find(scrolled)
	if !ok || before.Y < list.Y || before.Y >= list.Y+list.H {
		t.Fatalf("scroll did not bring the expected row into view: %+v (list %+v)", before, list)
	}
	s.Apply(req, searchresults.Batch{Results: rows[1:], Complete: true})
	tt.Frame()
	after, ok := tt.Find(scrolled)
	if !ok || after.Y != before.Y {
		t.Fatalf("unchanged completion moved a manually scrolled list: before=%+v after=%+v", before, after)
	}
}

func TestNativeWidePointerAndNarrowFocusRecovery(t *testing.T) {
	doc := searchresults.NewDocument("a", "1", "notes", "notes", "hit\nhit")
	rows := hits(t, doc, "hit")
	var s searchresults.State
	req := s.Begin("hit")
	s.Apply(req, searchresults.Batch{Results: rows})
	var reader editor.State
	reader.Buffer = editor.NewBuffer(doc.Text())
	reader.ReadOnly = true
	width := ui.NewSignal(float32(900))
	tt := testkit.New(t, func() {
		searchresults.Panel(&s, searchresults.Options{
			Preview: func(p searchresults.Preview) ui.Element {
				return codeeditor.CodeEditor(&reader, codeeditor.Options{Label: prop.Str("preview"), Height: 220})
			},
		}).Style(style.Width(width.Get))
	}, testkit.WithSize(900, 500), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	row, ok := tt.Find("notes · notes · 2:1")
	if !ok {
		t.Fatal("second row missing")
	}
	tt.ClickAt(ui.Point{X: row.X + 20, Y: row.Y + 20})
	if got, ok := s.Selected(); !ok || got.ID() != rows[1].ID() || !tt.Focused("Text matches") {
		t.Fatalf("single click should select and keep list focus, got %q", got.ID())
	}
	tt.Advance(20 * time.Millisecond)
	tt.ClickCount(ui.Point{X: row.X + 20, Y: row.Y + 20}, 2)
	if !tt.Focused("preview") {
		t.Error("double click did not focus the wide preview")
	}
	// Direct reader focus also needs to survive a resize, without another Enter.
	if err := tt.Click("preview"); err != nil {
		t.Fatal(err)
	}
	width.Set(420)
	tt.Frame()
	if !tt.Focused("preview") {
		t.Error("width threshold hid the focused reader")
	}
	s.Apply(req, searchresults.Batch{Complete: true})
	tt.Frame()
	if !tt.Focused("Search files") {
		t.Error("empty receipt did not restore query focus")
	}
}

func TestControlsOnlyNarrowPreviewCanReturnWithKeyboard(t *testing.T) {
	doc := searchresults.NewDocument("a", "1", "notes", "notes", "hit")
	var s searchresults.State
	s.Apply(s.Begin("hit"), searchresults.Batch{Results: hits(t, doc, "hit"), Complete: true})
	tt := testkit.New(t, func() {
		searchresults.Panel(&s, searchresults.Options{Width: 430})
	}, testkit.WithSize(900, 500), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	if err := tt.Click("Search files"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("Text matches") {
		t.Fatal("Escape in a controls-only preview did not return to the list")
	}
	row, ok := tt.Find("notes · notes · 1:1")
	if !ok {
		t.Fatal("row missing after returning")
	}
	tt.ClickAt(ui.Point{X: row.X + 20, Y: row.Y + 20})
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Esc Back to results"); !ok {
		t.Fatal("single click did not enter the narrow preview")
	}
	if err := tt.Click("Search files"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("Text matches") {
		t.Fatal("Down from the query should restore a hidden narrow list")
	}
}

func TestBlackAppearanceKeepsPureBlackRowInteriors(t *testing.T) {
	doc := searchresults.NewDocument("a", "1", "copy.go", "ui/copy.go", "hit\nhit")
	rows := hits(t, doc, "hit")
	var s searchresults.State
	s.Apply(s.Begin("hit"), searchresults.Batch{Results: rows, Complete: true})
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(app.Theme)
		searchresults.Panel(&s, searchresults.Options{Width: 900})
	}, testkit.WithSize(900, 500), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	first, ok := tt.Find("copy.go · ui/copy.go · 1:1")
	if !ok {
		t.Fatal("first row missing")
	}
	second, ok := tt.Find("copy.go · ui/copy.go · 2:1")
	if !ok {
		t.Fatal("second row missing")
	}
	tt.MoveTo(ui.Point{X: second.X + 20, Y: second.Y + 20})
	tt.Advance(time.Second)
	img := tt.Image()
	// Selected row uses Selection.Surface while unselected hovered row uses Surface.Hover
	// (distinct from both pure black Canvas and Selection.Surface).
	tok := app.Tokens()
	wantSel := color.RGBA{R: tok.Selection.Surface.R, G: tok.Selection.Surface.G, B: tok.Selection.Surface.B, A: 255}
	wantHov := color.RGBA{R: tok.Surface.Hover.R, G: tok.Surface.Hover.G, B: tok.Surface.Hover.B, A: 255}
	if px := img.RGBAAt(int(first.X+first.W-20), int(first.Y+32)); px != wantSel {
		t.Fatalf("OLED selected row interior = %+v, want %+v", px, wantSel)
	}
	if px := img.RGBAAt(int(second.X+second.W-20), int(second.Y+32)); px != wantHov {
		t.Fatalf("OLED hovered row interior = %+v, want Surface.Hover %+v", px, wantHov)
	}
	// Selected row draws a visible leading indicator at X+4..X+5; hovered row does not.
	selBar := img.RGBAAt(int(first.X+5), int(first.Y+20))
	hovBar := img.RGBAAt(int(second.X+5), int(second.Y+20))
	if selBar == hovBar {
		t.Fatalf("OLED selected indicator did not distinguish from hovered row: %+v", selBar)
	}
}

func TestPanelInvalidDimensionsUseDefaults(t *testing.T) {
	var s searchresults.State
	tt := testkit.New(t, func() {
		searchresults.Panel(&s, searchresults.Options{}).Label("Search panel")
	}, testkit.WithSize(680, 540))
	baseline, ok := tt.Find("Search panel")
	if !ok {
		t.Fatal("default search panel missing")
	}
	for _, invalid := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		var st searchresults.State
		cur := testkit.New(t, func() {
			searchresults.Panel(&st, searchresults.Options{Width: invalid, Height: invalid}).Label("Search panel")
		}, testkit.WithSize(680, 540))
		got, ok := cur.Find("Search panel")
		if !ok || got != baseline {
			t.Fatalf("dimension %v produced %+v, default bounds %+v", invalid, got, baseline)
		}
	}
}

func TestPanelDisabledContract(t *testing.T) {
	doc := searchresults.NewDocument("a", "1", "copy.go", "ui/copy.go", "hit\nhit")
	rows := hits(t, doc, "hit")
	makeState := func() *searchresults.State {
		st := new(searchresults.State)
		req := st.Begin("hit")
		st.Apply(req, searchresults.Batch{Results: rows, Complete: true})
		return st
	}
	states := []*searchresults.State{makeState(), makeState()}
	phase := 0
	var (
		active *searchresults.State
		fires  int
	)
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			active = states[phase]
			phase++
			return searchresults.Panel(active, searchresults.Options{
				Width:    320,
				Height:   148,
				OnSearch: func(searchresults.Request) { fires++ },
				OnOpen:   func(searchresults.Result) { fires++ },
			})
		},
		ChurnInternal: func(h *testkit.Harness) {
			active.Select(rows[1].ID())
			h.SettleFrames(1)
			active.Select(rows[0].ID())
		},
		Trigger: func(h *testkit.Harness) {
			for _, node := range h.AccessAll() {
				if node.Role == ui.RoleButton && !node.Offscreen && node.Bounds.W > 0 && node.Bounds.H > 0 {
					h.ClickAt(testkit.AccessCenter(node))
					h.SettleFrames(1)
					return
				}
			}
		},
		Fires: func() int { return fires },
	})
}

func cropRectBytes(img *image.RGBA, r image.Rectangle) []byte {
	r = r.Intersect(img.Bounds())
	out := make([]byte, 0, max(0, r.Dx()*r.Dy()*4))
	for y := r.Min.Y; y < r.Max.Y; y++ {
		off := img.PixOffset(r.Min.X, y)
		out = append(out, img.Pix[off:off+r.Dx()*4]...)
	}
	return out
}

func TestSearchResultsFileTypeIconsAndIconTint(t *testing.T) {
	goDoc := searchresults.NewDocument("go", "v1", "copy.go", "ui/copy.go", "hit\n")
	mdDoc := searchresults.NewDocument("md", "v1", "Reading notes", "docs/reading.md", "hit\n")
	plainDoc := searchresults.NewDocument("plain", "v1", "Reading notes", "docs/reading", "hit\n")

	renderPanel := func(docs []*searchresults.Document, selectTitle string, tint theme.Tint) (listPix, readerIconPix []byte) {
		var s searchresults.State
		var rows []searchresults.Result
		for _, doc := range docs {
			rows = append(rows, hits(t, doc, "hit")...)
		}
		s.Apply(s.Begin("hit"), searchresults.Batch{Results: rows, Complete: true})
		tt := testkit.New(t, func() {
			ui.Current().SetTheme(theme.Theme(true))
			searchresults.Panel(&s, searchresults.Options{
				Width:    900,
				Height:   360,
				IconTint: tint,
				Preview: func(_ searchresults.Preview) ui.Element {
					return ui.Box().Style(style.Size(style.Fill))
				},
			})
		}, testkit.WithSize(900, 380), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
		if selectTitle != "" {
			if err := tt.Click(selectTitle); err != nil {
				t.Fatalf("selecting %q: %v", selectTitle, err)
			}
			tt.Frame()
		}
		sel, ok := s.Selected()
		if !ok {
			t.Fatal("expected selected search result")
		}
		if len(docs) == 2 && selectTitle == "" && (!tt.HasText("Go") || !tt.HasText("M↓")) {
			t.Fatalf("expected file-type icon marks for .go and path-resolved .md, texts=%v", tt.Texts())
		}
		if selectTitle != "" && sel.Document().Title() != selectTitle {
			t.Fatalf("selected title = %q, want %q", sel.Document().Title(), selectTitle)
		}
		img := tt.Image()
		// Left list pane occupies X in [0, 360); right reader toolbar occupies
		// X in [360, 900), Y in [48, 88), with the 14px source icon at X in [373, 387]
		// (path text starts at X >= 393, excluded from the icon crop).
		listPix = cropRectBytes(img, image.Rect(0, 48, 355, 325))
		readerIconPix = cropRectBytes(img, image.Rect(368, 54, 390, 82))
		return listPix, readerIconPix
	}

	docs := []*searchresults.Document{goDoc, mdDoc}
	listMono, readerGoMono := renderPanel(docs, "", theme.TintPercent(0))
	listDef, readerGoDef := renderPanel(docs, "", theme.Tint{})
	listVivid, readerGoVivid := renderPanel(docs, "", theme.TintPercent(100))
	if bytes.Equal(listMono, listDef) || bytes.Equal(listDef, listVivid) || bytes.Equal(listMono, listVivid) {
		t.Fatal("SearchResults list icons should reflect 0%, 40% default, and 100% IconTint")
	}
	if bytes.Equal(readerGoMono, readerGoDef) || bytes.Equal(readerGoDef, readerGoVivid) || bytes.Equal(readerGoMono, readerGoVivid) {
		t.Fatal("SearchResults reader toolbar Go icon should reflect 0%, 40% default, and 100% IconTint")
	}

	// Switch to extensionless-title Markdown result and verify reader toolbar path fallback + tint scaling.
	_, readerMdMono := renderPanel(docs, "Reading notes", theme.TintPercent(0))
	_, readerMdDef := renderPanel(docs, "Reading notes", theme.Tint{})
	_, readerMdVivid := renderPanel(docs, "Reading notes", theme.TintPercent(100))
	_, readerPlain := renderPanel([]*searchresults.Document{plainDoc}, "", theme.TintPercent(100))
	if bytes.Equal(readerMdMono, readerMdDef) || bytes.Equal(readerMdDef, readerMdVivid) || bytes.Equal(readerMdMono, readerMdVivid) {
		t.Fatal("SearchResults reader toolbar path-resolved Markdown icon should reflect 0%, 40%, and 100% IconTint")
	}
	if bytes.Equal(readerMdVivid, readerPlain) {
		t.Fatal("SearchResults reader toolbar did not fall back to document path extension for Markdown icon")
	}
}

func TestStateCloseNilSafeAndIdempotent(t *testing.T) {
	var nilState *searchresults.State
	nilState.Reset()
	nilState.Reset()

	doc := searchresults.NewDocument("d1", "v1", "notes.txt", "notes.txt", "alpha beta alpha")
	rows := hits(t, doc, "alpha")

	var s searchresults.State
	// Adopt an incomplete batch so the state simultaneously holds displayed results
	// and an active in-flight request before Close.
	inFlight := s.Begin("alpha")
	if !s.Apply(inFlight, searchresults.Batch{Results: rows, Complete: false}) {
		t.Fatal("expected partial batch adoption")
	}
	if len(s.Results()) != len(rows) || !s.Loading() {
		t.Fatalf("expected active partial results before Close: results=%d loading=%v", len(s.Results()), s.Loading())
	}

	reads := 0
	tt := testkit.New(t, func() {
		ui.Watch(func() int {
			reads++
			_ = s.Loading()
			return len(s.Results())
		}, func(_, _ int) {})
	}, testkit.WithSize(120, 40))
	tt.Frame()
	readsBeforeClose := reads

	s.Reset()
	tt.Frame()
	if reads <= readsBeforeClose {
		t.Fatalf("first Close did not publish state change: before=%d after=%d", readsBeforeClose, reads)
	}
	if len(s.Results()) != 0 || s.RanQuery() != "" || s.Loading() {
		t.Fatalf("closed state retained data: results=%d ran=%q loading=%v", len(s.Results()), s.RanQuery(), s.Loading())
	}
	if _, ok := s.Selected(); ok {
		t.Fatal("closed state retained selection")
	}
	if s.Apply(inFlight, searchresults.Batch{Results: rows, Complete: true}) {
		t.Fatal("closed state accepted late completion for in-flight request")
	}

	readsAfterFirstClose := reads
	s.Reset()
	s.Reset()
	tt.Frame()
	if reads != readsAfterFirstClose {
		t.Fatalf("repeated Close republished clean closed state: afterFirst=%d afterRepeat=%d", readsAfterFirstClose, reads)
	}

	reused := s.Begin("alpha")
	tt.Frame()
	if reads <= readsAfterFirstClose {
		t.Fatalf("observer was no longer live after repeated Close: reads=%d", reads)
	}
	if !s.Apply(reused, searchresults.Batch{Results: rows, Complete: true}) || len(s.Results()) != len(rows) {
		t.Fatalf("reused state after Close failed to accept new request: results=%d", len(s.Results()))
	}
}

func TestSameLineDuplicateHitsHighlightOnlyPrimarySnippetMatch(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			inset := theme.Composite(tok.Surface.Inset, tok.Surface.Canvas)
			wash := theme.Composite(tok.Selection.MatchSurface, inset)
			near := func(a, b uint8) bool { return max(a, b)-min(a, b) <= 2 }
			var st searchresults.State
			t.Cleanup(st.Reset)
			var revealed searchresults.Result
			tt := testkit.New(t, func() {
				theme.AdoptAppearance(app)
				searchresults.Panel(&st, searchresults.Options{
					Width: 900, Height: 460,
					Preview: func(p searchresults.Preview) ui.Element {
						p.OnReveal(func(r searchresults.Result) { revealed = r })
						return ui.Text(p.Document.Text())
					},
				})
			}, testkit.WithoutTheme(), testkit.WithSize(920, 480), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			for _, tc := range []struct{ file, text, query string }{
				{"reading.md", "AnimateTo keeps a target; AnimateTo updates it.", "AnimateTo"},
				{"guide.md", "Heading\n定位 🧭 到原文；定位 保留阅读位置。", "定位"},
			} {
				doc := searchresults.NewDocument(tc.file, "v1", tc.file, "docs/"+tc.file, tc.text)
				rows := hits(t, doc, tc.query)
				if len(rows) != 2 {
					t.Fatalf("expected two hits in %s", tc.file)
				}
				st.Apply(st.Begin(tc.query), searchresults.Batch{Results: rows, Complete: true})
				tt.Frame()
				img := tt.Image()
				prevEnd := -1
				for _, hit := range rows {
					line, col := hit.Position()
					row, ok := tt.Find(fmt.Sprintf("%s · %s · %d:%d", doc.Title(), doc.Path(), line, col))
					if !ok {
						t.Fatalf("missing row for %s at %d:%d", tc.file, line, col)
					}
					// The two highlights must occupy disjoint, ordered columns in the snippet band.
					// Require adjacent solid pill columns (n >= 8) so anti-aliased gray glyph stems on monochrome
					// OLED do not alias with the neutral match wash.
					prevSolid := false
					left, right := img.Bounds().Max.X, -1
					for x := int(row.X) + 34; x < int(row.X+row.W)-10; x++ {
						n := 0
						for y := int(row.Y+row.H) - 26; y < int(row.Y+row.H)-11; y++ {
							p := img.RGBAAt(x, y)
							if near(p.R, wash.R) && near(p.G, wash.G) && near(p.B, wash.B) {
								n++
							}
						}
						if n >= 8 && prevSolid {
							left, right = min(left, x-1), max(right, x)
						}
						prevSolid = n >= 8
					}
					if right-left < 5 || left <= prevEnd {
						t.Fatalf("%s at %d:%d: highlight %d..%d after %d", tc.file, line, col, left, right, prevEnd)
					}
					prevEnd = right
					tt.ClickAt(row.Center())
					tt.Frame()
					if revealed.Document() != doc || revealed.Match() != hit.Match() {
						t.Fatalf("%s: revealed %v, want %v", tc.file, revealed.Match(), hit.Match())
					}
				}
			}
		})
	}
}

func BenchmarkPrepareSearchBatch(b *testing.B) {
	for _, n := range []int{1000, 5000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			source := strings.Repeat("K hit text\n", n)
			b.ReportAllocs()
			for b.Loop() {
				doc := searchresults.NewDocument("id", "v1", "hit.go", "dir/hit.go", source)
				var s searchresults.State
				if !s.Apply(s.Begin("hit"), searchresults.Batch{Results: hits(b, doc, "hit"), Complete: true}) {
					b.Fatal("batch rejected")
				}
			}
		})
	}
}

func TestBlankAndInvalidReceipts(t *testing.T) {
	var st searchresults.State
	rows := hits(t, searchresults.NewDocument("a", "1", "", "", "�"), "�")
	for _, q := range []string{"", " \t"} {
		st.Apply(st.Begin("�"), searchresults.Batch{Results: rows})
		r := st.Begin(q)
		if st.Loading() || len(st.Results()) != 0 || st.Apply(r, searchresults.Batch{}) || st.Loading() {
			t.Errorf("partial revived blank search %q", q)
		}
		if !st.Apply(r, searchresults.Batch{Complete: true}) || st.Apply(r, searchresults.Batch{}) {
			t.Errorf("blank completion %q", q)
		}
	}
	r := st.Begin("\xff")
	if st.Apply(r, searchresults.Batch{Results: rows}) || !st.Apply(r, searchresults.Batch{Error: "invalid"}) {
		t.Error("invalid byte matched replacement character or prevented error delivery")
	}
	if !st.Apply(st.Begin("�"), searchresults.Batch{Results: rows}) {
		t.Fatal("valid replacement character rejected")
	}
}

func TestLeadingLineBreakExcerpt(t *testing.T) {
	for _, q := range []string{"\nhit", "\n\n中文"} {
		doc := searchresults.NewDocument("a", "1", "", "", q+" tail")
		r := hits(t, doc, q)[0]
		text, span := r.Snippet()
		line, col := r.Position()
		if line != 1 || col != 1 || r.Match().End != len(q) || span.End <= span.Start || strings.Contains(text, "\n") || !strings.Contains(text[span.Start:span.End], strings.TrimSpace(q)) {
			t.Errorf("excerpt %q range %+v", text, span)
		}
	}
}

func TestRepeatedPartialReceipt(t *testing.T) {
	var st searchresults.State
	rows := hits(t, searchresults.NewDocument("a", "1", "hit", "hit", "hit hit"), "hit")
	r := st.Begin("hit")
	b := searchresults.Batch{Results: rows}
	st.Apply(r, b)
	st.Select(rows[1].ID())
	if n := testing.AllocsPerRun(10, func() {
		if !st.Apply(r, b) {
			t.Fatal("repeat rejected")
		}
	}); n != 0 {
		t.Errorf("unchanged partial allocated %g times", n)
	}
	b.Complete = true
	if !st.Apply(r, b) || st.Loading() || st.Apply(r, b) {
		t.Fatal("identical completion did not retire request")
	}
	if sel, ok := st.Selected(); !ok || sel.ID() != rows[1].ID() {
		t.Error("lost selection")
	}
}

func TestPendingInputAndRetry(t *testing.T) {
	var st searchresults.State
	var got string
	h := testkit.New(t, func() {
		searchresults.Panel(&st, searchresults.Options{OnSearch: func(r searchresults.Request) { got = r.Query() }})
	}, testkit.WithSize(900, 500))
	h.SetLocale("en")
	st.SetQuery("xyz")
	h.Frame()
	if h.HasText("Input changed · Results for “”") {
		t.Error("unsubmitted input describes stale results")
	}
	st.Apply(st.Begin("hit"), searchresults.Batch{Error: "fail"})
	h.Frame()
	st.SetQuery("xyz")
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleButton, "Retry search"); ok {
		t.Error("retry offered for different input")
	}
	st.SetQuery("hit")
	h.Frame()
	if err := h.Click("Retry search"); err != nil || got != "hit" {
		t.Fatalf("retry %q: %v", got, err)
	}
}

func TestFocusHintsAndWidening(t *testing.T) {
	var st searchresults.State
	rows := hits(t, searchresults.NewDocument("a", "1", "", "", "hit hit hit"), "hit")
	st.Apply(st.Begin("hit"), searchresults.Batch{Results: rows})
	var searches, opens int
	h := testkit.New(t, func() {
		searchresults.Panel(&st, searchresults.Options{
			OnSearch: func(searchresults.Request) { searches++ }, OnOpen: func(searchresults.Result) { opens++ },
			Preview: func(searchresults.Preview) ui.Element {
				return ui.Box().Style(style.Size(style.Fill)).Label("Reader").TabStop(true)
			},
		})
	}, testkit.WithSize(430, 520), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	hint := func(label string, want bool) {
		t.Helper()
		if _, ok := h.AccessByRole(ui.RoleGroup, label); ok != want {
			t.Errorf("hint %q present=%t", label, ok)
		}
	}
	for range 2 {
		if err := h.Click("Search files"); err != nil {
			t.Fatal(err)
		}
		hint("Enter Search", true)
		hint("↓ Results", true)
		hint("Enter Preview", false)
		hint("Alt+Enter Open", false)
		hint("Esc Back to results", false)
		h.Key(0, ui.KeyDown)
		hint("Enter Preview", true)
		h.Key(0, ui.KeyEnter)
		hint("Esc Back to results", true)
	}
	h.Key(ui.Shift, ui.KeyTab)
	h.Key(ui.Shift, ui.KeyTab)
	h.Key(ui.Shift, ui.KeyTab)
	if !h.Focused("← Search results") {
		t.Fatal("back not focused")
	}
	h.Resize(900, 520)
	h.Frame()
	if !h.Focused("Reader") {
		t.Error("reader lost focus on widening")
	}
	h.Key(0, ui.KeyEscape)
	if !h.Focused("Text matches") {
		t.Error("escape did not return to list")
	}
	st.FocusQuery()
	h.Frame()
	h.Key(ui.Alt, ui.KeyEnter)
	h.Key(0, ui.KeyEnter)
	if opens != 0 || searches != 1 || len(st.Results()) != 0 {
		t.Error("incorrect query actions")
	}
}

func TestFocusResultsRequests(t *testing.T) {
	rows := hits(t, searchresults.NewDocument("doc", "1", "file", "file", "hit hit hit"), "hit")
	for _, mode := range []string{"results", "query", "reset", "empty", "edited", "loading"} {
		t.Run(mode, func(t *testing.T) {
			var st searchresults.State
			st.Apply(st.Begin("hit"), searchresults.Batch{Results: rows, Complete: mode != "loading"})
			st.Select(rows[1].ID())
			st.FocusQuery()
			st.FocusResults()
			switch mode {
			case "query":
				st.FocusQuery()
			case "reset":
				st.Reset()
			case "empty":
				st.Apply(st.Begin("absent"), searchresults.Batch{Complete: true})
			case "edited":
				st.SetQuery("changed")
			}
			h := testkit.New(t, func() { searchresults.Panel(&st, searchresults.Options{}) }, testkit.WithSize(900, 560))
			h.SetLocale("en")
			h.Frame()
			if mode == "results" {
				if !h.Focused("Text matches") {
					t.Fatal("pending list focus was lost")
				}
				h.Key(0, ui.KeyDown)
				if r, ok := st.Selected(); !ok || r.ID() != rows[2].ID() {
					t.Fatal("lost selection on focus")
				}
			} else if mode == "reset" {
				if h.Focused("Text matches") || h.Focused("Search files") {
					t.Fatal("reset retained pending focus")
				}
			} else if !h.Focused("Search files") {
				t.Fatal("expected query focus")
			}
		})
	}
}

func TestFocusRequestBeforeFirstLayout(t *testing.T) {
	rows := hits(t, searchresults.NewDocument("doc", "1", "file", "file", "hit hit"), "hit")
	for _, mode := range []string{"query", "results", "reset", "edited", "loading"} {
		t.Run(mode, func(t *testing.T) {
			var st searchresults.State
			st.Apply(st.Begin("hit"), searchresults.Batch{Results: rows, Complete: true})
			if mode == "results" || mode == "reset" {
				st.FocusQuery()
			} else {
				st.FocusResults()
			}
			h := testkit.New(t, func() {
				searchresults.Panel(&st, searchresults.Options{})
				c := ui.Current()
				c.Post(func() {
					if c.FocusTakesText() {
						t.Error("query received focus before the pending request settled")
					}
					switch mode {
					case "query":
						st.FocusQuery()
					case "results":
						st.FocusResults()
					case "reset":
						st.Reset()
					case "edited":
						st.SetQuery("changed")
					case "loading":
						st.Begin("next")
					}
				})
			}, testkit.WithSize(900, 560))
			h.SetLocale("en")
			h.Frame()
			if h.Focused("Text matches") != (mode == "results") || h.Focused("Search files") != (mode != "results" && mode != "reset") {
				t.Fatalf("query=%v list=%v", h.Focused("Search files"), h.Focused("Text matches"))
			}
		})
	}
}

func TestMountedFocusResults(t *testing.T) {
	rows := hits(t, searchresults.NewDocument("doc", "1", "file", "file", "hit hit hit"), "hit")
	var st searchresults.State
	h := testkit.New(t, func() {
		ui.Button("Other")
		searchresults.Panel(&st, searchresults.Options{Preview: func(searchresults.Preview) ui.Element { return ui.Box().Label("Reader").TabStop(true) }})
	}, testkit.WithSize(430, 560))
	h.SetLocale("en")
	fallback := func() {
		t.Helper()
		h.MustClick("Other")
		st.FocusResults()
		h.Frame()
		if !h.Focused("Search files") {
			t.Fatal("missing fallback to query")
		}
	}
	fallback()
	req := st.Begin("hit")
	fallback()
	st.Apply(req, searchresults.Batch{Results: rows})
	fallback()
	st.Apply(req, searchresults.Batch{Results: rows, Complete: true})
	st.Select(rows[1].ID())
	st.FocusResults()
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if !h.Focused("Reader") {
		t.Fatal("preview not focused")
	}
	st.FocusResults()
	h.Frame()
	if !h.Focused("Text matches") {
		t.Fatal("list not restored")
	}
	h.Key(0, ui.KeyDown)
	if r, ok := st.Selected(); !ok || r.ID() != rows[2].ID() {
		t.Fatal("first Down did not advance")
	}
	st.FocusQuery()
	h.Frame()
	if !h.Focused("Search files") {
		t.Fatal("query not restored")
	}
	st.SetQuery("edited")
	fallback()
}

func TestKeyboardSelectionDismissesPathTip(t *testing.T) {
	path := "src/" + strings.Repeat("example/", 8) + "notes.txt"
	rows := hits(t, searchresults.NewDocument("notes", "1", "Notes", path, "hit hit hit"), "hit")
	p := newActionPanel(t, 900, rows)
	p.focus(t, "Text matches")
	h := p.tester
	h.Key(0, ui.KeyHome)
	h.Advance(time.Second)
	r := h.MustFind("Text matches")
	h.MoveTo(ui.Point{X: r.X + 55, Y: r.Y + 206})
	h.Advance(time.Second)
	h.MustAccessByRole(ui.RoleTooltip, path)
	h.Key(0, ui.KeyDown)
	h.Advance(time.Second)
	got, _ := p.state.Selected()
	checkHit(t, got, rows[1])
	if _, ok := h.AccessByRole(ui.RoleTooltip, path); ok {
		t.Fatal("previous path tooltip obscured keyboard selection")
	}
	h.MoveTo(ui.Point{X: r.X + 80, Y: r.Y + 206})
	h.Advance(time.Second)
	h.MustAccessByRole(ui.RoleTooltip, path)
	p.tabTo(t, "Next match")
	h.Key(0, ui.KeyEnter)
	h.Advance(time.Second)
	got, _ = p.state.Selected()
	checkHit(t, got, rows[2])
	if _, ok := h.AccessByRole(ui.RoleTooltip, path); ok {
		t.Fatal("previous path tooltip remained after Next match")
	}
}
