package filepanel_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestReopenedQueueChecksSavePolicy(t *testing.T) {
	for _, mode := range []string{"read-only", "hidden", "manual"} {
		t.Run(mode, func(t *testing.T) {
			w := openSession(t, "doc.go", true)
			w.replace("BC")
			w.leaveDocument()
			d := *w.doc.Peek()
			switch mode {
			case "read-only":
				d.ReadOnly = true
			case "hidden":
				w.SetWindowHidden(true)
			case "manual":
				w.prefs.AutoSave = false
			}
			w.selectDocument(&d)
			w.replies[0]("2", nil)
			w.Advance(time.Second)
			w.expectWrites(t, 1, "1", "B")
			if !w.panel.HasUnsavedChanges(d.Path) {
				t.Fatal("lost newer draft")
			}
		})
	}
}

func TestKindChangeDuringReceiptReleasesDraft(t *testing.T) {
	w := openSession(t, "doc.go", false)
	if w.draft == nil {
		t.Fatal("missing reader")
	}
	notices := 0
	w.onDraft = func() { notices++ }
	w.ctx.Post(func() {
		w.data.Set(&filepanel.Data{Document: &filepanel.Document{Path: "doc.go", Revision: "2", Kind: filepanel.KindBinary}})
		w.replies[0]("2", nil)
	})
	w.Frame()
	if w.draft != nil || notices != 1 {
		t.Fatalf("reader retained %v, notifications %d", w.draft != nil, notices)
	}
}

func TestViewAutoSaveAfterReadOnly(t *testing.T) {
	w := openFileInput(t, true, "doc.go", "A", true)
	w.Key(ui.Cmd, ui.KeyA)
	w.Type("B")
	w.readOnly.Set(true)
	w.Frame()
	w.Advance(time.Second)
	w.expect(t, []string{"B"}, nil)
	w.readOnly.Set(false)
	w.Frame()
	w.Advance(time.Second)
	w.expect(t, []string{"B"}, []string{"B"})
}

func TestUnnamedDraftDeparture(t *testing.T) {
	var state filepanel.State
	draft := "draft"
	data := ui.NewSignal(&filepanel.Data{Document: &filepanel.Document{Kind: filepanel.KindCode, Content: "original", Draft: &draft}})
	tt := panelTester(t, func() {
		filepanel.Panel(&state, data, filepanel.Options{Prefs: &filepanel.Prefs{AutoSave: true}, OnSave: func(r filepanel.SaveRequest, _ func(string, error)) { t.Errorf("unexpected write %+v", r) }})
	}, 760, 560)
	tt.Frame()
	if !state.HasUnsavedChanges("") {
		t.Fatal("missing unnamed draft")
	}
	data.Set(&filepanel.Data{Document: &filepanel.Document{Path: "b.go"}})
	tt.Frame()
}

func TestPanelQueuedWriteUsesCurrentMount(t *testing.T) {
	var state filepanel.State
	visible := ui.NewSignal(true)
	doc := &filepanel.Document{Path: "doc.go", Revision: "1", Content: "base"}
	var replies []func(string, error)
	var hosts []int
	mounts := 0
	tt := panelTester(t, func() {
		ui.Show(visible.Get, func() {
			mounts++
			host := mounts
			filepanel.Panel(&state, ui.NewSignal(&filepanel.Data{Document: doc}), filepanel.Options{
				Prefs: &filepanel.Prefs{TreeClosed: true},
				OnSave: func(_ filepanel.SaveRequest, done func(string, error)) {
					hosts = append(hosts, host)
					replies = append(replies, done)
				},
			})
		})
	}, 760, 560)
	tt.Frame()
	edit := func() {
		clickEditorBody(t, tt, doc.Path)
		tt.Type("B")
		tt.Key(ui.Cmd, ui.KeyS)
		tt.Frame()
	}
	edit()
	visible.Set(false)
	tt.Frame()
	visible.Set(true)
	tt.Frame()
	edit()
	if len(replies) != 1 {
		t.Fatalf("expected one outstanding write, got %d", len(replies))
	}
	replies[0]("2", nil)
	tt.Frame()
	if len(hosts) != 2 || hosts[1] != 2 {
		t.Fatalf("write hosts %v", hosts)
	}
}
