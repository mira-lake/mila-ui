package filepanel

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestSaveNotificationEndsTransition(t *testing.T) {
	ui.TakeTurn(t)
	for _, action := range []string{"refresh", "leave", "return", "reset", "inline-reset"} {
		t.Run(action, func(t *testing.T) {
			var s State
			doc := &Document{Path: "doc.go", Content: "A", Revision: "1", Draft: new("B")}
			other := &Document{Path: "other.go", Revision: "1"}
			data := ui.NewSignal(&Data{Document: doc})
			type state struct {
				updates, id   uint64
				active, owned *saveSession
				target        docSyncKey
				buffer        *editor.Buffer
				writes        int
			}
			var writes int
			snapshot := func() state {
				return state{s.updates.Changes(), s.save.nextID, s.save.queue, s.save.paths[doc.Path], s.save.target, s.Code.Buffer, writes}
			}
			var done func(string, error)
			var notified func()
			o := Options{
				Width: 760, Prefs: &Prefs{TreeClosed: true},
				OnSave: func(_ SaveRequest, complete func(string, error)) {
					writes++
					done = complete
					if action == "inline-reset" && writes == 2 {
						complete("3", nil)
					}
				},
				OnDraftChange: func(_ string, _ func() string) {
					if notified != nil {
						notified()
					}
				},
			}
			tt := ui.NewTester(func() { Panel(&s, data, o) }, 760, 560)
			defer tt.Close()
			tt.Frame()
			s.saveDocument(s.codeSyncedKey, o.OnSave)
			if action == "return" {
				data.Set(&Data{Document: other})
				tt.Frame()
			} else {
				s.Code.Buffer.Set("BC")
				tt.Frame()
				s.saveDocument(s.codeSyncedKey, o.OnSave)
			}
			before := s.updates.Changes()
			var end state
			notified = func() {
				notified = nil
				if s.updates.Changes() == before {
					t.Error("host notified before refresh")
				}
				switch action {
				case "refresh":
					s.Refresh()
				case "leave":
					data.Set(&Data{Document: other})
				case "return":
					data.Set(&Data{Document: doc})
				case "reset", "inline-reset":
					s.Reset()
				}
				if action != "return" && writes != 2 {
					t.Error("follow-up still pending at notification")
				}
				end = snapshot()
				notified = func() { t.Error("notification replayed after the host transition") }
			}
			done("2", nil)
			if after := snapshot(); end.writes == 0 || after != end {
				t.Fatalf("save changed state after notification: %+v -> %+v", end, after)
			}
		})
	}
}

func TestLeaveWhileAwaitingReload(t *testing.T) {
	ui.TakeTurn(t)
	for _, mode := range []string{"idle", "saving"} {
		t.Run(mode, func(t *testing.T) {
			var s State
			key := docSyncKey{path: "doc.go", kind: KindCode, revision: "1"}
			s.Code.Buffer = editor.NewBuffer("A")
			s.Code.Buffer.Set("BC")
			s.hasCodeSynced = true
			s.save.attach(&Document{Path: key.path, Revision: "1"}, key, s.saveEditor())
			q := s.save.queue
			if mode == "saving" {
				s.saveDocument(key, func(SaveRequest, func(string, error)) {})
			}
			q.adopt(&Document{Path: key.path, Revision: "3", Content: "R"})
			s.leave(true, func(SaveRequest, func(string, error)) { t.Error("flushed stale text") })
			if q.hasDocument() || s.save.queue != nil || s.save.owns(q) != (mode == "saving") || !q.reload {
				t.Fatal("retained stale document or lost pending reload")
			}
		})
	}
}

func TestDiscardViewRetiresPendingSave(t *testing.T) {
	ui.TakeTurn(t)
	var s ViewState
	s.save.view = true
	s.Code.Buffer = editor.NewBuffer("B")
	key := docSyncKey{path: "doc.go", kind: KindCode, revision: "1"}
	s.save.attach(&Document{Path: key.path, Revision: "1"}, key, saveEditor{code: &s.Code, md: &s.Markdown, edits: &s.fileEdits})
	q := s.save.queue
	var done func(string, error)
	s.save.submit(key, explicitSave, func(_ SaveRequest, complete func(string, error)) { done = complete })
	s.discardDocument()
	done("late", nil)
	if q.flight != nil || q.editor != nil || s.save.queue != nil {
		t.Fatal("discarded view retained the write snapshot")
	}
}
