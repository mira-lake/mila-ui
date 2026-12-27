package messagenav_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/messagenav"
)

func TestListKeyboardDuringPress(t *testing.T) {
	for _, kind := range []string{"rail", "directory"} {
		for _, gesture := range []string{"outside", "inside", "secondary"} {
			t.Run(kind+"/"+gesture, func(t *testing.T) {
				var state messagenav.State
				var jumps []string
				entries := railTurns(4)
				opts := messagenav.Options{Height: 260, OnNavigate: func(id string) { jumps = append(jumps, id) }}
				h := testkit.New(t, func() {
					if kind == "rail" {
						messagenav.Rail(&state, entries, opts)
					} else {
						messagenav.Directory(&state, entries, messagenav.DirectoryOptions{Options: opts})
					}
				}, testkit.WithSize(420, 360), testkit.WithReduceMotion(true))
				row := func(i int) ui.AccessInfo { return h.MustAccessByRole(ui.RoleButton, entries[i].Label) }
				h.ClickAt(row(0).Bounds.Center())
				pt := row(2).Bounds.Center()
				h.PressButton(pt, 0, 1)
				if gesture == "secondary" {
					p := row(1).Bounds.Center()
					h.PressButton(p, 1, 1)
					h.ReleaseButton(p, 0)
					h.ReleaseButton(p, 1)
					h.Key(0, ui.KeyDown)
				} else {
					h.Key(0, ui.KeyDown)
					if gesture == "outside" {
						pt = ui.Point{X: 410, Y: 345}
						h.MoveTo(pt)
					}
					h.ReleaseButton(pt, 0)
				}
				if kind == "directory" && !row(1).Checked {
					t.Error("keyboard selection moved on release")
				}
				if gesture != "secondary" && !slices.Equal(jumps, []string{"0"}) {
					t.Errorf("press navigated: %v", jumps)
				}
				h.Key(0, ui.KeyEnter)
				h.Key(0, ui.KeyDown)
				if len(jumps) < 2 || !slices.Equal(jumps[len(jumps)-2:], []string{"1", "2"}) {
					t.Fatalf("keyboard jumps %v", jumps)
				}
			})
		}
	}
}

func TestRailEscapeHandling(t *testing.T) {
	var state messagenav.State
	var input *ui.TextInputElement
	escapes := 0
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEscape, func() { escapes++ })
		input = ui.TextInput(ui.NewSignal(""))
		messagenav.Rail(&state, railTurns(8), messagenav.Options{})
	}, testkit.WithSize(600, 400))
	input.Focus()
	pt := h.MustAccessByRole(ui.RoleButton, "Turn 3").Bounds.Center()
	out := ui.Point{X: 400, Y: 300}
	h.MoveTo(pt)
	h.Advance(time.Second)
	if !h.HasText("Detail 3") {
		t.Fatal("missing hover card")
	}
	h.Key(0, ui.KeyEscape)
	h.Advance(time.Second)
	if escapes != 0 || h.HasText("Detail 3") {
		t.Error("Escape failed to close preview with text focus")
	}
	h.ClickAt(pt)
	h.MoveTo(out)
	h.Advance(time.Second)
	h.Key(0, ui.KeyEscape)
	if escapes != 1 {
		t.Error("idle rail swallowed Escape")
	}
	h.MoveTo(pt)
	h.Key(0, ui.KeyEscape)
	h.Advance(time.Second)
	if escapes != 1 || h.HasText("Detail 3") {
		t.Error("Escape failed to cancel dwell")
	}
	h.MoveTo(out)
	h.MoveTo(pt)
	h.Advance(time.Second)
	h.MoveTo(out)
	h.Advance(35 * time.Millisecond)
	if !h.HasText("Detail 3") {
		t.Fatal("missing grace preview")
	}
	h.Key(0, ui.KeyEscape)
	h.Key(0, ui.KeyEscape)
	h.Advance(time.Second)
	if escapes != 2 || h.HasText("Detail 3") {
		t.Error("fading card captured Escape")
	}
	h.MoveTo(pt)
	h.Advance(time.Second)
	if !h.HasText("Detail 3") {
		t.Error("first reentry failed")
	}
}

func TestRailCapturedMove(t *testing.T) {
	var state messagenav.State
	h := testkit.New(t, func() {
		messagenav.Rail(&state, railTurns(8), messagenav.Options{OnNavigate: func(string) { t.Error("drag navigated") }})
	}, testkit.WithSize(600, 400))
	pt := h.MustAccessByRole(ui.RoleButton, "Turn 2").Bounds.Center()
	out := ui.Point{X: 400, Y: 300}
	h.MoveTo(pt)
	h.Advance(time.Second)
	h.PressButton(pt, 0, 1)
	for _, p := range []ui.Point{h.MustAccessByRole(ui.RoleButton, "Turn 5").Bounds.Center(), out, pt, out} {
		h.MoveTo(p)
		h.Advance(time.Second)
		if h.HasText("Detail 2") != (p == pt) {
			t.Errorf("wrong preview at %v", p)
		}
	}
	h.ReleaseButton(out, 0)
}

func TestRailPrependPreservesVisibleActive(t *testing.T) {
	for _, away := range []bool{false, true} {
		entries := railTurns(200)
		src := ui.NewSignalFunc(entries[100:], nil)
		var state messagenav.State
		var rail ui.Element
		h := testkit.New(t, func() { rail = messagenav.Rail(&state, src, messagenav.Options{ActiveID: prop.Str("104"), Height: 96}) }, testkit.WithSize(600, 400), testkit.WithReduceMotion(true))
		if away {
			h.Scroll(rail.Bounds().Center(), 0, 480)
		}
		visible := func() bool { a, ok := h.AccessByRole(ui.RoleButton, "Turn 104"); return ok && !a.Offscreen }
		h.SettleFrames(3)
		if visible() == away {
			t.Fatal("wrong initial visibility")
		}
		src.Set(entries)
		h.SettleFrames(3)
		if visible() == away {
			t.Errorf("prepend changed visibility, scrolled away=%v", away)
		}
	}
}

func TestRailLivePlacement(t *testing.T) {
	var state messagenav.State
	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center)).Children(func() { messagenav.Rail(&state, railTurns(8), messagenav.Options{}) })
	}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
	h.ClickAt(h.MustAccessByRole(ui.RoleButton, "Turn 2").Bounds.Center())
	h.Key(0, ui.KeyDown)
	for _, w := range []int{200, 640} {
		h.Resize(float32(w), 400)
		h.SettleFrames(3)
		r := h.MustAccessByRole(ui.RoleTooltip, "").Bounds
		if r.X < 12 || r.X+r.W > float32(w)-12 || w == 640 && r.X < 320 {
			t.Errorf("width %d preview %v", w, r)
		}
	}
}

func TestNavigatorLivePlacement(t *testing.T) {
	var state messagenav.NavigatorState
	offset := ui.NewSignal[float32](0)
	prefs := ui.NewSignal(messagenav.NavigatorPrefs{Pinned: true})
	var jumps []string
	var outside ui.Element
	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill)).Children(func() {
			ui.Box().Style(s.Width(offset))
			messagenav.Navigator(&state, railTurns(8), messagenav.NavigatorOptions{Options: messagenav.Options{Label: prop.Str("Turns"), OnNavigate: func(id string) { jumps = append(jumps, id) }}, Prefs: prefs})
		})
		outside = ui.Button("Outside")
	}, testkit.WithSize(640, 740), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	state.SetOpen(true)
	h.SettleFrames(3)
	outside.Focus()
	offset.Set(300)
	h.SettleFrames(3)
	if r := h.MustAccessByRole(ui.RolePopup, "Turns").Bounds; r.W != 380 || r.X+r.W > 628 {
		t.Errorf("moved popup %v", r)
	}
	offset.Set(0)
	h.Resize(360, 740)
	h.SettleFrames(3)
	if !outside.Focused() {
		t.Error("popup stole focus")
	}
	state.SetOpen(false)
	h.Frame()
	state.SetOpen(true)
	h.Frame()
	h.Key(0, ui.KeyEnter)
	h.Resize(640, 740)
	h.SettleFrames(3)
	if h.MustAccessByRole(ui.RoleTextField, "Search conversation").Focused {
		t.Error("list lost focus on resize")
	}
	h.Key(0, ui.KeyDown)
	if !slices.Equal(jumps, []string{"0", "1"}) {
		t.Fatalf("keyboard after resize %v", jumps)
	}
}

func TestNavigatorPinSkipsProjection(t *testing.T) {
	keys, lookup := numberedIndex(100)
	var state messagenav.NavigatorState
	state.SetOpen(true)
	state.Directory.SetQuery("prompt")
	prefs := ui.NewSignal(messagenav.NavigatorPrefs{})
	calls := 0
	h := testkit.New(t, func() {
		messagenav.IndexedNavigator(&state, func(q messagenav.IndexQuery) messagenav.EntryIndex {
			calls++
			return messagenav.EntryIndex{Keys: keys, Lookup: lookup, MaxRound: 100}
		}, messagenav.NavigatorOptions{Prefs: prefs})
	}, testkit.WithSize(720, 640), testkit.WithReduceMotion(true))
	h.SettleFrames(3)
	calls = 0
	for _, pin := range []bool{true, false} {
		prefs.Set(messagenav.NavigatorPrefs{Pinned: pin})
		h.Frame()
	}
	if calls != 0 {
		t.Errorf("pin changes queried index %d times", calls)
	}
	calls = 0
	prefs.Set(messagenav.NavigatorPrefs{IncludeReverted: true})
	h.Frame()
	if calls != 2 {
		t.Errorf("history change queried index %d times", calls)
	}
}

func TestDirectorySummaryReads(t *testing.T) {
	var state messagenav.State
	count := 0
	title := ui.NewSignal("Initial")
	h := testkit.New(t, func() {
		messagenav.Directory(&state, railTurns(4), messagenav.DirectoryOptions{Summary: func() string { count++; return title.Get() }})
	})
	count = 0
	title.Set("Updated")
	h.Frame()
	if count != 1 || !h.HasText("Updated") {
		t.Fatalf("summary evaluated %d times", count)
	}
}

func TestDirectoryDenseExcerpt(t *testing.T) {
	var state messagenav.State
	detail := strings.Repeat("x ", 1000)
	h := testkit.New(t, func() {
		messagenav.Directory(&state, []messagenav.Entry{{ID: "a", Label: "Title", Detail: detail}}, messagenav.DirectoryOptions{Search: true, Numbered: true})
	}, testkit.WithSize(420, 360))
	state.SetQuery("x")
	h.SettleFrames(2)
	if h.HasExactText(detail) {
		t.Error("invisible matches were sent to the renderer")
	}
	if !strings.Contains(h.MustAccessByRole(ui.RoleButton, "Title").Description, detail) {
		t.Error("missing accessible detail")
	}
}

func BenchmarkDirectoryExcerpt(b *testing.B) {
	for _, item := range []struct{ name, text string }{{"dense", strings.Repeat("x ", 5000)}, {"sparse", "x " + strings.Repeat("y ", 4999)}, {"adjacent", strings.Repeat("x", 10000)}} {
		b.Run(item.name, func(b *testing.B) {
			var state messagenav.State
			h := testkit.New(b, func() {
				messagenav.Directory(&state, []messagenav.Entry{{ID: "a", Label: "Title", Detail: item.text}}, messagenav.DirectoryOptions{Search: true, Numbered: true})
			}, testkit.WithSize(420, 360))
			b.ResetTimer()
			for range b.N {
				state.SetQuery("x")
				h.Frame()
				b.StopTimer()
				state.SetQuery("")
				h.Frame()
				b.StartTimer()
			}
		})
	}
}

func TestDirectoryEditorEscapeWithoutDismiss(t *testing.T) {
	var state messagenav.State
	escapes := 0
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEscape, func() { escapes++ })
		messagenav.Directory(&state, railTurns(3), messagenav.DirectoryOptions{Search: true})
	})
	h.SetLocale("en")
	h.ClickAt(h.MustAccessByRole(ui.RoleTextField, "Search conversation").Bounds.Center())
	h.Key(0, ui.KeyEscape)
	if escapes != 1 {
		t.Fatal("editor swallowed unhandled Escape")
	}
}

func BenchmarkNavigatorPin(b *testing.B) {
	keys, lookup := numberedIndex(100)
	var state messagenav.NavigatorState
	state.SetOpen(true)
	state.Directory.SetQuery("prompt")
	prefs := ui.NewSignal(messagenav.NavigatorPrefs{})
	calls := 0
	h := testkit.New(b, func() {
		messagenav.IndexedNavigator(&state, func(q messagenav.IndexQuery) messagenav.EntryIndex {
			calls++
			return messagenav.EntryIndex{Keys: keys, Lookup: lookup, MaxRound: 100}
		}, messagenav.NavigatorOptions{Prefs: prefs})
	}, testkit.WithSize(720, 640), testkit.WithReduceMotion(true))
	h.SettleFrames(3)
	calls = 0
	b.ResetTimer()
	for i := range b.N {
		prefs.Set(messagenav.NavigatorPrefs{Pinned: i%2 == 0})
		h.Frame()
	}
	b.ReportMetric(float64(calls)/float64(b.N), "queries/op")
}

func TestDirectoryExcerptReflows(t *testing.T) {
	var state messagenav.State
	detail := strings.Repeat("x\u0301", 1800)
	state.SetQuery("x\u0301")
	h := testkit.New(t, func() {
		messagenav.Directory(&state, []messagenav.Entry{{ID: "a", Label: "Title", Detail: detail}}, messagenav.DirectoryOptions{Search: true, Numbered: true})
	}, testkit.WithSize(280, 360))
	displayed := func() int {
		h.SettleFrames(3)
		for _, text := range h.Texts() {
			if len(text) > 30 && strings.HasPrefix(text, "x\u0301") {
				if !strings.HasSuffix(text, "\u0301") {
					t.Fatal("excerpt split a cluster")
				}
				return len(text)
			}
		}
		t.Fatal("missing excerpt")
		return 0
	}
	small := displayed()
	h.Resize(840, 360)
	if wide := displayed(); wide <= small {
		t.Errorf("excerpt did not reflow: %d to %d", small, wide)
	}
}

func TestNavigatorClearSearchFocusAcrossPlacement(t *testing.T) {
	var state messagenav.NavigatorState
	h := testkit.New(t, func() {
		messagenav.Navigator(&state, railTurns(8), messagenav.NavigatorOptions{})
	}, testkit.WithSize(640, 740), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	state.SetOpen(true)
	h.Frame()
	h.Type("unmatched")
	h.Key(0, ui.KeyTab)
	if !h.Focused("Clear search") {
		t.Fatal("Tab did not focus Clear search")
	}
	for _, w := range []float32{360, 640} {
		h.Resize(w, 740)
		h.SettleFrames(3)
		if !h.Focused("Clear search") {
			t.Fatalf("Clear search lost focus at width %v", w)
		}
	}
	h.Key(0, ui.KeyEnter)
	if state.Directory.Query() != "" || !h.Focused("Search conversation") {
		t.Fatal("Enter did not clear the query and restore editor focus")
	}
}
