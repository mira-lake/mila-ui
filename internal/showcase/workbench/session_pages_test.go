package workbench

import (
	"math"
	"runtime"
	"slices"
	"testing"
	"time"
	"weak"

	"github.com/egoist/mygo/ui"
)

func pageStarts(t *sessionTranscriptState) []int {
	var starts []int
	for _, p := range t.pages {
		starts = append(starts, p.start)
	}
	return starts
}

func TestSessionPagesReuseAndRelease(t *testing.T) {
	h := &sessionTranscriptState{saved: savedHistory{locale: "en", count: 400003}}
	last := h.message(400002)
	if last.id != 400003 || last.round != 400005 || len(h.pages) != 1 || len(h.pages[0].rows) != 3 {
		t.Fatalf("wrong partial page: %v", pageStarts(h))
	}
	first := h.message(3)
	old := weak.Make(h.message(125).reply)
	if h.message(3).reply != first.reply {
		t.Fatal("cache hit rebuilt a reply")
	}
	h.message(365)
	if got := pageStarts(h); !slices.Equal(got, []int{350, 0, 100}) {
		t.Fatalf("wrong reuse order: %v", got)
	}
	h.message(752)
	if got := pageStarts(h); !slices.Equal(got, []int{750, 350, 0}) {
		t.Fatalf("wrong eviction: %v", got)
	}
	for range 3 {
		runtime.GC()
	}
	if old.Value() != nil {
		t.Fatal("cache retained a reply after eviction")
	}
	m := h.message(400002)
	if m.reply == last.reply || m.text != last.text || m.reply.source.Peek() != last.reply.source.Peek() || m.sentAt != last.sentAt {
		t.Fatal("could not recover an evicted turn")
	}
	h.close()
	if h.pages != nil || h.saved.count != 0 || h.expanded != nil || h.extraMsgs != nil {
		t.Fatal("closed transcript retained history")
	}
}

func TestSessionCloseRetiresHistoryBeforeUnmount(t *testing.T) {
	for _, mounted := range []bool{false, true} {
		var st sessionViewState
		h := &st.transcript
		h.saved = savedHistory{count: longSessionTurns - 2, locale: "en", report: "Last reply"}
		if !mounted {
			st.close()
			if h.saved != (savedHistory{}) {
				t.Error("retained a report for a view that never mounted")
			}
			continue
		}
		st.canvas.FollowLatest()
		tt, shown := sessionTester(t, &st, nil)
		if len(h.pages) == 0 || len(h.keys) < longSessionTurns {
			t.Fatal("history was not mounted")
		}
		st.close()
		if h.messageCount.Peek() != 0 || len(h.rows()) != 0 || h.outlineIndex("en").lastID() != "" {
			t.Errorf("closed view still exposes %d messages", h.messageCount.Peek())
		}
		tt.Frame()
		tt.Frame()
		if len(h.pages) != 0 || len(h.keys) != 0 || h.saved != (savedHistory{}) {
			t.Error("late layout retained history")
		}
		shown.Set(false)
		tt.Frame()
		st.close()
	}
}

func TestSessionPublishesCompleteSubmission(t *testing.T) {
	var st sessionViewState
	defer st.close()
	h := &st.transcript
	h.saved = savedHistory{count: sessionPageSize - 1, locale: "en"}
	tt, _ := sessionTester(t, &st, nil)
	observed := false
	st.progress = func() {
		if st.script == nil {
			return
		}
		observed = true
		i := st.script.submission
		if i != 0 || i >= len(h.extraMsgs) || h.extraMsgs[i].active != st.script.reply ||
			h.extraMsgs[i].round != st.working.turn.Peek().round || h.messageCount.Peek() != sessionPageSize {
			t.Errorf("incomplete submission at notification: slot=%d submitted=%d count=%d", i, len(h.extraMsgs), h.messageCount.Peek())
		}
	}
	focusSessionInput(t, tt)
	tt.Type("first reply")
	tt.Key(0, ui.KeyEnter)
	if !observed {
		t.Fatal("no reply start notification")
	}
}

func TestSessionPageBoundaryWhileReading(t *testing.T) {
	var st sessionViewState
	defer st.close()
	h := &st.transcript
	h.saved = savedHistory{count: 1200, locale: "en"}
	st.canvas.FollowLatest()
	tt, shown := sessionTester(t, &st, nil)
	if !h.scrollToAnchor("extra-user-1105", &st.canvas) {
		t.Fatal("failed to jump near boundary")
	}
	settle := func() {
		for range 4 {
			tt.Frame()
		}
	}
	settle()
	track := st.canvas.ScrollBounds()
	seen := false
	for range 64 {
		tt.Scroll(track.Center(), 0, -100)
		settle()
		box := h.anchors["extra-user-1100"].Bounds()
		if box.Empty() || box.Y < track.Y || box.Y+box.H > track.Y+track.H {
			continue
		}
		seen = true
		if !slices.Contains(pageStarts(h), 1050) || !slices.Contains(pageStarts(h), 1100) {
			t.Fatalf("missing adjacent pages: %v", pageStarts(h))
		}
		shown.Set(false)
		settle()
		shown.Set(true)
		settle()
		after := h.anchors["extra-user-1100"].Bounds()
		if after.Empty() || math.Abs(float64(box.Y-after.Y)) > 1 {
			t.Fatalf("reopening across the boundary moved the prompt: %v -> %v", box, after)
		}
		break
	}
	if !seen {
		t.Fatal("scroll never exposed the previous page")
	}
}

func TestSessionEvictedStreamAndStoppedReply(t *testing.T) {
	var st sessionViewState
	defer st.close()
	h := &st.transcript
	h.saved = savedHistory{count: 998, locale: "en"}
	st.canvas.FollowLatest()
	tt, shown := sessionTester(t, &st, nil)
	settle := func() {
		for range 3 {
			tt.Frame()
		}
	}
	send := func(text string) {
		focusSessionInput(t, tt)
		tt.Type(text)
		tt.Key(0, ui.KeyEnter)
		settle()
	}
	away := func() {
		t.Helper()
		for _, id := range []string{"extra-user-115", "extra-user-325", "extra-user-615"} {
			if !h.scrollToAnchor(id, &st.canvas) {
				t.Fatalf("jump %s", id)
			}
			settle()
			if !h.anchors[id].Valid() {
				t.Fatalf("missing %s", id)
			}
		}
		if slices.Contains(pageStarts(h), 950) {
			t.Fatal("tail page still resident")
		}
	}
	send("read file")
	first := st.script
	send("two")
	if first == nil || st.script != first || st.composer.OrchestrationMessageCount() != 1 {
		t.Fatal("expected an active and a queued request")
	}
	away()
	if st.script != first || h.extraMsgs[0].active != first.reply {
		t.Fatal("eviction dropped live reply")
	}
	st.canvas.FollowLatest()
	settle()
	if h.message(998).reply != first.reply {
		t.Fatal("remount made another live reply")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyEscape)
	settle()
	part := first.reply.source.Peek()
	if part == "" || part == first.text || !first.reply.stopped.Peek() {
		t.Fatal("missing stopped prefix")
	}
	away()
	restored := h.message(998)
	if restored.reply == first.reply || !restored.reply.stopped.Peek() || restored.reply.streaming.Peek() || restored.reply.source.Peek() != part {
		t.Fatal("stopped prefix or status changed after reloading")
	}
	if err := tt.Click("Resume queue dispatch"); err != nil {
		t.Fatal(err)
	}
	settle()
	next := st.script
	if next == nil || len(h.extraMsgs) != 2 || h.count() != 1000 {
		t.Fatal("queued turn missing")
	}
	away()
	focusSessionInput(t, tt)
	tt.Type("draft")
	shown.Set(false)
	settle()
	tt.Advance(10 * time.Second)
	shown.Set(true)
	settle()
	st.canvas.FollowLatest()
	settle()
	if st.script != nil || h.count() != 1000 || h.message(999).reply.source.Peek() != next.text || h.message(998).reply.source.Peek() != part || st.composer.Text != "draft" {
		t.Fatal("eviction lost a queued reply, the stopped prefix or the draft")
	}
	if h.extraMsgs[0].active != nil || h.extraMsgs[1].active != nil {
		t.Fatal("finished messages kept live signals")
	}
	send("across the boundary")
	if st.script == nil || h.count() != 1001 || h.message(1000).reply != st.script.reply || !h.anchors["extra-user-1001"].Valid() {
		t.Fatal("append on a new page lost the active message")
	}
}

func TestSessionRepliesKeepOwnersAcrossPages(t *testing.T) {
	var st sessionViewState
	defer st.close()
	h := &st.transcript
	h.saved = savedHistory{count: 999, locale: "en"}
	st.canvas.FollowLatest()
	tt, _ := sessionTester(t, &st, nil)
	focusSessionInput(t, tt)
	tt.Type("check a file")
	tt.Key(0, ui.KeyEnter)
	first := st.script
	if first == nil {
		t.Fatal("missing live reply")
	}
	st.composer.EnqueueBlock("follow", nil, nil)
	tt.Frame()
	if err := tt.Hover("#1 follow"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Send immediately"); err != nil {
		t.Fatal(err)
	}
	if st.script != first || h.count() != 1001 || h.message(999).round != h.message(1000).round {
		t.Fatal("immediate follow-up started a different turn")
	}
	a := st.composer.EnqueueBlock("first in queue", nil, nil)
	b := st.composer.EnqueueBlock("last in queue", nil, nil)
	if !st.composer.MergeBlocks(b.ID, a.ID) {
		t.Fatal("failed to merge queued messages")
	}
	tt.Frame()
	tt.Advance(6 * time.Second)
	merged := st.script
	if merged == nil || merged == first || h.count() != 1003 {
		t.Fatal("merged turn did not start")
	}
	tt.Advance(10 * time.Second)
	if st.script != nil {
		t.Fatal("merged turn still running")
	}
	for _, i := range []int{0, 100, 200} {
		h.message(i)
	}
	if got := pageStarts(h); !slices.Equal(got, []int{200, 100, 0}) {
		t.Fatalf("tail pages did not leave cache: %v", got)
	}
	if h.message(1000).reply != nil || h.message(1001).reply != nil {
		t.Fatal("extra prompt picked up a reply")
	}
	for i, live := range map[int]*replyScript{999: first, 1002: merged} {
		reply := h.message(i).reply
		if reply == nil || reply == live.reply || reply.source.Peek() != live.text || reply.streaming.Peek() {
			t.Fatalf("wrong owner or data for reply at %d", i)
		}
	}
}
