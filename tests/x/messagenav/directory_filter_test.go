package messagenav_test

import (
	"image"
	"image/color"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/messagenav"
)

func TestDirectoryLiteralFieldBoundaries(t *testing.T) {
	entries := []messagenav.Entry{{ID: "a", Label: "İzmir K", Detail: "ÉTUDE", Meta: "Maße"}}
	var state messagenav.State
	h := testkit.New(t, func() {
		messagenav.Directory(&state, entries, messagenav.DirectoryOptions{Search: true})
	}, testkit.WithSize(400, 360))
	for _, tc := range []struct {
		query string
		match bool
	}{
		{"  İZMİR k\nétude\nMAẞE  ", true},
		{"kétude", false},
		{"k étude", false},
		{"DE\nMA", true},
		{"e\u0301tude", false},
		{"masse", false},
	} {
		state.SetQuery(tc.query)
		h.Frame()
		if _, ok := h.AccessByRole(ui.RoleButton, entries[0].Label); ok != tc.match {
			t.Errorf("query %q: row present = %t, want %t", tc.query, ok, tc.match)
		}
	}
}

func TestDirectorySwitchesBetweenRoundChapterAndLiteralFilters(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "a", Label: "Opening", Detail: "Note", Round: 4},
		{ID: "b", Label: "Index", Meta: "#004", Kind: messagenav.Chapter, Round: 19},
		{ID: "c", Label: "Closing", Meta: "Note", Kind: messagenav.Chapter, Round: 4},
	}
	entriesSig := ui.NewSignalFunc(entries, nil)
	var state messagenav.State
	state.SetQuery("note")
	type modeCfg struct {
		search, numbered, chapters bool
	}
	modeSig := ui.NewSignal(modeCfg{search: true, numbered: true, chapters: false})
	h := testkit.New(t, func() {
		ui.DynamicOn(modeSig.Get, func(m modeCfg) {
			messagenav.Directory(&state, entriesSig, messagenav.DirectoryOptions{
				Search:       m.search,
				Numbered:     m.numbered,
				ChaptersOnly: m.chapters,
			})
		})
	}, testkit.WithSize(400, 420))
	h.SetLocale("en")
	checkRows := func(labels ...string) {
		t.Helper()
		h.Frame()
		m := modeSig.Peek()
		for _, e := range entries {
			if _, ok := h.AccessByRole(ui.RoleButton, e.Label); ok != slices.Contains(labels, e.Label) {
				t.Fatalf("query %q numbered=%t chapters=%t search=%t: %q present = %t, want rows %v",
					state.Query(), m.numbered, m.chapters, m.search, e.Label, ok, labels)
			}
		}
	}
	checkRows("Opening", "Closing")
	state.SetQuery("#004")
	checkRows("Opening", "Closing")
	m := modeSig.Peek()
	m.chapters = true
	modeSig.Set(m)
	checkRows("Closing")
	entries[2].Round = 83
	entries[0].Detail, entries[1].Detail, entries[2].Meta = "", "Note", ""
	entriesSig.Notify()
	checkRows()
	m.numbered = false
	modeSig.Set(m)
	checkRows("Index")
	state.SetQuery("NOTE")
	checkRows("Index")
	entries[1].Kind, entries[0].Kind = messagenav.Turn, messagenav.Chapter
	entriesSig.Notify()
	checkRows()
	m.search = false
	modeSig.Set(m)
	checkRows("Opening", "Closing")
	if _, ok := h.AccessByRole(ui.RoleTextField, "Search conversation"); ok {
		t.Fatal("search field is visible with search disabled")
	}
	m.chapters = false
	modeSig.Set(m)
	checkRows("Opening", "Index", "Closing")
	m.search = true
	modeSig.Set(m)
	checkRows("Index")
}

func TestDirectoryNavigatesEditedAndReorderedSources(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "hidden", Label: "Other"},
		{ID: "a", Label: "First", Detail: "Marked", Round: 8},
		{ID: "b", Label: "Second", Detail: "Source text", Meta: "Marked", Round: 53},
	}
	entriesSig := ui.NewSignalFunc(entries, nil)
	var jumps []string
	var state messagenav.State
	state.SetQuery("marked")
	h := testkit.New(t, func() {
		messagenav.Directory(&state, entriesSig, messagenav.DirectoryOptions{
			Options: messagenav.Options{OnNavigate: func(id string) { jumps = append(jumps, id) }},
			Search:  true, Numbered: true,
		})
	}, testkit.WithSize(400, 360))
	h.SetLocale("en")
	entries[1], entries[2] = entries[2], entries[1]
	entriesSig.Notify()
	h.Frame()
	entries[1].ID, entries[1].Round, entries[1].Reverted = "edited", 103, true
	entriesSig.Notify()
	h.Frame()
	row, ok := h.AccessByRole(ui.RoleButton, "Second")
	if !ok || row.Description != "Marked · Source text · Reverted" || !h.HasText("103") {
		t.Fatalf("edited row missing its original round or context: %+v", row)
	}
	if err := h.Click("Search conversation"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyDown)
	if !slices.Equal(jumps, []string{"edited", "a"}) {
		t.Fatalf("navigation after reorder = %v", jumps)
	}
	entries = entries[:1]
	entriesSig.Set(entries)
	h.Frame()
	entries = append(entries, messagenav.Entry{ID: "next", Label: "Marked in label"})
	entriesSig.Set(entries)
	h.Frame()
	if err := h.Click("Marked in label"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(jumps, []string{"edited", "a", "next"}) {
		t.Fatalf("navigation after source replacement = %v", jumps)
	}
}

func TestDirectoryReleasesBorrowedRowsOnUnmount(t *testing.T) {
	entries := make([]messagenav.Entry, 128)
	for i := range entries {
		id := strconv.Itoa(i)
		entries[i] = messagenav.Entry{ID: id, Label: "Source " + id}
	}
	source := weak.Make(&entries[0])
	entriesSig := ui.NewSignalFunc(entries, nil)
	var state messagenav.State
	state.SetQuery("absent")
	mounted := ui.NewSignal(true)
	searchSig := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Show(mounted, func() {
			ui.DynamicOn(searchSig.Get, func(search bool) {
				messagenav.Directory(&state, entriesSig, messagenav.DirectoryOptions{
					Search: search,
				})
			})
		})
	}, testkit.WithSize(400, 360))
	searchSig.Set(false)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleButton, "Source 0"); !ok {
		t.Fatal("unfiltered source missing")
	}
	mounted.Set(false)
	entries = nil
	entriesSig.Set(nil)
	h.Frame()
	h.Frame()
	runtime.GC()
	if source.Value() != nil {
		t.Fatal("unmounted directory retained the borrowed source slice")
	}
	runtime.KeepAlive(h)
	runtime.KeepAlive(&state)
}

func TestNavigatorFilteredRowsAfterOwnerChange(t *testing.T) {
	for _, action := range []string{"replace open owner", "reopen during exit"} {
		t.Run(action, func(t *testing.T) {
			owner := &messagenav.NavigatorState{}
			owner.SetOpen(true)
			owner.Directory.SetQuery("source")
			ownerSig := ui.NewSignal(owner)
			prefsSig := ui.NewSignal(messagenav.NavigatorPrefs{Pinned: true})
			entriesSig := ui.NewSignalFunc([]messagenav.Entry{
				{ID: "a", Label: "Source A", Round: 1},
				{ID: "b", Label: "Source B", Round: 2},
				{ID: "c", Label: "Source C", Round: 3},
			}, nil)
			var jumps []string
			h := testkit.New(t, func() {
				ui.DynamicOn(ownerSig.Get, func(cur *messagenav.NavigatorState) {
					messagenav.Navigator(cur, entriesSig, messagenav.NavigatorOptions{
						Options: messagenav.Options{OnNavigate: func(id string) { jumps = append(jumps, id) }},
						Prefs:   prefsSig,
					})
				})
			}, testkit.WithSize(640, 600))
			h.SetLocale("en")
			h.Advance(time.Second)
			if !h.HasText("3 matches") {
				t.Fatal("original directory missing its matches")
			}
			if action == "reopen during exit" {
				owner.SetOpen(false)
				h.Frame()
				h.Advance(16 * time.Millisecond)
				if _, ok := h.AccessByRole(ui.RolePopup, "Turns & chapters"); ok {
					t.Fatal("closed directory remains accessible")
				}
				owner.SetOpen(true)
			} else {
				owner = &messagenav.NavigatorState{}
				owner.SetOpen(true)
				owner.Directory.SetQuery("source")
				ownerSig.Set(owner)
			}
			entriesSig.Set([]messagenav.Entry{{ID: "replacement", Label: "New source", Round: 24}})
			h.Frame()
			h.Advance(time.Second)
			if !h.HasText("24") {
				t.Fatal("new directory missing its original turn number")
			}
			if err := h.Click("Search conversation"); err != nil {
				t.Fatal(err)
			}
			h.Key(0, ui.KeyDown)
			if !slices.Equal(jumps, []string{"replacement"}) || !owner.Open() {
				t.Fatalf("after %s: jumps=%v open=%t", action, jumps, owner.Open())
			}
		})
	}
}

func BenchmarkDirectoryChangingQuery(b *testing.B) {
	for _, size := range []int{8, 8192} {
		entries := make([]messagenav.Entry, size)
		for i := range entries {
			id := strconv.Itoa(i + 1)
			entries[i] = messagenav.Entry{ID: id, Label: "Source " + id, Detail: "Meeting notes", Meta: "Chapter", Round: i + 1}
		}
		for _, tc := range []struct{ name, first, second string }{
			{"miss", "absent", "absent word"}, {"hit", "meeting", "meeting n"},
		} {
			b.Run(strconv.Itoa(size)+"/"+tc.name, func(b *testing.B) {
				var state messagenav.State
				state.SetQuery(tc.first)
				tt := ui.NewTester(func() {
					messagenav.Directory(&state, entries, messagenav.DirectoryOptions{
						Search: true, Numbered: true,
					})
				}, 400, 360)
				defer tt.Close()
				tt.SetReduceMotion(true)
				tt.Frame()
				b.ReportAllocs()
				for b.Loop() {
					if state.Query() == tc.first {
						state.SetQuery(tc.second)
					} else {
						state.SetQuery(tc.first)
					}
					tt.Frame()
				}
			})
		}
	}
}

// locateMatchHighlight locates the rendered search-match highlight pill inside
// area by matching pixels painted with tok.Selection.MatchSurface composited
// over rowBg. This cannot be fooled by neutral antialiased text edges.
func locateMatchHighlight(img *image.RGBA, area ui.Rect, rowBg color.RGBA, tok *theme.Tokens) (ui.Rect, color.RGBA, bool) {
	b := img.Bounds()
	x0 := max(b.Min.X, int(area.X))
	y0 := max(b.Min.Y, int(area.Y))
	x1 := min(b.Max.X, int(area.X+area.W))
	y1 := min(b.Max.Y, int(area.Y+area.H))
	if x0 >= x1 || y0 >= y1 {
		return ui.Rect{}, color.RGBA{}, false
	}
	wantPill := testkit.ColorFromStyle(theme.Composite(tok.Selection.MatchSurface, s.RGB(rowBg.R, rowBg.G, rowBg.B)))
	minX, minY := x1, y1
	maxX, maxY := x0-1, y0-1
	counts := make(map[color.RGBA]int)
	total := 0
	for x := x0; x < x1; x++ {
		colHits := 0
		colMinY, colMaxY := y1, y0-1
		for y := y0; y < y1; y++ {
			px := img.RGBAAt(x, y)
			if testkit.RGBANear(px, wantPill, 3) && testkit.ColorDist(px, rowBg) >= 4 {
				colHits++
				colMinY = min(colMinY, y)
				colMaxY = max(colMaxY, y)
			}
		}
		// Require a vertical pill band so isolated antialiased gray glyph stems
		// on monochrome OLED cannot alias with neutral Selection.MatchSurface.
		if colHits < 6 {
			continue
		}
		minX, maxX = min(minX, x), max(maxX, x)
		minY, maxY = min(minY, colMinY), max(maxY, colMaxY)
		for y := colMinY; y <= colMaxY; y++ {
			px := img.RGBAAt(x, y)
			if testkit.RGBANear(px, wantPill, 3) && testkit.ColorDist(px, rowBg) >= 4 {
				total++
				counts[px]++
			}
		}
	}
	if total < 12 || maxX < minX || maxY < minY {
		return ui.Rect{}, color.RGBA{}, false
	}
	var pillBg color.RGBA
	best := 0
	for c, n := range counts {
		if n > best {
			best = n
			pillBg = c
		}
	}
	rect := ui.Rect{
		X: float32(minX),
		Y: float32(minY),
		W: float32(maxX - minX + 1),
		H: float32(maxY - minY + 1),
	}
	if rect.W < 4 || rect.H < 8 {
		return ui.Rect{}, color.RGBA{}, false
	}
	return rect, pillBg, true
}

func assertMatchVisibleInRow(t *testing.T, img *image.RGBA, row ui.Rect, leftInset float32, tok *theme.Tokens) (ui.Rect, color.RGBA, color.RGBA) {
	t.Helper()
	rowBg := img.RGBAAt(int(row.X+row.W-6), int(row.Y+row.H-5))
	textArea := ui.Rect{
		X: row.X + leftInset,
		Y: row.Y + 2,
		W: max(0, row.W-leftInset-4),
		H: max(0, row.H-4),
	}
	pill, pillBg, ok := locateMatchHighlight(img, textArea, rowBg, tok)
	if !ok {
		t.Fatalf("match highlight pill not visibly painted inside row %+v (textArea=%+v rowBg=%v)", row, textArea, rowBg)
	}
	if pill.X+pill.W > row.X+row.W-1 {
		t.Fatalf("match highlight pill %+v clips past row right edge %.1f", pill, row.X+row.W)
	}
	if ratio := testkit.PeakContrast(img, pill, pillBg); ratio < theme.ContrastNormalText {
		t.Fatalf("match glyph contrast on highlight fill %v = %.2f:1, want >= %.1f:1 (pill=%+v)",
			pillBg, ratio, theme.ContrastNormalText, pill)
	}
	return pill, pillBg, rowBg
}

func countExactText(texts []string, want string) int {
	n := 0
	for _, s := range texts {
		if s == want {
			n++
		}
	}
	return n
}

func TestDirectoryExcerptPreservesDottedI(t *testing.T) {
	const shortLabel = "İİİİİİİİİİ/İnput"
	longLabel := strings.Repeat("İ", 140) + "/İnput"
	var state messagenav.State
	state.SetQuery("input")
	h := testkit.New(t, func() {
		messagenav.Directory(&state, []messagenav.Entry{
			{ID: "short", Label: shortLabel},
			{ID: "long", Label: longLabel},
		}, messagenav.DirectoryOptions{Search: true})
	}, testkit.WithSize(400, 260))
	h.Frame()
	if !h.HasExactText(shortLabel) || countExactText(h.Texts(), "…İİİİİİİ/İnput") != 1 {
		t.Fatalf("expected untrimmed short dotted-I and single trimmed long dotted-I: %q", h.Texts())
	}
	img := h.Image()
	shortRow := h.MustAccessByRole(ui.RoleButton, shortLabel)
	longRow := h.MustAccessByRole(ui.RoleButton, longLabel)
	tok := h.Tokens().Peek()
	assertMatchVisibleInRow(t, img, h.PixelRect(shortRow.Bounds), 8, tok)
	assertMatchVisibleInRow(t, img, h.PixelRect(longRow.Bounds), 8, tok)
}

func TestDirectorySearchExcerptVisibilityWidthsAndIsolation(t *testing.T) {
	const (
		shortEn  = "Finding a narrative thread"
		longEn   = "Beginning a five-day Kyoto journal covering morning walks, quiet tea houses, evening rivers, paper grain, and finding a narrative thread for the reader"
		shortCJK = "在京都五日行程里寻找一条清晰的叙事线索"
		longCJK  = "第一天从鸭川出发并记录沿途光线与茶室气味，接着整理照片留白、纸张纹理和装订结构，最后再回到前半段重新寻找一条清晰的叙事线索串起全部内容"
	)

	t.Run("navigator short long english cjk and non-search", func(t *testing.T) {
		var nav messagenav.NavigatorState
		nav.SetOpen(true)
		var navigated []string
		entries := []messagenav.Entry{
			{ID: "t1", Round: 1, Label: "Opening prompt", Meta: "Turn 1 · You"},
			{ID: "c1", Round: 2, Kind: messagenav.Chapter, Label: shortEn, Meta: "Chapter · Turn 2"},
			{ID: "t2", Round: 3, Label: longEn, Meta: "Turn 3 · You"},
			{ID: "c2", Round: 4, Kind: messagenav.Chapter, Label: shortCJK, Meta: "Chapter · Turn 4"},
			{ID: "t3", Round: 5, Label: longCJK, Meta: "Turn 5 · You"},
		}
		h := testkit.New(t, func() {
			messagenav.Navigator(&nav, entries, messagenav.NavigatorOptions{
				Options: messagenav.Options{
					Label:      prop.Str("Turns"),
					ActiveID:   prop.Str("t1"),
					OnNavigate: func(id string) { navigated = append(navigated, id) },
				},
			})
		}, testkit.WithSize(640, 620), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		// Non-search keeps untrimmed source text without leading ellipsis.
		if !h.HasExactText(shortEn) || !h.HasExactText(longEn) || h.HasExactText("…nding a narrative thread") {
			t.Fatalf("non-search unexpectedly altered titles: %q", h.Texts())
		}

		popup := h.MustAccessByRole(ui.RolePopup, "Turns")
		findPopupRow := func(name string) ui.AccessInfo {
			t.Helper()
			for _, a := range h.AccessAll() {
				if a.Role == ui.RoleButton && a.Name == name && a.Bounds.X >= popup.Bounds.X {
					return a
				}
			}
			t.Fatalf("missing popup row %q", name)
			return ui.AccessInfo{}
		}

		// English search: short stays complete, long excerpts around match, both matches paint visibly.
		nav.Directory.SetQuery("narrative")
		h.Frame()
		if countExactText(h.Texts(), shortEn) < 2 || h.HasExactText("…nding a narrative thread") {
			t.Fatalf("short English search title was trimmed: %q", h.Texts())
		}
		if !h.HasExactText("…nding a narrative thread for the reader") {
			t.Fatalf("long English search title did not excerpt near match: %q", h.Texts())
		}
		shortRow := findPopupRow(shortEn)
		longRow := findPopupRow(longEn)
		if !(shortRow.Bounds.H > 0 && longRow.Bounds.H > 0 && shortRow.Bounds.Y < longRow.Bounds.Y && shortRow.Checked && !longRow.Checked) {
			t.Fatalf("unexpected filtered row order/selection: short=%+v long=%+v", shortRow, longRow)
		}
		tok := h.Tokens().Peek()
		img := h.Image()
		assertMatchVisibleInRow(t, img, h.PixelRect(shortRow.Bounds), 40, tok)
		assertMatchVisibleInRow(t, img, h.PixelRect(longRow.Bounds), 30, tok)

		// CJK search: short stays complete, long excerpts cleanly on UTF-8 boundaries, both paint visibly.
		nav.Directory.SetQuery("叙事")
		h.Frame()
		if countExactText(h.Texts(), shortCJK) < 2 {
			t.Fatalf("short CJK search title was trimmed: %q", h.Texts())
		}
		if !h.HasExactText("…新寻找一条清晰的叙事线索串起全部内容") {
			t.Fatalf("long CJK search title did not excerpt near match: %q", h.Texts())
		}
		img = h.Image()
		assertMatchVisibleInRow(t, img, h.PixelRect(findPopupRow(shortCJK).Bounds), 40, tok)
		assertMatchVisibleInRow(t, img, h.PixelRect(findPopupRow(longCJK).Bounds), 30, tok)

		h.Key(0, ui.KeyEnter)
		if !slices.Equal(navigated, []string{"c2"}) {
			t.Fatalf("Enter navigated to %v, want [c2]", navigated)
		}
	})

	t.Run("wide window narrow panel first frame and shrink first frame", func(t *testing.T) {
		const midTitle = "Opening chapter notes for finding a narrative"
		widthSig := ui.NewSignal[float32](145)
		var state messagenav.State
		state.SetQuery("narrative")
		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(widthSig.Get), s.Height(220)).Children(func() {
				messagenav.Directory(&state, []messagenav.Entry{
					{ID: "c1", Kind: messagenav.Chapter, Label: midTitle},
				}, messagenav.DirectoryOptions{Search: true})
			})
		}, testkit.WithSize(1000, 360), testkit.WithReduceMotion(true))
		// Single frame on mount: List.OnWidth must supply the real 145-DIP width
		// before row creation so the match is visibly painted inside the row on frame 1.
		tok := h.Tokens().Peek()
		row := h.MustAccessByRole(ui.RoleButton, midTitle)
		if row.Bounds.W > 146 {
			t.Fatalf("expected narrow row width <= 146, got %.1f", row.Bounds.W)
		}
		assertMatchVisibleInRow(t, h.Image(), h.PixelRect(row.Bounds), 8, tok)

		// Widen to 400 DIP (full title fits), then shrink back to 145 DIP in ONE frame.
		widthSig.Set(400)
		h.Frame()
		if slices.ContainsFunc(h.Texts(), func(txt string) bool { return strings.HasPrefix(txt, "…") }) {
			t.Fatalf("widened directory kept leading ellipsis: %q", h.Texts())
		}
		widthSig.Set(145)
		h.Frame()
		row = h.MustAccessByRole(ui.RoleButton, midTitle)
		assertMatchVisibleInRow(t, h.Image(), h.PixelRect(row.Bounds), 8, tok)
	})

	t.Run("tight single-line prefix ellipsis does not squeeze out match", func(t *testing.T) {
		const ixLabel = "iXWWWWWWWWWWWWWWWW"
		const abxLabel = "abXWWWWWWWWWWWWWWWW"
		tok := theme.ResolveOptions(theme.AppearanceOptions{Mode: theme.AppearanceDark}, false)
		baseAttr := s.Of(s.Font(tok.Typography.UIFont), s.FontSize(tok.Typography.Label), s.FontWeight(s.Medium))
		matchAttr := s.FontWeight(s.Semibold)

		var ixBoxW, abxBoxW float32
		var state1, state2 messagenav.State
		state1.SetQuery("X")
		state2.SetQuery("X")
		h := testkit.New(t, func() {
			c := ui.Current()
			ixW := c.ShapeRichText([]ui.Span{{Text: "i"}, {Text: "X", Style: matchAttr}, {Text: "…"}}, baseAttr, 0).Width
			ellXW := c.ShapeRichText([]ui.Span{{Text: "…"}, {Text: "X", Style: matchAttr}, {Text: "…"}}, baseAttr, 0).Width
			xEllW := c.ShapeRichText([]ui.Span{{Text: "X", Style: matchAttr}, {Text: "…"}}, baseAttr, 0).Width
			// Pick row text width strictly between "iX…" and "…X…", plus horizontal padding + border (22 DIP).
			ixBoxW = (ixW+ellXW)/2 + 22
			// Pick row text width strictly between "X…" and "…X…", plus padding + border (22 DIP).
			abxBoxW = (xEllW+ellXW)/2 + 22
			ui.Row().Style(s.Gap(12)).Children(func() {
				ui.Box().Style(s.Width(ixBoxW), s.Height(180)).Children(func() {
					messagenav.Directory(&state1, []messagenav.Entry{{ID: "ix", Label: ixLabel}}, messagenav.DirectoryOptions{Search: true})
				})
				ui.Box().Style(s.Width(abxBoxW), s.Height(180)).Children(func() {
					messagenav.Directory(&state2, []messagenav.Entry{{ID: "abx", Label: abxLabel}}, messagenav.DirectoryOptions{Search: true})
				})
			})
		}, testkit.WithSize(400, 220), testkit.WithReduceMotion(true))

		if h.HasExactText("…XWWWWWWWWWWWWWWWW") {
			t.Fatalf("tight single-line rows prepended leading ellipsis that squeezes out X (ixBoxW=%.1f abxBoxW=%.1f): %q",
				ixBoxW, abxBoxW, h.Texts())
		}
		if countExactText(h.Texts(), "XWWWWWWWWWWWWWWWW") != 1 {
			t.Fatalf("expected only ultra-narrow abX row to drop prefix to XWWWW..., got (ixBoxW=%.1f abxBoxW=%.1f): %q",
				ixBoxW, abxBoxW, h.Texts())
		}
		img := h.Image()
		tokLive := h.Tokens().Peek()
		assertMatchVisibleInRow(t, img, h.PixelRect(h.MustAccessByRole(ui.RoleButton, ixLabel).Bounds), 8, tokLive)
		assertMatchVisibleInRow(t, img, h.PixelRect(h.MustAccessByRole(ui.RoleButton, abxLabel).Bounds), 8, tokLive)
	})

	t.Run("rtl keeps full short title and keyboard navigation", func(t *testing.T) {
		var state messagenav.State
		state.SetQuery("narrative")
		var jumped string
		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Direction(ui.RightToLeft).Children(func() {
				messagenav.Directory(&state, []messagenav.Entry{
					{ID: "c1", Round: 2, Kind: messagenav.Chapter, Label: shortEn},
				}, messagenav.DirectoryOptions{
					Options:  messagenav.Options{OnNavigate: func(id string) { jumped = id }},
					Search:   true,
					Numbered: true,
				})
			})
		}, testkit.WithSize(380, 260), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()
		if !h.HasExactText(shortEn) || slices.ContainsFunc(h.Texts(), func(txt string) bool { return strings.HasPrefix(txt, "…") }) {
			t.Fatalf("RTL directory trimmed short title: %q", h.Texts())
		}
		row := h.MustAccessByRole(ui.RoleButton, shortEn)
		assertMatchVisibleInRow(t, h.Image(), h.PixelRect(row.Bounds), 8, h.Tokens().Peek())
		h.MustClick("Search conversation")
		h.Key(0, ui.KeyEnter)
		if jumped != "c1" {
			t.Fatalf("RTL Enter navigated to %q, want c1", jumped)
		}
	})

	t.Run("selection work and source replacement while mounted", func(t *testing.T) {
		measureMove := func(count int) ui.Stats {
			entries := make([]messagenav.Entry, count)
			for i := range entries {
				entries[i] = messagenav.Entry{
					ID:     strconv.Itoa(i),
					Round:  i + 1,
					Label:  "Finding a narrative thread #" + strconv.Itoa(i),
					Detail: strings.Repeat("context ", 30) + "narrative",
				}
			}
			var state messagenav.State
			state.SetQuery("narrative")
			h := testkit.New(t, func() {
				messagenav.Directory(&state, entries, messagenav.DirectoryOptions{
					Options:  messagenav.Options{Height: 900},
					Search:   true,
					Numbered: true,
				})
			}, testkit.WithSize(400, 960), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.MustClick(entries[0].Label)
			h.Frame()
			before := h.Stats()
			h.Key(0, ui.KeyDown)
			after := h.Stats()
			return ui.Stats{
				Bindings: after.Bindings - before.Bindings,
				Shaped:   after.Shaped - before.Shaped,
				Restyled: after.Restyled - before.Restyled,
			}
		}
		small := measureMove(4)
		large := measureMove(18)
		if large.Bindings > small.Bindings+4 {
			t.Fatalf("selection move scaled with visible rows: 4 rows=%d bindings, 18 rows=%d bindings",
				small.Bindings, large.Bindings)
		}

		// Clearing the query and replacing the source while mounted must release
		// the old entry slice.
		big := make([]messagenav.Entry, 64)
		for i := range big {
			big[i] = messagenav.Entry{
				ID:     "big-" + strconv.Itoa(i),
				Round:  i + 1,
				Label:  "Short #" + strconv.Itoa(i),
				Detail: strings.Repeat("context ", 512) + "needle",
			}
		}
		ref := weak.Make(&big[0])
		entriesSig := ui.NewSignalFunc(big, nil)
		var state messagenav.State
		state.SetQuery("needle")
		h := testkit.New(t, func() {
			messagenav.Directory(&state, entriesSig, messagenav.DirectoryOptions{Search: true, Numbered: true})
		}, testkit.WithSize(400, 360), testkit.WithReduceMotion(true))
		h.Frame()
		state.SetQuery("")
		big = nil
		entriesSig.Set([]messagenav.Entry{{ID: "next", Round: 1, Label: "Fresh"}})
		h.Frame()
		h.Frame()
		runtime.GC()
		if ref.Value() != nil {
			t.Fatal("replacing a filtered source retained the previous entry slice")
		}
		runtime.KeepAlive(h)
		runtime.KeepAlive(&state)
	})
}

func TestNavigatorSelectedSearchChapterContrastAcrossModes(t *testing.T) {
	const chapterTitle = "Finding a narrative thread"
	testkit.ForEachMode(t, func(t *testing.T, mode theme.AppearanceMode) {
		var nav messagenav.NavigatorState
		nav.SetOpen(true)
		entries := []messagenav.Entry{
			{ID: "t1", Round: 1, Label: "Kyoto travel journal", Meta: "Turn 1 · You"},
			{ID: "c1", Round: 2, Kind: messagenav.Chapter, Label: chapterTitle, Meta: "Chapter · Turn 2"},
		}
		h := testkit.New(t, func() {
			messagenav.Navigator(&nav, entries, messagenav.NavigatorOptions{
				Options: messagenav.Options{
					Label:    prop.Str("Turns"),
					ActiveID: prop.Str("t1"),
				},
			})
		}, testkit.WithSize(640, 520), testkit.WithMode(mode), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Type("narrative")
		h.Frame()

		if !h.HasExactText(chapterTitle) || h.HasExactText("…nding a narrative thread") {
			t.Fatalf("%s: expected full chapter title without leading ellipsis: %q", mode, h.Texts())
		}
		popup := h.MustAccessByRole(ui.RolePopup, "Turns")
		var row ui.AccessInfo
		found := false
		for _, a := range h.AccessAll() {
			if a.Role == ui.RoleButton && a.Name == chapterTitle && a.Bounds.X >= popup.Bounds.X {
				row = a
				found = true
				break
			}
		}
		if !found || !row.Checked {
			t.Fatalf("%s: selected chapter row missing or unchecked: found=%t row=%+v", mode, found, row)
		}

		tok := theme.ResolveOptions(theme.AppearanceOptions{Mode: mode}, false)
		img := h.Image()
		rowRect := h.PixelRect(row.Bounds)
		popupRect := h.PixelRect(popup.Bounds)
		rowBg := img.RGBAAt(int(rowRect.X+rowRect.W-12), int(rowRect.Y+rowRect.H/2))
		popupBg := img.RGBAAt(int(popupRect.X+popupRect.W-12), int(rowRect.Y+rowRect.H+20))
		if rowBg == popupBg {
			t.Fatalf("%s: selected row fill %v matches popup background %v", mode, rowBg, popupBg)
		}
		accentFill := testkit.ColorFromStyle(tok.Action.Primary)
		if rowBg == accentFill {
			t.Fatalf("%s: selected row painted raw solid accent %v instead of Selection.Surface", mode, rowBg)
		}

		// Locate the actual rendered highlight pill and verify matched glyph
		// contrast against the highlight pill fill (not rowBg), and context
		// text contrast to the left of the pill against rowBg.
		pill, pillBg, _ := assertMatchVisibleInRow(t, img, rowRect, 40, tok)
		contextStart := rowRect.X + 42
		if pill.X-contextStart < 30 {
			t.Fatalf("%s: highlight pill started too far left (pill=%+v, row=%+v); expected untrimmed prefix",
				mode, pill, rowRect)
		}
		contextRect := ui.Rect{
			X: contextStart,
			Y: rowRect.Y + 4,
			W: pill.X - contextStart - 2,
			H: rowRect.H - 8,
		}
		if ratio := testkit.PeakContrast(img, contextRect, rowBg); ratio < theme.ContrastNormalText {
			t.Fatalf("%s: selected chapter context contrast = %.2f:1 on %v, want >= %.1f:1 (rect=%+v)",
				mode, ratio, rowBg, theme.ContrastNormalText, contextRect)
		}
		if pillBg == rowBg {
			t.Fatalf("%s: highlight fill %v indistinguishable from row fill %v", mode, pillBg, rowBg)
		}
	})
}

func TestDirectoryKeepsDisplayedCursorAcrossLiveReorder(t *testing.T) {
	for _, numbered := range []bool{false, true} {
		t.Run("numbered="+strconv.FormatBool(numbered), func(t *testing.T) {
			entries := []messagenav.Entry{
				{ID: "skip", Label: "Stage"},
				{ID: "", Label: "Stage", Kind: messagenav.Chapter, Round: 8},
				{ID: "b", Label: "Stage", Kind: messagenav.Chapter, Round: 9},
			}
			source := ui.NewSignalFunc(entries, nil)
			var state messagenav.State
			state.SetQuery("stage")
			var jumps []string
			h := testkit.New(t, func() {
				messagenav.Directory(&state, source, messagenav.DirectoryOptions{
					Options: messagenav.Options{OnNavigate: func(id string) { jumps = append(jumps, id) }},
					Search:  true, ChaptersOnly: true, Numbered: numbered,
				})
			}, testkit.WithSize(400, 360), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.MustClick("Search conversation")
			next := slices.Clone(entries)
			source.Set(next)
			h.Frame()
			next[1], next[2] = next[2], next[1]
			h.Key(0, ui.KeyEnter)
			h.Key(0, ui.KeyEnter)
			h.Key(0, ui.KeyDown)
			if !slices.Equal(jumps, []string{"", "", "b"}) {
				t.Fatalf("search, repeat and Down after unpublished reorder = %q", jumps)
			}
			next[1].Label = "Updated stage"
			source.Notify()
			h.Frame()
			h.MustAccessByRole(ui.RoleButton, "Updated stage")
			h.Key(0, ui.KeyEnter)
			next[1].Kind = messagenav.Turn
			h.Key(0, ui.KeyEnter)
			if !slices.Equal(jumps, []string{"", "", "b", "b"}) {
				t.Fatalf("repeat before and after live chapter removal = %q", jumps)
			}
		})
	}
}

func TestDirectoryKeyboardAfterPressedRowRetires(t *testing.T) {
	entries := railTurns(3)
	source := ui.NewSignalFunc(entries, nil)
	var state messagenav.State
	var jumps []string
	h := testkit.New(t, func() {
		messagenav.Directory(&state, source, messagenav.DirectoryOptions{
			Options: messagenav.Options{OnNavigate: func(id string) { jumps = append(jumps, id) }},
		})
	}, testkit.WithSize(400, 360), testkit.WithReduceMotion(true))
	h.MustClick("Turn 0")
	pt := h.MustAccessByRole(ui.RoleButton, "Turn 2").Bounds.Center()
	h.Press(pt, 0)
	source.Set(entries[:2])
	h.Frame()
	h.Release(pt)
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(jumps, []string{"0", "1", "1"}) {
		t.Fatalf("retired press affected Down and Enter: %q", jumps)
	}
}

func TestDirectoryFirstAsyncPageRevealsActiveRow(t *testing.T) {
	checkFirstAsyncPage(t, 240, func(state *messagenav.State, source *ui.Async[[]messagenav.Entry], options messagenav.Options) {
		messagenav.Directory(state, source, messagenav.DirectoryOptions{Options: options})
	})
}

func TestDirectoryControlledLocationUsesPublishedRows(t *testing.T) {
	entries := railTurns(100)
	source := ui.NewSignalFunc(entries, nil)
	active := ui.NewSignal("0")
	var state messagenav.State
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Button("Move").OnClick(func() {
				active.Set("1")
				next := slices.Clone(entries)
				next[1], next[99] = next[99], next[1]
				source.Set(next)
			})
			messagenav.Directory(&state, source, messagenav.DirectoryOptions{Options: messagenav.Options{
				Height: 240, ActiveID: active.Get,
				OnNavigate: func(id string) { t.Fatalf("controlled update navigated to %q", id) },
			}})
		})
	}, testkit.WithSize(420, 320), testkit.WithReduceMotion(true))
	entries[1].Label = "Updated turn"
	active.Set("1")
	h.Frame()
	if row := h.MustAccessByRole(ui.RoleButton, "Turn 1"); row.Current != ui.CurrentLocation {
		t.Fatal("active change lost the published label")
	}
	active.Set("0")
	h.Frame()
	h.MustClick("Move")
	row := h.MustAccessByRole(ui.RoleButton, "Updated turn")
	if row.Offscreen || row.Current != ui.CurrentLocation || row.Bounds.H <= 0 {
		t.Fatalf("active row was not revealed at its new position: %+v", row)
	}
}
