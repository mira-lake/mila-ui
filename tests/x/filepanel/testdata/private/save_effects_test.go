package filepanel

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

type effectPanel struct {
	*ui.Tester
	state           State
	ctx             *ui.Context
	data            *ui.Signal[*Data]
	opts            Options
	events          []string
	replies         []func(string, error)
	onSend, onDraft func()
	inHost, nested  bool
}

func openEffectPanel(t *testing.T, auto bool) *effectPanel {
	t.Helper()
	ui.TakeTurn(t)
	w := &effectPanel{data: ui.NewSignal(&Data{Document: &Document{Path: "doc.go", Revision: "1", Content: "A"}})}
	w.opts = Options{
		Width: 760, Prefs: &Prefs{TreeClosed: true, AutoSave: auto},
		OnSave: func(req SaveRequest, done func(string, error)) {
			if req.Path != "doc.go" || req.ID != uint64(len(w.replies)+1) {
				t.Fatalf("unexpected save %+v", req)
			}
			w.replies = append(w.replies, done)
			w.events = append(w.events, "save "+req.Content+"@"+req.Revision)
			w.host(&w.onSend)
		},
		OnDraftChange: func(path string, read func() string) {
			if path != "doc.go" {
				t.Fatalf("unexpected draft %q", path)
			}
			text := "nil"
			if read != nil {
				text = read()
			}
			w.events = append(w.events, "draft "+text)
			w.host(&w.onDraft)
		},
	}
	w.Tester = ui.NewTester(func() { w.ctx = ui.Current(); Panel(&w.state, w.data, w.opts) }, 760, 560)
	t.Cleanup(w.Close)
	w.Frame()
	w.ClickAt(w.state.codeHandle.Bounds().Center())
	w.Key(ui.Cmd, ui.KeyA)
	w.Type("B")
	w.save()
	w.check(t, "draft B", "save B@1")
	return w
}

func (w *effectPanel) host(action *func()) {
	if w.inHost {
		w.nested = true
	}
	if f := *action; f != nil {
		*action = nil
		w.inHost = true
		f()
		w.inHost = false
	}
}

func (w *effectPanel) check(t *testing.T, want ...string) {
	t.Helper()
	if !slices.Equal(w.events, want) || w.nested {
		t.Fatalf("events %q, nested=%v, want %q without recursion", w.events, w.nested, want)
	}
}

func (w *effectPanel) save() { w.state.saveDocument(w.state.codeSyncedKey, w.opts.OnSave) }

func (w *effectPanel) away() { w.data.Set(&Data{Document: &Document{Path: "other.go", Revision: "1"}}) }

func (w *effectPanel) reopen(rev, text string) {
	w.data.Set(&Data{Document: &Document{Path: "doc.go", Revision: rev, Content: text}})
}

func (w *effectPanel) replaceRoot() {
	w.data.Set(&Data{RootPath: "new", Document: &Document{Path: "doc.go", Revision: "1", Content: "new", Draft: new("restored")}})
}

func TestFollowupInvalidatesOldRoot(t *testing.T) {
	for _, mode := range []string{"reset", "reset-posted", "replace-root"} {
		t.Run(mode, func(t *testing.T) {
			w := openEffectPanel(t, true)
			w.Type("C")
			w.save()
			w.onSend = func() {
				if mode == "replace-root" {
					w.replaceRoot()
				} else {
					w.state.Reset()
				}
			}
			complete := func() { w.replies[0]("2", nil) }
			if mode == "reset-posted" {
				w.ctx.Post(complete)
			} else {
				complete()
			}
			w.Frame()
			w.Advance(time.Second)
			w.check(t, "draft B", "save B@1", "draft BC", "save BC@2")
			if w.state.save.activeTarget() {
				t.Fatal("old auto-save target survived")
			}
			if mode == "replace-root" && w.state.Code.Buffer.String() != "restored" {
				t.Fatal("changed the restored draft")
			}
		})
	}
}

func TestFollowupReopensExternalRevision(t *testing.T) {
	for _, mode := range []string{"async", "inline"} {
		t.Run(mode, func(t *testing.T) {
			w := openEffectPanel(t, false)
			w.Type("C")
			w.save()
			w.onSend = func() {
				w.away()
				w.reopen("3", "R")
				if mode == "inline" {
					w.replies[1]("2b", nil)
				}
			}
			w.replies[0]("2", nil)
			if mode == "async" {
				w.replies[1]("2b", nil)
			}
			w.Frame()
			w.check(t, "draft B", "save B@1", "draft BC", "save BC@2", "draft nil")
			if w.state.Code.Buffer.String() != "R" || w.state.HasUnsavedChanges("doc.go") {
				t.Fatal("external content became a draft")
			}
		})
	}
}

func TestFailedFollowupReattachesCleanSession(t *testing.T) {
	w := openEffectPanel(t, true)
	q := w.state.save.queue
	w.Key(ui.Cmd, ui.KeyZ)
	w.Frame()
	w.away()
	w.onSend = func() { w.reopen("1", "A"); w.replies[1]("", context.Canceled) }
	w.replies[0]("", context.Canceled)
	w.Frame()
	w.check(t, "draft B", "save B@1", "draft nil", "save A@1")
	if w.state.save.queue != q || !q.failed || q.flight != nil || w.state.Code.Buffer.String() != "A" || w.state.HasUnsavedChanges("doc.go") {
		t.Fatal("outer failure retired the reattached session")
	}
}

func TestDueSaveReportsDraftInOrder(t *testing.T) {
	for _, mode := range []string{"version", "unchanged", "reset"} {
		t.Run(mode, func(t *testing.T) {
			w := openEffectPanel(t, true)
			w.Type("C")
			if !w.state.save.activeTarget() {
				t.Fatal("missing deadline")
			}
			// Expire the deadline before the timer callback runs.
			w.state.save.due = w.ctx.Now().Add(-time.Millisecond)
			w.onSend = func() {
				rev := "3"
				if mode == "unchanged" {
					rev = ""
				}
				if mode == "reset" {
					w.onDraft = w.state.Reset
				}
				w.replies[1](rev, nil)
			}
			w.replies[0]("2", nil)
			w.Frame()
			w.check(t, "draft B", "save B@1", "draft BC", "draft BC", "save BC@2", "draft nil")
			if w.state.HasUnsavedChanges("doc.go") {
				t.Fatal("final draft was saved")
			}
		})
	}
}

func TestReloadNotificationInsideBatch(t *testing.T) {
	w := openEffectPanel(t, false)
	w.Type("C")
	w.reopen("3", "R")
	w.Frame()
	w.onDraft = func() {
		if w.state.HasUnsavedChanges("doc.go") {
			t.Error("discarded text reported dirty before batch end")
		}
	}
	w.ctx.Post(func() { w.replies[0]("2", nil) })
	w.Frame()
	w.check(t, "draft B", "save B@1", "draft BC", "draft nil")
	if w.state.Code.Buffer.String() != "R" {
		t.Fatal("missing external revision")
	}
}

func TestHostReentersSavePipeline(t *testing.T) {
	for _, callback := range []string{"save", "draft"} {
		for _, action := range []string{"reset", "root", "leave", "return", "resubmit", "version", "unchanged", "failure"} {
			t.Run(callback+"/"+action, func(t *testing.T) {
				w := openEffectPanel(t, false)
				w.Type("C")
				w.save()
				reenter := func() {
					switch action {
					case "reset":
						w.state.Reset()
					case "root":
						w.replaceRoot()
					case "leave":
						w.away()
					case "return":
						w.away()
						w.reopen("1", "A")
					case "resubmit":
						w.save()
					case "version":
						w.replies[1]("3", nil)
					case "unchanged":
						w.replies[1]("", nil)
					case "failure":
						w.replies[1]("", context.Canceled)
					}
				}
				if callback == "save" {
					w.onSend = reenter
				} else {
					w.onDraft = reenter
				}
				w.replies[0]("2", nil)
				if w.onSend != nil || w.onDraft != nil {
					t.Fatal("host callback missing")
				}
				// Repeated and retired receipts must not change the event stream.
				w.replies[1]("3", nil)
				w.Frame()
				want := []string{"draft B", "save B@1", "draft BC", "save BC@2"}
				if callback == "draft" || action == "leave" || action == "return" || action == "resubmit" || action == "failure" {
					want = append(want, "draft BC")
				}
				if action != "reset" && action != "root" && action != "failure" {
					want = append(want, "draft nil")
				}
				w.check(t, want...)
				q := w.state.save.paths["doc.go"]
				switch action {
				case "reset":
					if q != nil || w.state.save.activeTarget() {
						t.Fatal("reset revived a session")
					}
				case "root":
					if q == nil || q.base != "1" || w.state.Code.Buffer.String() != "restored" || !w.state.HasUnsavedChanges("doc.go") {
						t.Fatal("touched the new root")
					}
				case "leave":
					if q != nil || w.state.HasUnsavedChanges("doc.go") {
						t.Fatal("saved session was not retired")
					}
				default:
					base := "3"
					if action == "unchanged" || action == "failure" {
						base = "2"
					}
					if q == nil || q.base != base || q.flight != nil || w.state.Code.Buffer.String() != "BC" || w.state.HasUnsavedChanges("doc.go") != (action == "failure") {
						t.Fatal("final session disagrees with the host")
					}
				}
			})
		}
	}
}

func TestDraftCallbackSupersedesDueWrite(t *testing.T) {
	for _, mode := range []string{"reset", "root", "resubmit", "external"} {
		t.Run(mode, func(t *testing.T) {
			w := openEffectPanel(t, true)
			w.Type("C")
			w.state.save.due = w.ctx.Now().Add(-time.Millisecond)
			w.onDraft = func() {
				switch mode {
				case "reset":
					w.state.Reset()
				case "root":
					w.replaceRoot()
				case "external":
					w.reopen("3", "R")
				case "resubmit":
					w.save()
				}
			}
			w.replies[0]("2", nil)
			w.Frame()
			want := []string{"draft B", "save B@1", "draft BC", "draft BC"}
			if mode == "external" {
				want = append(want, "draft nil")
				if w.state.Code.Buffer.String() != "R" {
					t.Error("external revision was not adopted")
				}
			}
			if mode == "resubmit" {
				w.replies[1]("3", nil)
				want = append(want, "save BC@2", "draft nil")
			}
			w.check(t, want...)
		})
	}
}

func TestRebuiltPathRejectsRetiredNotification(t *testing.T) {
	w := openEffectPanel(t, false)
	w.Type("C")
	w.save()
	w.onSend = func() {
		w.away()
		w.replies[1]("3", nil)
		w.reopen("3", "BC")
		w.away()
	}
	w.replies[0]("2", nil)
	w.Frame()
	w.check(t, "draft B", "save B@1", "draft BC", "save BC@2")
}

func TestDraftReplacementCancelsStaleTextChange(t *testing.T) {
	w := openEffectPanel(t, false)
	w.replies[0]("2", nil)
	w.Type("C")
	w.onDraft = func() { w.reopen("3", "R") }
	w.opts.OnChange = func(_, text string) { w.events = append(w.events, "change "+text) }
	// Deliver an edit outside a batch so the host can adopt its replacement
	// immediately between the draft and text callbacks.
	p := &w.state.save
	p.begin()
	w.opts.reportEdit(p, "doc.go", true, "", w.state.Code.Buffer)
	p.end()
	w.Frame()
	w.check(t, "draft B", "save B@1", "draft nil", "draft BC", "draft BC", "draft nil")
	if w.state.Code.Buffer.String() != "R" || w.state.HasUnsavedChanges("doc.go") {
		t.Fatal("replacement left a stale draft")
	}
}
