package filepanel

import (
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestPendingSaveComparisonAllocations(t *testing.T) {
	var s State
	b := editor.NewBuffer(strings.Repeat("source\n", 8192))
	s.Code.Buffer = b
	s.save.queue = &saveSession{saveQueue: saveQueue{key: docSyncKey{kind: KindCode}, flight: &saveFlight{saveAttempt: saveAttempt{code: b.Snapshot()}}}}
	b.Edit(editor.Edit{Start: 10, End: 11, Text: "X"})
	b.Edit(editor.Edit{Start: 10, End: 11, Text: "r"})
	if n := testing.AllocsPerRun(20, func() {
		if !s.draftSubmitted() {
			t.Fatal("same bytes missed across chunks")
		}
	}); n != 0 {
		t.Fatalf("draft comparison allocated %.0f times", n)
	}
	b.Edit(editor.Edit{Start: 10, End: 11, Text: "X"})
	if s.draftSubmitted() {
		t.Fatal("different bytes matched")
	}
}

func TestSavedCompositionComparisonAllocations(t *testing.T) {
	ui.TakeTurn(t)
	var s State
	b := editor.NewBuffer(strings.Repeat("line\n", 256))
	b.Edit(editor.Edit{Start: 3, End: 4, Text: "E"})
	s.Code.Buffer = b
	s.resetCodeBuffer(b)
	saved := saveAttempt{code: b.Snapshot()}
	var el ui.Element
	tt := ui.NewTester(func() {
		el = editor.View(&s.Code).Style(style.Size(style.Fill))
		s.watchCode(&s.Code, el, func() bool { return s.Code.ReadOnly }, func() { s.save.pauseAutoSave() }, func(*editor.Buffer, bool) {})
	}, 480, 240)
	defer tt.Close()
	tt.Frame()
	tt.ClickAt(el.Bounds().Center())
	tt.Compose("pending", 7)
	tt.Frame()
	if !s.composing() {
		t.Fatal("expected a marked edit")
	}
	if n := testing.AllocsPerRun(20, func() {
		a := s.saveEditor().capture(KindCode)
		if !a.same(KindCode, &saved) {
			t.Fatal("provisional edit became a draft")
		}
	}); n != 0 {
		t.Fatalf("composition comparison allocated %.0f times", n)
	}
}

func TestSaveSubmissionAfterReset(t *testing.T) {
	ui.TakeTurn(t)
	for _, kind := range []Kind{KindCode, KindMarkdown} {
		var s State
		s.Code.Buffer = editor.NewBuffer("B")
		key := docSyncKey{path: "doc", revision: "1", kind: kind}
		s.Reset()
		s.saveDocument(key, func(req SaveRequest, _ func(string, error)) { t.Errorf("retired editor issued %+v", req) })
	}
}

func TestRetainedSessionCount(t *testing.T) {
	ui.TakeTurn(t)
	var s State
	data := ui.NewSignal(&Data{Document: &Document{Path: "dirty.go", Revision: "1", Draft: new("draft")}})
	var done func(string, error)
	opts := Options{Width: 760, Prefs: &Prefs{TreeClosed: true}, OnSave: func(req SaveRequest, complete func(string, error)) { done = complete }}
	tt := ui.NewTester(func() { Panel(&s, data, opts) }, 760, 560)
	defer tt.Close()
	tt.Frame()
	selectDoc := func(d *Document) { data.Set(&Data{Document: d}); tt.Frame() }
	selectDoc(&Document{Path: "writing.go", Revision: "1", Draft: new("in flight")})
	s.saveDocument(s.codeSyncedKey, opts.OnSave)
	for i := 0; i < 128; i++ {
		selectDoc(&Document{Path: strconv.Itoa(i) + ".go", Revision: "1", Content: "clean"})
		if n := len(s.save.paths); n != 3 {
			t.Fatalf("after file %d retained %d paths, want active, dirty and in-flight", i, n)
		}
	}
	selectDoc(nil)
	done("2", nil)
	if len(s.save.paths) != 1 || s.save.paths["dirty.go"] == nil {
		t.Fatal("did not release settled sessions")
	}
	selectDoc(&Document{Path: "dirty.go", Revision: "1"})
	s.saveDocument(s.codeSyncedKey, opts.OnSave)
	done("2", nil)
	selectDoc(nil)
	if len(s.save.paths) != 0 {
		t.Fatal("clean sessions remained after closing all tabs")
	}
}

func TestResetReleasesPendingBuffers(t *testing.T) {
	ui.TakeTurn(t)
	var s State
	var sessions []*saveSession
	var replies []func(string, error)
	for _, path := range []string{"parked.go", "active.go"} {
		key := docSyncKey{path: path, kind: KindCode, revision: "1"}
		s.Code.Buffer = editor.NewBuffer("A")
		s.hasCodeSynced = true
		s.save.attach(&Document{Path: path, Revision: "1"}, key, s.saveEditor())
		s.saveDocument(key, func(_ SaveRequest, complete func(string, error)) { replies = append(replies, complete) })
		sessions = append(sessions, s.save.queue)
		if path == "parked.go" {
			s.leave(false, nil)
		}
	}
	s.Reset()
	for i, q := range sessions {
		replies[i]("late", nil)
		if q.flight != nil || q.buffer != nil || q.editor != nil {
			t.Errorf("receipt retained %s after reset", q.key.path)
		}
	}
}

func TestRetiredSaveRefreshesPanel(t *testing.T) {
	ui.TakeTurn(t)
	var s State
	key := docSyncKey{path: "doc.go", kind: KindCode, revision: "1"}
	s.Code.Buffer = editor.NewBuffer("B")
	s.save.updates = &s.updates
	s.save.source = func(docSyncKey, bool) (*Document, bool) { return nil, false }
	s.save.attach(&Document{Path: key.path, Revision: "1"}, key, s.saveEditor())
	before := s.updates.Changes()
	s.saveDocument(key, func(_ SaveRequest, complete func(string, error)) { complete("2", nil) })
	if s.updates.Changes() == before {
		t.Fatal("invalid source retired without notifying the panel")
	}
}

func TestBinaryViewSkipsInitialReset(t *testing.T) {
	ui.TakeTurn(t)
	var state ViewState
	doc := ui.NewSignal(&Document{Path: "data.bin", Kind: KindBinary})
	tt := ui.NewTester(func() { View(&state, doc, ViewOptions{}) }, 760, 560)
	defer tt.Close()
	tt.Frame()
	if got := state.updates.Changes(); got != 0 {
		t.Fatalf("unexpected startup refresh: %d", got)
	}
}
