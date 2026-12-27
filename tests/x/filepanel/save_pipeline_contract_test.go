package filepanel_test

import (
	"context"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestSavePipelineContractsFilesPanel(t *testing.T) {
	for _, mode := range []string{"code", "markdown-source", "markdown-rich"} {
		t.Run(mode, func(t *testing.T) {
			path := "src/app.go"
			initial := "base"
			var state filepanel.State
			t.Cleanup(state.Reset)
			if mode != "code" {
				path = "docs/spec.md"
			}
			if mode == "markdown-source" {
				state.Markdown.SetMode(markdowneditor.ModeSource)
			}

			var saves []string
			var readOnly = ui.NewSignal(false)
			failNext := false
			data := filepanel.Data{
				RootPath: "/repo",
				Document: &filepanel.Document{Path: path, Revision: "1", Content: initial},
			}
			rev := 1
			prefs := &filepanel.Prefs{TreeClosed: true}
			opts := filepanel.Options{
				Width:    760,
				Prefs:    prefs,
				ReadOnly: readOnly.Get,
				OnSave: func(req filepanel.SaveRequest, complete func(string, error)) {
					p, content := req.Path, req.Content
					if p != path {
						t.Fatalf("unexpected save path %q", p)
					}
					saves = append(saves, content)
					if failNext {
						complete("", context.Canceled)
						return
					}
					rev++
					data.Document = &filepanel.Document{
						Path:     p,
						Revision: strconv.Itoa(rev),
						Content:  content,
					}
					complete(data.Document.Revision, nil)
					state.Refresh()
				},
			}
			tt := newFilesTester(t, &state, &data, &opts, theme.AppearanceLight, 760, 600, "en")
			clickEditorBody(t, tt, path)

			// 1. Dirty flag + undo back to clean + redo back to dirty.
			if state.HasUnsavedChanges(path) {
				t.Fatal("initial document reported unsaved changes")
			}
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type("edited")
			tt.Frame()
			if !state.HasUnsavedChanges(path) {
				t.Fatal("edit did not mark document dirty")
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, "Save"); !ok {
				t.Fatal("dirty document missing Save button")
			}
			if _, ok := tt.Find("Unsaved changes"); !ok {
				t.Fatal("dirty document missing unsaved dot")
			}
			tt.Key(ui.Cmd, ui.KeyZ)
			tt.Frame()
			if state.HasUnsavedChanges(path) {
				t.Fatal("undo back to baseline left document dirty")
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, "Save"); ok {
				t.Fatal("clean document after undo still showed Save button")
			}
			tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
			tt.Frame()
			if !state.HasUnsavedChanges(path) {
				t.Fatal("redo did not restore dirty flag")
			}

			// 2. Save failure (host does not confirm): stays dirty, retry succeeds via shortcut.
			failNext = true
			tt.Key(ui.Cmd, ui.KeyS)
			tt.Frame()
			if len(saves) != 1 || saves[0] != "edited" {
				t.Fatalf("save attempt = %q, want [edited]", saves)
			}
			if !state.HasUnsavedChanges(path) {
				t.Fatal("unacknowledged save cleared dirty flag")
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, "Save"); !ok {
				t.Fatal("unacknowledged save hid Save button")
			}

			// Retry succeeds and clears dirty flag while keeping undo history.
			failNext = false
			tt.Key(ui.Cmd, ui.KeyS)
			tt.Frame()
			if len(saves) != 2 || saves[1] != "edited" || state.HasUnsavedChanges(path) {
				t.Fatalf("retry save failed: saves=%q dirty=%v", saves, state.HasUnsavedChanges(path))
			}

			// 3. Undo after confirmed save makes document dirty again.
			tt.Key(ui.Cmd, ui.KeyZ)
			tt.Frame()
			if !state.HasUnsavedChanges(path) {
				t.Fatal("undo after save did not mark document dirty")
			}

			// 4. ReadOnly blocks Cmd+S shortcut and hides Save button.
			readOnly.Set(true)
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleButton, "Save"); ok {
				t.Fatal("read-only mode showed Save button")
			}
			tt.Key(ui.Cmd, ui.KeyS)
			tt.Frame()
			if len(saves) != 2 {
				t.Fatalf("read-only Cmd+S fired OnSave: %q", saves)
			}
			readOnly.Set(false)
			tt.Frame()

			// 5. Conflict: external revision with unrelated content drops pending queue and reloads.
			failNext = true
			tt.Key(ui.Cmd, ui.KeyS)
			tt.Frame()
			if len(saves) != 3 || saves[2] != initial {
				t.Fatalf("conflict pre-save attempt = %q (len=%d), want 3 saves ending with %q", saves, len(saves), initial)
			}
			data.Document = &filepanel.Document{Path: path, Revision: "conflict-rev", Content: "remote-version"}
			state.Refresh()
			tt.Frame()
			if state.HasUnsavedChanges(path) {
				t.Fatal("external conflict revision left stale dirty flag")
			}
			got := ""
			if mode == "code" {
				got = state.Code.Buffer.String()
			} else {
				got = state.Markdown.Markdown()
			}
			if got != "remote-version" {
				t.Fatalf("conflict reload text = %q, want %q", got, "remote-version")
			}
		})
	}
}

func TestSavePipelineContractsFileView(t *testing.T) {
	for _, mode := range []string{"code", "markdown-source", "markdown-rich"} {
		t.Run(mode, func(t *testing.T) {
			path := "src/app.go"
			initial := "base"
			var state filepanel.ViewState
			t.Cleanup(state.Reset)
			if mode != "code" {
				path = "docs/spec.md"
			}
			if mode == "markdown-source" {
				state.Markdown.SetMode(markdowneditor.ModeSource)
			}

			var saves []string
			readOnly := ui.NewSignal(false)
			rootSig := ui.NewSignal("/ws-a")
			var onSaveHook func(p, content string)
			docSig := ui.NewSignal(&filepanel.Document{Path: path, Revision: "1", Content: initial})
			prefs := &filepanel.Prefs{}
			tt := panelTester(t, func() {
				filepanel.View(&state, docSig, filepanel.ViewOptions{
					RetainOnUnmount: true,
					RootPath:        rootSig.Get,
					Prefs:           prefs,
					ReadOnly:        readOnly.Get,
					OnSave: func(req filepanel.SaveRequest, complete func(string, error)) {
						p, content := req.Path, req.Content
						if p != path {
							t.Fatalf("unexpected save path %q", p)
						}
						saves = append(saves, content)
						if onSaveHook != nil {
							onSaveHook(p, content)
						}
						if docSig.Peek().Error != "" {
							complete("", context.Canceled)
						} else {
							complete("", nil)
						}
					},
				})
			}, 760, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()
			clickEditorBody(t, tt, path)

			// 1. Edit -> dirty flag + Save button + undo back to clean + redo back to dirty.
			if state.HasUnsavedChanges() {
				t.Fatal("initial View reported unsaved changes")
			}
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type("edited")
			tt.Frame()
			if !state.HasUnsavedChanges() {
				t.Fatal("edit did not mark View dirty")
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, "Save"); !ok {
				t.Fatal("dirty View missing Save button")
			}
			if _, ok := tt.Find("Unsaved changes"); !ok {
				t.Fatal("dirty View missing unsaved dot")
			}
			tt.Key(ui.Cmd, ui.KeyZ)
			tt.Frame()
			if state.HasUnsavedChanges() {
				t.Fatal("undo back to baseline left View dirty")
			}
			tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
			tt.Frame()
			if !state.HasUnsavedChanges() {
				t.Fatal("redo did not restore dirty flag")
			}

			// 2. Conflict: external revision while dirty preserves local draft.
			docSig.Set(&filepanel.Document{Path: path, Revision: "2", Content: "remote-conflict"})
			tt.Frame()
			if !state.HasUnsavedChanges() || fileViewText(&state, path) != "edited" {
				t.Fatalf("external revision overwrote dirty View draft: dirty=%v text=%q", state.HasUnsavedChanges(), fileViewText(&state, path))
			}

			// 3. ReadOnly blocks Cmd+S and hides or disables Save button.
			readOnly.Set(true)
			tt.Frame()
			if saveBtn, ok := tt.AccessByRole(ui.RoleButton, "Save"); ok && !saveBtn.Disabled {
				t.Fatal("read-only View showed enabled Save button")
			}
			tt.Key(ui.Cmd, ui.KeyS)
			tt.Frame()
			if len(saves) != 0 {
				t.Fatalf("read-only View Cmd+S fired OnSave: %q", saves)
			}
			readOnly.Set(false)
			tt.Frame()

			// 4. Save via Cmd+S clears dirty immediately, undo makes dirty again.
			tt.Key(ui.Cmd, ui.KeyS)
			tt.Frame()
			if !slices.Equal(saves, []string{"edited"}) || state.HasUnsavedChanges() {
				t.Fatalf("Cmd+S save: saves=%q dirty=%v", saves, state.HasUnsavedChanges())
			}
			tt.Key(ui.Cmd, ui.KeyZ)
			tt.Frame()
			if !state.HasUnsavedChanges() {
				t.Fatal("undo after save did not mark View dirty")
			}

			// 5. Auto-save waits for the full 780 ms debounce before firing, then clean external revision reloads.
			prefs.AutoSave = true
			state.Refresh()
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleButton, "Save"); ok {
				t.Fatal("auto-save mode should hide manual Save button")
			}
			if len(saves) != 1 || !state.HasUnsavedChanges() {
				t.Fatalf("auto-save fired immediately on enable: saves=%q dirty=%v", saves, state.HasUnsavedChanges())
			}
			tt.Advance(700 * time.Millisecond)
			tt.Frame()
			if len(saves) != 1 || !state.HasUnsavedChanges() {
				t.Fatalf("auto-save fired before 780ms debounce expired: saves=%q dirty=%v", saves, state.HasUnsavedChanges())
			}
			tt.Advance(100 * time.Millisecond)
			tt.Frame()
			if len(saves) != 2 || state.HasUnsavedChanges() {
				t.Fatalf("auto-save after 780ms debounce: saves=%q dirty=%v", saves, state.HasUnsavedChanges())
			}
			docSig.Set(&filepanel.Document{Path: path, Revision: "3", Content: "fresh-clean"})
			tt.Frame()
			if fileViewText(&state, path) != "fresh-clean" || state.HasUnsavedChanges() {
				t.Fatalf("clean View missed new revision: text=%q dirty=%v", fileViewText(&state, path), state.HasUnsavedChanges())
			}

			// 6. Concurrent edit inside OnSave preserves dirty flag (does not falsely MarkSaved).
			prefs.AutoSave = false
			state.Refresh()
			tt.Frame()
			clickEditorBody(t, tt, path)
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type("first-draft")
			tt.Frame()
			onSaveHook = func(_, _ string) {
				if mode == "code" {
					n := state.Code.Buffer.Len()
					state.Code.Buffer.Edit(editor.Edit{Start: n, End: n, Text: "!"})
				} else {
					state.Markdown.RestoreDraft("fresh-clean", "first-draft!")
				}
			}
			tt.Key(ui.Cmd, ui.KeyS)
			tt.Frame()
			if len(saves) != 3 || saves[2] != "first-draft" {
				t.Fatalf("concurrent-edit save attempt = %q, want 3 saves ending with %q", saves, "first-draft")
			}
			if !state.HasUnsavedChanges() {
				t.Fatal("concurrent edit inside OnSave lost dirty flag")
			}
			if got := fileViewText(&state, path); got != "first-draft!" {
				t.Fatalf("concurrent edit text = %q, want %q", got, "first-draft!")
			}

			// 7. Root switch inside OnSave skips MarkSaved even when the destination root has
			// an identical draft string, preserving dirty state on both old and new roots.
			clickEditorBody(t, tt, path)
			oldBuf := state.Code.Buffer
			onSaveHook = func(p, content string) {
				rootSig.Set("/ws-b")
				docSig.Set(&filepanel.Document{
					Path:     p,
					Revision: "b1",
					Content:  "ws-b-base",
					Draft:    new(content),
				})
			}
			tt.Key(ui.Cmd, ui.KeyS)
			tt.Frame()
			if len(saves) != 4 || saves[3] != "first-draft!" {
				t.Fatalf("root-switch save attempt = %q, want 4 saves ending with %q", saves, "first-draft!")
			}
			if !state.HasUnsavedChanges() || fileViewText(&state, path) != "first-draft!" {
				t.Fatalf("root switch inside OnSave falsely cleared new root draft dirty flag: dirty=%v text=%q", state.HasUnsavedChanges(), fileViewText(&state, path))
			}
			if mode == "code" && !oldBuf.Modified() {
				t.Fatal("root switch inside OnSave falsely called MarkSaved on the previous root's buffer")
			}

			// 8. Save failure transitioning to error document renders error guardrail state.
			onSaveHook = func(p, _ string) {
				docSig.Set(&filepanel.Document{Path: p, Revision: "err", Error: "disk full"})
			}
			clickEditorBody(t, tt, path)
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type("failing")
			tt.Frame()
			tt.Key(ui.Cmd, ui.KeyS)
			tt.Frame()
			if len(saves) != 5 || saves[4] != "failing" || !tt.HasText("disk full") {
				t.Fatalf("save failure error state not rendered: saves=%q hasError=%v", saves, tt.HasText("disk full"))
			}
		})
	}
}
