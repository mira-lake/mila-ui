package threadpanel_test

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func TestFileViewNativeOwnerRetirement(t *testing.T) {
	for _, path := range []string{"notes.md", "source.go"} {
		t.Run(path, func(t *testing.T) {
			var st threadpanel.FileViewState
			first := &threadpanel.FileDocument{Path: path, Revision: "one", Content: "alpha"}
			second := &threadpanel.FileDocument{Path: "next/" + path, Revision: "two", Content: "beta"}
			active := ui.NewSignal(first)
			mounted := ui.NewSignal(true)
			changes := []string{}
			tt := panelTester(t, func() {
				ui.Show(mounted.Get, func() {
					threadpanel.FileView(&st, nil, threadpanel.FileViewOptions{Snapshot: func() (*threadpanel.FileDocument, threadpanel.FileViewOptions) {
						return active.Get(), threadpanel.FileViewOptions{ReduceMotion: true, OnChange: func(p, _ string) { changes = append(changes, p) }}
					}})
				})
			}, 720, 430)
			tt.Frame()
			content := func() string {
				if strings.HasSuffix(path, ".md") {
					return st.Markdown.Markdown()
				}
				return st.Code.Buffer.String()
			}
			tt.ClickAt(ui.Point{X: 148, Y: 115})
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
			tt.ClickAt(ui.Point{X: 148, Y: 115})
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
	var state threadpanel.FilesState
	a := &threadpanel.FileDocument{Path: "a.go", Revision: "one", Content: "a"}
	b := &threadpanel.FileDocument{Path: "b.go", Revision: "one", Content: "b"}
	active := ui.NewSignal(a)
	var calls []string
	reads := 0
	mounted := ui.NewSignal(true)
	var root ui.Element
	tt := panelTester(t, func() {
		ui.Show(mounted.Get, func() {
			root = threadpanel.FilesPanel(&state, threadpanel.FilesData{}, threadpanel.FilesOptions{Snapshot: func() (threadpanel.FilesData, threadpanel.FilesOptions) {
				reads++
				return threadpanel.FilesData{Document: active.Get()}, threadpanel.FilesOptions{Width: 740, ReduceMotion: true, OnChange: func(name, text string) {
					calls = append(calls, name)
					if text == "publish" {
						active.Set(b)
					}
				}}
			}})
		})
	}, 740, 490)
	tt.Frame()
	initial := reads
	old := state.Code.Buffer
	old.Set("edit")
	tt.Frame()
	if reads != initial || !root.Valid() || state.Code.Buffer != old {
		t.Fatal("typing rebuilt the document owner or reread host data")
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
	done := reads
	active.Set(a)
	tt.Frame()
	if reads != done || root.Valid() {
		t.Fatal("snapshot subscription remained active after unmount")
	}
}

func TestFilesTransformedSplitterLosesCapture(t *testing.T) {
	for _, button := range []int{1, 2} {
		var st threadpanel.FilesState
		var prefs threadpanel.FilesPrefs
		prefs.TreeWidth = 240
		prefs.TreePosition = threadpanel.FilesTreeLeft
		commits := 0
		disabled := ui.NewSignal(false)
		var parent ui.Element
		tt := panelTester(t, func() {
			parent = ui.Box().Style(s.Size(s.Fill), s.Scale(.75), s.Rotate(5)).Disabled(disabled)
			parent.Children(func() {
				threadpanel.FilesPanel(&st, threadpanel.FilesData{Tree: sampleFilesTree()}, threadpanel.FilesOptions{Width: 800, Prefs: &prefs, ReduceMotion: true, OnPrefsChange: func(threadpanel.FilesPrefs) { commits++ }})
			})
		}, 800, 550)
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

func TestLaunchCanvasKeepsSessionMountedAndQuiesces(t *testing.T) {
	var state threadpanel.LaunchState
	active := ui.NewSignal(false)
	ready := ui.NewSignal(true)
	var session ui.Element
	builds, ends := 0, 0
	tt := panelTester(t, func() {
		ui.Show(ready.Get, func() {
			threadpanel.LaunchCanvas(&state, threadpanel.LaunchCanvasOptions{ActiveFunc: active.Get, Composer: func() { ui.Text("Compose") }, SessionView: func() {
				builds++
				session = ui.Text("Working")
			}, OnTransitionEnd: func() { ends++ }})
		})
	}, 740, 460)
	active.Set(true)
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	first := session
	tt.Advance(time.Second)
	if first != session || !first.Valid() || builds != 1 || ends != 1 {
		t.Fatalf("session remounted or completion repeated %d/%d", builds, ends)
	}
	active.Set(false)
	tt.Frame()
	active.Set(true)
	tt.Frame()
	tt.SetWindowHidden(true)
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatalf("hidden launch has timers %d", tt.Timers())
	}
	ready.Set(false)
	tt.SetWindowHidden(false)
	tt.Advance(time.Second)
	if ends != 1 || tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatalf("late launch completion or live animation after unmount %d", ends)
	}
}

func TestFileEditorsSuspendDebounceAndUnsubscribe(t *testing.T) {
	for _, standalone := range []bool{false, true} {
		var panel threadpanel.FilesState
		var view threadpanel.FileViewState
		doc := &threadpanel.FileDocument{Path: "code.go", Revision: "r1", Content: "start"}
		prefs := threadpanel.FilesPrefs{AutoSave: true}
		mounted := ui.NewSignal(true)
		var saved []string
		save := func(path, text string) { saved = append(saved, path+"="+text) }
		tt := panelTester(t, func() {
			ui.Show(mounted.Get, func() {
				if standalone {
					threadpanel.FileView(&view, doc, threadpanel.FileViewOptions{Prefs: &prefs, OnSave: save, ReduceMotion: true})
				} else {
					threadpanel.FilesPanel(&panel, threadpanel.FilesData{Document: doc}, threadpanel.FilesOptions{Prefs: &prefs, OnSave: save, ReduceMotion: true, Width: 740})
				}
			})
		}, 740, 450)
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

func TestCollaborationSearchKeepsHeaderAndInputHistory(t *testing.T) {
	var state threadpanel.CollaborationState
	reads := 0
	data := sampleCollabData()
	var action ui.Element
	tt := panelTester(t, func() {
		threadpanel.CollaborationPanel(&state, threadpanel.CollaborationData{}, threadpanel.CollaborationOptions{Snapshot: func() (threadpanel.CollaborationData, threadpanel.CollaborationOptions) {
			reads++
			return data, threadpanel.CollaborationOptions{ReduceMotion: true, Actions: func() { action = ui.Text("Tools") }}
		}})
	}, 420, 650)
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Search collaboration"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	first, n := action, reads
	tt.Type("schema")
	tt.Frame()
	if !tt.HasText("Schema diff subagent") || !tt.Focused("Search collaboration") {
		t.Fatalf("search did not filter or lost focus, query=%q, open=%v", state.Query, state.SearchOpen)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Frame()
	if state.Query != "" {
		t.Fatalf("lost input undo history %q", state.Query)
	}
	tt.Compose("ni", 2)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !state.SearchOpen {
		t.Fatal("preedit Escape dismissed the search")
	}
	tt.Compose("", 0)
	tt.Type("schema")
	tt.Frame()
	if reads != n || action != first || !first.Valid() {
		t.Fatalf("search remounted the header or read host data again %d/%d", reads, n)
	}
}

func TestSameNameDocumentChangeRetiresFocusedEditor(t *testing.T) {
	for _, standalone := range []bool{false, true} {
		var panel threadpanel.FilesState
		var view threadpanel.FileViewState
		root := ui.NewSignal("one")
		prefs := threadpanel.FilesPrefs{AutoSave: true, TreeClosed: true}
		saves := 0
		save := func(string, string) { saves++ }
		document := func() *threadpanel.FileDocument {
			return &threadpanel.FileDocument{Path: "src.go", Revision: "r1", Content: root.Get()}
		}
		tt := panelTester(t, func() {
			if standalone {
				threadpanel.FileView(&view, nil, threadpanel.FileViewOptions{Snapshot: func() (*threadpanel.FileDocument, threadpanel.FileViewOptions) {
					return document(), threadpanel.FileViewOptions{RootPath: root.Get(), Prefs: &prefs, ReduceMotion: true, OnSave: save}
				}})
			} else {
				threadpanel.FilesPanel(&panel, threadpanel.FilesData{}, threadpanel.FilesOptions{Snapshot: func() (threadpanel.FilesData, threadpanel.FilesOptions) {
					return threadpanel.FilesData{Document: document(), RootPath: root.Get()}, threadpanel.FilesOptions{Width: 760, Prefs: &prefs, ReduceMotion: true, OnSave: save}
				}})
			}
		}, 760, 520)
		tt.Frame()
		code := &panel.Code
		if standalone {
			code = &view.Code
		}
		tt.ClickAt(ui.Point{X: 117, Y: 141})
		tt.Type("edit")
		tt.Frame()
		if !code.Focused() || !code.Buffer.Modified() {
			t.Fatal("expected a focused dirty editor")
		}
		old := code.Buffer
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

func TestSessionCanvasLiveCompanionWidth(t *testing.T) {
	var state threadpanel.SessionCanvasState
	var body ui.Element
	width := ui.NewSignal(float32(1060))
	tt := panelTester(t, func() {
		threadpanel.SessionCanvas(&state, threadpanel.SessionCanvasOptions{
			FullBleed: true, ReduceMotion: true,
			Body: func() { body = ui.Box().Style(s.Size(s.Fill)) },
			Companion: threadpanel.CompanionOptions{
				Cards:              []threadpanel.CompanionCard{{ID: "notes", Title: "Notes", Render: func() { ui.Text("Details") }}},
				AvailableWidthFunc: width.Get,
			},
		})
	}, 1060, 620)
	tt.Frame()
	first := body
	w := first.Bounds().W
	if !tt.HasText("Details") || w >= 1060 {
		t.Fatalf("did not reserve the dock %v", w)
	}
	width.Set(620)
	tt.Frame()
	if tt.HasText("Details") || first != body || !first.Valid() || body.Bounds().W != 1060 {
		t.Fatalf("live viewport left a stale reservation or replaced body %v", body.Bounds())
	}
	width.Set(1060)
	tt.Frame()
	if !tt.HasText("Details") || body != first || body.Bounds().W != w {
		t.Fatal("dock did not return to its original placement")
	}
}

func TestFileTreeWidthRestoredBeforeReplacingDrag(t *testing.T) {
	var state threadpanel.FilesState
	prefs := threadpanel.FilesPrefs{TreeWidth: 240, TreePosition: threadpanel.FilesTreeLeft}
	commits := 0
	tt := panelTester(t, func() {
		threadpanel.FilesPanel(&state, threadpanel.FilesData{Tree: sampleFilesTree()}, threadpanel.FilesOptions{Width: 800, Prefs: &prefs, ReduceMotion: true, OnPrefsChange: func(threadpanel.FilesPrefs) { commits++ }})
	}, 800, 550)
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
	var state threadpanel.FilesState
	prefs := threadpanel.FilesPrefs{TreeClosed: true, AutoSave: true}
	doc := &threadpanel.FileDocument{Path: "input.go", Revision: "1", Content: ""}
	var changes, saves []string
	tt := panelTester(t, func() {
		threadpanel.FilesPanel(&state, threadpanel.FilesData{Document: doc}, threadpanel.FilesOptions{Width: 760, Prefs: &prefs, ReduceMotion: true,
			OnChange: func(_ string, text string) { changes = append(changes, text) }, OnSave: func(_ string, text string) { saves = append(saves, text) }})
	}, 760, 480)
	tt.Frame()
	tt.ClickAt(ui.Point{X: 145, Y: 146})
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
	var state threadpanel.FileViewState
	outer := ui.NewSignal(false)
	doc := &threadpanel.FileDocument{Path: "example.go", Revision: "1", Content: "first"}
	tt := panelTester(t, func() {
		ui.DynamicOn(outer.Get, func(on bool) {
			threadpanel.FileView(&state, doc, threadpanel.FileViewOptions{ReduceMotion: on})
		})
	}, 780, 500)
	tt.Frame()
	buf := state.Code.Buffer
	buf.Set("working")
	tt.Frame()
	outer.Set(true)
	tt.Frame()
	if state.Code.Buffer != buf || buf.String() != "working" {
		t.Fatal("cleanup of outgoing view dropped the active draft")
	}
	tt.ClickAt(ui.Point{X: 127, Y: 120})
	tt.Type("x")
	tt.Frame()
	if !strings.Contains(buf.String(), "x") {
		t.Fatal("remounted owner lost keyboard input")
	}
}

func TestCachePolicyDisableLayersAndPointerTakeover(t *testing.T) {
	var state threadpanel.CachePolicyState
	mode := ui.NewSignal(threadpanel.CachePolicyOff)
	parent, chain, inside := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	calls := 0
	tt := panelTester(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Disabled(parent).Children(func() {
			threadpanel.CachePolicyControl(&state, threadpanel.CachePolicyOptions{ModeFunc: mode.Get, DisabledFunc: inside.Get, ReduceMotion: true, OnChange: func(next threadpanel.CachePolicyMode) { calls++; mode.Set(next) }}).Disabled(chain)
		})
	}, 400, 250)
	tt.Frame()
	trigger, ok := tt.AccessByRole(ui.RoleButton, "Enable auto compact")
	if !ok {
		t.Fatal("missing toggle")
	}
	caret, ok := tt.AccessByRole(ui.RoleMenuButton, "Choose cache policy")
	if !ok {
		t.Fatal("missing caret")
	}
	a, b := trigger.Bounds.Center(), caret.Bounds.Center()
	for i, layer := range []*ui.Signal[bool]{parent, chain, inside} {
		tt.Press(a, 0)
		layer.Set(true)
		tt.Release(a)
		if calls > 0 || state.MenuOpen {
			t.Fatalf("release while disabled, layer=%d calls=%d open=%v", i, calls, state.MenuOpen)
		}
		if layer != inside {
			inside.Set(true)
			inside.Set(false)
		}
		tt.ClickAt(a)
		tt.ClickAt(b)
		if calls != 0 || state.MenuOpen {
			t.Fatalf("internal state overrode disabled owner, layer=%d calls=%d open=%v", i, calls, state.MenuOpen)
		}
		layer.Set(false)
		tt.Frame()
	}
	for _, button := range []int{1, 2} {
		tt.Press(a, 0)
		tt.PressButton(b, button, 1)
		tt.ReleaseButton(b, 0)
		tt.ReleaseButton(b, button)
		if calls != 0 || state.MenuOpen {
			t.Fatalf("button %d stole a primary action", button)
		}
	}
	tt.ClickAt(a)
	if calls != 1 || mode.Peek() != threadpanel.CachePolicyAutoCompact {
		t.Fatal("fresh press was not delivered exactly once")
	}
}

func TestPanelHeaderRejectsTransferredPress(t *testing.T) {
	active := ui.NewSignal("overview")
	tabs := []threadpanel.PanelTab{
		{ID: "overview", Label: "Overview", Icon: icons.Info()},
		{ID: "files", Label: "Files", Icon: icons.FolderOpen()},
	}
	var calls []string
	tt := panelTester(t, func() {
		threadpanel.PanelHeader("", tabs, threadpanel.PanelHeaderOptions{
			ActiveFunc: active.Get, ReduceMotion: true,
			OnSelect: func(id string) { calls = append(calls, id); active.Set(id) },
		})
	}, 460, 90)
	tt.Frame()
	for _, button := range []int{1, 2} {
		a, foundA := tt.AccessByRole(ui.RoleButton, "Overview")
		b, foundB := tt.AccessByRole(ui.RoleButton, "Files")
		if !foundA || !foundB {
			t.Fatal("missing tab")
		}
		tt.Press(a.Bounds.Center(), 0)
		tt.PressButton(b.Bounds.Center(), button, 1)
		tt.ReleaseButton(b.Bounds.Center(), 0)
		tt.ReleaseButton(b.Bounds.Center(), button)
		tt.Frame()
		if len(calls) != 0 {
			t.Fatalf("button %d transferred selection to %v", button, calls)
		}
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(calls) != 1 || calls[0] != "overview" {
		t.Fatalf("keyboard activation after capture change: %v", calls)
	}
}
