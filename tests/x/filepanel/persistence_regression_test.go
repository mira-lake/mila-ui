package filepanel_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestCodeSaveLineEndings(t *testing.T) {
	for _, view := range []bool{false, true} {
		w := openFileInput(t, view, "doc.go", "a\r\nb\rc\n", false)
		w.Type("x")
		w.Key(ui.Cmd, ui.KeyS)
		w.Frame()
		if len(w.saves) != 1 || len(w.changes) != 1 || w.saves[0] != w.changes[0] || strings.ReplaceAll(w.saves[0], "x", "") != "a\r\nb\rc\n" {
			t.Errorf("view=%v changes=%q saves=%q", view, w.changes, w.saves)
		}
		w.source.Buffer.SetLineEnding("\n")
		w.Key(ui.Cmd, ui.KeyS)
		w.Frame()
		w.complete[0]("", context.Canceled)
		w.Frame()
		if len(w.saves) != 2 || w.saves[1] != w.source.Buffer.String() {
			t.Errorf("view=%v queued conversion lost: %q", view, w.saves)
		}
	}
}

func TestCodeDraftLineEndings(t *testing.T) {
	var st filepanel.State
	var read func() string
	var done func(string, error)
	doc := &filepanel.Document{Path: "a.go", Content: "a\r\nb\r"}
	tt := panelTester(t, func() {
		filepanel.Panel(&st, ui.NewSignal(&filepanel.Data{Document: doc}), filepanel.Options{Prefs: &filepanel.Prefs{TreeClosed: true}, OnDraftChange: func(_ string, r func() string) { read = r }, OnSave: func(_ filepanel.SaveRequest, f func(string, error)) { done = f }})
	}, 760, 560)
	tt.Frame()
	clickEditorBody(t, tt, doc.Path)
	tt.Type("x")
	tt.Frame()
	if read == nil || strings.ReplaceAll(read(), "x", "") != doc.Content {
		t.Error("edit reader changed endings")
	}
	tt.Key(ui.Cmd, ui.KeyS)
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Frame()
	done("2", nil)
	tt.Frame()
	if read == nil || read() != doc.Content {
		t.Error("completion reader changed endings")
	}
}

func TestPanelDisabledSave(t *testing.T) {
	for _, park := range []bool{false, true} {
		var st filepanel.State
		disabled := ui.NewSignal(false)
		data := ui.NewSignal(&filepanel.Data{Document: &filepanel.Document{Path: "a.go", Content: "a"}})
		var replies []func(string, error)
		tt := panelTester(t, func() {
			ui.Column().Disabled(disabled.Get).Children(func() {
				filepanel.Panel(&st, data, filepanel.Options{Prefs: &filepanel.Prefs{AutoSave: true, TreeClosed: true}, OnSave: func(_ filepanel.SaveRequest, f func(string, error)) { replies = append(replies, f) }})
			})
		}, 760, 560)
		tt.Frame()
		clickEditorBody(t, tt, "a.go")
		tt.Type("B")
		tt.Frame()
		if park {
			tt.Key(ui.Cmd, ui.KeyS)
			tt.Type("C")
			data.Set(&filepanel.Data{Document: &filepanel.Document{Path: "b.go"}})
			tt.Frame()
		}
		disabled.Set(true)
		tt.Frame()
		tt.Frame()
		if park {
			replies[0]("2", nil)
		}
		tt.Advance(time.Second)
		tt.Frame()
		want := 0
		if park {
			want = 1
		}
		if len(replies) != want {
			t.Errorf("park=%v disabled writes %d", park, len(replies))
		}
		disabled.Set(false)
		tt.Frame()
		tt.Frame()
		if park {
			data.Set(&filepanel.Data{Document: &filepanel.Document{Path: "a.go", Revision: "2"}})
			tt.Frame()
		}
		tt.Advance(time.Second)
		tt.Frame()
		if len(replies) != want+1 {
			t.Errorf("park=%v resumed writes %d", park, len(replies))
		}
	}
}

func TestPanelKindReleasesReader(t *testing.T) {
	w := openSession(t, "doc.go", false)
	if w.draft == nil {
		t.Fatal("missing draft")
	}
	w.selectDocument(&filepanel.Document{Path: "doc.go", Kind: filepanel.KindBinary, Binary: true, Revision: "2"})
	if w.draft != nil {
		t.Fatal("retained obsolete reader")
	}
}

func TestPanelResetClearsActiveDraft(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md"} {
		w := openSession(t, path, false)
		w.panel.Reset()
		if w.panel.HasUnsavedChanges(path) {
			t.Errorf("%s dirty after reset", path)
		}
		w.panel.Refresh()
		w.Frame()
		if got := w.panelText(path); got != "A" {
			t.Errorf("%s retained %q", path, got)
		}
	}
}

func TestPanelRichSelectionDeparture(t *testing.T) {
	var st filepanel.State
	st.PreviewTab = true
	st.PreviewPath = "doc.md"
	doc := &filepanel.Document{Path: "doc.md", Content: "hello"}
	data := ui.NewSignal(&filepanel.Data{Document: doc})
	var writes []string
	tt := panelTester(t, func() {
		filepanel.Panel(&st, data, filepanel.Options{Prefs: &filepanel.Prefs{TreeClosed: true, AutoSave: true}, OnSave: func(r filepanel.SaveRequest, _ func(string, error)) { writes = append(writes, r.Content) }})
	}, 760, 560)
	tt.Frame()
	clickEditorBody(t, tt, doc.Path)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Compose("pin", 3)
	tt.Frame()
	if !st.Markdown.Composing() {
		t.Fatal("composition not established")
	}
	if st.PreviewPath == "" {
		t.Error("pinned preview")
	}
	data.Set(&filepanel.Data{Document: &filepanel.Document{Path: "b.go"}})
	tt.Frame()
	data.Set(&filepanel.Data{Document: doc})
	tt.Frame()
	if len(writes) != 0 || st.Markdown.Markdown() != "hello" {
		t.Errorf("saved %q restored %q", writes, st.Markdown.Markdown())
	}
}

func TestRevealRemovalDuringComposition(t *testing.T) {
	for _, view := range []bool{false, true} {
		var st filepanel.State
		var v filepanel.ViewState
		md := &st.Markdown
		doc := &filepanel.Document{Path: "doc.md", Content: "hello", Reveal: &filepanel.Location{Line: 1}}
		data := ui.NewSignal(&filepanel.Data{Document: doc})
		sig := ui.NewSignal(doc)
		tt := panelTester(t, func() {
			if view {
				md = &v.Markdown
				filepanel.View(&v, sig, filepanel.ViewOptions{})
			} else {
				filepanel.Panel(&st, data, filepanel.Options{Prefs: &filepanel.Prefs{TreeClosed: true}})
			}
		}, 760, 560)
		tt.Frame()
		tt.Frame()
		clickEditorBody(t, tt, doc.Path)
		tt.Compose("pin", 3)
		tt.Frame()
		if !md.Composing() {
			t.Fatal("not composing")
		}
		next := *doc
		next.Reveal = nil
		sig.Set(&next)
		data.Set(&filepanel.Data{Document: &next})
		tt.Frame()
		tt.Frame()
		if md.Mode() != markdowneditor.ModeSource {
			t.Errorf("view=%v left source with mark", view)
			continue
		}
		tt.Compose("", 0)
		tt.Frame()
		tt.Frame()
		if md.Mode() != markdowneditor.ModeRich || md.Markdown() != "hello" {
			t.Errorf("view=%v mode=%s text=%q", view, md.Mode(), md.Markdown())
		}
	}
}

func TestRestoredDraftLineEndings(t *testing.T) {
	var st filepanel.State
	draft := "a\nb\rc\r\n"
	tt := panelTester(t, func() {
		filepanel.Panel(&st, ui.NewSignal(&filepanel.Data{Document: &filepanel.Document{Path: "a.go", Content: "a\r\nb\nc\r", Draft: &draft}}), filepanel.Options{})
	}, 760, 560)
	tt.Frame()
	var out strings.Builder
	st.Code.Buffer.WriteTo(&out)
	if out.String() != draft {
		t.Errorf("draft became %q", out.String())
	}
}

func mountDraftHost(t *testing.T, surface string, panel *filepanel.State, view *filepanel.ViewState, doc *filepanel.Document, host *string, save func(filepanel.SaveRequest, func(string, error))) (*ui.Tester, *ui.Signal[bool]) {
	t.Helper()
	shown := ui.NewSignal(true)
	tt := panelTester(t, func() {
		ui.Show(shown.Get, func() {
			if surface == "view" {
				filepanel.View(view, ui.NewSignal(doc), filepanel.ViewOptions{RetainOnUnmount: true, OnSave: save, OnChange: func(_ string, s string) { *host = s }})
			} else {
				filepanel.Panel(panel, ui.NewSignal(&filepanel.Data{Document: doc}), filepanel.Options{Prefs: &filepanel.Prefs{TreeClosed: true}, OnSave: save, OnDraftChange: func(_ string, read func() string) {
					*host = ""
					if read != nil {
						*host = read()
					}
				}})
			}
		})
	}, 760, 560)
	tt.Frame()
	tt.Frame()
	clickEditorBody(t, tt, doc.Path)
	return tt, shown
}

// The host consumes draft readers synchronously and can write that copy
// directly when a tab closes, even if an older save just completed.
func TestHostDraftBytes(t *testing.T) {
	for _, surface := range []string{"panel", "view"} {
		for _, path := range []string{"doc.go", "doc.md"} {
			t.Run(surface+"/"+path, func(t *testing.T) {
				const initial = "alpha\r\nbeta\ngamma\r\n"
				doc := &filepanel.Document{Path: path, Content: initial, Revision: "1"}
				var panel filepanel.State
				var view filepanel.ViewState
				md, ed := &panel.Markdown, &panel.Code
				if surface == "view" {
					md, ed = &view.Markdown, &view.Code
				}
				if path == "doc.md" {
					md.SetMode(markdowneditor.ModeSource)
					ed = md.SourceState()
				}
				text := func() string {
					var b strings.Builder
					ed.Buffer.WriteTo(&b)
					return b.String()
				}
				var host string
				var receipts []func(string, error)
				save := func(req filepanel.SaveRequest, done func(string, error)) {
					if host != req.Content || req.Content != text() {
						t.Errorf("draft=%q save=%q buffer=%q", host, req.Content, text())
					}
					receipts = append(receipts, done)
				}
				tt, shown := mountDraftHost(t, surface, &panel, &view, doc, &host, save)
				tt.Type("X")
				tt.Frame()
				ed.Buffer.EndGroup()
				submitted := text()
				if strings.ReplaceAll(submitted, "X", "") != initial || submitted == initial {
					t.Fatalf("edit %q", submitted)
				}
				tt.Key(ui.Cmd, ui.KeyS)
				tt.Frame()
				tt.Type("Y")
				tt.Frame()
				ed.Buffer.EndGroup()
				latest := text()
				tt.Compose("pin", 3)
				tt.Frame()
				if !ed.Composing() || len(receipts) != 1 {
					t.Fatal("expected mark and one request")
				}
				receipts[0]("2", nil)
				tt.Frame()
				if !ed.Composing() || host != latest || latest == submitted {
					t.Errorf("receipt changed composition or draft: %q want %q", host, latest)
				}
				tt.Compose("", 0)
				tt.Frame()
				tt.Frame()
				if text() != latest || host != latest || !ed.Buffer.Modified() {
					t.Errorf("post-cancel %q %q", text(), host)
				}
				tt.Key(ui.Cmd, ui.KeyZ)
				tt.Frame()
				if text() != submitted || ed.Buffer.Modified() {
					t.Errorf("undo missed saved bytes %q", text())
				}
				tt.Key(ui.Cmd, ui.KeyZ)
				tt.Frame()
				if text() != initial || host != initial {
					t.Errorf("second undo %q %q", text(), host)
				}
				tt.Key(ui.Cmd, ui.KeyS)
				tt.Frame()
				tt.Type("Z")
				tt.Frame()
				if len(receipts) != 2 {
					t.Fatal("missing second write")
				}
				receipts[1]("3", nil)
				tt.Frame()
				closing := text()
				shown.Set(false)
				tt.Frame()
				if host != closing || host != text() || strings.ReplaceAll(host, "Z", "") != initial {
					t.Errorf("close draft=%q editor=%q expected=%q", host, text(), closing)
				}
			})
		}
	}
}

func TestPrefixEditPreservesHostBytes(t *testing.T) {
	for _, tc := range []struct{ name, original string }{
		{"lf", "first\nsecond\nthird\n"},
		{"lfBlocks", "first\n\nsecond\n\nthird\n"},
		{"crlf", "first\r\nsecond\r\nthird\r\n"},
		{"crlfBlocks", "first\r\n\r\nsecond\r\n\r\nthird\r\n"},
		{"mixed", "first\r\nsecond\nthird\r\n"},
		{"mixedBlocks", "first\r\n\r\nsecond\n\nthird\r\n"},
	} {
		t.Run(tc.name, func(t *testing.T) { checkPrefixDraft(t, tc.original) })
	}
}

func checkPrefixDraft(t *testing.T, original string) {
	want := "prefix" + original
	for _, surface := range []string{"panel", "view"} {
		for _, mode := range []string{"code", "source", "rich"} {
			t.Run(surface+"/"+mode, func(t *testing.T) {
				var panel filepanel.State
				var view filepanel.ViewState
				md, ed := &panel.Markdown, &panel.Code
				if surface == "view" {
					md, ed = &view.Markdown, &view.Code
				}
				path := "a.go"
				if mode != "code" {
					path = "a.md"
				}
				if mode == "source" {
					md.SetMode(markdowneditor.ModeSource)
					ed = md.SourceState()
				}
				doc := &filepanel.Document{Path: path, Content: original, Revision: "1"}
				var host, submitted string
				var receipt func(string, error)
				save := func(req filepanel.SaveRequest, done func(string, error)) {
					submitted, receipt = req.Content, done
					if host != submitted || submitted != want {
						t.Errorf("draft=%q write=%q want %q", host, submitted, want)
					}
				}
				tt, shown := mountDraftHost(t, surface, &panel, &view, doc, &host, save)
				if mode == "rich" {
					md.Document().SetSelection(0, 0)
				} else {
					ed.Select(0, 0)
				}
				tt.Type("prefix")
				tt.Frame()
				if host != want {
					t.Errorf("first draft=%q", host)
				}
				tt.Key(ui.Cmd, ui.KeyS)
				tt.Frame()
				if receipt == nil {
					t.Fatal("missing save request")
				}
				if mode != "code" && (md.Markdown() != want || !md.Dirty()) {
					t.Errorf("pending markdown=%q dirty=%t", md.Markdown(), md.Dirty())
				}
				shown.Set(false)
				tt.Frame()
				if host != want {
					t.Errorf("closing draft=%q", host)
				}
				if mode != "code" {
					md.MarkSavedAs(submitted)
					if md.Markdown() != want || md.Dirty() {
						t.Errorf("saved markdown=%q dirty=%t", md.Markdown(), md.Dirty())
					}
				}
			})
		}
	}
}

func TestRichReceiptPreservesHostDraft(t *testing.T) {
	for _, surface := range []string{"panel", "view"} {
		t.Run(surface, func(t *testing.T) {
			const initial = "alpha\r\nbeta\ngamma\r\n"
			doc := &filepanel.Document{Path: "doc.md", Content: initial, Revision: "1"}
			var panel filepanel.State
			var view filepanel.ViewState
			md := &panel.Markdown
			if surface == "view" {
				md = &view.Markdown
			}
			var host string
			var receipt func(string, error)
			tt, shown := mountDraftHost(t, surface, &panel, &view, doc, &host, func(req filepanel.SaveRequest, done func(string, error)) {
				if receipt != nil || req.Content != "X"+initial || host != req.Content {
					t.Fatalf("save=%q host=%q", req.Content, host)
				}
				receipt = done
			})
			md.Document().SetSelection(0, 0)
			tt.Type("X")
			tt.Frame()
			tt.Key(ui.Cmd, ui.KeyS)
			tt.Frame()
			tt.Type("Y")
			tt.Frame()
			tt.Compose("pin", 3)
			tt.Frame()
			if receipt == nil || !md.Composing() {
				t.Fatal("expected pending save and composition")
			}
			receipt("2", nil)
			tt.Frame()
			const want = "XY" + initial
			if !md.Composing() || !md.Dirty() || host != want || md.Markdown() != want {
				t.Errorf("composition=%t dirty=%t host=%q markdown=%q", md.Composing(), md.Dirty(), host, md.Markdown())
			}
			tt.Compose("", 0)
			tt.Frame()
			shown.Set(false)
			tt.Frame()
			if host != want || md.Markdown() != host {
				t.Errorf("close host=%q markdown=%q", host, md.Markdown())
			}
		})
	}
}
