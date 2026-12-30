package filepanel_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestFilesPanelSaveButtonDoesNotShiftEditControls(t *testing.T) {
	t.Run("markdown", func(t *testing.T) {
		var state filepanel.State
		defer state.Reset()
		doc := &filepanel.Document{Path: "README.md", Revision: "r1", Content: "# Title\n\nBody.\n"}
		data := filepanel.Data{Tree: sampleFilesTree(), Document: doc}
		saves := 0
		opts := filepanel.Options{
			Width: 760,
			OnSave: func(req filepanel.SaveRequest, complete func(string, error)) {
				saves++
				doc.Content = req.Content
				doc.Revision = fmt.Sprintf("r%d", saves+1)
				complete(doc.Revision, nil)
				state.Refresh()
			},
		}
		tt := newFilesTester(t, &state, &data, &opts, theme.AppearanceDark, 760, 560, "en")

		undoBefore, okU := tt.AccessByRole(ui.RoleButton, "Undo")
		redoBefore, okR := tt.AccessByRole(ui.RoleButton, "Redo")
		fmtBefore, okF := tt.AccessByRole(ui.RoleButton, "Format")
		if !okU || !okR || !okF {
			t.Fatalf("missing edit controls before edit: undo=%v redo=%v fmt=%v", okU, okR, okF)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Save"); ok {
			t.Fatal("clean document should hide Save button")
		}

		// Edit Markdown: Save appears to the LEFT of Undo, shifting zero controls.
		clickEditorBody(t, tt, "README.md")
		tt.Type("x")
		tt.Frame()

		saveBtn, okS := tt.AccessByRole(ui.RoleButton, "Save")
		undoDirty, _ := tt.AccessByRole(ui.RoleButton, "Undo")
		redoDirty, _ := tt.AccessByRole(ui.RoleButton, "Redo")
		fmtDirty, _ := tt.AccessByRole(ui.RoleButton, "Format")
		if !okS {
			t.Fatal("missing Save button after edit")
		}
		if saveBtn.Bounds.X+saveBtn.Bounds.W > undoDirty.Bounds.X+0.5 {
			t.Fatalf("Save (%+v) should sit left of Undo (%+v)", saveBtn.Bounds, undoDirty.Bounds)
		}
		for name, delta := range map[string]float64{
			"Undo":   math.Abs(float64(undoDirty.Bounds.X - undoBefore.Bounds.X)),
			"Redo":   math.Abs(float64(redoDirty.Bounds.X - redoBefore.Bounds.X)),
			"Format": math.Abs(float64(fmtDirty.Bounds.X - fmtBefore.Bounds.X)),
		} {
			if delta > 0.5 {
				t.Fatalf("%s shifted by %.1f DIP when Save appeared", name, delta)
			}
		}

		// Double-clicking Save at the exact same point saves once and never opens Format or triggers Undo/Redo.
		pt := saveBtn.Bounds.Center()
		beforeText := state.Markdown.Markdown()
		tt.ClickAt(pt)
		tt.Frame()
		tt.ClickAt(pt)
		tt.Frame()
		if saves != 1 {
			t.Fatalf("saves = %d, want 1", saves)
		}
		if state.Markdown.FormattingOpen() {
			t.Fatal("second click on vanished Save button accidentally opened Format bar")
		}
		if state.Markdown.Markdown() != beforeText {
			t.Fatalf("second click mutated content: got %q, want %q", state.Markdown.Markdown(), beforeText)
		}

		// Positive controls: Undo, Redo, and Format still work on first click.
		clickNamed(t, tt, "Format")
		if !state.Markdown.FormattingOpen() {
			t.Fatal("Format button did not open formatting bar on first click")
		}
		clickNamed(t, tt, "Undo")
		if state.Markdown.Markdown() == beforeText {
			t.Fatal("Undo button did not undo edit on first click")
		}
		clickNamed(t, tt, "Redo")
		if state.Markdown.Markdown() != beforeText {
			t.Fatal("Redo button did not redo edit on first click")
		}
	})

	t.Run("code", func(t *testing.T) {
		var state filepanel.State
		defer state.Reset()
		doc := &filepanel.Document{Path: "src/main.go", Revision: "r1", Content: "package main\n"}
		data := filepanel.Data{Tree: sampleFilesTree(), Document: doc}
		saves := 0
		opts := filepanel.Options{
			Width: 760,
			OnSave: func(req filepanel.SaveRequest, complete func(string, error)) {
				saves++
				doc.Content = req.Content
				doc.Revision = fmt.Sprintf("r%d", saves+1)
				complete(doc.Revision, nil)
				state.Refresh()
			},
		}
		tt := newFilesTester(t, &state, &data, &opts, theme.AppearanceDark, 760, 560, "en")

		undoBefore, okU := tt.AccessByRole(ui.RoleButton, "Undo")
		redoBefore, okR := tt.AccessByRole(ui.RoleButton, "Redo")
		if !okU || !okR {
			t.Fatalf("missing code Undo/Redo before edit: undo=%v redo=%v", okU, okR)
		}

		clickEditorBody(t, tt, "src/main.go")
		tt.Type("// 1\n")
		tt.Frame()

		saveBtn, okS := tt.AccessByRole(ui.RoleButton, "Save")
		undoDirty, _ := tt.AccessByRole(ui.RoleButton, "Undo")
		redoDirty, _ := tt.AccessByRole(ui.RoleButton, "Redo")
		if !okS {
			t.Fatal("missing code Save button after edit")
		}
		if saveBtn.Bounds.X+saveBtn.Bounds.W > undoDirty.Bounds.X+0.5 {
			t.Fatalf("code Save (%+v) should sit left of Undo (%+v)", saveBtn.Bounds, undoDirty.Bounds)
		}
		if math.Abs(float64(undoDirty.Bounds.X-undoBefore.Bounds.X)) > 0.5 || math.Abs(float64(redoDirty.Bounds.X-redoBefore.Bounds.X)) > 0.5 {
			t.Fatalf("code Undo/Redo shifted when Save appeared: undo %.1f->%.1f redo %.1f->%.1f",
				undoBefore.Bounds.X, undoDirty.Bounds.X, redoBefore.Bounds.X, redoDirty.Bounds.X)
		}

		pt := saveBtn.Bounds.Center()
		savedText := state.Code.Buffer.String()
		tt.ClickAt(pt)
		tt.Frame()
		tt.ClickAt(pt)
		tt.Frame()
		if saves != 1 || state.Code.Buffer.String() != savedText {
			t.Fatalf("double-click code Save shifted another button under cursor: saves=%d text=%q", saves, state.Code.Buffer.String())
		}
	})
}

func TestFileViewSaveButtonDoesNotShiftEditControls(t *testing.T) {
	for _, path := range []string{"README.md", "src/main.go"} {
		t.Run(path, func(t *testing.T) {
			var state filepanel.ViewState
			defer state.Reset()
			docSig := ui.NewSignal(&filepanel.Document{Path: path, Revision: "r1", Content: "base\n"})
			saves := 0
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
			tt := panelTester(t, func() {
				ui.Current().SetTheme(app.Theme)
				filepanel.View(&state, docSig, filepanel.ViewOptions{
					OnSave: func(req filepanel.SaveRequest, complete func(string, error)) {
						saves++
						complete(fmt.Sprintf("r%d", saves+1), nil)
					},
				}).Key("file-view")
			}, 760, 520)
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			undoBefore, okU := tt.AccessByRole(ui.RoleButton, "Undo")
			redoBefore, okR := tt.AccessByRole(ui.RoleButton, "Redo")
			if !okU || !okR {
				t.Fatalf("missing View Undo/Redo: undo=%v redo=%v", okU, okR)
			}

			clickEditorBody(t, tt, path)
			tt.Type("x")
			tt.Frame()

			saveBtn, okS := tt.AccessByRole(ui.RoleButton, "Save")
			undoDirty, _ := tt.AccessByRole(ui.RoleButton, "Undo")
			redoDirty, _ := tt.AccessByRole(ui.RoleButton, "Redo")
			if !okS {
				t.Fatal("missing View Save button after edit")
			}
			if saveBtn.Bounds.X+saveBtn.Bounds.W > undoDirty.Bounds.X+0.5 {
				t.Fatalf("View Save (%+v) should sit left of Undo (%+v)", saveBtn.Bounds, undoDirty.Bounds)
			}
			if math.Abs(float64(undoDirty.Bounds.X-undoBefore.Bounds.X)) > 0.5 || math.Abs(float64(redoDirty.Bounds.X-redoBefore.Bounds.X)) > 0.5 {
				t.Fatalf("View Undo/Redo shifted: undo %.1f->%.1f redo %.1f->%.1f",
					undoBefore.Bounds.X, undoDirty.Bounds.X, redoBefore.Bounds.X, redoDirty.Bounds.X)
			}

			pt := saveBtn.Bounds.Center()
			tt.ClickAt(pt)
			tt.Frame()
			tt.ClickAt(pt)
			tt.Frame()
			if saves != 1 || (path == "README.md" && state.Markdown.FormattingOpen()) {
				t.Fatalf("double-click View Save triggered unintended control: saves=%d format=%v", saves, state.Markdown.FormattingOpen())
			}
		})
	}
}
