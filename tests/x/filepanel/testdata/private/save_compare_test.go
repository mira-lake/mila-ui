package filepanel

import (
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
	s.save.queue = &saveQueue{key: docSyncKey{kind: KindCode}, flight: &saveFlight{saveAttempt: saveAttempt{code: b.Snapshot()}}}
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
		s.watchCode(&s.Code, el, nil, func(*editor.Buffer, bool) {})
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
		if s.draftAfterSave(saved) != nil {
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
