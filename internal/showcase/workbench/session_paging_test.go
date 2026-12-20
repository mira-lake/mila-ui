package workbench

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSessionPagingDemo(t *testing.T) {
	s := New()
	defer s.Close()
	s.OpenPagingSession()
	tt := newWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		s.View(Host{Chrome: ChromeWeb})
	}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	view := &s.b1.sessions[pagingSessionID].anchor.sessionView
	h := &view.transcript
	settle := func() {
		for range 4 {
			tt.Frame()
		}
	}
	check := func(round, reads, evictions, cached int, spans ...string) {
		t.Helper()
		settle()
		v := h.paging.visible.Peek()
		if v.reads != reads || v.evictions != evictions || v.pages != len(spans) || v.cached != cached || v.pages != len(h.pages) {
			t.Fatalf("unexpected paging totals at #%d: %+v", round, v)
		}
		for i, want := range spans {
			if v.spans[i] != spanOf(h.pages[i]) || v.spans[i].text() != want || !tt.HasText(want) {
				t.Fatalf("span %d at #%d: want %s, got %+v", i, round, want, v)
			}
		}
		id := messageAnchor(round - 2)
		b, track := h.anchors[id].Bounds(), view.canvas.ScrollBounds()
		if b.Empty() || b.Y+b.H <= track.Y || b.Y >= track.Y+track.H || view.activeID.Peek() != id {
			t.Fatalf("missing target #%d: %v in %v, active %q", round, b, track, view.activeID.Peek())
		}
	}
	click := func(name string) {
		t.Helper()
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
	}
	check(10000, 1, 0, 48, "9953–10000")
	if h.paging.visible.Peek().loaded != 48 {
		t.Error("opening the transcript must report the initial read")
	}
	selection := view.activeID
	tt.SetLocale("en")
	check(10000, 1, 0, 48, "9953–10000")
	if view.activeID != selection || !tt.HasText("Loaded 48") {
		t.Error("relabeling the session changed its selection or read result")
	}
	// A larger viewport mounts more rows of the pinned tail without
	// asking for a different position.
	tt.Resize(960, 1626)
	check(10000, 1, 0, 48, "9953–10000")
	tt.Resize(1440, 900)
	check(10000, 1, 0, 48, "9953–10000")
	if !tt.HasText("Loaded 48") {
		t.Error("settling the viewport reported a navigation that never happened")
	}
	click("Open turn directory")
	settle()
	tt.Type("#7777")
	settle()
	if h.paging.visible.Peek().reads != 1 || len(h.pages) != 1 {
		t.Fatal("searching the directory read the transcript")
	}
	tt.Key(0, ui.KeyEscape)
	settle()

	click("#42")
	check(42, 2, 0, 98, "3–52", "9953–10000")
	click("#42")
	check(42, 2, 0, 98, "3–52", "9953–10000")
	if !tt.HasText("Cache hit") {
		t.Error("revisiting the mounted target kept the previous read result")
	}
	click("#1024")
	check(1024, 3, 0, 148, "1003–1052", "3–52", "9953–10000")
	click("#42")
	check(42, 3, 0, 148, "3–52", "1003–1052", "9953–10000")
	if !tt.HasText("Cache hit") {
		t.Fatal("missing cache reuse feedback")
	}
	click("#8888")
	check(8888, 4, 1, 150, "8853–8902", "3–52", "1003–1052")
	if h.paging.visible.Peek().evicted.text() != "9953–10000" || !tt.HasText("Loaded 50") {
		t.Fatal("missing eviction or read result")
	}
	click("Latest")
	check(10000, 5, 2, 148, "9953–10000", "8853–8902", "3–52")
	if !tt.HasText("Loaded 48") {
		t.Error("returning to the evicted tail should read it again")
	}
	click("Latest")
	check(10000, 5, 2, 148, "9953–10000", "8853–8902", "3–52")
	if !tt.HasText("Cache hit") {
		t.Error("returning to the mounted tail should reuse it")
	}
	focusSessionInput(t, tt)
	tt.Type("Continue the discussion")
	tt.Key(0, ui.KeyEnter)
	check(10001, 6, 2, 149, "9953–10001", "8853–8902", "3–52")
	if !tt.HasText("Loaded 1") {
		t.Fatal("an append must count only the additional row")
	}

	s.OpenLongSession()
	settle()
	if s.b1.sessions[longSessionID].anchor.sessionView.transcript.paging != nil || tt.HasText("9953–10001") {
		t.Fatal("ordinary conversation acquired a page observer")
	}
	s.OpenPagingSession()
	check(10001, 6, 2, 149, "9953–10001", "8853–8902", "3–52")
}

func TestSessionPagingDemoReads(t *testing.T) {
	var state sessionViewState
	defer state.close()
	h := &state.transcript
	h.saved = savedHistory{count: longSessionTurns - 2, locale: "en"}
	h.paging = newPagingDemo()
	state.canvas.FollowLatest()
	tt, _ := sessionTester(t, &state, nil)
	jump := func(round, reads, loaded int) {
		t.Helper()
		if err := tt.Click("Open turn directory"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Type(fmt.Sprintf("#%d", round))
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		for range 4 {
			tt.Frame()
		}
		v := h.paging.visible.Peek()
		if state.activeID.Peek() != messageAnchor(round-2) || v.reads != reads || v.loaded != loaded || !tt.HasText(v.result("en")) {
			t.Errorf("jump to #%d: want %d reads, %d loaded, got %+v", round, reads, loaded, v)
		}
	}
	jump(9960, 1, 0)
	jump(42, 2, 50)
	jump(5, 2, 0)
	jump(1024, 3, 50)
	// At a page boundary the viewport also mounts preceding rows. The
	// previous page is cached at #53, but both pages are new at #503.
	jump(53, 4, 50)
	jump(503, 6, 100)
}

func TestSessionPagingDemoScroll(t *testing.T) {
	var state sessionViewState
	defer state.close()
	h := &state.transcript
	h.saved = savedHistory{count: longSessionTurns - 2, locale: "en"}
	h.paging = newPagingDemo()
	state.canvas.FollowLatest()
	tt := newWorkbenchTester(t, func() {
		theme.AdoptOptions(ui.NewSignal(theme.AppearanceOptions{
			Mode: theme.AppearanceDark, Typography: theme.TypographyOptions{BaseSize: theme.BaseSizeMax},
		}))
		renderSessionView(&state, sessionViewOptions{Locale: "en", ReduceMotion: true})
	}, shellConversationMin, 760, ui.TesterOptions{ReduceMotion: true})
	for range 4 {
		tt.Frame()
	}
	track := state.canvas.ScrollBounds()
	shortcut := func(name string) ui.Point {
		t.Helper()
		b, ok := tt.AccessByRole(ui.RoleButton, name)
		if !ok || b.Bounds.X < theme.SpaceGroup || b.Bounds.X+b.Bounds.W > track.W-theme.SpaceGroup || b.Bounds.Y+b.Bounds.H > track.Y {
			t.Fatalf("shortcut %q outside the narrow header: %v", name, b.Bounds)
		}
		return b.Bounds.Center()
	}
	for _, n := range []int{1024, 8888, 42} {
		tt.ClickAt(shortcut(fmt.Sprintf("#%d", n)))
		for range 4 {
			tt.Frame()
		}
		if state.canvas.ScrollBounds() != track || state.activeID.Peek() != messageAnchor(n-2) {
			t.Fatalf("unstable track or missed shortcut #%d", n)
		}
	}
	before := h.paging.visible.Peek()
	hit := false
	for i := 0; i < 60 && h.paging.visible.Peek().reads == before.reads; i++ {
		tt.Scroll(track.Center(), 0, 180)
		tt.Frame()
		tt.Frame()
		hit = hit || tt.HasText("Cache hit")
	}
	after := h.paging.visible.Peek()
	if !hit || after.reads != before.reads+1 || after.evictions != before.evictions+1 || !tt.HasText("53–102") || state.canvas.ScrollBounds() != track {
		t.Fatalf("scroll through the next page: %+v to %+v", before, after)
	}
	tt.ClickAt(shortcut("Latest"))
	for range 4 {
		tt.Frame()
	}
	if state.activeID.Peek() != messageAnchor(h.count()) || !tt.HasText("9953–10000") {
		t.Fatal("latest did not reach the tail on the narrow header")
	}
}
