package messagenav_test

import (
	"runtime"
	"slices"
	"strconv"
	"testing"
	"time"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/messagenav"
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

func TestDirectoryExcerptPreservesDottedI(t *testing.T) {
	const label = "İİİİİİİİİİ/İnput"
	var state messagenav.State
	state.SetQuery("input")
	h := testkit.New(t, func() {
		messagenav.Directory(&state, []messagenav.Entry{{ID: "a", Label: label}}, messagenav.DirectoryOptions{Search: true})
	}, testkit.WithSize(400, 200))
	if !h.HasText("…İİİİİİİ/İnput") {
		t.Fatalf("excerpt missing: %v", h.AccessAll())
	}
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
