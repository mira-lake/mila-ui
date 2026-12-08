package messagenav_test

import (
	"runtime"
	"slices"
	"strconv"
	"testing"
	"time"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/messagenav"
)

func TestDirectoryLiteralFieldBoundaries(t *testing.T) {
	entries := []messagenav.Entry{{ID: "a", Label: "İzmir K", Detail: "ÉTUDE", Meta: "Maße"}}
	var state messagenav.State
	tt := ui.NewTester(func(c *ui.Context) {
		messagenav.Directory(c, &state, entries, messagenav.DirectoryOptions{Search: true})
	}, 400, 360)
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
		state.Query = tc.query
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, entries[0].Label); ok != tc.match {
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
	state := messagenav.State{Query: "note"}
	options := messagenav.DirectoryOptions{Search: true, Numbered: true}
	tt := ui.NewTester(func(c *ui.Context) {
		messagenav.Directory(c, &state, entries, options)
	}, 400, 420)
	tt.SetLocale("en")
	checkRows := func(labels ...string) {
		t.Helper()
		tt.Frame()
		for _, e := range entries {
			if _, ok := tt.AccessByRole(ui.RoleButton, e.Label); ok != slices.Contains(labels, e.Label) {
				t.Fatalf("query %q numbered=%t chapters=%t search=%t: %q present = %t, want rows %v",
					state.Query, options.Numbered, options.ChaptersOnly, options.Search, e.Label, ok, labels)
			}
		}
	}
	checkRows("Opening", "Closing")
	state.Query = "#004"
	checkRows("Opening", "Closing")
	options.ChaptersOnly = true
	checkRows("Closing")
	entries[2].Round = 83
	entries[0].Detail, entries[1].Detail, entries[2].Meta = "", "Note", ""
	checkRows()
	options.Numbered = false
	checkRows("Index")
	state.Query = "NOTE"
	checkRows("Index")
	entries[1].Kind, entries[0].Kind = messagenav.Turn, messagenav.Chapter
	checkRows()
	options.Search = false
	checkRows("Opening", "Closing")
	if _, ok := tt.AccessByRole(ui.RoleTextField, "Search conversation"); ok {
		t.Fatal("search field is visible with search disabled")
	}
	options.ChaptersOnly = false
	checkRows("Opening", "Index", "Closing")
	options.Search = true
	checkRows("Index")
}

func TestDirectoryNavigatesEditedAndReorderedSources(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "hidden", Label: "Other"},
		{ID: "a", Label: "First", Detail: "Marked", Round: 8},
		{ID: "b", Label: "Second", Detail: "Source text", Meta: "Marked", Round: 53},
	}
	var jumps []string
	state := messagenav.State{Query: "marked"}
	tt := ui.NewTester(func(c *ui.Context) {
		messagenav.Directory(c, &state, entries, messagenav.DirectoryOptions{
			Options: messagenav.Options{OnNavigate: func(id string) { jumps = append(jumps, id) }},
			Search:  true, Numbered: true,
		})
	}, 400, 360)
	tt.SetLocale("en")
	entries[1], entries[2] = entries[2], entries[1]
	tt.Frame()
	entries[1].ID, entries[1].Round, entries[1].Reverted = "edited", 103, true
	tt.Frame()
	row, ok := tt.AccessByRole(ui.RoleButton, "Second")
	if !ok || row.Description != "Marked · Source text · Reverted" || !tt.HasText("103") {
		t.Fatalf("edited row missing its original round or context: %+v", row)
	}
	if err := tt.Click("Search conversation"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	if !slices.Equal(jumps, []string{"edited", "a"}) {
		t.Fatalf("navigation after reorder = %v", jumps)
	}
	entries = entries[:1]
	tt.Frame()
	entries = append(entries, messagenav.Entry{ID: "next", Label: "Marked in label"})
	tt.Frame()
	if err := tt.Click("Marked in label"); err != nil {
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
	state := messagenav.State{Query: "absent"}
	mounted := true
	options := messagenav.DirectoryOptions{Search: true}
	tt := ui.NewTester(func(c *ui.Context) {
		if mounted {
			messagenav.Directory(c, &state, entries, options)
		}
	}, 400, 360)
	options.Search = false
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Source 0"); !ok {
		t.Fatal("unfiltered source missing")
	}
	mounted = false
	entries = nil
	tt.Frame()
	tt.Frame()
	runtime.GC()
	if source.Value() != nil {
		t.Fatal("unmounted directory retained the borrowed source slice")
	}
	runtime.KeepAlive(tt)
	runtime.KeepAlive(&state)
}

func TestNavigatorFilteredRowsAfterOwnerChange(t *testing.T) {
	for _, action := range []string{"replace open owner", "reopen during exit"} {
		t.Run(action, func(t *testing.T) {
			owner := &messagenav.NavigatorState{Open: true}
			prefs := messagenav.NavigatorPrefs{Pinned: true}
			owner.Directory.Query = "source"
			entries := []messagenav.Entry{
				{ID: "a", Label: "Source A", Round: 1},
				{ID: "b", Label: "Source B", Round: 2},
				{ID: "c", Label: "Source C", Round: 3},
			}
			var jumps []string
			tt := ui.NewTester(func(c *ui.Context) {
				messagenav.Navigator(c, owner, entries, messagenav.NavigatorOptions{
					Options: messagenav.Options{OnNavigate: func(id string) { jumps = append(jumps, id) }},
					Prefs:   &prefs,
				})
			}, 640, 600)
			tt.SetLocale("en")
			tt.Advance(time.Second)
			if !tt.HasText("3 matches") {
				t.Fatal("original directory missing its matches")
			}
			if action == "reopen during exit" {
				owner.Open = false
				tt.Frame()
				tt.Advance(16 * time.Millisecond)
				if _, ok := tt.AccessByRole(ui.RolePopup, "Turns & chapters"); ok {
					t.Fatal("closed directory remains accessible")
				}
				owner.Open = true
			} else {
				owner = &messagenav.NavigatorState{Open: true}
				owner.Directory.Query = "source"
			}
			entries = []messagenav.Entry{{ID: "replacement", Label: "New source", Round: 24}}
			tt.Frame()
			tt.Advance(time.Second)
			if !tt.HasText("24") {
				t.Fatal("new directory missing its original turn number")
			}
			if err := tt.Click("Search conversation"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyDown)
			if !slices.Equal(jumps, []string{"replacement"}) || !owner.Open {
				t.Fatalf("after %s: jumps=%v open=%t", action, jumps, owner.Open)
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
				state := messagenav.State{Query: tc.first}
				tt := ui.NewTester(func(c *ui.Context) {
					messagenav.Directory(c, &state, entries, messagenav.DirectoryOptions{
						Options: messagenav.Options{ReduceMotion: true}, Search: true, Numbered: true,
					})
				}, 400, 360)
				tt.Frame()
				b.ReportAllocs()
				for b.Loop() {
					if state.Query == tc.first {
						state.Query = tc.second
					} else {
						state.Query = tc.first
					}
					tt.Frame()
				}
			})
		}
	}
}

func TestDirectoryExcerptPreservesDottedI(t *testing.T) {
	const label = "İİİİİİİİİİ/İnput"
	state := messagenav.State{Query: "input"}
	tt := ui.NewTester(func(c *ui.Context) {
		messagenav.Directory(c, &state, []messagenav.Entry{{ID: "a", Label: label}}, messagenav.DirectoryOptions{Search: true})
	}, 400, 200)
	if !tt.HasText("…İİİİİİİ/İnput") {
		t.Fatalf("excerpt missing: %v", tt.AccessAll())
	}
}
