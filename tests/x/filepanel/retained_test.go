package filepanel_test

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestFileViewNativeOwnerRetirement(t *testing.T) {
	for _, path := range []string{"notes.md", "source.go"} {
		t.Run(path, func(t *testing.T) {
			var st filepanel.ViewState
			first := &filepanel.Document{Path: path, Revision: "one", Content: "alpha"}
			second := &filepanel.Document{Path: "next/" + path, Revision: "two", Content: "beta"}
			active := ui.NewSignal(first)
			mounted := ui.NewSignal(true)
			changes := []string{}
			tt := panelTester(t, func() {
				ui.Show(mounted.Get, func() {
					filepanel.View(&st, active, filepanel.ViewOptions{OnChange: func(p, _ string) { changes = append(changes, p) }})
				})
			}, 720, 430, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Frame()
			content := func() string {
				if strings.HasSuffix(path, ".md") {
					return st.Markdown.Markdown()
				}
				return st.Code.Buffer.String()
			}
			clickEditorBody(t, tt, first.Path)
			tt.Type("fresh")
			tt.Frame()
			if !strings.Contains(content(), "fresh") {
				t.Fatal("editor did not take keyboard focus")
			}
			tt.Key(ui.Cmd, ui.KeyZ)
			tt.Frame()
			if content() != "alpha" {
				t.Fatalf("unexpected undo result %q", content())
			}
			beforeMark := len(changes)
			tt.Compose("mark", 4)
			tt.Frame()
			if strings.HasSuffix(path, ".md") && content() != "alpha" {
				t.Fatal("rich editor committed composition prematurely")
			}
			if strings.HasSuffix(path, ".go") && !strings.Contains(content(), "mark") {
				t.Fatal("missing native composition")
			}
			if len(changes) != beforeMark {
				t.Fatalf("preedit leaked to host %v", changes)
			}
			active.Set(second)
			tt.Frame()
			before := len(changes)
			tt.Type("stale")
			tt.Frame()
			if content() != "beta" || len(changes) != before {
				t.Fatalf("new document inherited prior focus or preedit, body=%q events=%v", content(), changes)
			}
			clickEditorBody(t, tt, second.Path)
			tt.Type("edit")
			tt.Frame()
			if !strings.Contains(content(), "edit") || len(changes) != before+1 || changes[before] != second.Path {
				t.Fatalf("wrong receiver after switch, body=%q events=%v", content(), changes)
			}
			tt.MoveTo(ui.Point{X: 1, Y: 1})
			mounted.Set(false)
			tt.Frame()
			if tt.Timers() != 0 {
				t.Fatalf("timers after retiring input %d", tt.Timers())
			}
		})
	}
}

func TestFilesSnapshotReentrantEditAndRetiredSource(t *testing.T) {
	var state filepanel.State
	a := &filepanel.Document{Path: "a.go", Revision: "one", Content: "a"}
	b := &filepanel.Document{Path: "b.go", Revision: "one", Content: "b"}
	dataSig := ui.NewSignal(&filepanel.Data{Document: a})
	var calls []string
	mounted := ui.NewSignal(true)
	var root ui.Element
	tt := panelTester(t, func() {
		ui.Show(mounted.Get, func() {
			root = filepanel.Panel(&state, dataSig, filepanel.Options{Width: 740, OnChange: func(name, text string) {
				calls = append(calls, name)
				if text == "publish" {
					dataSig.Set(&filepanel.Data{Document: b})
				}
			}})
		})
	}, 740, 490, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	old := state.Code.Buffer
	old.Set("edit")
	tt.Frame()
	if !root.Valid() || state.Code.Buffer != old {
		t.Fatal("typing rebuilt the document owner")
	}
	old.Set("publish")
	tt.Frame()
	if state.Code.Buffer == old || state.Code.Buffer.String() != "b" || len(calls) != 2 {
		t.Fatalf("unexpected reentrant delivery %v", calls)
	}
	old.Set("retired")
	tt.Frame()
	if len(calls) != 2 {
		t.Fatalf("retired edit was delivered %v", calls)
	}
	state.Code.Buffer.Set("current")
	tt.Frame()
	if len(calls) != 3 || calls[2] != "b.go" {
		t.Fatalf("live change delivered to wrong file %v", calls)
	}
	mounted.Set(false)
	tt.Frame()
	dataSig.Set(&filepanel.Data{Document: a})
	if tt.FrameRequested() || root.Valid() {
		t.Fatal("signal subscription remained active after unmount")
	}
}

func TestFilesTransformedSplitterLosesCapture(t *testing.T) {
	for _, button := range []int{1, 2} {
		var st filepanel.State
		var prefs filepanel.Prefs
		prefs.TreeWidth = 240
		prefs.TreePosition = filepanel.TreeLeft
		commits := 0
		disabled := ui.NewSignal(false)
		var parent ui.Element
		tt := panelTester(t, func() {
			parent = ui.Box().Style(s.Size(s.Fill), s.Scale(.75), s.Rotate(5)).Disabled(disabled)
			parent.Children(func() {
				filepanel.Panel(&st, ui.NewSignal(&filepanel.Data{Tree: sampleFilesTree()}), filepanel.Options{Width: 800, Prefs: &prefs, OnPrefsChange: func(filepanel.Prefs) { commits++ }})
			})
		}, 800, 550, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		point := func(x float32) ui.Point { wx, wy := parent.LocalToWindow(x, 180); return ui.Point{X: wx, Y: wy} }
		tt.Press(point(240), 0)
		tt.MoveTo(point(280))
		if prefs.TreeWidth < 279 || prefs.TreeWidth > 281 {
			t.Fatalf("wrong local width %.2f", prefs.TreeWidth)
		}
		tt.PressButton(point(550), button, 1)
		tt.ReleaseButton(point(550), 0)
		tt.ReleaseButton(point(550), button)
		tt.Frame()
		if prefs.TreeWidth != 240 || commits != 0 {
			t.Fatalf("button %d did not interrupt drag, width=%v commits=%d", button, prefs.TreeWidth, commits)
		}
		tt.Press(point(240), 0)
		tt.MoveTo(point(280))
		disabled.Set(true)
		tt.Release(point(280))
		tt.Frame()
		if prefs.TreeWidth != 240 || commits != 0 {
			t.Fatal("disabled drag was committed")
		}
	}
}

func TestFileEditorsSuspendDebounceAndUnsubscribe(t *testing.T) {
	for _, standalone := range []bool{false, true} {
		var panel filepanel.State
		var view filepanel.ViewState
		doc := &filepanel.Document{Path: "code.go", Revision: "r1", Content: "start"}
		prefs := filepanel.Prefs{AutoSave: true}
		mounted := ui.NewSignal(true)
		var saved []string
		save := func(req filepanel.SaveRequest, complete func(string, error)) {
			path, text := req.Path, req.Content
			saved = append(saved, path+"="+text)
			complete("", nil)
		}
		tt := panelTester(t, func() {
			ui.Show(mounted.Get, func() {
				if standalone {
					filepanel.View(&view, ui.NewSignal(doc), filepanel.ViewOptions{Prefs: &prefs, OnSave: save})
				} else {
					filepanel.Panel(&panel, ui.NewSignal(&filepanel.Data{Document: doc}), filepanel.Options{Prefs: &prefs, OnSave: save, Width: 740})
				}
			})
		}, 740, 450, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		buf := panel.Code.Buffer
		if standalone {
			buf = view.Code.Buffer
		}
		buf.Set("draft")
		tt.Frame()
		if tt.Timers() == 0 {
			t.Fatal("missing pending save")
		}
		tt.SetWindowHidden(true)
		tt.Frame()
		if n := tt.Timers(); n != 0 {
			t.Fatalf("hidden editor retained %d timers", n)
		}
		tt.Advance(2 * time.Second)
		if len(saved) > 0 {
			t.Fatalf("saved while hidden %v", saved)
		}
		tt.SetWindowHidden(false)
		tt.Frame()
		tt.Advance(2 * time.Second)
		if len(saved) != 1 || saved[0] != "code.go=draft" {
			t.Fatalf("expected one resumed save, got %v", saved)
		}
		buf.Set("not delivered")
		tt.Frame()
		mounted.Set(false)
		tt.Frame()
		if tt.Timers() != 0 {
			t.Fatalf("unmounted editor retained %d timers", tt.Timers())
		}
		tt.Advance(2 * time.Second)
		if len(saved) != 1 {
			t.Fatalf("stale save after unmount %v", saved)
		}
	}
}

func TestSameNameDocumentChangeRetiresFocusedEditor(t *testing.T) {
	for _, standalone := range []bool{false, true} {
		var panel filepanel.State
		var view filepanel.ViewState
		root := ui.NewSignal("one")
		prefs := filepanel.Prefs{AutoSave: true, TreeClosed: true}
		saves := 0
		save := func(req filepanel.SaveRequest, complete func(string, error)) {
			saves++
			complete("", nil)
		}
		document := func(r string) *filepanel.Document {
			return &filepanel.Document{Path: "src.go", Revision: "r1", Content: r}
		}
		docSig := ui.NewSignal(document("one"))
		panelDataSig := ui.NewSignal(&filepanel.Data{Document: document("one"), RootPath: "one"})
		tt := panelTester(t, func() {
			if standalone {
				filepanel.View(&view, docSig, filepanel.ViewOptions{RootPath: root.Get, Prefs: &prefs, OnSave: save})
			} else {
				filepanel.Panel(&panel, panelDataSig, filepanel.Options{Width: 760, Prefs: &prefs, OnSave: save})
			}
		}, 760, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		code := &panel.Code
		if standalone {
			code = &view.Code
		}
		clickEditorBody(t, tt, "src.go")
		tt.Type("edit")
		tt.Frame()
		if !code.Focused() || !code.Buffer.Modified() {
			t.Fatal("expected a focused dirty editor")
		}
		old := code.Buffer
		docSig.Set(document("two"))
		panelDataSig.Set(&filepanel.Data{Document: document("two"), RootPath: "two"})
		root.Set("two")
		tt.Frame()
		tt.Type("stale")
		old.Set("late")
		tt.Advance(time.Second)
		if code.Focused() || code.Buffer.String() != "two" || saves != 0 {
			t.Fatalf("root change retained focus or saved a stale draft, body %q, saves %d", code.Buffer.String(), saves)
		}
	}
}

func TestFileTreeWidthRestoredBeforeReplacingDrag(t *testing.T) {
	var state filepanel.State
	prefs := filepanel.Prefs{TreeWidth: 240, TreePosition: filepanel.TreeLeft}
	commits := 0
	tt := panelTester(t, func() {
		filepanel.Panel(&state, ui.NewSignal(&filepanel.Data{Tree: sampleFilesTree()}), filepanel.Options{Width: 800, Prefs: &prefs, OnPrefsChange: func(filepanel.Prefs) { commits++ }})
	}, 800, 550, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	start := ui.Point{X: 240, Y: 184}
	finish := ui.Point{X: 290, Y: 184}
	tt.Press(start, 0)
	tt.MoveTo(finish)
	if prefs.TreeWidth != 290 {
		t.Fatal("drag preview did not start")
	}
	state.Refresh()
	tt.Frame()
	tt.Release(finish)
	tt.Frame()
	splitter, ok := tt.AccessByRole(ui.RoleSplitter, "File tree divider")
	if !ok || prefs.TreeWidth != 240 || !almostEqual(splitter.Bounds.Center().X, 240, 1) || commits != 0 {
		t.Fatalf("replacement mounted with temporary width %v, splitter=%v, commits=%d", prefs.TreeWidth, splitter.Bounds, commits)
	}
}

func TestCodePreeditDoesNotPublishOrSave(t *testing.T) {
	var state filepanel.State
	prefs := filepanel.Prefs{TreeClosed: true, AutoSave: true}
	doc := &filepanel.Document{Path: "input.go", Revision: "1", Content: ""}
	var changes, saves []string
	tt := panelTester(t, func() {
		filepanel.Panel(&state, ui.NewSignal(&filepanel.Data{Document: doc}), filepanel.Options{Width: 760, Prefs: &prefs,
			OnChange: func(_ string, text string) { changes = append(changes, text) }, OnSave: func(req filepanel.SaveRequest, complete func(string, error)) {
				saves = append(saves, req.Content)
				complete("", nil)
			}})
	}, 760, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	clickEditorBody(t, tt, doc.Path)
	tt.Type("x")
	tt.Compose("ni", 2)
	tt.Key(ui.Ctrl, ui.KeyS)
	tt.Advance(time.Second)
	if len(changes) != 1 || changes[0] != "x" || len(saves) != 0 {
		t.Fatalf("published marked text %v or saved %v", changes, saves)
	}
	tt.Type("你")
	tt.Advance(time.Second)
	if len(changes) != 2 || changes[1] != "x你" || len(saves) != 1 || saves[0] != "x你" {
		t.Fatalf("commit delivered changes %v saves %v", changes, saves)
	}
}

func TestFileViewRemountedWithSameOwner(t *testing.T) {
	var state filepanel.ViewState
	outer := ui.NewSignal(false)
	doc := &filepanel.Document{Path: "example.go", Revision: "1", Content: "first"}
	docSig := ui.NewSignal(doc)
	tt := panelTester(t, func() {
		ui.DynamicOn(outer.Get, func(bool) {
			filepanel.View(&state, docSig, filepanel.ViewOptions{})
		})
	}, 780, 500, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	buf := state.Code.Buffer
	buf.Set("working")
	tt.Frame()
	outer.Set(true)
	tt.Frame()
	if state.Code.Buffer != buf || buf.String() != "working" {
		t.Fatal("cleanup of outgoing view dropped the active draft")
	}
	clickEditorBody(t, tt, doc.Path)
	tt.Type("x")
	tt.Frame()
	if !strings.Contains(buf.String(), "x") {
		t.Fatal("remounted owner lost keyboard input")
	}
}

func TestViewResetFromChange(t *testing.T) {
	for _, path := range []string{"doc.go", "rich.md"} {
		t.Run(path, func(t *testing.T) {
			var state filepanel.ViewState
			doc := ui.NewSignal(&filepanel.Document{Path: path, Content: "A"})
			var changes []string
			tt := panelTester(t, func() {
				filepanel.View(&state, doc, filepanel.ViewOptions{OnChange: func(_ string, text string) {
					changes = append(changes, text)
					if len(changes) == 1 {
						state.Reset()
					}
				}})
			}, 760, 560)
			tt.Frame()
			for _, text := range []string{"B", "C"} {
				clickEditorBody(t, tt, path)
				tt.Key(ui.Cmd, ui.KeyA)
				tt.Type(text)
				tt.Frame()
			}
			if len(changes) != 2 || changes[1] != "C" || !state.HasUnsavedChanges() {
				t.Fatalf("edits after reset: %q", changes)
			}
		})
	}
}

func TestPanelResetFromChange(t *testing.T) {
	for _, path := range []string{"doc.go", "rich.md"} {
		t.Run(path, func(t *testing.T) {
			w := mountPanelDocument(t, &filepanel.Document{Path: path, Content: "A"}, false, 760)
			w.onDraft = func() { w.onDraft = nil; w.panel.Reset() }
			w.replace("B")
			clickEditorBody(t, w.Tester, path)
			w.replace("C")
			if w.draft == nil || w.draft() != "C" || !w.panel.HasUnsavedChanges(path) {
				t.Fatal("lost edit after reset")
			}
		})
	}
}

func TestRichDraftBeforeTabSwitch(t *testing.T) {
	for _, action := range []string{"switch", "batch", "readonly", "detach", "space", "star", "heading", "star-readonly"} {
		t.Run(action, func(t *testing.T) {
			w := mountPanelDocument(t, &filepanel.Document{Path: "rich.md", Content: "A"}, false, 760)
			w.Key(ui.Cmd, ui.KeyA)
			client := w.TextInputState().Client
			if action == "switch" {
				client.ReplaceText(nil, "B")
				w.leaveDocument()
			} else {
				w.ctx.Post(func() {
					switch action {
					case "space":
						client.ReplaceText(nil, "B")
						client.ReplaceText(nil, " ")
					case "star", "star-readonly":
						client.ReplaceText(nil, "*")
					case "heading":
						client.ReplaceText(nil, "#")
						client.ReplaceText(nil, " ")
					default:
						client.ReplaceText(nil, "B")
					}
					switch action {
					case "batch", "space", "star", "heading":
						w.data.Set(&filepanel.Data{Document: &filepanel.Document{Path: "other.go"}})
					case "readonly", "star-readonly":
						w.ro.Set(true)
					case "detach":
						w.visible.Set(false)
					}
				})
				w.Frame()
			}
			if w.draft == nil {
				t.Fatal("left tab without reporting the edit")
			}
			got := w.draft()
			if action != "detach" {
				w.selectDocument(w.doc.Peek())
				if text := w.panel.Markdown.Markdown(); got != text {
					t.Fatalf("reported %q, text %q", got, text)
				}
			}
		})
	}
}

func TestViewRichEditBeforeReadOnly(t *testing.T) {
	var state filepanel.ViewState
	doc := ui.NewSignal(&filepanel.Document{Path: "rich.md", Content: "A"})
	ro := ui.NewSignal(false)
	var c *ui.Context
	var changes []string
	tt := panelTester(t, func() {
		c = ui.Current()
		filepanel.View(&state, doc, filepanel.ViewOptions{ReadOnly: ro.Get, OnChange: func(_ string, text string) { changes = append(changes, text) }})
	}, 760, 560)
	tt.Frame()
	clickEditorBody(t, tt, "rich.md")
	tt.Key(ui.Cmd, ui.KeyA)
	client := tt.TextInputState().Client
	c.Post(func() { client.ReplaceText(nil, "*"); ro.Set(true) })
	tt.Frame()
	if len(changes) != 1 || changes[0] != state.Markdown.Markdown() {
		t.Fatalf("changes %q, text %q", changes, state.Markdown.Markdown())
	}
}
