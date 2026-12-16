package messagenav_test

import (
	"fmt"
	"image/color"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/messagenav"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestNumberedDirectoryFitsSourceTextWithoutRepeatedMetadata(t *testing.T) {
	var state messagenav.State
	chosen := ""
	entries := []messagenav.Entry{
		{ID: "short", Round: 1, Label: "Plan the journal", Meta: "Turn 1 · User", Detail: "Original request"},
		{ID: "long", Round: 2, Label: strings.Repeat("Keep the original source readable. ", 8), Meta: "Turn 2 · User"},
		{ID: "chapter", Round: 2, Kind: messagenav.Chapter, Label: "Reading rhythm", Meta: "Chapter · Turn 2"},
	}
	h := testkit.New(t, func() {
		messagenav.Directory(&state, entries, messagenav.DirectoryOptions{
			Options: messagenav.Options{Height: 320, OnNavigate: func(id string) { chosen = id }}, Numbered: true,
		})
	}, testkit.WithSize(280, 360))
	short, ok := h.AccessByRole(ui.RoleButton, entries[0].Label)
	if !ok || short.Bounds.H < 36 || short.Bounds.H > 44 {
		t.Fatalf("short source retains empty vertical space: %+v", short.Bounds)
	}
	long, ok := h.AccessByRole(ui.RoleButton, entries[1].Label)
	if !ok || long.Bounds.H <= short.Bounds.H || long.Bounds.H > 60 {
		t.Fatalf("long source must grow to two bounded lines: short=%+v long=%+v", short.Bounds, long.Bounds)
	}
	if short.Description != "Turn 1 · User · Original request" {
		t.Fatalf("original context lost from accessibility: %q", short.Description)
	}
	for _, entry := range entries {
		for _, text := range h.Texts() {
			if text == entry.Meta {
				t.Fatalf("numbered source repeats metadata %q", entry.Meta)
			}
		}
	}
	if err := h.Click("Reading rhythm"); err != nil {
		t.Fatal(err)
	}
	if chosen != "chapter" {
		t.Fatalf("compact chapter lost source identity: %q", chosen)
	}
	h.SetPreferences(ui.Preferences{Pointer: ui.PointerCoarse})
	h.Frame()
	short, _ = h.AccessByRole(ui.RoleButton, entries[0].Label)
	if short.Bounds.H < 44 {
		t.Fatalf("compact coarse-pointer target too small: %+v", short.Bounds)
	}
}

func TestNumberedDirectoryKeepsLargeTurnOnOneLine(t *testing.T) {
	var state messagenav.State
	entries := []messagenav.Entry{
		{ID: "short", Round: 8, Label: "Short source"},
		{ID: "long", Round: 12345, Label: "Long numbered source"},
	}
	h := testkit.New(t, func() {
		messagenav.Directory(&state, entries, messagenav.DirectoryOptions{Numbered: true})
	}, testkit.WithSize(320, 240))
	short, shortOK := h.Find("8")
	long, longOK := h.Find("12345")
	longRow, rowOK := h.AccessByRole(ui.RoleButton, "Long numbered source")
	if !shortOK || !longOK || !rowOK || long.W <= 16 || short.X+short.W != long.X+long.W || long.H != short.H || longRow.Bounds.H > 40 {
		t.Fatalf("long turn number must fit on one line: short=%+v long=%+v row=%+v", short, long, longRow.Bounds)
	}
}

func TestDirectorySearchKeepsOriginalAnchorAndDoesNotNavigateOnTyping(t *testing.T) {
	var state messagenav.State
	chosen, calls := "", 0
	entriesSig := ui.NewSignalFunc([]messagenav.Entry{
		{ID: "turn-a", Label: "Opening", Meta: "Turn 1"},
		{ID: "chapter-a", Kind: messagenav.Chapter, Label: "Layout", Detail: "中文 İSTANBUL Kelvin", Meta: "Turn 1"},
		{ID: "chapter-b", Kind: messagenav.Chapter, Label: "Layout", Detail: "Binding", Meta: "Turn 1"},
	}, nil)
	h := testkit.New(t, func() {
		messagenav.Directory(&state, entriesSig, messagenav.DirectoryOptions{
			Options: messagenav.Options{Label: prop.Str("Contents"), Height: 320, OnNavigate: func(id string) { chosen = id; calls++ }},
			Search:  true,
		})
	}, testkit.WithSize(340, 400))
	h.SetLocale("en")
	if err := h.Click("Search conversation"); err != nil {
		t.Fatal(err)
	}
	h.Type("中文 istanbul kelvin")
	if calls != 0 {
		t.Fatal("typing navigated")
	}
	if err := h.Click("Layout"); err != nil {
		t.Fatal(err)
	}
	if chosen != "chapter-a" || calls != 1 {
		t.Fatalf("jump=%q calls=%d", chosen, calls)
	}
	h.Key(0, ui.KeyEscape)
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("Binding")
	if err := h.Click("Layout"); err != nil {
		t.Fatal(err)
	}
	if chosen != "chapter-b" || calls != 2 {
		t.Fatalf("filtered repeated title lost identity: %q calls=%d", chosen, calls)
	}
	entriesSig.Set([]messagenav.Entry{{ID: "replacement", Label: "New", Detail: "Binding"}})
	h.Frame()
	if calls != 2 {
		t.Fatal("source replacement navigated")
	}
	if err := h.Click("New"); err != nil {
		t.Fatal(err)
	}
	if chosen != "replacement" || calls != 3 {
		t.Fatalf("replacement %q %d", chosen, calls)
	}
}

func TestRailKeyboardWindowingAndSettling(t *testing.T) {
	var state messagenav.State
	entries := make([]messagenav.Entry, 1000)
	for i := range entries {
		entries[i] = messagenav.Entry{ID: fmt.Sprint(i), Label: fmt.Sprintf("Turn %d", i)}
	}
	chosen := ""
	h := testkit.New(t, func() {
		messagenav.Rail(&state, entries, messagenav.Options{Label: prop.Str("Turns"), Height: 220, ActiveID: prop.Str("0"), OnNavigate: func(id string) { chosen = id }})
	}, testkit.WithSize(400, 250))
	if _, ok := h.Find("Turn 500"); ok {
		t.Fatal("offscreen row mounted")
	}
	if err := h.Click("Turn 0"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyEnd)
	if chosen != "999" {
		t.Fatalf("End chose %q", chosen)
	}
	h.Key(0, ui.KeyHome)
	if chosen != "0" {
		t.Fatalf("Home chose %q", chosen)
	}
	h.MoveTo(ui.Point{X: 300, Y: 240})
	h.Advance(time.Second)
	h.Advance(time.Second)
	if h.Animating() || h.FrameRequested() {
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
	h := testkit.New(t, func() {
		messagenav.Rail(&state, entries, messagenav.Options{OnNavigate: func(id string) { chosen = id }})
	}, testkit.WithSize(500, 400))
	if err := h.Click("First"); err != nil {
		t.Fatal(err)
	}
	third, _ := h.Find("Third")
	h.MoveTo(ui.Point{X: third.X + third.W/2, Y: third.Y + third.H/2})
	h.Advance(300 * time.Millisecond)
	if !h.HasText("Third source detail") {
		t.Fatal("pointer preview did not open")
	}
	h.Key(0, ui.KeyDown)
	h.Advance(300 * time.Millisecond)
	if !h.HasText("Second source detail") || h.HasText("Third source detail") {
		list, _ := h.AccessByRole(ui.RoleList, "")
		t.Fatalf("keyboard/pointer preview handoff: chosen=%s focused=%v %v", chosen, list.Focused, h.Texts())
	}
	h.Key(0, ui.KeyEscape)
	h.Advance(time.Second)
	if h.HasText("Second source detail") || h.HasText("Third source detail") {
		t.Fatal("Escape reopens the resting pointer preview")
	}
	first, _ := h.Find("First")
	h.MoveTo(ui.Point{X: first.X + first.W/2, Y: first.Y + first.H/2})
	h.Advance(300 * time.Millisecond)
	if !h.HasText("First source detail") {
		t.Fatal("moving to another source did not restore pointer previews")
	}
	h.MoveTo(ui.Point{X: third.X + third.W/2, Y: third.Y + third.H/2})
	h.Advance(300 * time.Millisecond)
	if !h.HasText("Third source detail") {
		t.Fatal("returning to the dismissed source kept its preview suppressed")
	}
}

func TestRailLongPreviewStaysWithinItsSurface(t *testing.T) {
	var state messagenav.State
	entries := []messagenav.Entry{{ID: "a", Meta: strings.Repeat("Source context ", 80), Label: strings.Repeat("An original source prompt\n", 35), Detail: strings.Repeat("Original response detail\n", 35)}}
	h := testkit.New(t, func() { messagenav.Rail(&state, entries, messagenav.Options{}) }, testkit.WithSize(500, 600))
	h.MoveTo(ui.Point{X: 18, Y: 7})
	h.Advance(time.Second)
	tip, ok := h.AccessByRole(ui.RoleTooltip, "")
	if !ok || tip.Bounds.W <= 0 || tip.Bounds.H <= 0 || tip.Bounds.H > 300 {
		t.Fatalf("preview missing or exceeds its bounded height: %+v", tip.Bounds)
	}
	img := h.Image()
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
	h := testkit.New(t, func() { messagenav.Rail(&state, entries, messagenav.Options{ActiveID: prop.Str("a")}) }, testkit.WithSize(400, 240))
	row, _ := h.Find("First stage")
	h.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
	h.Advance(300 * time.Millisecond)
	img := h.Image()
	widths := make([]int, len(entries))
	for i, entry := range entries {
		a, _ := h.AccessByRole(ui.RoleButton, entry.Label)
		r := a.Bounds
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
	var state messagenav.State
	state.SetQuery("missing")
	calls := 0
	entries := []messagenav.Entry{{ID: "a", Label: "Paper"}, {ID: "b", Label: "Paper binding"}}
	h := testkit.New(t, func() {
		messagenav.Directory(&state, entries, messagenav.DirectoryOptions{
			Options: messagenav.Options{OnNavigate: func(string) { calls++ }},
			Search:  true, Numbered: true, Summary: prop.Str("2 indexed · 3 saved"),
		})
	}, testkit.WithSize(340, 360), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	if !h.HasText("0 matches") || !h.HasText("2 indexed · 3 saved") || !h.HasText("No matching entries") {
		t.Fatal("search outcome hid its result count or original index facts")
	}
	if err := h.Click("Clear search"); err != nil {
		t.Fatal(err)
	}
	inp, _ := h.AccessByRole(ui.RoleTextField, "Search conversation")
	if state.Query() != "" || calls != 0 || !inp.Focused {
		t.Fatal("clear search navigated or lost editor focus")
	}
	h.Type("Paper")
	if !h.HasText("2 matches") || !h.HasText("2 indexed · 3 saved") || calls != 0 {
		t.Fatal("matching query changed source facts or navigated")
	}
	h.Type(" binding")
	if !h.HasText("1 match") || h.HasText("1 matches") || calls != 0 {
		t.Fatal("one result should use the singular count without navigating")
	}
}

func TestDirectoryFilteringRemovesTheOldScrollFade(t *testing.T) {
	entries := make([]messagenav.Entry, 20)
	for i := range entries {
		entries[i] = messagenav.Entry{ID: fmt.Sprint(i), Round: i + 1, Label: fmt.Sprintf("Source %d", i)}
	}
	entries[0].Label = "Paper and binding"
	newDirectory := func(state *messagenav.State) *testkit.Harness {
		return testkit.New(t, func() {
			messagenav.Directory(state, entries, messagenav.DirectoryOptions{
				Options: messagenav.Options{ActiveID: prop.Str("0")}, Search: true, Numbered: true,
			})
		}, testkit.WithSize(340, 360), testkit.WithMode(theme.AppearanceDark))
	}
	var state messagenav.State
	h := newDirectory(&state)
	list, ok := h.AccessByRole(ui.RoleList, "")
	if !ok || list.Bounds.W <= 0 || list.Bounds.H <= 0 {
		t.Fatal("source list missing before scrolling")
	}
	h.Scroll(ui.Point{X: list.Bounds.X + 100, Y: list.Bounds.Y + 100}, 0, 10000)
	state.SetQuery("Paper")
	h.Frame()
	var refState messagenav.State
	refState.SetQuery("Paper")
	reference := newDirectory(&refState)
	row, ok := reference.Find("Paper and binding")
	if !ok || row.W <= 0 || row.H <= 0 {
		t.Fatal("reference source missing")
	}
	actual, ok := h.Find("Paper and binding")
	if !ok || actual != row {
		t.Fatalf("filtered source missing or misplaced: actual=%+v want=%+v", actual, row)
	}
	got, want := h.Image(), reference.Image()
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
	reduced := ui.NewSignal(false)
	h := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			messagenav.Rail(&state, entries, messagenav.Options{Height: 180})
		}).Style(s.Size(s.Fill))
	}, testkit.WithSize(400, 240), testkit.WithMode(theme.AppearanceLight))
	mark := func() (int, int) {
		img := h.Image()
		a, ok := h.AccessByRole(ui.RoleButton, "4")
		if !ok {
			t.Fatal("wave target row missing")
		}
		row := a.Bounds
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
	row, _ := h.Find("4")
	h.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
	h.Advance(60 * time.Millisecond)
	movingLeft, moving := mark()
	h.Advance(240 * time.Millisecond)
	peakLeft, peak := mark()
	if rest < 3 || rest > 5 || moving <= rest || peak < moving || peak > 28 {
		t.Fatalf("wave widths rest=%d moving=%d peak=%d", rest, moving, peak)
	}
	h.MoveTo(ui.Point{X: 350, Y: 220})
	h.Advance(60 * time.Millisecond)
	leavingLeft, leaving := mark()
	if restLeft != movingLeft || restLeft != peakLeft || restLeft != leavingLeft {
		t.Fatalf("wave moves its left edge: rest=%d moving=%d peak=%d leaving=%d", restLeft, movingLeft, peakLeft, leavingLeft)
	}
	if leaving < rest || leaving >= peak {
		t.Fatalf("wave does not contract on exit: rest=%d leaving=%d peak=%d", rest, leaving, peak)
	}
	reduced.Set(true)
	h.Frame()
	if left, got := mark(); left != restLeft || got != rest {
		t.Fatalf("reduced mark left=%d width=%d want=%d/%d", left, got, restLeft, rest)
	}
	h.MoveTo(ui.Point{X: 350, Y: 220})
	h.Advance(2 * time.Second)
	if h.Animating() || h.FrameRequested() {
		t.Fatal("resting rail continues requesting frames")
	}
}

func TestRailKeepsHostSurfaceAndCompactAlignedMarks(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		t.Run(string(mode), func(t *testing.T) {
			var state messagenav.State
			entries := []messagenav.Entry{{ID: "a", Label: "Opening"}, {ID: "b", Label: "Next"}, {ID: "chapter", Label: "Stage", Kind: messagenav.Chapter}}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Background(s.Palette.Surface)).Children(func() {
					messagenav.Rail(&state, entries, messagenav.Options{ActiveID: prop.Str("a")})
				})
			}, testkit.WithSize(200, 200), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			row, ok := h.Find("Opening")
			if !ok || row.W > 36 {
				t.Fatalf("oversized rail: %+v", row)
			}
			img := h.Image()
			for _, p := range [][2]int{{1, 2}, {34, 2}, {1, 20}, {34, 35}} {
				if got, want := img.RGBAAt(p[0], p[1]), img.RGBAAt(190, p[1]); got != want {
					t.Fatalf("mode=%v rail paints a separate surface at %v: %v != %v", mode, p, got, want)
				}
			}
			baseline := -1
			for _, label := range []string{"Opening", "Next", "Stage"} {
				r, _ := h.Find(label)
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
		})
	}
}

func TestNavigatorRetainsCoarsePointerTargets(t *testing.T) {
	var state messagenav.NavigatorState
	h := testkit.New(t, func() {
		messagenav.Navigator(&state, []messagenav.Entry{{ID: "a", Label: "Opening"}, {ID: "b", Label: "Next"}}, messagenav.NavigatorOptions{})
	}, testkit.WithSize(400, 400))
	h.SetLocale("en")
	h.SetPreferences(ui.Preferences{Pointer: ui.PointerCoarse})
	h.Frame()
	var previous ui.Rect
	for _, label := range []string{"Open turn directory", "Opening", "Next"} {
		info, ok := h.AccessByRole(ui.RoleButton, label)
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
	var state messagenav.State
	var chosen string
	entriesSig := ui.NewSignalFunc([]messagenav.Entry{
		{ID: "turn", Label: "Prompt"},
		{ID: "design", Label: "Design", Kind: messagenav.Chapter, Meta: "Turn 1"},
		{ID: "verify", Label: "Verify", Kind: messagenav.Chapter, Meta: "Turn 1"},
	}, nil)
	h := testkit.New(t, func() {
		messagenav.Directory(&state, entriesSig, messagenav.DirectoryOptions{
			Options: messagenav.Options{OnNavigate: func(id string) { chosen = id }}, ChaptersOnly: true,
		})
	}, testkit.WithSize(320, 360))
	if _, ok := h.Find("Prompt"); ok {
		t.Fatal("chapter view includes ordinary turn")
	}
	if err := h.Click("Verify"); err != nil {
		t.Fatal(err)
	}
	if chosen != "verify" {
		t.Fatal(chosen)
	}
	entriesSig.Set(nil)
	h.Frame()
	h.Advance(time.Second)
	if h.Animating() || h.FrameRequested() {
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
	h := testkit.New(t, func() {
		messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{
			Options: messagenav.Options{Label: prop.Str("Turns & chapters"), ActiveID: prop.Str("t1")},
		})
	}, testkit.WithSize(640, 480))
	first, ok := h.Find("First source")
	if !ok {
		t.Fatal("first rail row missing")
	}
	chapter, ok := h.Find("Chapter stage")
	if !ok {
		t.Fatal("chapter rail row missing")
	}
	h.MoveTo(ui.Point{X: first.X + first.W/2, Y: first.Y + first.H/2})
	h.Advance(250 * time.Millisecond)
	tip1, ok := h.AccessByRole(ui.RoleTooltip, "")
	if !ok || !h.HasText("First detail") {
		t.Fatal("initial rail preview did not appear")
	}
	// Scrubbing to another tick updates the single gliding preview immediately (warm handoff).
	h.MoveTo(ui.Point{X: chapter.X + chapter.W/2, Y: chapter.Y + chapter.H/2})
	h.Advance(40 * time.Millisecond)
	if !h.HasText("Chapter detail") || h.HasText("First detail") {
		t.Fatalf("warm handoff did not switch preview cleanly: %v", h.Texts())
	}
	mid, midOK := h.AccessByRole(ui.RoleTooltip, "")
	h.Advance(300 * time.Millisecond)
	tip2, ok := h.AccessByRole(ui.RoleTooltip, "")
	if !midOK || !ok || mid.Bounds.Y <= tip1.Bounds.Y || mid.Bounds.Y >= tip2.Bounds.Y {
		t.Fatalf("gliding preview must pass between anchors: before=%+v midway=%+v after=%+v", tip1.Bounds, mid.Bounds, tip2.Bounds)
	}
	// Opening the anchored directory suppresses rail hover previews so they never collide.
	state.SetOpen(true)
	h.Frame()
	h.Advance(200 * time.Millisecond)
	if h.HasText("Chapter detail") {
		t.Fatal("rail preview remained visible over open directory")
	}
	state.SetOpen(false)
	h.MoveTo(ui.Point{X: 600, Y: 440})
	h.Advance(time.Second)
	h.Advance(time.Second)
	if h.Animating() || h.FrameRequested() {
		t.Fatal("dismissed rail and directory continue requesting frames")
	}
}

func TestRailPreviewUsesWindowAppearanceAndFitsCenteredNarrowRail(t *testing.T) {
	var state messagenav.State
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Align(s.Center)).Children(func() {
			messagenav.Rail(&state, []messagenav.Entry{{ID: "t", Label: "Original turn", Detail: "Source preview"}}, messagenav.Options{})
		})
	}, testkit.WithSize(420, 250), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
	row, ok := h.Find("Original turn")
	if !ok {
		t.Fatal("rail row is missing")
	}
	h.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
	h.Advance(time.Second)
	tip, ok := h.AccessByRole(ui.RoleTooltip, "")
	if !ok || tip.Bounds.W <= 0 || tip.Bounds.H <= 0 {
		t.Fatalf("preview is missing: %+v", tip.Bounds)
	}
	if tip.Bounds.X < 12 || tip.Bounds.X+tip.Bounds.W > 408 {
		t.Errorf("centered rail preview escapes window margins: %+v", tip.Bounds)
	}
	img := h.Image()
	x, y := int(tip.Bounds.X+tip.Bounds.W)-14, int(tip.Bounds.Y)+10
	if got, want := img.RGBAAt(x, y), img.RGBAAt(0, 249); got != want {
		t.Errorf("pure black preview body = %v, window canvas = %v", got, want)
	}
}

func TestNavigatorOpeningDirectoryImmediatelySuppressesPaintedRailPreview(t *testing.T) {
	var state messagenav.NavigatorState
	entries := make([]messagenav.Entry, 25)
	for i := range entries {
		entries[i] = messagenav.Entry{ID: fmt.Sprint(i), Label: fmt.Sprintf("Source %d", i+1), Detail: "Original preview detail"}
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Background(s.Hex("#ccddee"))).Children(func() {
			messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{PanelHeight: 180})
		})
	}, testkit.WithSize(640, 480))
	row, ok := h.Find("Source 25")
	if !ok {
		t.Fatal("preview source missing")
	}
	h.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
	h.Advance(400 * time.Millisecond)
	tip, ok := h.AccessByRole(ui.RoleTooltip, "")
	if !ok || tip.Bounds.Y < 240 || tip.Bounds.W < 100 {
		t.Fatalf("preview missing or overlaps directory fixture: %+v", tip.Bounds)
	}
	x, y := int(tip.Bounds.X+tip.Bounds.W)-14, int(tip.Bounds.Y)+12
	before := h.Image()
	canvas := before.RGBAAt(639, y)
	if before.RGBAAt(x, y) == canvas {
		t.Fatal("sample misses the painted preview")
	}
	state.SetOpen(true)
	h.Frame()
	if got := h.Image().RGBAAt(x, y); got != canvas {
		t.Fatalf("opening left the preview's exit copy painted: got %v, want %v", got, canvas)
	}
}

func TestRailColdHoverDwellAndTouchOnlyActivation(t *testing.T) {
	var state messagenav.State
	var chosen string
	entries := []messagenav.Entry{
		{ID: "a", Label: "First source", Detail: "First preview"},
		{ID: "b", Label: "Second source", Detail: "Second preview"},
	}
	h := testkit.New(t, func() {
		messagenav.Rail(&state, entries, messagenav.Options{OnNavigate: func(id string) { chosen = id }})
	}, testkit.WithSize(420, 250), testkit.WithReduceMotion(true))
	moveTo := func(label string) {
		t.Helper()
		row, ok := h.Find(label)
		if !ok {
			t.Fatalf("missing %q", label)
		}
		h.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
	}
	// Each MoveTo advances 16ms and Advance(d) advances d+16ms, so 18ms
	// advances 50ms total (< 70ms cold dwell) per tick.
	moveTo("First source")
	h.Advance(18 * time.Millisecond)
	moveTo("Second source")
	h.Advance(18 * time.Millisecond)
	if h.HasText("Second preview") {
		t.Error("cold hover inherited the previous tick's dwell")
	}
	h.Advance(40 * time.Millisecond)
	if !h.HasText("Second preview") {
		t.Error("preview is missing after the second tick's dwell")
	}

	h.SetPreferences(ui.Preferences{Pointer: ui.PointerCoarse, AnyPointer: ui.PointerCoarse, NoHover: true, NoAnyHover: true})
	h.UsePointer(ui.PointerTouch, .5)
	h.Frame()
	first, _ := h.Find("First source")
	pt := ui.Point{X: first.X + first.W/2, Y: first.Y + first.H/2}
	h.Press(pt, 0)
	h.Advance(200 * time.Millisecond)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Error("touch-only press opened a hover preview")
	}
	h.Release(pt)
	if chosen != "a" {
		t.Fatalf("tap chose %q, want a", chosen)
	}
	h.Key(0, ui.KeyDown)
	if chosen != "b" || !h.HasText("Second preview") {
		t.Fatalf("keyboard inspection on a touch-capable window: chose %q, texts %v", chosen, h.Texts())
	}
}

func TestRailPreviewGlideHonorsBothReducedMotionSettings(t *testing.T) {
	for _, system := range []bool{false, true} {
		t.Run(fmt.Sprintf("system=%v", system), func(t *testing.T) {
			var state messagenav.State
			entries := make([]messagenav.Entry, 16)
			for i := range entries {
				entries[i] = messagenav.Entry{ID: fmt.Sprint(i), Label: fmt.Sprintf("Source %02d", i)}
			}
			reduced := ui.NewSignal(false)
			h := testkit.New(t, func() {
				theme.WithReducedMotion(reduced, func() {
					messagenav.Rail(&state, entries, messagenav.Options{})
				}).Style(s.Size(s.Fill))
			}, testkit.WithSize(460, 250))
			moveTo := func(i int) {
				t.Helper()
				row, ok := h.Find(entries[i].Label)
				if !ok {
					t.Fatalf("missing source %d", i)
				}
				h.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
			}
			tipY := func() float32 {
				t.Helper()
				tip, ok := h.AccessByRole(ui.RoleTooltip, "")
				if !ok || tip.Bounds.H <= 0 {
					t.Fatal("preview missing")
				}
				return tip.Bounds.Y
			}
			moveTo(4)
			h.Advance(400 * time.Millisecond)
			before := tipY()
			moveTo(14)
			h.Advance(40 * time.Millisecond)
			mid := tipY()
			if system {
				h.SetPreferences(ui.Preferences{ReduceMotion: true})
				h.Frame()
			} else {
				reduced.Set(true)
				h.Frame()
			}
			after := tipY()
			if !(before < mid && mid < after) {
				t.Fatalf("reducing in-flight movement should snap to target: before=%v mid=%v after=%v", before, mid, after)
			}
			h.Advance(time.Second)
			if settled := tipY(); settled != after || h.Animating() || h.FrameRequested() {
				t.Fatalf("reduced preview did not immediately settle: after=%v settled=%v", after, settled)
			}
		})
	}
}

func TestDirectoryRefreshesMatchesAfterInPlaceSourceEdit(t *testing.T) {
	var state messagenav.State
	state.SetQuery("journal")
	entries := []messagenav.Entry{
		{ID: "before", Label: "First source", Detail: "journal notes", Round: 4},
		{ID: "after", Label: "Second source", Detail: "reading list", Round: 5},
	}
	entriesSig := ui.NewSignalFunc(entries, nil)
	var chosen string
	h := testkit.New(t, func() {
		messagenav.Directory(&state, entriesSig, messagenav.DirectoryOptions{
			Options: messagenav.Options{OnNavigate: func(id string) { chosen = id }},
			Search:  true, Numbered: true,
		})
	}, testkit.WithSize(460, 300))
	h.SetLocale("en")
	if _, ok := h.Find("First source"); !ok {
		t.Fatal("original match is missing")
	}
	entries[0].Detail, entries[1].Detail = entries[1].Detail, entries[0].Detail
	entriesSig.Notify()
	h.Frame()
	if _, ok := h.Find("First source"); ok {
		t.Fatal("stale match survived source edit")
	}
	if err := h.Click("Second source"); err != nil || chosen != "after" {
		t.Fatalf("updated result chose %q, click error %v", chosen, err)
	}
	state.SetQuery("#4")
	h.Frame()
	if err := h.Click("First source"); err != nil || chosen != "before" {
		t.Fatalf("numeric result chose %q, click error %v", chosen, err)
	}
	entries[0].Round, entries[1].Round = entries[1].Round, entries[0].Round
	entriesSig.Notify()
	h.Frame()
	if err := h.Click("Second source"); err != nil || chosen != "after" {
		t.Fatalf("updated numeric result chose %q, click error %v", chosen, err)
	}
}

func TestRailUnmountImmediatelyRemovesPaintedPreview(t *testing.T) {
	var state messagenav.State
	entries := []messagenav.Entry{{ID: "a", Label: "First source", Detail: "Original preview detail"}}
	mounted := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Background(s.Hex("#ccddee"))).Children(func() {
			ui.Show(mounted, func() {
				messagenav.Rail(&state, entries, messagenav.Options{})
			})
		})
	}, testkit.WithSize(640, 480))
	open := func() {
		t.Helper()
		row, ok := h.Find("First source")
		if !ok {
			t.Fatal("rail source missing")
		}
		h.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
		h.Advance(400 * time.Millisecond)
	}
	open()
	tip, ok := h.AccessByRole(ui.RoleTooltip, "")
	if !ok {
		t.Fatal("rail preview did not open")
	}
	x, y := int(tip.Bounds.X+tip.Bounds.W)-14, int(tip.Bounds.Y)+12
	canvas := h.Image().RGBAAt(639, y)
	if h.Image().RGBAAt(x, y) == canvas {
		t.Fatal("sample misses the painted preview")
	}
	h.MoveTo(ui.Point{X: 639, Y: 479})
	if h.Image().RGBAAt(x, y) == canvas {
		t.Fatal("ordinary pointer exit lost its animation")
	}
	h.Advance(time.Second)
	open()
	mounted.Set(false)
	h.Frame()
	if got := h.Image().RGBAAt(x, y); got != canvas {
		t.Fatalf("unmounted rail left its exit preview painted: got %v, want %v", got, canvas)
	}
}

func TestDirectoryRTLLeadingMark(t *testing.T) {
	var state messagenav.State
	h := testkit.New(t, func() {
		messagenav.Directory(&state, []messagenav.Entry{{ID: "a", Label: "Alpha"}}, messagenav.DirectoryOptions{
			Options: messagenav.Options{ActiveID: prop.Str("a")},
		})
	}, testkit.WithSize(340, 200), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	marker := theme.TokensFor(theme.Theme(false)).Selection.Mark
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		h.SetDirection(dir)
		h.Frame()
		row, ok := h.AccessByRole(ui.RoleButton, "Alpha")
		if !ok {
			t.Fatal("missing row")
		}
		b := row.Bounds
		x := int(b.X) + 4
		if dir == ui.RightToLeft {
			x = int(b.X+b.W) - 5
		}
		got := h.Image().RGBAAt(x, int(b.Y+b.H/2))
		if got.R != marker.R || got.G != marker.G || got.B != marker.B {
			t.Fatalf("direction %v leading mark=%v, want %v", dir, got, marker)
		}
	}
}

func TestActiveSourceRevealAfterPaging(t *testing.T) {
	for _, surface := range []string{"rail", "directory"} {
		t.Run(surface, func(t *testing.T) {
			all := make([]messagenav.Entry, 120)
			for i := range all {
				all[i] = messagenav.Entry{ID: fmt.Sprint(i), Label: fmt.Sprintf("Source %d", i)}
			}
			entriesSig := ui.NewSignalFunc(all[:20], nil)
			activeSig := ui.NewSignal(all[0].ID)
			pendingSig := ui.NewSignal("")
			var state messagenav.State
			var chosen []string
			o := messagenav.Options{
				Height:     140,
				Label:      prop.Str("Sources"),
				ActiveID:   activeSig.Get,
				PendingID:  pendingSig.Get,
				OnNavigate: func(id string) { chosen = append(chosen, id) },
			}
			h := testkit.New(t, func() {
				if surface == "rail" {
					messagenav.Rail(&state, entriesSig, o)
				} else {
					messagenav.Directory(&state, entriesSig, messagenav.DirectoryOptions{Options: o})
				}
			}, testkit.WithSize(360, 200), testkit.WithReduceMotion(true))
			if err := h.Click(all[0].Label); err != nil {
				t.Fatal(err)
			}
			pendingSig.Set(all[1].ID)
			h.Frame()
			pending, ok := h.AccessByRole(ui.RoleButton, all[1].Label)
			if !ok || !pending.Busy || pending.Current == ui.CurrentLocation {
				t.Fatal("requesting a location must mark that source busy until the host reports reading it")
			}
			target := all[100]
			activeSig.Set(target.ID)
			pendingSig.Set("")
			h.Frame()
			entriesSig.Set(all)
			h.Frame()
			row, ok := h.AccessByRole(ui.RoleButton, target.Label)
			if !ok || row.Bounds.H <= 0 || row.Bounds.Y < 0 || row.Bounds.Y+row.Bounds.H > o.Height || row.Current != ui.CurrentLocation {
				t.Fatalf("paged active source is outside the viewport: found=%t bounds=%+v", ok, row.Bounds)
			}
			h.Scroll(ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2}, 0, -20000)
			h.Advance(time.Second)
			if first, ok := h.AccessByRole(ui.RoleButton, all[0].Label); !ok || first.Offscreen {
				t.Fatal("manual scrolling did not return to the first source")
			}
			entriesSig.Set(append([]messagenav.Entry{{ID: "older", Label: "Older source"}}, all...))
			h.Frame()
			if first, ok := h.AccessByRole(ui.RoleButton, all[0].Label); !ok || first.Offscreen {
				t.Fatal("prepending an older source pulled the viewport away from manual reading")
			}
			if len(chosen) != 1 || chosen[0] != all[0].ID {
				t.Fatalf("receiving a page emitted navigation: %v", chosen)
			}
		})
	}
}

func TestRailPointerClickDoesNotPaintFocusRing(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tok := app.Tokens()
	var state messagenav.State
	entries := []messagenav.Entry{
		{ID: "a", Label: "Turn 1"},
		{ID: "b", Label: "Turn 2"},
		{ID: "c", Label: "Turn 3"},
	}
	chosen := ""
	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Background(tok.Surface.Canvas)).Children(func() {
			messagenav.Rail(&state, entries, messagenav.Options{
				Label:      prop.Str("Turns"),
				Height:     120,
				ActiveID:   prop.Str("a"),
				OnNavigate: func(id string) { chosen = id },
			})
		})
	}, testkit.WithSize(160, 180), testkit.WithMode(theme.AppearanceLight))
	if err := h.Click("Turn 2"); err != nil {
		t.Fatal(err)
	}
	h.MoveTo(ui.Point{X: 150, Y: 170})
	h.Frame()
	if chosen != "b" {
		t.Fatalf("pointer click did not navigate: chosen=%q", chosen)
	}
	ring := color.RGBA{R: tok.Focus.Ring.R, G: tok.Focus.Ring.G, B: tok.Focus.Ring.B, A: 255}
	hasFocusRing := func() bool {
		img := h.Image()
		for x := 12; x < 70; x++ {
			for y := 12; y < 142; y++ {
				if img.RGBAAt(x, y) == ring {
					return true
				}
			}
		}
		return false
	}
	if hasFocusRing() {
		t.Fatalf("pointer click painted focus ring %v", ring)
	}

	h.Key(0, ui.KeyEnter)
	h.Frame()
	if !hasFocusRing() {
		t.Fatalf("pointer click -> Enter did not restore focus ring %v", ring)
	}

	if err := h.Click("Turn 2"); err != nil {
		t.Fatal(err)
	}
	h.MoveTo(ui.Point{X: 150, Y: 170})
	h.Frame()
	if hasFocusRing() {
		t.Fatalf("second pointer click painted focus ring %v", ring)
	}
	h.Key(0, ui.KeyDown)
	h.Frame()
	if chosen != "c" {
		t.Fatalf("ArrowDown after click did not navigate to c: chosen=%q", chosen)
	}
	if !hasFocusRing() {
		t.Fatalf("pointer click -> ArrowDown did not restore focus ring %v", ring)
	}

	if err := h.Click("Turn 3"); err != nil {
		t.Fatal(err)
	}
	h.MoveTo(ui.Point{X: 150, Y: 170})
	h.Frame()
	if hasFocusRing() {
		t.Fatalf("last-row pointer click painted focus ring %v", ring)
	}
	h.Key(0, ui.KeyDown)
	h.Frame()
	if !hasFocusRing() {
		t.Fatalf("pointer click on last row -> ArrowDown did not restore focus ring %v", ring)
	}
}
