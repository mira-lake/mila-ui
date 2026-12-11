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
	searchSig := ui.NewSignal(true)
	numberedSig := ui.NewSignal(true)
	chaptersSig := ui.NewSignal(false)
	h := testkit.New(t, func() {
		messagenav.Directory(&state, entriesSig, messagenav.DirectoryOptions{
			SearchFunc:       searchSig.Get,
			NumberedFunc:     numberedSig.Get,
			ChaptersOnlyFunc: chaptersSig.Get,
		})
	}, testkit.WithSize(400, 420))
	h.SetLocale("en")
	checkRows := func(labels ...string) {
		t.Helper()
		h.Frame()
		for _, e := range entries {
			if _, ok := h.AccessByRole(ui.RoleButton, e.Label); ok != slices.Contains(labels, e.Label) {
				t.Fatalf("query %q numbered=%t chapters=%t search=%t: %q present = %t, want rows %v",
					state.Query(), numberedSig.Peek(), chaptersSig.Peek(), searchSig.Peek(), e.Label, ok, labels)
			}
		}
	}
	checkRows("Opening", "Closing")
	state.SetQuery("#004")
	checkRows("Opening", "Closing")
	chaptersSig.Set(true)
	checkRows("Closing")
	entries[2].Round = 83
	entries[0].Detail, entries[1].Detail, entries[2].Meta = "", "Note", ""
	entriesSig.Notify()
	checkRows()
	numberedSig.Set(false)
	checkRows("Index")
	state.SetQuery("NOTE")
	checkRows("Index")
	entries[1].Kind, entries[0].Kind = messagenav.Turn, messagenav.Chapter
	entriesSig.Notify()
	checkRows()
	searchSig.Set(false)
	checkRows("Opening", "Closing")
	if _, ok := h.AccessByRole(ui.RoleTextField, "Search conversation"); ok {
		t.Fatal("search field is visible with search disabled")
	}
	chaptersSig.Set(false)
	checkRows("Opening", "Index", "Closing")
	searchSig.Set(true)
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
			messagenav.Directory(&state, entriesSig, messagenav.DirectoryOptions{
				SearchFunc: searchSig.Get,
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
				messagenav.Navigator(ownerSig.Peek(), entriesSig, messagenav.NavigatorOptions{
					Options:   messagenav.Options{OnNavigate: func(id string) { jumps = append(jumps, id) }},
					Prefs:     prefsSig,
					StateFunc: ownerSig.Get,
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
						Options: messagenav.Options{ReduceMotion: true}, Search: true, Numbered: true,
					})
				}, 400, 360)
				defer tt.Close()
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
