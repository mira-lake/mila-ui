package commandpalette_test

import (
	"fmt"
	"math"
	"runtime"
	"strings"
	"testing"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPaletteScopesWithOnSearchTabPreservesScopeFocus(t *testing.T) {
	s := commandpalette.State{Open: ui.NewSignal(true)}
	var searchQueries []string
	var scopeChanges []string

	tt := tester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		commandpalette.Palette(&s, sampleScopedItems(), commandpalette.Options{
			Title:         prop.Str("Search"),
			Scopes:        sampleScopes,
			OnScopeChange: func(id string) { scopeChanges = append(scopeChanges, id) },
			OnSearch:      func(q string) { searchQueries = append(searchQueries, q) },
		})
	}, 800, 640)

	if !tt.Focused("Search") {
		t.Fatal("editor did not receive initial focus")
	}

	// Shift+Tab from the search editor enters the scope strip without triggering OnSearch.
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Frame()
	if !s.Open.Peek() || len(searchQueries) != 0 {
		t.Fatalf("Shift+Tab from editor closed palette or fired OnSearch: open=%v queries=%v", s.Open.Peek(), searchQueries)
	}
	if !tt.Focused("All") {
		t.Fatal("Shift+Tab from editor did not focus active scope tab")
	}

	// Arrow navigation works inside the scope strip.
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if s.Scope.Peek() != "sessions" || !tt.Focused("Sessions") {
		t.Fatalf("Right on scope tab: scope=%q focused=%v", s.Scope.Peek(), tt.Focused("Sessions"))
	}

	// Pressing Tab while a scope button has focus must return focus to the search editor
	// instead of closing the dialog and firing OnSearch.
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !s.Open.Peek() || len(searchQueries) != 0 {
		t.Fatalf("Tab from scope button stole focus and triggered OnSearch: open=%v queries=%v", s.Open.Peek(), searchQueries)
	}
	if !tt.Focused("Search") {
		t.Fatal("Tab from scope button did not return focus to search editor")
	}

	// Once back in the search editor, Tab still triggers OnSearch handoff.
	s.Query.Set("audit")
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if s.Open.Peek() || len(searchQueries) != 1 || searchQueries[0] != "audit" {
		t.Fatalf("Tab from editor failed OnSearch handoff: open=%v queries=%v", s.Open.Peek(), searchQueries)
	}
}

func TestPaletteMissDoesNotRetainFilteredCatalog(t *testing.T) {
	s := commandpalette.State{Open: ui.NewSignal(true), Query: ui.NewSignal("no-such-command")}
	items := make([]commandpalette.Item, 512)
	for i := range items {
		items[i] = commandpalette.Item{
			ID:       fmt.Sprint(i),
			Label:    "Open workspace file",
			Shortcut: []string{"Ctrl", "P"},
		}
	}
	tailPtr := weak.Make(&items[len(items)-1].Shortcut[0])
	source := items
	rev := ui.NewSignal(0)

	tt := tester(t, func() {
		commandpalette.Palette(&s, func() []commandpalette.Item {
			rev.Get()
			return source
		}, commandpalette.Options{Title: prop.Str("Commands")})
	}, 640, 500)
	tt.Frame()

	// Drop the caller's slice reference without updating rev; the miss projection
	// must not retain the filtered-out catalog slice.
	items = nil
	source = nil
	runtime.GC()
	runtime.GC()
	if tailPtr.Value() != nil {
		t.Fatal("empty-match projection retained filtered-out catalog slice")
	}
	runtime.KeepAlive(tt)
}

func TestPaletteResizeUpdatesListHeightOnFirstFrame(t *testing.T) {
	s := commandpalette.State{Open: ui.NewSignal(true)}
	detail := strings.Repeat("wrapping detail segment ", 8)
	items := make([]commandpalette.Item, 16)
	for i := range items {
		items[i] = commandpalette.Item{
			ID:     fmt.Sprintf("item-%d", i),
			Label:  fmt.Sprintf("Command %d", i),
			Detail: detail,
		}
	}

	tt := tester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		commandpalette.Palette(&s, items, commandpalette.Options{Title: prop.Str("Commands"), MaxHeight: 420})
	}, 720, 640)
	tt.Frame()
	tt.Frame()

	wideList, ok := tt.AccessByRole(ui.RoleList, "Commands")
	if !ok {
		t.Fatal("missing command list at wide size")
	}

	// Narrow the window so each wrapping Detail expands in height; tt.Resize runs
	// the first resized frame immediately without waiting for a second settle frame.
	tt.Resize(300, 640)
	firstFrameList, ok := tt.AccessByRole(ui.RoleList, "Commands")
	if !ok {
		t.Fatal("missing command list after resize")
	}
	tt.Frame()
	tt.Frame()
	settledList, ok := tt.AccessByRole(ui.RoleList, "Commands")
	if !ok {
		t.Fatal("missing command list after settling")
	}

	t.Logf("list height: wide=%.1f firstFrameNarrow=%.1f settledNarrow=%.1f",
		wideList.Bounds.H, firstFrameList.Bounds.H, settledList.Bounds.H)
	if math.Abs(float64(wideList.Bounds.H-settledList.Bounds.H)) < 8 {
		t.Fatalf("test setup did not change snapped list height between wide (%.1f) and narrow (%.1f)",
			wideList.Bounds.H, settledList.Bounds.H)
	}
	if math.Abs(float64(firstFrameList.Bounds.H-settledList.Bounds.H)) > 2 {
		t.Fatalf("first frame after resize used stale cached row heights: first=%.1f settled=%.1f (wide=%.1f)",
			firstFrameList.Bounds.H, settledList.Bounds.H, wideList.Bounds.H)
	}
}

func BenchmarkPaletteLocalFilter(b *testing.B) {
	items := make([]commandpalette.Item, 1000)
	for i := range items {
		items[i] = commandpalette.Item{
			ID:       fmt.Sprintf("cmd-%04d", i),
			Label:    fmt.Sprintf("Run workspace task %d", i),
			Detail:   "Execute build and verification pipeline",
			Keywords: "build test check deploy",
			Meta:     "OPS-100",
			Group:    "Tasks",
		}
	}
	s := commandpalette.State{Open: ui.NewSignal(true), Query: ui.NewSignal("task 99")}
	tt := tester(b, func() {
		commandpalette.Palette(&s, items, commandpalette.Options{Title: prop.Str("Commands")})
	}, 800, 640)
	tt.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if i%2 == 0 {
			s.Query.Set("task 999")
		} else {
			s.Query.Set("no-matching-query")
		}
		tt.Frame()
	}
}

func TestPaletteDetailUpdatesListHeightOnFirstFrame(t *testing.T) {
	s := commandpalette.State{Open: ui.NewSignal(true)}
	detail := strings.Repeat("wrapping detail segment ", 8)
	items := make([]commandpalette.Item, 16)
	for i := range items {
		items[i] = commandpalette.Item{
			ID:    fmt.Sprintf("item-%d", i),
			Label: fmt.Sprintf("Command %d", i),
		}
	}

	live := ui.NewSignalFunc(items, nil)
	tt := tester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		commandpalette.Palette(&s, live, commandpalette.Options{Title: prop.Str("Commands"), MaxHeight: 420})
	}, 410, 640)
	tt.Frame()
	tt.Frame()

	shortList, ok := tt.AccessByRole(ui.RoleList, "Commands")
	if !ok {
		t.Fatal("missing initial command list")
	}

	updated := append([]commandpalette.Item(nil), items...)
	for i := range updated {
		updated[i].Detail = detail
	}
	live.Set(updated)
	tt.Frame()
	firstFrameList, ok := tt.AccessByRole(ui.RoleList, "Commands")
	if !ok {
		t.Fatal("missing command list after detail update")
	}
	tt.Frame()
	tt.Frame()
	settledList, ok := tt.AccessByRole(ui.RoleList, "Commands")
	if !ok {
		t.Fatal("missing command list after settling")
	}

	t.Logf("list height: short=%.1f firstFrameLong=%.1f settledLong=%.1f",
		shortList.Bounds.H, firstFrameList.Bounds.H, settledList.Bounds.H)
	if math.Abs(float64(shortList.Bounds.H-settledList.Bounds.H)) < 8 {
		t.Fatalf("test setup did not change snapped list height between short (%.1f) and long (%.1f)",
			shortList.Bounds.H, settledList.Bounds.H)
	}
	if math.Abs(float64(firstFrameList.Bounds.H-settledList.Bounds.H)) > 2 {
		t.Fatalf("first frame after detail update used stale cached row heights: first=%.1f settled=%.1f (short=%.1f)",
			firstFrameList.Bounds.H, settledList.Bounds.H, shortList.Bounds.H)
	}
}

func BenchmarkPaletteAllMatches(b *testing.B) {
	items := make([]commandpalette.Item, 1000)
	for i := range items {
		items[i] = commandpalette.Item{ID: fmt.Sprint(i), Label: "Command"}
	}
	for _, host := range []bool{false, true} {
		b.Run(fmt.Sprintf("host=%t", host), func(b *testing.B) {
			rev := ui.NewSignal(0)
			s := commandpalette.State{Open: ui.NewSignal(true)}
			if host {
				s.Query = ui.NewSignal("prepared")
			}
			tt := tester(b, func() {
				commandpalette.Palette(&s, func() []commandpalette.Item { rev.Get(); return items }, commandpalette.Options{HostFiltered: prop.Flag(host)})
			}, 800, 640)
			tt.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				rev.Set(i + 1)
				tt.Frame()
			}
		})
	}
}
