package messagenav_test

import (
	"fmt"
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/messagenav"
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

func TestNumberedDirectoryKeepsLargeTurnOnOneLine(t *testing.T) {
	var state messagenav.State
	entries := []messagenav.Entry{
		{ID: "short", Round: 8, Label: "Short source"},
		{ID: "long", Round: 12345, Label: "Long numbered source"},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		messagenav.Directory(c, &state, entries, messagenav.DirectoryOptions{Numbered: true})
	}, 320, 240)
	short, shortOK := tt.Find("8")
	long, longOK := tt.Find("12345")
	longRow, rowOK := tt.AccessByRole(ui.RoleButton, "Long numbered source")
	if !shortOK || !longOK || !rowOK || long.W <= 16 || short.X+short.W != long.X+long.W || long.H != short.H || longRow.Bounds.H > 40 {
		t.Fatalf("long turn number must fit on one line: short=%+v long=%+v row=%+v", short, long, longRow.Bounds)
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
		messagenav.Directory(c, &state, entries, messagenav.DirectoryOptions{Options: messagenav.Options{ReduceMotion: true, OnNavigate: func(string) { calls++ }}, Search: true, Numbered: true, Summary: "2 indexed · 3 saved"})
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
		messagenav.Rail(c, &state, entries, messagenav.Options{Height: 180, ReduceMotion: reduced})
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
	if rest < 3 || rest > 5 || moving <= rest || peak < moving || peak > 28 {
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
			ui.Column(c).Fill().Background(c.Theme().Surface).Children(func() { messagenav.Rail(c, &state, entries, messagenav.Options{ActiveID: "a", ReduceMotion: true}) })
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
	mid, midOK := tt.AccessByRole(ui.RoleTooltip, "")
	tt.Advance(300 * time.Millisecond)
	tip2, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !midOK || !ok || mid.Bounds.Y <= tip1.Bounds.Y || mid.Bounds.Y >= tip2.Bounds.Y {
		t.Fatalf("gliding preview must pass between anchors: before=%+v midway=%+v after=%+v", tip1.Bounds, mid.Bounds, tip2.Bounds)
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

func TestRailPreviewUsesWindowAppearanceAndFitsCenteredNarrowRail(t *testing.T) {
	var state messagenav.State
	black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(black.Theme)
		ui.Column(c).Fill().AlignItems(ui.Center).Children(func() {
			messagenav.Rail(c, &state, []messagenav.Entry{{ID: "t", Label: "Original turn", Detail: "Source preview"}}, messagenav.Options{ReduceMotion: true})
		})
	}, 420, 250)
	row, ok := tt.Find("Original turn")
	if !ok {
		t.Fatal("rail row is missing")
	}
	tt.Move(row.X+row.W/2, row.Y+row.H/2)
	tt.Advance(time.Second)
	tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok || tip.Bounds.W <= 0 || tip.Bounds.H <= 0 {
		t.Fatalf("preview is missing: %+v", tip.Bounds)
	}
	if tip.Bounds.X < 12 || tip.Bounds.X+tip.Bounds.W > 408 {
		t.Errorf("centered rail preview escapes window margins: %+v", tip.Bounds)
	}
	img := tt.Image()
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
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Background(ui.Hex("#ccddee")).Children(func() {
			messagenav.Navigator(c, &state, entries, messagenav.NavigatorOptions{PanelHeight: 180})
		})
	}, 640, 480)
	row, ok := tt.Find("Source 25")
	if !ok {
		t.Fatal("preview source missing")
	}
	tt.Move(row.X+row.W/2, row.Y+row.H/2)
	tt.Advance(400 * time.Millisecond)
	tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok || tip.Bounds.Y < 240 || tip.Bounds.W < 100 {
		t.Fatalf("preview missing or overlaps directory fixture: %+v", tip.Bounds)
	}
	x, y := int(tip.Bounds.X+tip.Bounds.W)-14, int(tip.Bounds.Y)+12
	before := tt.Image()
	canvas := before.RGBAAt(639, y)
	if before.RGBAAt(x, y) == canvas {
		t.Fatal("sample misses the painted preview")
	}
	state.Open = true
	tt.Frame()
	if got := tt.Image().RGBAAt(x, y); got != canvas {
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
	tt := ui.NewTester(func(c *ui.Context) {
		messagenav.Rail(c, &state, entries, messagenav.Options{ReduceMotion: true, OnNavigate: func(id string) { chosen = id }})
	}, 420, 250)
	moveTo := func(label string) {
		t.Helper()
		row, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing %q", label)
		}
		tt.Move(row.X+row.W/2, row.Y+row.H/2)
	}
	moveTo("First source")
	tt.Advance(50 * time.Millisecond)
	moveTo("Second source")
	tt.Advance(50 * time.Millisecond)
	if tt.HasText("Second preview") {
		t.Error("cold hover inherited the previous tick's dwell")
	}
	tt.Advance(70 * time.Millisecond)
	if !tt.HasText("Second preview") {
		t.Error("preview is missing after the second tick's dwell")
	}

	tt.SetPreferences(ui.Preferences{Pointer: ui.PointerCoarse, AnyPointer: ui.PointerCoarse, NoHover: true, NoAnyHover: true})
	tt.UsePointer(ui.PointerTouch, .5)
	first, _ := tt.Find("First source")
	x, y := first.X+first.W/2, first.Y+first.H/2
	tt.Press(x, y)
	tt.Advance(200 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Error("touch-only press opened a hover preview")
	}
	tt.Release(x, y)
	if chosen != "a" {
		t.Fatalf("tap chose %q, want a", chosen)
	}
	tt.Key(0, ui.KeyDown)
	if chosen != "b" || !tt.HasText("Second preview") {
		t.Fatalf("keyboard inspection on a touch-capable window: chose %q, texts %v", chosen, tt.Texts())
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
			reduced := false
			tt := ui.NewTester(func(c *ui.Context) {
				messagenav.Rail(c, &state, entries, messagenav.Options{ReduceMotion: reduced})
			}, 460, 250)
			moveTo := func(i int) {
				t.Helper()
				row, ok := tt.Find(entries[i].Label)
				if !ok {
					t.Fatalf("missing source %d", i)
				}
				tt.Move(row.X+row.W/2, row.Y+row.H/2)
			}
			tipY := func() float32 {
				t.Helper()
				tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
				if !ok || tip.Bounds.H <= 0 {
					t.Fatal("preview missing")
				}
				return tip.Bounds.Y
			}
			moveTo(4)
			tt.Advance(400 * time.Millisecond)
			before := tipY()
			moveTo(14)
			tt.Advance(40 * time.Millisecond)
			mid := tipY()
			if system {
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			} else {
				reduced = true
				tt.Frame()
			}
			after := tipY()
			if !(before < mid && mid < after) {
				t.Fatalf("reducing in-flight movement should snap to target: before=%v mid=%v after=%v", before, mid, after)
			}
			tt.Advance(time.Second)
			if settled := tipY(); settled != after || tt.FramePending() {
				t.Fatalf("reduced preview did not immediately settle: after=%v settled=%v", after, settled)
			}
		})
	}
}

func TestDirectoryRefreshesMatchesAfterInPlaceSourceEdit(t *testing.T) {
	state := messagenav.State{Query: "journal"}
	entries := []messagenav.Entry{
		{ID: "before", Label: "First source", Detail: "journal notes", Round: 4},
		{ID: "after", Label: "Second source", Detail: "reading list", Round: 5},
	}
	var chosen string
	tt := ui.NewTester(func(c *ui.Context) {
		messagenav.Directory(c, &state, entries, messagenav.DirectoryOptions{
			Options: messagenav.Options{OnNavigate: func(id string) { chosen = id }},
			Search:  true, Numbered: true,
		})
	}, 460, 300)
	tt.SetLocale("en")
	if _, ok := tt.Find("First source"); !ok {
		t.Fatal("original match is missing")
	}
	entries[0].Detail, entries[1].Detail = entries[1].Detail, entries[0].Detail
	tt.Frame()
	if _, ok := tt.Find("First source"); ok {
		t.Fatal("stale match survived source edit")
	}
	if err := tt.Click("Second source"); err != nil || chosen != "after" {
		t.Fatalf("updated result chose %q, click error %v", chosen, err)
	}
	state.Query = "#4"
	tt.Frame()
	if err := tt.Click("First source"); err != nil || chosen != "before" {
		t.Fatalf("numeric result chose %q, click error %v", chosen, err)
	}
	entries[0].Round, entries[1].Round = entries[1].Round, entries[0].Round
	tt.Frame()
	if err := tt.Click("Second source"); err != nil || chosen != "after" {
		t.Fatalf("updated numeric result chose %q, click error %v", chosen, err)
	}
}

func TestRailUnmountImmediatelyRemovesPaintedPreview(t *testing.T) {
	var state messagenav.State
	entries := []messagenav.Entry{{ID: "a", Label: "First source", Detail: "Original preview detail"}}
	mounted := true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Background(ui.Hex("#ccddee")).Children(func() {
			if mounted {
				messagenav.Rail(c.Key("rail"), &state, entries, messagenav.Options{})
			}
		})
	}, 640, 480)
	open := func() {
		t.Helper()
		row, ok := tt.Find("First source")
		if !ok {
			t.Fatal("rail source missing")
		}
		tt.Move(row.X+row.W/2, row.Y+row.H/2)
		tt.Advance(400 * time.Millisecond)
	}
	open()
	tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok {
		t.Fatal("rail preview did not open")
	}
	x, y := int(tip.Bounds.X+tip.Bounds.W)-14, int(tip.Bounds.Y)+12
	canvas := tt.Image().RGBAAt(639, y)
	if tt.Image().RGBAAt(x, y) == canvas {
		t.Fatal("sample misses the painted preview")
	}
	tt.Move(639, 479)
	if tt.Image().RGBAAt(x, y) == canvas {
		t.Fatal("ordinary pointer exit lost its animation")
	}
	tt.Advance(time.Second)
	open()
	mounted = false
	tt.Frame()
	if got := tt.Image().RGBAAt(x, y); got != canvas {
		t.Fatalf("unmounted rail left its exit preview painted: got %v, want %v", got, canvas)
	}
}

func TestDirectoryRTLLeadingMark(t *testing.T) {
	var s messagenav.State
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		messagenav.Directory(c, &s, []messagenav.Entry{{ID: "a", Label: "Alpha"}}, messagenav.DirectoryOptions{Options: messagenav.Options{ActiveID: "a", ReduceMotion: true}})
	}, 340, 200)
	marker := theme.TokensFor(theme.Theme(false)).Selection.Mark
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		tt.SetDirection(dir)
		row, ok := tt.AccessByRole(ui.RoleButton, "Alpha")
		if !ok {
			t.Fatal("missing row")
		}
		b := row.Bounds
		x := int(b.X) + 4
		if dir == ui.RightToLeft {
			x = int(b.X+b.W) - 5
		}
		got := tt.Image().RGBAAt(x, int(b.Y+b.H/2))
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
			entries := all[:20]
			var s messagenav.State
			var chosen []string
			o := messagenav.Options{Height: 140, Label: "Sources", ReduceMotion: true, ActiveID: entries[0].ID,
				OnNavigate: func(id string) { chosen = append(chosen, id) }}
			tt := ui.NewTester(func(c *ui.Context) {
				if surface == "rail" {
					messagenav.Rail(c, &s, entries, o)
				} else {
					messagenav.Directory(c, &s, entries, messagenav.DirectoryOptions{Options: o})
				}
			}, 360, 200)
			if err := tt.Click(all[0].Label); err != nil {
				t.Fatal(err)
			}
			o.PendingID = all[1].ID
			tt.Frame()
			pending, ok := tt.AccessByRole(ui.RoleButton, all[1].Label)
			if !ok || !pending.Busy || pending.Current == ui.CurrentLocation {
				t.Fatal("requesting a location must mark that source busy until the host reports reading it")
			}
			target := all[100]
			o.ActiveID = target.ID
			o.PendingID = ""
			tt.Frame()
			entries = all
			tt.Frame()
			row, ok := tt.AccessByRole(ui.RoleButton, target.Label)
			if !ok || row.Bounds.H <= 0 || row.Bounds.Y < 0 || row.Bounds.Y+row.Bounds.H > o.Height || row.Current != ui.CurrentLocation {
				t.Fatalf("paged active source is outside the viewport: found=%t bounds=%+v", ok, row.Bounds)
			}
			tt.Scroll(row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2, 0, -20000)
			tt.Advance(time.Second)
			if first, ok := tt.AccessByRole(ui.RoleButton, all[0].Label); !ok || first.Offscreen {
				t.Fatal("manual scrolling did not return to the first source")
			}
			entries = append([]messagenav.Entry{{ID: "older", Label: "Older source"}}, entries...)
			tt.Frame()
			if first, ok := tt.AccessByRole(ui.RoleButton, all[0].Label); !ok || first.Offscreen {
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
	var s messagenav.State
	entries := []messagenav.Entry{
		{ID: "a", Label: "Turn 1"},
		{ID: "b", Label: "Turn 2"},
		{ID: "c", Label: "Turn 3"},
	}
	chosen := ""
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Box(c).Fill().Padding(16).Background(tok.Surface.Canvas).Children(func() {
			messagenav.Rail(c, &s, entries, messagenav.Options{
				Label:      "Turns",
				Height:     120,
				ActiveID:   "a",
				OnNavigate: func(id string) { chosen = id },
			})
		})
	}, 160, 180)
	if err := tt.Click("Turn 2"); err != nil {
		t.Fatal(err)
	}
	tt.Move(150, 170)
	tt.Frame()
	if chosen != "b" {
		t.Fatalf("pointer click did not navigate: chosen=%q", chosen)
	}
	// Verify no focus ring pixel is painted along the outer perimeter of the rail.
	ring := color.RGBA{R: tok.Focus.Ring.R, G: tok.Focus.Ring.G, B: tok.Focus.Ring.B, A: 255}
	hasFocusRing := func() bool {
		img := tt.Image()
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

	// Pointer-click followed by Enter restores the visible focus ring immediately.
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !hasFocusRing() {
		t.Fatalf("pointer click -> Enter did not restore focus ring %v", ring)
	}

	// Clicking again suppresses the focus ring, and ArrowDown restores it (including on last row).
	if err := tt.Click("Turn 2"); err != nil {
		t.Fatal(err)
	}
	tt.Move(150, 170)
	tt.Frame()
	if hasFocusRing() {
		t.Fatalf("second pointer click painted focus ring %v", ring)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if chosen != "c" {
		t.Fatalf("ArrowDown after click did not navigate to c: chosen=%q", chosen)
	}
	if !hasFocusRing() {
		t.Fatalf("pointer click -> ArrowDown did not restore focus ring %v", ring)
	}

	// Same-row boundary navigation (ArrowDown on last item) also restores focus ring.
	if err := tt.Click("Turn 3"); err != nil {
		t.Fatal(err)
	}
	tt.Move(150, 170)
	tt.Frame()
	if hasFocusRing() {
		t.Fatalf("last-row pointer click painted focus ring %v", ring)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if !hasFocusRing() {
		t.Fatalf("pointer click on last row -> ArrowDown did not restore focus ring %v", ring)
	}
}
