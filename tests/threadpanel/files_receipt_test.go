package threadpanel_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func TestFilesSearchUndoFollowsQuery(t *testing.T) {
	var state threadpanel.FilesState
	data := threadpanel.FilesData{Tree: sampleFilesTree()}
	opts := threadpanel.FilesOptions{Width: 760, ReduceMotion: true}
	tt := newFilesTester(t, &state, &data, &opts, theme.AppearanceLight, 760, 800, "en")
	field, ok := tt.AccessByRole(ui.RoleTextField, "Search files")
	if !ok {
		t.Fatal("missing search field")
	}
	tt.ClickAt(field.Bounds.Center())
	tt.Type("view")
	tt.Type(".go")
	if state.Tree.Query != "view.go" {
		t.Fatalf("search text never published: %q", state.Tree.Query)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Frame()
	if text := tt.TextInputState().Text; text != "view" || state.Tree.Query != text {
		t.Fatalf("undo left search text %q and tree query %q", text, state.Tree.Query)
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	tt.Frame()
	if text := tt.TextInputState().Text; text != "view.go" || state.Tree.Query != text {
		t.Fatalf("redo left search text %q and tree query %q", text, state.Tree.Query)
	}
}

func TestFilesSaveAcknowledgement(t *testing.T) {
	for _, marked := range []string{"文", "wen"} {
		t.Run(marked, func(t *testing.T) {
			var state threadpanel.FilesState
			doc := &threadpanel.FileDocument{Path: "src/view.go", Revision: "1"}
			data := threadpanel.FilesData{RootPath: "project", Document: doc}
			prefs := threadpanel.FilesPrefs{AutoSave: true, TreeClosed: true}
			var edits, saves []string
			opts := threadpanel.FilesOptions{Width: 760, Prefs: &prefs, ReduceMotion: true,
				OnChange: func(p, text string) { edits = append(edits, text) },
				OnSave: func(p, text string) {
					if p != data.Document.Path {
						t.Fatalf("unexpected save for %s", p)
					}
					saves = append(saves, text)
					data.Document = &threadpanel.FileDocument{Path: p, Revision: strconv.Itoa(len(saves) + 1), Content: text}
					state.Refresh()
				},
			}
			tt := newFilesTester(t, &state, &data, &opts, theme.AppearanceLight, 760, 800, "en")
			tt.ClickAt(ui.Point{X: 145, Y: 140})
			buf := state.Code.Buffer
			tt.Compose(marked, len([]rune(marked)))
			tt.Advance(time.Second)
			if len(edits) != 0 || len(saves) != 0 {
				t.Fatalf("marked text published: %v %v", edits, saves)
			}
			tt.Type("文")
			tt.Advance(time.Second)
			tt.Frame()
			if len(edits) != 1 || edits[0] != "文" || len(saves) != 1 || saves[0] != "文" || data.Document.Revision != "2" {
				t.Fatalf("missing or duplicate commit: edits=%q saves=%q revision=%s", edits, saves, data.Document.Revision)
			}
			if state.Code.Buffer != buf || !state.Code.Focused() || !buf.CanUndo() || buf.Modified() {
				t.Fatalf("save replaced editing state: same=%t focused=%t undo=%t dirty=%t", state.Code.Buffer == buf, state.Code.Focused(), buf.CanUndo(), buf.Modified())
			}
			tt.Advance(time.Second)
			if len(saves) != 1 || len(edits) != 1 {
				t.Fatal("acknowledgement echoed an edit")
			}
			tt.Key(ui.Cmd, ui.KeyZ)
			tt.Frame()
			if buf.String() != "" || !buf.Modified() {
				t.Fatal("save discarded undo")
			}
			tt.Type("next")
			tt.Advance(time.Second)
			if len(saves) != 2 || saves[1] != "next" || data.Document.Revision != "3" || state.Code.Buffer != buf || buf.Modified() {
				t.Fatalf("second edit stayed on old revision: saves=%v revision=%q", saves, data.Document.Revision)
			}
			tt.Type("pending")
			data.Document = &threadpanel.FileDocument{Path: doc.Path, Revision: "4", Content: "external"}
			state.Refresh()
			tt.Frame()
			tt.Type("stale")
			buf.Set("old")
			tt.Advance(time.Second)
			if len(saves) != 2 || state.Code.Buffer == buf || state.Code.Buffer.String() != "external" || state.Code.Buffer.CanUndo() || state.Code.Focused() {
				t.Fatal("external revision inherited stale edits, pending save or focus")
			}
		})
	}
}

func TestFilesSaveAcknowledgementAfterTyping(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md"} {
		t.Run(path, func(t *testing.T) {
			var state threadpanel.FilesState
			source := &state.Code
			if path == "doc.md" {
				state.Markdown.SetMode(markdowneditor.ModeSource)
				source = state.Markdown.SourceState()
			}
			data := threadpanel.FilesData{RootPath: "first", Document: &threadpanel.FileDocument{Path: path, Revision: "1"}}
			var saves []string
			opts := threadpanel.FilesOptions{Width: 760, ReduceMotion: true, Prefs: &threadpanel.FilesPrefs{TreeClosed: true}, OnSave: func(p, content string) {
				if p != path {
					t.Fatalf("save sent to %q", p)
				}
				saves = append(saves, content)
			}}
			tt := newFilesTester(t, &state, &data, &opts, theme.AppearanceLight, 760, 600, "en")
			tt.ClickAt(ui.Point{X: 145, Y: 140})
			tt.Type("submitted")
			tt.Key(ui.Cmd, ui.KeyS)
			if len(saves) != 1 || saves[0] != "submitted" {
				t.Fatalf("manual saves=%q", saves)
			}
			buf := source.Buffer
			tt.Type(" newer")
			data.Document = &threadpanel.FileDocument{Path: path, Revision: "2", Content: saves[0]}
			state.Refresh()
			tt.Frame()
			if source.Buffer != buf || !buf.Modified() || buf.String() != "submitted newer" || !buf.CanUndo() || !source.Focused() {
				t.Fatalf("late save replaced newer input, same=%t dirty=%t text=%q undo=%t focus=%t", source.Buffer == buf, buf.Modified(), buf.String(), buf.CanUndo(), source.Focused())
			}
			tt.Key(ui.Cmd, ui.KeyS)
			if len(saves) != 2 || saves[1] != "submitted newer" {
				t.Fatalf("second manual save=%q", saves)
			}
			data.Document = &threadpanel.FileDocument{Path: path, Revision: "3", Content: saves[1]}
			state.Refresh()
			tt.Frame()
			if source.Buffer != buf || buf.Modified() || !buf.CanUndo() || !source.Focused() {
				t.Fatal("matching manual save did not confirm in place")
			}
			data.Document = &threadpanel.FileDocument{Path: path, Revision: "4", Content: saves[1]}
			state.Refresh()
			tt.Frame()
			if source.Buffer == buf || source.Buffer.CanUndo() || source.Focused() {
				t.Fatal("unrequested identical external revision was treated as a save")
			}
		})
	}
}

func TestFilesPromotionSweepStops(t *testing.T) {
	var state threadpanel.FilesState
	doc := &threadpanel.FileDocument{Path: "doc.go", Revision: "1", Content: "sample"}
	show, disabled := ui.NewSignal(true), ui.NewSignal(false)
	policy := ui.NewSignal(motion.Policy{ReduceMotion: true})
	tt := panelTester(t, func() {
		motion.Adopt(policy)
		ui.Show(show.Get, func() {
			threadpanel.FilesPanel(&state, threadpanel.FilesData{Document: doc}, threadpanel.FilesOptions{
				Width: 760, OnOpenInTab: func(string) {},
			}).Disabled(disabled)
		})
	}, 760, 540)
	tt.Frame()
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatal("reduced motion started a sweep")
	}
	policy.Set(motion.Policy{})
	tt.Frame()
	tt.Frame()
	tt.Advance(time.Second)
	if tt.Timers() == 0 {
		t.Fatal("no pending sweep")
	}
	for _, stop := range []struct {
		name  string
		pause func(bool)
	}{
		{"disabled", disabled.Set}, {"inactive", func(paused bool) { tt.SetWindowActive(!paused) }}, {"hidden", tt.SetWindowHidden}, {"reduced", tt.SetReduceMotion},
	} {
		stop.pause(true)
		tt.Frame()
		if n := tt.Timers(); n != 0 {
			t.Fatalf("sweep left %d timer(s) when %s", n, stop.name)
		}
		stop.pause(false)
		tt.Frame()
		tt.Frame()
		if tt.Timers() == 0 {
			t.Fatalf("sweep never resumed after %s", stop.name)
		}
	}
	show.Set(false)
	tt.Frame()
	if n := tt.Timers(); n != 0 {
		t.Fatalf("sweep left %d timer(s) after unmount", n)
	}
}

func TestPanelOwnedStateClose(t *testing.T) {
	(*threadpanel.ArtifactViewState)(nil).Close()
	(*threadpanel.ArtifactsState)(nil).Close()
	(*threadpanel.GitState)(nil).Close()
	doc := sampleArtifactsData().Items[1]
	for _, tc := range []struct {
		name  string
		state interface{ Close() }
		build func(any)
	}{
		{"document", &threadpanel.ArtifactViewState{}, func(v any) {
			threadpanel.ArtifactView(v.(*threadpanel.ArtifactViewState), &doc, threadpanel.ArtifactViewOptions{ReduceMotion: true})
		}},
		{"artifacts", &threadpanel.ArtifactsState{SelectedID: doc.ID}, func(v any) {
			threadpanel.ArtifactsPanel(v.(*threadpanel.ArtifactsState), threadpanel.ArtifactsData{Items: []threadpanel.Artifact{doc}}, threadpanel.ArtifactsOptions{Width: 850, ReduceMotion: true})
		}},
		{"actions", &threadpanel.GitState{}, func(v any) {
			threadpanel.GitPanel(v.(*threadpanel.GitState), sampleGitData(), threadpanel.GitOptions{ReduceMotion: true})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			show := ui.NewSignal(true)
			tt := panelTester(t, func() {
				ui.Show(show.Get, func() { tc.build(tc.state) })
			}, 850, 700)
			if tc.name == "actions" {
				tt.SetLocale("en")
			}
			for i := range 2 {
				tt.Frame()
				tt.Frame()
				switch st := tc.state.(type) {
				case *threadpanel.ArtifactViewState:
					if st.Markdown.View() == nil {
						t.Fatalf("missing reader on pass %d, text=%v", i, tt.HasText("Final Report"))
					}
				case *threadpanel.ArtifactsState:
					if !tt.HasText("Final Report") {
						t.Fatal("missing document preview")
					}
				case *threadpanel.GitState:
					if err := tt.Click("More Git actions"); err != nil {
						t.Fatal(err)
					}
					if !tt.HasText("Amend last commit") {
						t.Fatal("missing Git action")
					}
				}
				tc.state.Close()
				tc.state.Close()
				if st, ok := tc.state.(*threadpanel.ArtifactViewState); ok && st.Markdown.View() != nil {
					t.Fatal("reader remained attached")
				}
				if tt.HasText("Amend last commit") {
					t.Fatal("action menu remained open")
				}
				show.Set(false)
				tt.Frame()
				if tt.Timers() != 0 {
					t.Fatalf("retained %d timers", tt.Timers())
				}
				show.Set(true)
			}
		})
	}
}

func TestFilesComposingRefreshAndCancel(t *testing.T) {
	var state threadpanel.FilesState
	doc := &threadpanel.FileDocument{Path: "doc.go", Revision: "1"}
	data := threadpanel.FilesData{Document: doc}
	var saves, edits []string
	opts := threadpanel.FilesOptions{Width: 760, ReduceMotion: true, Prefs: &threadpanel.FilesPrefs{TreeClosed: true, AutoSave: true}, OnSave: func(_, s string) { saves = append(saves, s) }, OnChange: func(_, s string) { edits = append(edits, s) }}
	tt := newFilesTester(t, &state, &data, &opts, theme.AppearanceLight, 760, 600, "en")
	tt.ClickAt(ui.Point{X: 145, Y: 140})
	tt.Compose("marked", 6)
	tt.Compose("", 0)
	tt.Advance(time.Second)
	if len(edits) != 0 || len(saves) != 0 || state.Code.Buffer.CanUndo() {
		t.Fatalf("cancel reported edits=%q saves=%q", edits, saves)
	}
	tt.Compose("pending", 7)
	state.Refresh()
	tt.Frame()
	tt.Advance(time.Second)
	if len(edits) != 0 || len(saves) != 0 || !state.Code.Focused() {
		t.Fatalf("refresh committed composition, edits=%q saves=%q", edits, saves)
	}
	tt.Type("done")
	tt.Advance(time.Second)
	if len(edits) != 1 || edits[0] != "done" || len(saves) != 1 || saves[0] != "done" {
		t.Fatalf("composition lost after refresh, edits=%q saves=%q", edits, saves)
	}
	tt.Type("!")
	tt.Compose("pending", 7)
	tt.Compose("", 0)
	tt.Advance(time.Second)
	if len(edits) != 2 || edits[1] != "done!" || len(saves) != 2 || saves[1] != "done!" {
		t.Fatalf("cancel lost pending save, edits=%q saves=%q", edits, saves)
	}
}

func TestFilesRestoreEmptyDraftAndConfirmSave(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md"} {
		t.Run(path, func(t *testing.T) {
			var state threadpanel.FilesState
			source := &state.Code
			if path == "doc.md" {
				state.Markdown.SetMode(markdowneditor.ModeSource)
				source = state.Markdown.SourceState()
			}
			empty := ""
			data := threadpanel.FilesData{RootPath: "project", Document: &threadpanel.FileDocument{
				Path: path, Revision: "1", Content: "saved", Draft: &empty,
			}}
			var changes, saves int
			opts := threadpanel.FilesOptions{Width: 760, ReduceMotion: true, Prefs: &threadpanel.FilesPrefs{TreeClosed: true},
				OnChange: func(string, string) { changes++ },
				OnSave: func(p, content string) {
					if p != path || content != "" {
						t.Fatalf("saved %q to %q", content, p)
					}
					saves++
					data.Document = &threadpanel.FileDocument{Path: path, Revision: "2", Content: content}
					state.Refresh()
				},
			}
			tt := newFilesTester(t, &state, &data, &opts, theme.AppearanceLight, 760, 600, "en")
			tt.ClickAt(ui.Point{X: 145, Y: 140})
			buf := source.Buffer
			if buf == nil || buf.String() != "" || !source.Focused() || changes != 0 || saves != 0 {
				t.Fatal("restoration should show an empty editor without a host callback")
			}
			stale := "late draft"
			data.Document = &threadpanel.FileDocument{Path: path, Revision: "1", Content: "saved", Draft: &stale}
			state.Refresh()
			tt.Frame()
			if source.Buffer != buf || buf.String() != "" || changes != 0 {
				t.Fatal("refresh reapplied a draft at the same revision")
			}
			tt.Key(ui.Cmd, ui.KeyS)
			tt.Frame()
			if saves != 1 || source.Buffer != buf || buf.Modified() || state.Markdown.Dirty() || !source.Focused() {
				t.Fatalf("empty save was not acknowledged in place, saves=%d", saves)
			}
		})
	}
}
