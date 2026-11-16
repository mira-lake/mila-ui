package messagenav_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/messagenav"
)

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
	width := func() int {
		img := tt.Image()
		bg := img.RGBAAt(2, 81)
		count := 0
		for x := 4; x < 60; x++ {
			if img.RGBAAt(x, 81) != bg {
				count++
			}
		}
		return count
	}
	rest := width()
	tt.Move(10, 81)
	tt.Advance(60 * time.Millisecond)
	moving := width()
	tt.Advance(240 * time.Millisecond)
	peak := width()
	if rest < 10 || moving <= rest || peak < moving {
		t.Fatalf("wave widths rest=%d moving=%d peak=%d", rest, moving, peak)
	}
	reduced = true
	tt.Frame()
	if got := width(); got != rest {
		t.Fatalf("reduced width=%d want=%d", got, rest)
	}
	tt.Move(350, 220)
	tt.Advance(2 * time.Second)
	if tt.FramePending() {
		t.Fatal("resting rail continues requesting frames")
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
