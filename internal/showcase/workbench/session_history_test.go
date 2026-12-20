package workbench

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/messagenav"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func outlineEntries(index *sessionOutline) []messagenav.Entry {
	view := index.project(messagenav.IndexQuery{})
	var rows []messagenav.Entry
	for _, key := range view.Keys {
		rows = append(rows, view.Lookup.Entry(key))
	}
	return rows
}

func TestSessionOutlineAppendAndRelabel(t *testing.T) {
	for _, fresh := range []bool{false, true} {
		history := sessionTranscriptState{fresh: fresh}
		history.extraMsgs = []sessionSubmission{{sessionExtraMessage: sessionExtraMessage{id: 1, round: 3, text: "first"}}}
		old := history.outlineIndex("en")
		first := outlineEntries(old)
		saved := slices.Clone(first)
		index := len(first) - 1
		if fresh != (index == 0) || first[index].Label != "first" {
			t.Fatalf("wrong starting row in fresh=%v: %+v", fresh, first)
		}
		history.extraMsgs = append(history.extraMsgs, sessionSubmission{sessionExtraMessage: sessionExtraMessage{
			id: 2, round: 3, attachments: []sessionExtraAttachment{{name: "config.json"}},
		}})
		next := outlineEntries(history.outlineIndex("en"))
		if len(next) != len(first)+1 || !slices.Equal(next[:len(first)], saved) || next[index].ID == next[index+1].ID || next[index+1].Label != "config.json" {
			t.Fatalf("appending a follow-up changed the original turn: %+v", next)
		}
		zh := outlineEntries(history.outlineIndex("zh"))
		if zh[index].ID != first[index].ID || zh[index].Meta != "刚刚" || !slices.Equal(outlineEntries(old), saved) {
			t.Fatal("locale change lost the anchor or edited a published directory")
		}
		history.close()
		if history.keys != nil {
			t.Fatal("closed history retained its directory")
		}
	}
}

func TestSessionLongHistory(t *testing.T) {
	s := New()
	defer s.Close()
	s.OpenLongSession()
	tt := newWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		s.View(Host{Chrome: ChromeWindows})
	}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	v := &s.b1.sessions[longSessionID].anchor.sessionView
	history := &v.transcript
	settle := func() {
		t.Helper()
		for range 4 {
			tt.Frame()
		}
		if n := len(history.anchors); n > 20 {
			t.Fatalf("%d mounted anchors for %d turns", n, longSessionTurns)
		}
	}
	settle()
	if n := history.count(); n != longSessionTurns-2 || v.working.turn.Peek().round != longSessionTurns {
		t.Fatalf("incomplete history: %d saved messages", n)
	}
	if len(history.extraMsgs) != 0 || !slices.Equal(pageStarts(history), []int{9950}) || len(history.pages[0].rows) != 48 {
		t.Fatalf("opening read more than the tail: %v", pageStarts(history))
	}
	position := func(round int) float32 {
		t.Helper()
		msg := sessionExtraMessage{id: round - 2}
		box := history.anchors[msg.anchorID()].Bounds()
		track := v.canvas.ScrollBounds()
		if box.Empty() || box.Y+box.H <= track.Y || box.Y >= track.Y+track.H {
			t.Fatalf("turn %d not visible: box=%+v track=%+v active=%s at %v/%v", round, box, track, v.activeID.Peek(), v.canvas.Scroll.Y(), v.canvas.Scroll.MaxY())
		}
		return box.Y - track.Y
	}
	position(10000)
	search := func(query string) {
		t.Helper()
		if err := tt.Click("Open turn directory"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Type(query)
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		settle()
		if !tt.Focused("Open turn directory") {
			t.Fatalf("directory did not close for %q, search text %q", query, v.msgNav.Directory.Query())
		}
	}
	search("#5000")
	for _, start := range pageStarts(history) {
		if start != 4950 && start != 5000 && start != 9950 {
			t.Fatalf("jump fetched an intermediate page at %d", start)
		}
	}
	if offset := position(5000); offset < threadpanel.CompanionDefaultStackTop {
		t.Fatalf("jump hid the message under the floating controls: %v", offset)
	}
	search("#5001")
	if offset := position(5001); offset < threadpanel.CompanionDefaultStackTop {
		t.Fatalf("nearby jump hid the message under the floating controls: %v", offset)
	}
	search("#5000")
	tt.Scroll(v.canvas.ScrollBounds().Center(), 0, 24)
	settle()
	before := position(5000)
	focusSessionInput(t, tt)
	tt.Type("draft to keep")
	switchAway := func() {
		t.Helper()
		for _, node := range tt.AccessAll() {
			if node.Role == ui.RoleTreeItem && strings.HasPrefix(node.Name, "OLED contrast verification") {
				tt.ClickAt(ui.Point{X: node.Bounds.X + 24, Y: node.Bounds.Center().Y})
				break
			}
		}
		settle()
		if v.mounted != nil || len(history.anchors) != 0 {
			t.Fatal("session left mounted when switching away")
		}
	}
	switchAway()
	s.OpenLongSession()
	settle()
	if after := position(5000); math.Abs(float64(before-after)) > 1 || v.composer.Text != "draft to keep" {
		t.Fatalf("lost draft or reading position: %v -> %v", before, after)
	}
	// A wide window can still have a narrow reading column. The table
	// immediately above this prompt should keep its wrapping on return.
	tt.Resize(1120, 900)
	settle()
	search("#4992")
	position(4992)
	if err := tt.Click("Show all"); err != nil {
		t.Fatal(err)
	}
	settle()
	if !tt.HasText("config-4992.json") {
		t.Fatal("expanded message did not reveal its attachment")
	}
	before = position(4992)
	switchAway()
	s.OpenLongSession()
	for range 4 {
		tt.Frame()
		if after := position(4992); math.Abs(float64(before-after)) > 1 {
			t.Fatalf("table above the prompt shifted it on return: %v -> %v", before, after)
		}
	}
	tt.Resize(1440, 900)
	settle()
	for _, query := range []string{"#117", "#3117", "#8117"} {
		search(query)
	}
	if slices.Contains(pageStarts(history), 4950) {
		t.Fatal("expected expanded row to leave the cache")
	}
	search("Confirm default companion cards")
	qa := history.anchors["turn-2-qa"].Bounds()
	track := v.canvas.ScrollBounds()
	if qa.Empty() || qa.Y >= track.Y+track.H || qa.Y+qa.H <= track.Y || history.pendingAnchor != "" {
		t.Fatalf("chapter not in view: %+v in %+v (pending %q)", qa, track, history.pendingAnchor)
	}
	focusSessionInput(t, tt)
	tt.Key(0, ui.KeyEnter)
	settle()
	if v.script == nil || history.count() != longSessionTurns-1 || len(history.extraMsgs) != 1 || history.extraMsgs[0].id != longSessionTurns-1 || v.working.turn.Peek().round != longSessionTurns+1 {
		t.Fatal("expected one new live turn after the saved conversation")
	}
	position(10001)
	search("#5000")
	before = position(5000)
	tt.Advance(10 * time.Second)
	settle()
	if after := position(5000); v.script != nil || after != before {
		t.Fatalf("stream stalled or moved the reader: %v -> %v", before, after)
	}
	search("#4992")
	position(4992)
	if !tt.HasText("Show less") || !tt.HasText("config-4992.json") {
		t.Fatal("lost expansion while the row was unmounted")
	}
	if err := tt.Click("Jump to latest"); err != nil {
		t.Fatal(err)
	}
	settle()
	position(10001)
}
