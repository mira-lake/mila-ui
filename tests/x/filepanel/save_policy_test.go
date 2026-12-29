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

func TestPreviewDraftRetention(t *testing.T) {
	for _, surface := range []string{"panel", "view"} {
		t.Run(surface, func(t *testing.T) {
			draft := "edited"
			doc := &filepanel.Document{Path: "a.html", Revision: "1", Content: "original", Draft: &draft}
			var panel filepanel.State
			var view filepanel.ViewState
			prefs := &filepanel.Prefs{TreeClosed: true, AutoSave: true}
			var writes []string
			save := func(r filepanel.SaveRequest, _ func(string, error)) { writes = append(writes, r.Content) }
			tt := panelTester(t, func() {
				if surface == "panel" {
					filepanel.Panel(&panel, ui.NewSignal(&filepanel.Data{Document: doc}), filepanel.Options{Prefs: prefs, OnSave: save})
				} else {
					filepanel.View(&view, ui.NewSignal(doc), filepanel.ViewOptions{Prefs: prefs, RenderHTML: func(filepanel.Document) {}, OnSave: save})
				}
			}, 760, 560)
			tt.Frame()
			if surface == "panel" && !panel.HasUnsavedChanges(doc.Path) || surface == "view" && !view.HasUnsavedChanges() {
				t.Error("preview lost host draft")
			}
			prefs.DisablePreview = true
			if surface == "panel" {
				panel.Refresh()
			} else {
				view.Refresh()
			}
			tt.Frame()
			tt.Advance(time.Second)
			if len(writes) != 1 || writes[0] != draft {
				t.Fatalf("writes %q", writes)
			}
		})
	}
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

func TestParkedPreviewSave(t *testing.T) {
	w := openSession(t, "a.html", false)
	w.replies[0]("2", nil)
	w.replace("draft")
	w.leaveDocument()
	w.prefs.DisablePreview = false
	w.selectDocument(w.doc.Peek())
	if !w.panel.HasUnsavedChanges("a.html") {
		t.Fatal("lost parked draft")
	}
	if err := w.Click("Save"); err != nil {
		t.Fatal(err)
	}
	w.Frame()
	w.expectWrites(t, 2, "2", "draft")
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

func TestExplicitSaveKeepsPriority(t *testing.T) {
	for _, mode := range []string{"timer", "leave", "leave-auto", "unmount"} {
		t.Run(mode, func(t *testing.T) {
			w := openSession(t, "doc.go", mode != "leave")
			w.replace("BC")
			w.save()
			w.Type("D")
			switch mode {
			case "timer":
				w.Advance(time.Second)
			case "unmount":
				w.visible.Set(false)
			default:
				w.leaveDocument()
			}
			w.prefs.AutoSave = false
			w.panel.Refresh()
			w.Frame()
			w.replies[0]("2", nil)
			w.expectWrites(t, 2, "2", "BCD")
			if w.requests[1].Path != "doc.go" {
				t.Fatalf("saved %q", w.requests[1].Path)
			}
		})
	}
}

func TestViewQueuedSavePolicy(t *testing.T) {
	for _, mode := range []string{"read-only", "hidden", "off", "manual", "unmounted"} {
		t.Run(mode, func(t *testing.T) {
			w := newSaveWindow(t, true, true)
			w.Advance(time.Second)
			w.expectWrites(t, 1, "1", "B")
			w.replace("BC")
			w.Advance(time.Second)
			switch mode {
			case "read-only":
				w.ro.Set(true)
			case "hidden":
				w.SetWindowHidden(true)
			case "unmounted":
				w.visible.Set(false)
			default:
				if mode == "manual" {
					w.save()
				}
				w.prefs.AutoSave = false
				w.view.Refresh()
			}
			w.Frame()
			w.replies[0]("2", nil)
			if mode == "manual" {
				w.expectWrites(t, 2, "2", "BC")
			} else {
				w.expectWrites(t, 1, "1", "B")
			}
		})
	}
}
