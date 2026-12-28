package main

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/composer"
)

func click(t *testing.T, window *ui.Tester, label string) {
	t.Helper()
	if err := window.Click(label); err != nil {
		t.Fatal(err)
	}
}

func TestSessionDrafts(t *testing.T) {
	w := newWorkbench()
	defer w.close()
	window := ui.NewTester(w.view, 900, 800)
	window.SetLocale("en")
	defer window.Close()
	click(t, window, "Message")
	window.Type("Keep this draft")
	click(t, window, "Test fixtures")
	if w.current.Peek().title != "Test fixtures" || window.HasExactText("Keep this draft") {
		t.Fatal("second session did not open with its own draft")
	}
	click(t, window, "Message")
	window.Type("Another draft")
	click(t, window, "Import validation")
	if !window.HasExactText("Keep this draft") {
		t.Fatal("original draft was lost")
	}
	click(t, window, "New session")
	if w.current.Peek().draft.Text != "" || len(w.current.Peek().turns.Peek()) != 0 {
		t.Fatal("new session was not empty")
	}
}

func TestViewRemount(t *testing.T) {
	w := newWorkbench()
	defer w.close()
	var locale string
	window := ui.NewTester(func() {
		locale = ui.Current().Locale()
		w.view()
	}, 900, 800)
	defer window.Close()
	click(t, window, "Message")
	window.Type("Keep this draft")
	window.SetLocale("fr")
	if locale != "fr" || !window.HasExactText("Keep this draft") {
		t.Fatal("draft missing after locale change and remount")
	}
	click(t, window, "Message")
	window.Key(0, ui.KeyEnd)
	window.Type("!")
	if !window.HasExactText("Keep this draft!") {
		t.Fatal("remounted composer is not editable")
	}
}

func submit(t *testing.T, window *ui.Tester, s *session) *turn {
	t.Helper()
	click(t, window, "Message")
	window.Type("Add a test")
	window.Key(0, ui.KeyEnter)
	turn := s.active.Peek()
	if turn == nil || turn.prompt != "Add a test" || s.draft.Text != "" {
		t.Fatal("Enter did not submit and clear the draft")
	}
	if !window.HasText("Run tests") || turn.answer.Peek() != "" {
		t.Fatal("expected a tool call before any output")
	}
	return turn
}

func TestReplyAcrossSessions(t *testing.T) {
	w := newWorkbench()
	defer w.close()
	window := ui.NewTester(w.view, 1200, 800)
	window.SetLocale("en")
	defer window.Close()
	s := w.current.Peek()
	turn := submit(t, window, s)
	window.Advance(2 * time.Second)
	if turn.answer.Peek() == "" || s.active.Peek() == nil {
		t.Fatal("expected a partial reply")
	}
	click(t, window, "Test fixtures")
	window.Advance(10 * time.Second)
	if n := window.Timers(); n != 0 {
		t.Fatalf("timers after background reply = %d, want 0", n)
	}
	if s.cancel != nil || s.active.Peek() != nil || turn.answer.Peek() != strings.Join(reply, "") {
		t.Fatal("background reply did not finish cleanly")
	}
	click(t, window, "Import validation")
	window.Advance(time.Second)
	window.Scroll(s.canvas.ScrollBounds().Center(), 0, -120)
	window.Advance(time.Second)
	y := s.canvas.Scroll.Y()
	if y <= 0 || s.canvas.AtEnd() {
		t.Fatalf("expected a position within the transcript, got %v of %v", y, s.canvas.Scroll.MaxY())
	}
	click(t, window, "Test fixtures")
	click(t, window, "Import validation")
	window.Advance(time.Second)
	if got := s.canvas.Scroll.Y(); got != y {
		t.Errorf("restored scroll position = %v, want %v", got, y)
	}
	if reads := window.Untracked(); len(reads) > 0 {
		t.Errorf("untracked reads: %v", reads)
	}
	if effects := window.StaticEffects(); len(effects) > 0 {
		t.Errorf("static effects: %v", effects)
	}
}

func mount(t *testing.T, w *workbench, width float32) (*ui.Tester, func()) {
	mounted := ui.NewSignal(true)
	window := ui.NewTester(func() { ui.Show(mounted, w.view) }, width, 800)
	t.Cleanup(window.Close)
	window.SetLocale("en")
	return window, func() {
		mounted.Set(false)
		window.Frame()
	}
}

func TestStop(t *testing.T) {
	w := newWorkbench()
	defer w.close()
	window, unmount := mount(t, w, 900)
	s := w.current.Peek()
	turn := submit(t, window, s)
	window.Advance(2 * time.Second)
	before := turn.answer.Peek()
	click(t, window, "Stop")
	click(t, window, "Message")
	window.Type("Next question")
	if s.active.Peek() != nil || s.draft.Text != "Next question" {
		t.Fatal("composer was not ready immediately after stop")
	}
	window.SetFocused(false)
	unmount()
	if n := window.Timers(); n != 0 {
		t.Fatalf("timers after stop = %d, want 0", n)
	}
	window.Advance(10 * time.Second)
	if before == "" || turn.answer.Peek() != before || !turn.stopped.Peek() || s.cancel != nil {
		t.Fatal("stop did not preserve the partial answer and cancel the timer")
	}
}

func TestSendReplacesReply(t *testing.T) {
	w := newWorkbench()
	defer w.close()
	s := w.current.Peek()
	window := ui.NewTester(func() {
		ui.Shortcut(0, ui.KeyEnter, func() { s.send(composer.SubmitEvent{Text: "Run tests"}) })
	}, 900, 800)
	defer window.Close()
	window.Key(0, ui.KeyEnter)
	first := s.active.Peek()
	window.Key(0, ui.KeyEnter)
	if first == nil || !first.stopped.Peek() || s.active.Peek() == nil || window.Timers() != 1 {
		t.Fatal("a second send should replace the running reply and its timer")
	}
}

func TestWindowClose(t *testing.T) {
	w := newWorkbench()
	window, unmount := mount(t, w, 1200)
	first := w.current.Peek()
	submit(t, window, first)
	click(t, window, "New session")
	second := w.current.Peek()
	submit(t, window, second)
	unmount()
	if n := window.Timers(); n != 2 {
		t.Fatalf("timers before close = %d, want 2", n)
	}
	w.close()
	if n := window.Timers(); n != 0 {
		t.Errorf("timers after close = %d, want 0", n)
	}
	for _, s := range []*session{first, second} {
		s.draft.ReplaceDraft("after close")
		if s.draft.Text != "" {
			t.Errorf("%s accepted a draft after close", s.title)
		}
		if s.cancel != nil || s.active.Peek() != nil {
			t.Errorf("%s still has a pending reply after close", s.title)
		}
	}
}
