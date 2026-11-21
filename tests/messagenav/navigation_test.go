package messagenav_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/messagenav"
)

func TestNumberedDirectoryFitsSourceTextWithoutRepeatedMetadata(t *testing.T) {
	var state messagenav.State
	chosen := ""
	entries := []messagenav.Entry{
		{ID: "short", Round: 1, Label: "Plan the journal", Meta: "Turn 1 · User", Detail: "Original request"},
		{ID: "long", Round: 2, Label: strings.Repeat("Keep the original source readable. ", 8), Meta: "Turn 2 · User"},
		{ID: "chapter", Round: 2, Kind: messagenav.Chapter, Label: "Reading rhythm", Meta: "Chapter · Turn 2"},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		messagenav.Directory(c, &state, entries, messagenav.DirectoryOptions{
			Options: messagenav.Options{Height: 320, OnNavigate: func(id string) { chosen = id }}, Numbered: true,
		})
	}, 280, 360)
	short, ok := tt.AccessByRole(ui.RoleButton, entries[0].Label)
	if !ok || short.Bounds.H < 36 || short.Bounds.H > 44 {
		t.Fatalf("short source retains empty vertical space: %+v", short.Bounds)
	}
	long, ok := tt.AccessByRole(ui.RoleButton, entries[1].Label)
	if !ok || long.Bounds.H <= short.Bounds.H || long.Bounds.H > 60 {
		t.Fatalf("long source must grow to two bounded lines: short=%+v long=%+v", short.Bounds, long.Bounds)
	}
	if short.Description != "Turn 1 · User · Original request" {
		t.Fatalf("original context lost from accessibility: %q", short.Description)
	}
	for _, entry := range entries {
		for _, text := range tt.Texts() {
			if text == entry.Meta {
				t.Fatalf("numbered source repeats metadata %q", entry.Meta)
			}
		}
	}
	if err := tt.Click("Reading rhythm"); err != nil {
		t.Fatal(err)
	}
	if chosen != "chapter" {
		t.Fatalf("compact chapter lost source identity: %q", chosen)
	}
	tt.SetPreferences(ui.Preferences{Pointer: ui.PointerCoarse})
	short, _ = tt.AccessByRole(ui.RoleButton, entries[0].Label)
	if short.Bounds.H < 44 {
		t.Fatalf("compact coarse-pointer target too small: %+v", short.Bounds)
	}
}

func TestDirectorySearchKeepsOriginalAnchorAndDoesNotNavigateOnTyping(t *testing.T) {
	var s messagenav.State
	chosen, calls := "", 0
	entries := []messagenav.Entry{
		{ID: "turn-a", Label: "Opening", Meta: "Turn 1"},
		{ID: "chapter-a", Kind: messagenav.Chapter, Label: "Layout", Detail: "中文 İSTANBUL Kelvin", Meta: "Turn 1"},
		{ID: "chapter-b", Kind: messagenav.Chapter, Label: "Layout", Detail: "Binding", Meta: "Turn 1"},
	}
	options := messagenav.DirectoryOptions{Options: messagenav.Options{Label: "Contents", Height: 320, OnNavigate: func(id string) { chosen = id; calls++ }}, Search: true}
	tt := ui.NewTester(func(c *ui.Context) { messagenav.Directory(c, &s, entries, options) }, 340, 400)
	tt.SetLocale("en")
	if err := tt.Click("Search conversation"); err != nil {
		t.Fatal(err)
	}
	tt.Type("中文 istanbul kelvin")
	if calls != 0 {
		t.Fatal("typing navigated")
	}
	if err := tt.Click("Layout"); err != nil {
		t.Fatal(err)
	}
	if chosen != "chapter-a" || calls != 1 {
		t.Fatalf("jump=%q calls=%d", chosen, calls)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Binding")
	if err := tt.Click("Layout"); err != nil {
		t.Fatal(err)
	}
	if chosen != "chapter-b" || calls != 2 {
		t.Fatalf("filtered repeated title lost identity: %q calls=%d", chosen, calls)
	}
	entries = []messagenav.Entry{{ID: "replacement", Label: "New", Detail: "Binding"}}
	tt.Frame()
	if calls != 2 {
		t.Fatal("source replacement navigated")
	}
	if err := tt.Click("New"); err != nil {
		t.Fatal(err)
	}
	if chosen != "replacement" || calls != 3 {
		t.Fatalf("replacement %q %d", chosen, calls)
	}
}

func TestRailKeyboardWindowingAndSettling(t *testing.T) {
	var s messagenav.State
	entries := make([]messagenav.Entry, 1000)
	for i := range entries {
		entries[i] = messagenav.Entry{ID: fmt.Sprint(i), Label: fmt.Sprintf("Turn %d", i)}
	}
	chosen := ""
	tt := ui.NewTester(func(c *ui.Context) {
		messagenav.Rail(c, &s, entries, messagenav.Options{Label: "Turns", Height: 220, ActiveID: "0", OnNavigate: func(id string) { chosen = id }})
	}, 400, 250)
	if _, ok := tt.Find("Turn 500"); ok {
		t.Fatal("offscreen row mounted")
	}
	if err := tt.Click("Turn 0"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnd)
	if chosen != "999" {
		t.Fatalf("End chose %q", chosen)
	}
	tt.Key(0, ui.KeyHome)
	if chosen != "0" {
		t.Fatalf("Home chose %q", chosen)
	}
	tt.Move(300, 240)
	tt.Advance(time.Second)
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("idle rail keeps animating")
	}
}

func TestRailKeyboardInspectionOwnsOnePreview(t *testing.T) {
	var state messagenav.State
	chosen := ""
	entries := []messagenav.Entry{
		{ID: "a", Label: "First", Detail: "First source detail"},
		{ID: "b", Label: "Second", Detail: "Second source detail"},
		{ID: "c", Label: "Third", Detail: "Third source detail"},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		messagenav.Rail(c, &state, entries, messagenav.Options{OnNavigate: func(id string) { chosen = id }})
	}, 500, 400)
	if err := tt.Click("First"); err != nil {
		t.Fatal(err)
	}
	third, _ := tt.Find("Third")
	tt.Move(third.X+third.W/2, third.Y+third.H/2)
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("Third source detail") {
		t.Fatal("pointer preview did not open")
	}
	tt.Key(0, ui.KeyDown)
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("Second source detail") || tt.HasText("Third source detail") {
		list, _ := tt.AccessByRole(ui.RoleList, "")
		t.Fatalf("keyboard/pointer preview handoff: chosen=%s focused=%v %v", chosen, list.Focused, tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if tt.HasText("Second source detail") || tt.HasText("Third source detail") {
		t.Fatal("Escape reopens the resting pointer preview")
	}
	first, _ := tt.Find("First")
	tt.Move(first.X+first.W/2, first.Y+first.H/2)
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("First source detail") {
		t.Fatal("moving to another source did not restore pointer previews")
	}
	tt.Move(third.X+third.W/2, third.Y+third.H/2)
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("Third source detail") {
		t.Fatal("returning to the dismissed source kept its preview suppressed")
	}
}

func TestRailLongPreviewStaysWithinItsSurface(t *testing.T) {
	var state messagenav.State
	entries := []messagenav.Entry{{ID: "a", Meta: strings.Repeat("Source context ", 80), Label: strings.Repeat("An original source prompt\n", 35), Detail: strings.Repeat("Original response detail\n", 35)}}
	tt := ui.NewTester(func(c *ui.Context) { messagenav.Rail(c, &state, entries, messagenav.Options{}) }, 500, 600)
	tt.Move(18, 7)
	tt.Advance(time.Second)
	tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok || tip.Bounds.W <= 0 || tip.Bounds.H <= 0 || tip.Bounds.H > 300 {
		t.Fatalf("preview missing or exceeds its bounded height: %+v", tip.Bounds)
	}
	img := tt.Image()
	for y := int(tip.Bounds.Y+tip.Bounds.H) + 12; y < 600; y++ {
		background := img.RGBAAt(490, y)
		for x := int(tip.Bounds.X) + 16; x < int(tip.Bounds.X+tip.Bounds.W)-16; x++ {
			if img.RGBAAt(x, y) != background {
				t.Fatalf("preview text escapes its surface at %d,%d", x, y)
			}
		}
	}
}

func TestRailHoveredChapterIsTheUniqueWavePeak(t *testing.T) {
	var state messagenav.State
	entries := []messagenav.Entry{{ID: "a", Label: "Turn"}, {ID: "b", Kind: messagenav.Chapter, Label: "First stage"}, {ID: "c", Kind: messagenav.Chapter, Label: "Next stage"}}
	tt := ui.NewTester(func(c *ui.Context) { messagenav.Rail(c, &state, entries, messagenav.Options{ActiveID: "a"}) }, 400, 240)
	row, _ := tt.Find("First stage")
	tt.Move(row.X+row.W/2, row.Y+row.H/2)
	tt.Advance(300 * time.Millisecond)
	img := tt.Image()
	widths := make([]int, len(entries))
	for i, entry := range entries {
		r, _ := tt.Find(entry.Label)
		y := int(r.Y + r.H/2)
		bg := img.RGBAAt(390, y)
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if img.RGBAAt(x, y) != bg {
				widths[i]++
			}
		}
	}
	if widths[1] <= widths[0] || widths[1] <= widths[2] || widths[1] > 28 || widths[2] <= 14 {
		t.Fatalf("hovered chapter loses its peak to a neighbour: %v", widths)
	}
}

func TestDirectorySearchFactsAndClearRecovery(t *testing.T) {
	state := messagenav.State{Query: "missing"}
	calls := 0
	entries := []messagenav.Entry{{ID: "a", Label: "Paper"}, {ID: "b", Label: "Paper binding"}}
	tt := ui.NewTester(func(c *ui.Context) {
		messagenav.Directory(c, &state, entries, messagenav.DirectoryOptions{Options: messagenav.Options{ReducedMotion: true, OnNavigate: func(string) { calls++ }}, Search: true, Numbered: true, Summary: "2 indexed · 3 saved"})
	}, 340, 360)
	tt.SetLocale("en")
	if !tt.HasText("0 matches") || !tt.HasText("2 indexed · 3 saved") || !tt.HasText("No matching entries") {
		t.Fatal("search outcome hid its result count or original index facts")
	}
	if err := tt.Click("Clear search"); err != nil {
		t.Fatal(err)
	}
	input, _ := tt.AccessByRole(ui.RoleTextField, "Search conversation")
	if state.Query != "" || calls != 0 || !input.Focused {
		t.Fatal("clear search navigated or lost editor focus")
	}
	tt.Type("Paper")
	if !tt.HasText("2 matches") || !tt.HasText("2 indexed · 3 saved") || calls != 0 {
		t.Fatal("matching query changed source facts or navigated")
	}
}

func TestDirectoryFilteringRemovesTheOldScrollFade(t *testing.T) {
	entries := make([]messagenav.Entry, 20)
	for i := range entries {
		entries[i] = messagenav.Entry{ID: fmt.Sprint(i), Round: i + 1, Label: fmt.Sprintf("Source %d", i)}
	}
	entries[0].Label = "Paper and binding"
	newDirectory := func(state *messagenav.State) *ui.Tester {
		return ui.NewTester(func(c *ui.Context) {
			c.SetTheme(ui.DarkTheme())
			messagenav.Directory(c, state, entries, messagenav.DirectoryOptions{Options: messagenav.Options{ActiveID: "0"}, Search: true, Numbered: true})
		}, 340, 360)
	}
	var state messagenav.State
	tt := newDirectory(&state)
	list, ok := tt.AccessByRole(ui.RoleList, "")
	if !ok || list.Bounds.W <= 0 || list.Bounds.H <= 0 {
		t.Fatal("source list missing before scrolling")
	}
	tt.Wheel(list.Bounds.X+100, list.Bounds.Y+100, 0, 10000)
	state.Query = "Paper"
	tt.Frame()
	reference := newDirectory(&messagenav.State{Query: "Paper"})
	row, ok := reference.Find("Paper and binding")
	if !ok || row.W <= 0 || row.H <= 0 {
		t.Fatal("reference source missing")
	}
	actual, ok := tt.Find("Paper and binding")
	if !ok || actual != row {
		t.Fatalf("filtered source missing or misplaced: actual=%+v want=%+v", actual, row)
	}
	got, want := tt.Image(), reference.Image()
	for y := int(row.Y); y < int(row.Y+row.H); y++ {
		for x := int(row.X); x < int(row.X+row.W); x++ {
			if got.RGBAAt(x, y) != want.RGBAAt(x, y) {
				t.Fatalf("filtered source keeps a stale scroll fade at %d,%d", x, y)
			}
		}
	}
}

func TestRailWaveIsFiniteAndReducedMotionIsImmediate(t *testing.T) {
	var state messagenav.State
	entries := make([]messagenav.Entry, 10)
	for i := range entries {
		entries[i] = messagenav.Entry{ID: fmt.Sprint(i), Label: fmt.Sprint(i)}
	}
	reduced := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(ui.LightTheme())
		messagenav.Rail(c, &state, entries, messagenav.Options{Height: 180, ReducedMotion: reduced})
	}, 400, 240)
	mark := func() (int, int) {
		img := tt.Image()
		row, ok := tt.Find("4")
		if !ok {
			t.Fatal("wave target row missing")
		}
		y := int(row.Y + row.H/2)
		bg := img.RGBAAt(390, y)
		left, count := -1, 0
		for x := int(row.X); x < int(row.X+row.W); x++ {
			if img.RGBAAt(x, y) != bg {
				if left < 0 {
					left = x
				}
				count++
			}
		}
		return left, count
	}
	restLeft, rest := mark()
	row, _ := tt.Find("4")
	tt.Move(row.X+row.W/2, row.Y+row.H/2)
	tt.Advance(60 * time.Millisecond)
	movingLeft, moving := mark()
	tt.Advance(240 * time.Millisecond)
	peakLeft, peak := mark()
	if rest < 8 || rest > 12 || moving <= rest || peak < moving || peak > 28 {
		t.Fatalf("wave widths rest=%d moving=%d peak=%d", rest, moving, peak)
	}
	tt.Move(350, 220)
	tt.Advance(60 * time.Millisecond)
	leavingLeft, leaving := mark()
	if restLeft != movingLeft || restLeft != peakLeft || restLeft != leavingLeft {
		t.Fatalf("wave moves its left edge: rest=%d moving=%d peak=%d leaving=%d", restLeft, movingLeft, peakLeft, leavingLeft)
	}
	if leaving < rest || leaving >= peak {
		t.Fatalf("wave does not contract on exit: rest=%d leaving=%d peak=%d", rest, leaving, peak)
	}
	reduced = true
	tt.Frame()
	if left, got := mark(); left != restLeft || got != rest {
		t.Fatalf("reduced mark left=%d width=%d want=%d/%d", left, got, restLeft, rest)
	}
	tt.Move(350, 220)
	tt.Advance(2 * time.Second)
	if tt.FramePending() {
		t.Fatal("resting rail continues requesting frames")
	}
}

func TestRailKeepsHostSurfaceAndCompactAlignedMarks(t *testing.T) {
	for _, dark := range []bool{false, true} {
		var state messagenav.State
		entries := []messagenav.Entry{{ID: "a", Label: "Opening"}, {ID: "b", Label: "Next"}, {ID: "chapter", Label: "Stage", Kind: messagenav.Chapter}}
		tt := ui.NewTester(func(c *ui.Context) {
			if dark {
				c.SetTheme(ui.DarkTheme())
			} else {
				c.SetTheme(ui.LightTheme())
			}
			ui.Column(c).Fill().Background(c.Theme().Surface).Children(func() { messagenav.Rail(c, &state, entries, messagenav.Options{ActiveID: "a", ReducedMotion: true}) })
		}, 200, 200)
		row, ok := tt.Find("Opening")
		if !ok || row.W > 36 {
			t.Fatalf("oversized rail: %+v", row)
		}
		img := tt.Image()
		for _, p := range [][2]int{{1, 2}, {34, 2}, {1, 20}, {34, 35}} {
			if got, want := img.RGBAAt(p[0], p[1]), img.RGBAAt(190, p[1]); got != want {
				t.Fatalf("dark=%v rail paints a separate surface at %v: %v != %v", dark, p, got, want)
			}
		}
		baseline := -1
		for _, label := range []string{"Opening", "Next", "Stage"} {
			r, _ := tt.Find(label)
			y := int(r.Y + r.H/2)
			bg := img.RGBAAt(190, y)
			left, right := 200, -1
			for x := 0; x < int(r.W); x++ {
				if img.RGBAAt(x, y) != bg {
					left = min(left, x)
					right = max(right, x)
				}
			}
			if baseline < 0 {
				baseline = left
			}
			if right < left || left != baseline {
				t.Fatalf("%s mark does not share the left baseline: %d..%d want left=%d", label, left, right, baseline)
			}
		}
	}
}

func TestNavigatorRetainsCoarsePointerTargets(t *testing.T) {
	var state messagenav.NavigatorState
	tt := ui.NewTester(func(c *ui.Context) {
		messagenav.Navigator(c, &state, []messagenav.Entry{{ID: "a", Label: "Opening"}, {ID: "b", Label: "Next"}}, messagenav.NavigatorOptions{})
	}, 400, 400)
	tt.SetLocale("en")
	tt.SetPreferences(ui.Preferences{Pointer: ui.PointerCoarse})
	var previous ui.Rect
	for _, label := range []string{"Open turn directory", "Opening", "Next"} {
		info, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok || info.Bounds.W < 44 || info.Bounds.H < 44 {
			t.Fatalf("coarse target %s is too small: %+v", label, info.Bounds)
		}
		if previous.H > 0 && info.Bounds.Y < previous.Y+previous.H {
			t.Fatalf("coarse targets overlap: %+v %+v", previous, info.Bounds)
		}
		previous = info.Bounds
	}
}

func TestChaptersOnlyKeepsSeparateStagesInOneTurn(t *testing.T) {
	var s messagenav.State
	var chosen string
	entries := []messagenav.Entry{{ID: "turn", Label: "Prompt"}, {ID: "design", Label: "Design", Kind: messagenav.Chapter, Meta: "Turn 1"}, {ID: "verify", Label: "Verify", Kind: messagenav.Chapter, Meta: "Turn 1"}}
	tt := ui.NewTester(func(c *ui.Context) {
		messagenav.Directory(c, &s, entries, messagenav.DirectoryOptions{Options: messagenav.Options{OnNavigate: func(id string) { chosen = id }}, ChaptersOnly: true})
	}, 320, 360)
	if _, ok := tt.Find("Prompt"); ok {
		t.Fatal("chapter view includes ordinary turn")
	}
	if err := tt.Click("Verify"); err != nil {
		t.Fatal(err)
	}
	if chosen != "verify" {
		t.Fatal(chosen)
	}
	entries = nil
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("empty replacement does not settle")
	}
}

func TestRailPreviewGlidesBetweenTicksAndSuppressesWhileDirectoryOpen(t *testing.T) {
	var state messagenav.NavigatorState
	entries := []messagenav.Entry{
		{ID: "t1", Round: 1, Label: "First source", Detail: "First detail", Meta: "Turn 1"},
		{ID: "t2", Round: 2, Label: "Second source", Detail: "Second detail", Meta: "Turn 2"},
		{ID: "c1", Round: 2, Kind: messagenav.Chapter, Label: "Chapter stage", Detail: "Chapter detail", Meta: "Chapter · Turn 2"},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		messagenav.Navigator(c, &state, entries, messagenav.NavigatorOptions{
			Options: messagenav.Options{Label: "Turns & chapters", ActiveID: "t1"},
		})
	}, 640, 480)
	first, ok := tt.Find("First source")
	if !ok {
		t.Fatal("first rail row missing")
	}
	chapter, ok := tt.Find("Chapter stage")
	if !ok {
		t.Fatal("chapter rail row missing")
	}
	tt.Move(first.X+first.W/2, first.Y+first.H/2)
	tt.Advance(250 * time.Millisecond)
	tip1, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok || !tt.HasText("First detail") {
		t.Fatal("initial rail preview did not appear")
	}
	// Scrubbing to another tick updates the single gliding preview immediately (warm handoff).
	tt.Move(chapter.X+chapter.W/2, chapter.Y+chapter.H/2)
	tt.Advance(40 * time.Millisecond)
	if !tt.HasText("Chapter detail") || tt.HasText("First detail") {
		t.Fatalf("warm handoff did not switch preview cleanly: %v", tt.Texts())
	}
	tt.Advance(300 * time.Millisecond)
	tip2, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok || tip2.Bounds.Y <= tip1.Bounds.Y {
		t.Fatalf("gliding preview did not advance vertically: before=%+v after=%+v", tip1.Bounds, tip2.Bounds)
	}
	// Opening the anchored directory suppresses rail hover previews so they never collide.
	state.Open = true
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if tt.HasText("Chapter detail") {
		t.Fatal("rail preview remained visible over open directory")
	}
	state.Open = false
	tt.Move(600, 440)
	tt.Advance(time.Second)
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("dismissed rail and directory continue requesting frames")
	}
}
