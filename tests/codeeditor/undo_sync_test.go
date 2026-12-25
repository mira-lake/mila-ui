package codeeditor_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
)

const greetEditorSample = "package sample\n\n// Greet keeps the original Unicode text.\nfunc Greet(name string) string {\n\treturn name\n}\n"

func assertButtonDisabled(t *testing.T, tt *testkit.Harness, label string, want bool) {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok {
		t.Fatalf("missing button %q", label)
	}
	if a.Disabled != want {
		t.Fatalf("button %q disabled=%t, want %t", label, a.Disabled, want)
	}
}

func assertUndoSyncState(t *testing.T, tt *testkit.Harness, wantStatus, wantPos string, undoDis, redoDis bool) {
	t.Helper()
	if !tt.HasText(wantStatus) || (wantPos != "" && !tt.HasText(wantPos)) {
		t.Fatalf("stale editor state: want %q/%q in %v", wantStatus, wantPos, tt.Texts())
	}
	assertButtonDisabled(t, tt, "Undo edit", undoDis)
	assertButtonDisabled(t, tt, "Redo edit", redoDis)
}

func TestCodeEditorToolbarUndoRedoSyncWithoutBodyClick(t *testing.T) {
	buf := editor.NewBuffer(greetEditorSample)
	buf.SetLanguage(editor.LanguageNamed("go"))
	st := editor.State{Buffer: buf, KeepScrollbars: true, NoScrollPastEnd: true}
	var input ui.Element
	tt := testkit.New(t, func() {
		codeeditor.CodeEditor(&st, codeeditor.Options{
			Title: prop.Str("greet.go"), Label: prop.Str("greet.go"),
			Height: 320, Controls: true, Copy: true,
		}).Ref(&input)
	}, testkit.WithSize(720, 480))
	tt.SetLocale("en")
	tt.Frame()

	end := buf.Offset(editor.Pos{Line: 2, Col: len(buf.Line(2))})
	input.Focus()
	st.Select(end, end)
	st.Refresh()
	tt.Frame()
	assertUndoSyncState(t, tt, "Unmodified", "Ln 3 · Col 42", true, true)

	tt.Type("!")
	if buf.Line(2) != "// Greet keeps the original Unicode text.!" {
		t.Fatalf("line 3 after typing = %q", buf.Line(2))
	}
	assertUndoSyncState(t, tt, "Modified", "Ln 3 · Col 43", false, true)

	// Click toolbar Undo and move pointer away without clicking the editor body.
	if err := tt.Click("Undo edit"); err != nil {
		t.Fatal(err)
	}
	tt.MoveTo(ui.Point{X: 10, Y: 470})
	tt.Frame()
	if buf.Line(2) != "// Greet keeps the original Unicode text." || tt.HasText("Modified") {
		t.Fatalf("undo did not sync: line=%q texts=%v", buf.Line(2), tt.Texts())
	}
	assertUndoSyncState(t, tt, "Unmodified", "Ln 3 · Col 42", true, false)

	// Directly click toolbar Redo without touching the editor body.
	if err := tt.Click("Redo edit"); err != nil {
		t.Fatal(err)
	}
	tt.MoveTo(ui.Point{X: 10, Y: 470})
	tt.Frame()
	if buf.Line(2) != "// Greet keeps the original Unicode text.!" || tt.HasText("Unmodified") {
		t.Fatalf("redo did not sync: line=%q texts=%v", buf.Line(2), tt.Texts())
	}
	assertUndoSyncState(t, tt, "Modified", "Ln 3 · Col 43", false, true)
}

func TestCodeEditorUndoRedoHistoryKeyboardReadOnlyAndFocus(t *testing.T) {
	buf := editor.NewBuffer("alpha")
	st := editor.State{Buffer: buf}
	ro := ui.NewSignal(false)
	var input, outside ui.Element
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			outside = ui.Button("Outside")
			input = codeeditor.CodeEditor(&st, codeeditor.Options{
				Title: prop.Str("history.txt"), Controls: true, ReadOnly: ro.Get,
			})
		})
	}, testkit.WithSize(640, 480))
	tt.SetLocale("en")
	tt.Frame()

	input.Focus()
	tt.Key(0, ui.KeyEnd)
	tt.Type("1")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnd)
	tt.Type("2")
	assertUndoSyncState(t, tt, "Modified", "Ln 1 · Col 8", false, true)

	outside.Focus()
	tt.Frame()
	if err := tt.Click("Undo edit"); err != nil {
		t.Fatal(err)
	}
	if buf.String() != "alpha1" || !outside.Focused() || input.Focused() {
		t.Fatalf("toolbar undo stole focus or failed: text=%q outside=%t input=%t", buf.String(), outside.Focused(), input.Focused())
	}
	assertUndoSyncState(t, tt, "Modified", "Ln 1 · Col 7", false, false)

	if err := tt.Click("Undo edit"); err != nil {
		t.Fatal(err)
	}
	if buf.String() != "alpha" {
		t.Fatalf("second undo text = %q", buf.String())
	}
	assertUndoSyncState(t, tt, "Unmodified", "Ln 1 · Col 6", true, false)

	input.Focus()
	tt.Frame()
	tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	if buf.String() != "alpha1" {
		t.Fatalf("keyboard redo text = %q", buf.String())
	}
	assertUndoSyncState(t, tt, "Modified", "Ln 1 · Col 7", false, false)

	ro.Set(true)
	tt.Frame()
	assertUndoSyncState(t, tt, "Read-only", "", true, true)
	tt.Key(ui.Cmd, ui.KeyZ)
	if buf.String() != "alpha1" {
		t.Fatalf("read-only editor accepted undo: %q", buf.String())
	}
}

func TestCodeEditorToolbarUndoEndsIMECompositionAndSyncs(t *testing.T) {
	buf := editor.NewBuffer("hi")
	st := editor.State{Buffer: buf}
	var input ui.Element
	tt := testkit.New(t, func() {
		input = codeeditor.CodeEditor(&st, codeeditor.Options{Title: prop.Str("ime.txt"), Controls: true})
	}, testkit.WithSize(560, 420))
	tt.SetLocale("en")
	input.Focus()
	tt.Key(0, ui.KeyEnd)
	tt.Compose("ni", 2)
	if !st.Composing() || buf.String() != "hini" {
		t.Fatalf("IME precondition failed: composing=%t text=%q", st.Composing(), buf.String())
	}
	if err := tt.Click("Undo edit"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if st.Composing() || buf.String() != "hi" {
		t.Fatalf("IME toolbar undo failed: composing=%t text=%q", st.Composing(), buf.String())
	}
	assertUndoSyncState(t, tt, "Unmodified", "Ln 1 · Col 3", true, false)

	tt.Type("!")
	if buf.String() != "hi!" {
		t.Fatalf("post-IME typing = %q", buf.String())
	}
	assertUndoSyncState(t, tt, "Modified", "Ln 1 · Col 4", false, true)
}

func TestCodeEditorToolbarUndoSyncsSharedBufferSaveBaselineAndCallbackOnce(t *testing.T) {
	t.Run("shared-and-external-buffer", func(t *testing.T) {
		buf := editor.NewBuffer("one")
		left, right := editor.State{Buffer: buf}, editor.State{Buffer: buf}
		var leftInput ui.Element
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				leftInput = codeeditor.CodeEditor(&left, codeeditor.Options{Title: prop.Str("left"), Height: 90, Controls: true})
				codeeditor.CodeEditor(&right, codeeditor.Options{Title: prop.Str("right"), Height: 90, Controls: true})
			})
		}, testkit.WithSize(600, 460))
		tt.SetLocale("en")
		leftInput.Focus()
		tt.Key(0, ui.KeyEnd)
		tt.Type("!")
		if err := tt.Click("Undo edit"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if buf.String() != "one" || tt.HasText("Modified") || !tt.HasText("Unmodified") {
			t.Fatalf("shared buffer undo stale: text=%q texts=%v", buf.String(), tt.Texts())
		}
		buf.Edit(editor.Edit{Start: 3, End: 3, Text: "?"})
		tt.Frame()
		if !tt.HasText("Modified") {
			t.Fatalf("external edit missed Modified: %v", tt.Texts())
		}
		buf.Undo()
		tt.Frame()
		if tt.HasText("Modified") || !tt.HasText("Unmodified") {
			t.Fatalf("external undo missed Unmodified: %v", tt.Texts())
		}
	})

	t.Run("save-baseline-and-single-callback", func(t *testing.T) {
		doc := fileTestDocument("base")
		defer doc.Close()
		var req codeeditor.FileSave
		saves := 0
		var input ui.Element
		tt := testkit.New(t, func() {
			input = codeeditor.CodeEditor(&doc.Editor, codeeditor.Options{
				Title: prop.Str("main.go"), Controls: true,
				Revision: doc.Revision, Modified: doc.Dirty,
				ReadOnly: func() bool { return !doc.Editable() },
				SaveDisabled: func() bool {
					doc.Revision()
					return doc.Feedback == status.Saving || doc.Feedback == status.SaveUnknown
				},
				OnSave: func() {
					saves++
					var ok bool
					req, ok = doc.BeginSave()
					if !ok {
						t.Fatal("unexpected save trigger")
					}
				},
			})
		}, testkit.WithSize(600, 460))
		tt.SetLocale("en")
		input.Focus()
		tt.Key(0, ui.KeyEnd)
		tt.Type("!")
		if err := tt.Click("Undo edit"); err != nil {
			t.Fatal(err)
		}
		assertButtonDisabled(t, tt, "Save edited text", true)
		tt.Key(ui.Cmd, ui.KeyS)
		if saves != 0 {
			t.Fatalf("save fired on undone draft: %d", saves)
		}
		if err := tt.Click("Redo edit"); err != nil {
			t.Fatal(err)
		}
		assertButtonDisabled(t, tt, "Save edited text", false)
		if err := tt.Click("Save edited text"); err != nil {
			t.Fatal(err)
		}
		if saves != 1 || req.Text != "base!" || !doc.ApplySave(req, codeeditor.FileSaveReply{State: status.Confirmed, Version: "v2"}) {
			t.Fatalf("save/confirm failed: saves=%d text=%q", saves, req.Text)
		}
		tt.Frame()
		assertButtonDisabled(t, tt, "Save edited text", true)

		if err := tt.Click("Undo edit"); err != nil {
			t.Fatal(err)
		}
		if !tt.HasText("Modified") || !doc.Dirty() {
			t.Fatalf("undo past saved baseline not Modified: dirty=%t texts=%v", doc.Dirty(), tt.Texts())
		}
		assertButtonDisabled(t, tt, "Save edited text", false)

		if err := tt.Click("Redo edit"); err != nil {
			t.Fatal(err)
		}
		if !tt.HasText("Unmodified") || doc.Dirty() {
			t.Fatalf("redo to saved baseline not Unmodified: dirty=%t texts=%v", doc.Dirty(), tt.Texts())
		}
		assertButtonDisabled(t, tt, "Save edited text", true)
	})
}

func TestSharedBufferToolbarUndoUpdatesPeerStatusAndButtons(t *testing.T) {
	for _, tc := range []struct {
		name         string
		syncBeforeCB bool
	}{
		{"direct-toolbar", false},
		{"peer-synced-before-post", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			buf := editor.NewBuffer(greetEditorSample)
			buf.SetLanguage(editor.LanguageNamed("go"))
			st1 := editor.State{Buffer: buf, KeepScrollbars: true, NoScrollPastEnd: true}
			st2 := editor.State{Buffer: buf, KeepScrollbars: true, NoScrollPastEnd: true}
			showSecond := ui.NewSignal(true)
			var input1 ui.Element
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					codeeditor.CodeEditor(&st1, codeeditor.Options{
						Title: prop.Str("shared-1.go"), Label: prop.Str("shared-1.go"),
						Height: 180, Controls: true, Copy: true,
					}).Ref(&input1)
					ui.Show(showSecond, func() {
						codeeditor.CodeEditor(&st2, codeeditor.Options{
							Title: prop.Str("shared-2.go"), Label: prop.Str("shared-2.go"),
							Height: 180, Controls: true, Copy: true,
						})
					})
				})
			}, testkit.WithSize(760, 620))
			tt.SetLocale("en")
			tt.Frame()

			end := buf.Offset(editor.Pos{Line: 2, Col: len(buf.Line(2))})
			input1.Focus()
			st1.Select(end, end)
			st1.Refresh()
			tt.Frame()

			tt.Type(" edited")
			tt.Frame()
			if buf.Line(2) != "// Greet keeps the original Unicode text. edited" {
				t.Fatalf("shared buffer edit failed: %q", buf.Line(2))
			}

			buttonsByName := func(name string) []ui.AccessInfo {
				var out []ui.AccessInfo
				for _, node := range tt.AccessAll() {
					if node.Role == ui.RoleButton && node.Name == name {
						out = append(out, node)
					}
				}
				return out
			}

			undos := buttonsByName("Undo edit")
			if len(undos) != 2 || undos[0].Disabled || undos[1].Disabled {
				t.Fatalf("expected both Undo buttons enabled after typing: %+v", undos)
			}

			// Activate shared-2's Undo directly without blurring shared-1 or moving pointer over shared-1.
			if tc.syncBeforeCB {
				// Simulate platform text-input/IME querying the focused peer editor's
				// selection (calling ed.sync without notifyChanges) before deferred
				// buffer Post callbacks run.
				client := tt.TextInputState().Client
				if client == nil {
					t.Fatal("missing focused text input client for shared-1")
				}
				if !st2.Run(editor.Undo) {
					t.Fatal("shared-2 Undo failed")
				}
				st2.Refresh()
				client.Selection()
				tt.Frame()
			} else {
				tt.ClickAt(undos[1].Bounds.Center())
				tt.Frame()
			}

			if buf.Line(2) != "// Greet keeps the original Unicode text." {
				t.Fatalf("shared-2 undo did not revert buffer: %q", buf.Line(2))
			}
			if tt.HasText("Modified") {
				t.Fatalf("peer shared-1 remained Modified after shared-2 toolbar Undo: texts=%v", tt.Texts())
			}
			if !tt.HasText("Ln 3 · Col 42") || tt.HasText("Ln 3 · Col 49") {
				t.Fatalf("peer shared-1 caret position stayed stale after shared-2 toolbar Undo: texts=%v", tt.Texts())
			}
			undos = buttonsByName("Undo edit")
			redos := buttonsByName("Redo edit")
			if len(undos) != 2 || !undos[0].Disabled || !undos[1].Disabled {
				t.Fatalf("expected both Undo buttons disabled after shared-2 Undo: %+v", undos)
			}
			if len(redos) != 2 || redos[0].Disabled || redos[1].Disabled {
				t.Fatalf("expected both Redo buttons enabled after shared-2 Undo: %+v", redos)
			}

			// Activate shared-2's Redo directly and verify shared-1 syncs back.
			if tc.syncBeforeCB {
				client := tt.TextInputState().Client
				if client == nil {
					t.Fatal("missing focused text input client for shared-1")
				}
				if !st2.Run(editor.Redo) {
					t.Fatal("shared-2 Redo failed")
				}
				st2.Refresh()
				client.Selection()
				tt.Frame()
			} else {
				tt.ClickAt(redos[1].Bounds.Center())
				tt.Frame()
			}
			if tt.HasText("Unmodified") || !tt.HasText("Ln 3 · Col 49") {
				t.Fatalf("peer shared-1 did not sync after shared-2 toolbar Redo: texts=%v", tt.Texts())
			}
			undos = buttonsByName("Undo edit")
			if len(undos) != 2 || undos[0].Disabled || undos[1].Disabled {
				t.Fatalf("expected both Undo buttons enabled after shared-2 Redo: %+v", undos)
			}

			// Unmounting the second view leaves the first view cleanly synced and leak-free.
			showSecond.Set(false)
			tt.Frame()
			tt.ClickAt(undos[0].Bounds.Center())
			tt.Frame()
			if tt.HasText("Modified") || !tt.HasText("Unmodified") {
				t.Fatalf("remaining view failed to sync after peer unmount: texts=%v", tt.Texts())
			}
		})
	}
}
