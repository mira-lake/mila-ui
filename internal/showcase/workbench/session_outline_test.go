package workbench

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestSessionOutlineFollowsReadingTrack(t *testing.T) {
	var state sessionViewState
	defer state.close()
	h := &state.transcript
	h.saved = savedHistory{count: longSessionTurns - 2, locale: "en"}
	h.paging = newPagingDemo()
	state.canvas.FollowLatest()
	tt, shown := sessionTester(t, &state, nil)
	settle := func() {
		for range 5 {
			tt.Frame()
		}
	}
	current := func(prefix string) ui.Rect {
		t.Helper()
		settle()
		list, ok := tt.AccessByRole(ui.RoleList, "Conversation outline")
		if !ok {
			t.Fatal("outline missing")
		}
		for _, n := range tt.AccessAll() {
			if n.Role == ui.RoleButton && n.Current == ui.CurrentLocation && strings.HasPrefix(n.Name, prefix) {
				b := n.Bounds
				if n.Offscreen || b.Y < list.Bounds.Y || b.Y+b.H > list.Bounds.Y+list.Bounds.H {
					t.Fatalf("%s outside the outline: %v in %v", prefix, b, list.Bounds)
				}
				return b
			}
		}
		t.Fatalf("no visible current tick for %s, active %q", prefix, state.activeID.Peek())
		return ui.Rect{}
	}
	current("#10000 ")
	height := float32(930)
	for _, step := range []struct{ body, ticks float32 }{
		{800, 360}, {650, 300}, {500, 240}, {1000, 360},
	} {
		height += step.body - state.canvas.ScrollBounds().H
		tt.Resize(1280, height)
		current("#10000 ")
		list, _ := tt.AccessByRole(ui.RoleList, "Conversation outline")
		if list.Bounds.H != step.ticks {
			t.Fatalf("reading height %v: got %v, want %v", state.canvas.ScrollBounds().H, list.Bounds.H, step.ticks)
		}
	}
	if err := tt.Click("#42"); err != nil {
		t.Fatal(err)
	}
	row := current("#42 ")
	reads := h.paging.visible.Peek().reads
	tt.MoveTo(row.Center())
	tt.Advance(time.Second)
	if !tt.HasText("42 / 10,000") {
		t.Fatal("the hovered turn did not show the conversation total")
	}
	track := state.canvas.ScrollBounds()
	tt.MoveTo(track.Center())
	// Move the next user turn to the same place as the current one.
	first, next := h.anchors[messageAnchor(40)].Bounds(), h.anchors[messageAnchor(41)].Bounds()
	if first.Empty() || next.Empty() || next.Y <= first.Y {
		t.Fatalf("missing neighbors: %v %v", first, next)
	}
	tt.Scroll(track.Center(), 0, next.Y-first.Y)
	current("#43 ")
	tt.Scroll(track.Center(), 0, first.Y-next.Y)
	current("#42 ")
	if h.paging.visible.Peek().reads != reads {
		t.Fatal("reading ticks loaded another history page")
	}
	shown.Set(false)
	settle()
	shown.Set(true)
	current("#42 ")
	if err := tt.Click("Jump to latest"); err != nil {
		t.Fatal(err)
	}
	current("#10000 ")
	// A single wheel event can be the last frame presented. Do not
	// advance extra frames to make the tracker see the new scroll offset.
	tt.Scroll(state.canvas.ScrollBounds().Center(), 0, -100)
	if id := state.activeID.Peek(); id == messageAnchor(9998) || id == "" {
		t.Fatalf("first step away from latest left %q highlighted", id)
	}
	tt.Scroll(state.canvas.ScrollBounds().Center(), 0, 100)
	if id := state.activeID.Peek(); id != messageAnchor(9998) {
		t.Fatalf("returning to the end left %q highlighted", id)
	}
}

func TestSessionOutlineSendWithoutScrolling(t *testing.T) {
	var state sessionViewState
	defer state.close()
	state.transcript.fresh = true
	state.transcript.extraMsgs = []sessionSubmission{
		{sessionExtraMessage: sessionExtraMessage{id: 1, round: 1, text: "First"}},
		{sessionExtraMessage: sessionExtraMessage{id: 2, round: 2, text: "Second"}},
	}
	tt, _ := sessionTester(t, &state, nil)
	state.navigate(messageAnchor(1))
	tt.Frame()
	if state.activeID.Peek() != messageAnchor(1) {
		t.Fatal("short conversation ignored a visible selection")
	}
	focusSessionInput(t, tt)
	tt.Type("Next")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if state.canvas.Scroll.MaxY() != 0 || state.activeID.Peek() != messageAnchor(3) {
		t.Fatal("new turn did not take over from the selected message")
	}
}

func TestSessionOutlineChapterLanding(t *testing.T) {
	var state sessionViewState
	defer state.close()
	state.transcript.saved = savedHistory{count: longSessionTurns - 2, locale: "en"}
	state.canvas.FollowLatest()
	tt, shown := sessionTester(t, &state, nil)
	if err := tt.Click("Open turn directory"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Type("Confirm default companion cards")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	for range 6 {
		tt.Frame()
	}
	if id := state.activeID.Peek(); id != "turn-2-qa" {
		t.Fatalf("centered chapter lost its highlight to %q", id)
	}
	shown.Set(false)
	tt.Frame()
	shown.Set(true)
	for range 4 {
		tt.Frame()
	}
	if id := state.activeID.Peek(); id != "turn-2-qa" {
		t.Fatalf("returning to the same chapter highlighted %q", id)
	}
	tt.Scroll(state.canvas.ScrollBounds().Center(), 0, -4000)
	for range 4 {
		tt.Frame()
	}
	if id := state.activeID.Peek(); id != "turn-1" {
		t.Fatalf("reading the start kept %q highlighted", id)
	}
}

func TestSessionOutlineInterruptedChapter(t *testing.T) {
	var state sessionViewState
	defer state.close()
	h := &state.transcript
	h.saved = savedHistory{count: longSessionTurns - 2, locale: "en"}
	state.canvas.FollowLatest()
	tt, _ := sessionTester(t, &state, nil)
	state.navigate("turn-2-qa")
	if h.pendingAnchor == "" {
		t.Fatal("expected an unmounted chapter")
	}
	// The canvas can return to the end before the chapter row is built.
	state.canvas.FollowLatest()
	for range 4 {
		tt.Frame()
	}
	if h.pendingAnchor != "" || !state.canvas.AtEnd() || state.activeID.Peek() != messageAnchor(h.count()) {
		t.Fatalf("interrupted jump: pending %q, at end %v, current %q", h.pendingAnchor, state.canvas.AtEnd(), state.activeID.Peek())
	}
	tt.Scroll(state.canvas.ScrollBounds().Center(), 0, -600)
	if state.activeID.Peek() == messageAnchor(h.count()) {
		t.Fatal("interrupted chapter blocked subsequent reading")
	}
}

func TestSessionOutlineFirstVisiblePrompt(t *testing.T) {
	var state sessionViewState
	defer state.close()
	tt, _ := sessionTester(t, &state, nil)
	tt.Resize(1280, 930+84-state.canvas.ScrollBounds().H)
	for range 4 {
		tt.Frame()
	}
	track := state.canvas.ScrollBounds()
	if track.H != 84 {
		t.Fatalf("expected a short reading track, got %v", track)
	}
	state.navigate("turn-2")
	for range 4 {
		tt.Frame()
	}
	if state.activeID.Peek() != "turn-2" {
		t.Fatalf("second turn not current: %q", state.activeID.Peek())
	}
	tt.Scroll(track.Center(), 0, -4000)
	if id := state.activeID.Peek(); id != "turn-1" {
		t.Fatalf("first visible prompt at %v in %v left %q highlighted", state.transcript.anchors["turn-1"].Bounds(), track, id)
	}
}
