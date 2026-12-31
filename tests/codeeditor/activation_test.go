package codeeditor_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
)

func TestPanelLeavesHostShortcuts(t *testing.T) {
	for _, tc := range []struct {
		field string
		close string
		mods  ui.Modifiers
		key   ui.Key
	}{
		{"Find text", "Close find", ui.Cmd, ui.KeyF},
		{"Go to line", "Close go to line", ui.Ctrl, ui.KeyG},
	} {
		t.Run(tc.field, func(t *testing.T) {
			host := []editor.Binding{{Key: ui.KeyF9, Command: editor.SelectAll}}
			st := editor.State{Buffer: editor.NewBuffer("original"), Bindings: host}
			st.Buffer.Set("first\nsecond")
			var input ui.Element
			var calls [2]int
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill)).
					OnShortcut(0, ui.KeyF9, func() { calls[0]++ }).
					OnShortcut(ui.Cmd|ui.Shift, ui.KeyP, func() { calls[1]++ }).
					Children(func() { input = codeeditor.CodeEditor(&st, codeeditor.Options{}) })
			})
			tt.SetLocale("en")
			input.Focus()
			tt.Key(tc.mods, tc.key)
			if !tt.Focused(tc.field) {
				t.Fatal("missing field focus")
			}
			before := st.Selection()
			tt.Key(0, ui.KeyF9)
			tt.Key(ui.Cmd|ui.Shift, ui.KeyP)
			if calls != [2]int{1, 1} || !tt.Focused(tc.field) || st.Selection() != before {
				t.Errorf("host calls %v, selection %v, want %v", calls, st.Selection(), before)
			}
			// A button leaves editing keys to the editor's native key handler.
			if err := tt.Focus(tc.close); err != nil {
				t.Fatal(err)
			}
			st.Select(0, 5)
			st.Refresh()
			tt.SetClipboard("untouched")
			for _, key := range []ui.Key{ui.KeyX, ui.KeyZ} {
				tt.Key(ui.Cmd, key)
				if st.Buffer.String() != "first\nsecond" || st.SelectedText() != "first" || tt.Clipboard() != "untouched" {
					t.Fatalf("key %v reached the document", key)
				}
			}
			// The host can replace its shortcuts while the panel stays open.
			updated := []editor.Binding{{Key: ui.KeyF9, Command: editor.Cut}}
			st.Bindings = updated
			st.Refresh()
			tt.Key(0, ui.KeyF9)
			if calls[0] != 2 || st.SelectedText() != "first" || tt.Clipboard() != "untouched" {
				t.Fatal("updated document binding ran while the panel had focus")
			}
			tt.Key(0, ui.KeyEscape)
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Key(0, ui.KeyF9)
			if !input.Focused() || st.Buffer.String() != "" || tt.Clipboard() != "first\nsecond" || &st.Bindings[0] != &updated[0] {
				t.Fatal("document binding not restored")
			}
		})
	}
}

func TestToolActivationFollowsPress(t *testing.T) {
	for _, label := range []string{"Save edited text", "Copy edited text", "Undo edit"} {
		for _, method := range []string{"space", "repeat", "pointer"} {
			t.Run(label+"/"+method, func(t *testing.T) {
				space := method != "pointer"
				st := editor.State{Buffer: editor.NewBuffer("initial")}
				st.Buffer.Set("draft")
				next := editor.NewBuffer("next")
				next.Set("second")
				rev := ui.NewSignal(uint64(0))
				saves := 0
				tt := testkit.New(t, func() {
					codeeditor.CodeEditor(&st, codeeditor.Options{Controls: true, Copy: true, Revision: rev.Get, OnSave: func() { saves++ }})
				})
				tt.SetLocale("en")
				tt.SetClipboard("untouched")
				pt := toolPoint(t, tt, label)
				if err := tt.Focus(label); err != nil {
					t.Fatal(err)
				}
				if space {
					tt.KeyPress(0, ui.KeySpace)
				} else {
					tt.Press(pt, 0)
				}
				st.Buffer = next
				rev.Set(1)
				if space {
					if method == "repeat" {
						tt.KeyRepeat(0, ui.KeySpace)
					}
					tt.KeyRelease(0, ui.KeySpace)
				} else {
					tt.Key(0, ui.KeyF9)
					tt.Release(pt)
				}
				if saves != 0 || tt.Clipboard() != "untouched" || next.String() != "second" {
					t.Fatalf("stale activation saved %d, copied %q, text %q", saves, tt.Clipboard(), next.String())
				}
				if space {
					tt.Key(0, ui.KeySpace)
				} else {
					tt.ClickAt(pt)
				}
				switch label {
				case "Save edited text":
					if saves != 1 {
						t.Fatalf("fresh save count %d", saves)
					}
				case "Copy edited text":
					if tt.Clipboard() != "second" {
						t.Fatal("fresh copy failed")
					}
				case "Undo edit":
					if next.String() != "next" {
						t.Fatal("fresh undo failed")
					}
				}
			})
		}
	}
}

func TestReleaseInsideHiddenAncestor(t *testing.T) {
	for _, label := range []string{"Save edited text", "Copy edited text", "Replace all", "Close go to line"} {
		t.Run(label, func(t *testing.T) {
			t.Run("focused", func(t *testing.T) { hiddenRelease(t, label, true, true, false) })
			t.Run("focused before frame", func(t *testing.T) { hiddenRelease(t, label, true, false, false) })
			t.Run("outside", func(t *testing.T) { hiddenRelease(t, label, false, true, false) })
		})
	}
}

func TestHiddenToolReleaseBeforeFrameWithoutFocus(t *testing.T) {
	for _, label := range []string{"Save edited text", "Copy edited text", "Replace all", "Close go to line"} {
		t.Run(label, func(t *testing.T) { hiddenRelease(t, label, false, false, false) })
	}
}

// A host may publish its route state through both visibility and disabled bindings.
func TestHiddenPanelDisabledBeforeFrameWithoutFocus(t *testing.T) {
	for _, label := range []string{"Replace all", "Close go to line"} {
		t.Run(label, func(t *testing.T) { hiddenRelease(t, label, false, false, true) })
	}
}

func hiddenRelease(t *testing.T, label string, focus, frame, disable bool) {
	t.Helper()
	hidden := ui.NewSignal(false)
	st := editor.State{Buffer: editor.NewBuffer("initial")}
	st.Buffer.Set("cat cat")
	var input, outside ui.Element
	saves := 0
	opts := codeeditor.Options{Controls: true, Copy: true, OnSave: func() { saves++ }}
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			outside = ui.Button("Outside")
			ui.Column().Style(s.Width(s.Fill)).Hidden(hidden).Children(func() {
				input = codeeditor.CodeEditor(&st, opts)
				if disable {
					input.Disabled(hidden)
				}
			})
		})
	}, testkit.WithSize(720, 580))
	tt.SetLocale("en")
	input.Focus()
	switch label {
	case "Replace all":
		tt.ClickAt(toolPoint(t, tt, "Find and replace"))
		tt.Type("cat")
		tt.Key(0, ui.KeyTab)
		tt.Type("dog")
	case "Close go to line":
		tt.Key(ui.Ctrl, ui.KeyG)
	}
	if !focus {
		outside.Focus()
	}
	tt.Frame()
	tt.SetClipboard("untouched")
	pt := toolPoint(t, tt, label)
	tt.Press(pt, 0)
	if (input.FocusWithin() || tt.Focused("Replacement text")) != focus {
		t.Fatal("unexpected press focus")
	}
	hidden.Set(true)
	if frame {
		tt.Frame()
	}
	tt.Release(pt)
	hidden.Set(false)
	tt.Frame()
	if input.FocusWithin() || tt.Focused("Replacement text") || !focus && !outside.Focused() {
		t.Fatal("showing the editor moved focus")
	}
	_, open := tt.AccessByRole(ui.RoleDialog, "Go to line")
	if saves != 0 || tt.Clipboard() != "untouched" || st.Buffer.String() != "cat cat" || label == "Close go to line" && !open {
		t.Fatalf("hidden release saved %d, copied %q, text %q, line open %t", saves, tt.Clipboard(), st.Buffer.String(), open)
	}
	tt.ClickAt(toolPoint(t, tt, label))
	switch label {
	case "Save edited text":
		if saves != 1 {
			t.Fatalf("fresh save count %d", saves)
		}
	case "Copy edited text":
		if tt.Clipboard() != "cat cat" {
			t.Fatal("fresh copy failed")
		}
	case "Replace all":
		if st.Buffer.String() != "dog dog" {
			t.Fatal("fresh replacement failed")
		}
	case "Close go to line":
		if _, ok := tt.AccessByRole(ui.RoleDialog, "Go to line"); ok {
			t.Fatal("fresh close failed")
		}
	}
}

func TestPanelPressFollowsHostRevision(t *testing.T) {
	for _, method := range []string{"pointer", "space", "space repeat"} {
		t.Run(method, func(t *testing.T) {
			first := editor.NewBuffer("cat cat")
			st := editor.State{Buffer: first}
			revision := ui.NewSignal(uint64(0))
			var c *ui.Context
			tt := testkit.New(t, func() {
				c = ui.Current()
				codeeditor.CodeEditor(&st, codeeditor.Options{Controls: true, Revision: revision.Get})
			})
			tt.SetLocale("en")
			tt.ClickAt(toolPoint(t, tt, "Find and replace"))
			tt.Type("cat")
			tt.Key(0, ui.KeyTab)
			tt.Type("dog")
			wrap := toolPoint(t, tt, "Soft wrap")
			tt.Press(wrap, 0)
			revision.Set(1)
			tt.Release(wrap)
			if st.SoftWrap || !tt.Focused("Replacement text") {
				t.Fatal("host update activated a stale tool or lost field focus")
			}
			pt := toolPoint(t, tt, "Replace all")
			if method != "pointer" {
				if err := tt.Focus("Replace all"); err != nil {
					t.Fatal(err)
				}
				tt.KeyPress(0, ui.KeySpace)
			} else {
				tt.Press(pt, 0)
			}
			c.Post(func() {
				st.Buffer = editor.NewBuffer("another")
				revision.Set(2)
				st.Buffer = first
				revision.Set(3)
			})
			tt.Frame()
			if method == "space repeat" {
				tt.KeyRepeat(0, ui.KeySpace)
			}
			if method != "pointer" {
				tt.KeyRelease(0, ui.KeySpace)
			} else {
				tt.Release(pt)
			}
			if revision.Peek() != 3 || first.String() != "cat cat" {
				t.Fatal("panel press crossed host revisions")
			}
			tt.ClickAt(toolPoint(t, tt, "Replace all"))
			if first.String() != "dog dog" {
				t.Fatal("fresh panel action failed")
			}
		})
	}
}

func TestLineButtonReleaseDuringHostUpdate(t *testing.T) {
	for _, method := range []string{"pointer", "space"} {
		t.Run(method, func(t *testing.T) {
			st := editor.State{Buffer: editor.NewBuffer("one")}
			st.Buffer.Set("one\ntwo")
			rev := ui.NewSignal(uint64(0))
			var c *ui.Context
			tt := testkit.New(t, func() {
				c = ui.Current()
				codeeditor.CodeEditor(&st, codeeditor.Options{Controls: true, Revision: rev.Get})
			})
			tt.SetLocale("en")
			tt.ClickAt(toolPoint(t, tt, "Go to line"))
			closeAt := toolPoint(t, tt, "Close go to line")
			if method == "space" {
				if err := tt.Focus("Close go to line"); err != nil {
					t.Fatal(err)
				}
				tt.KeyPress(0, ui.KeySpace)
			} else {
				tt.Press(closeAt, 0)
			}
			c.Post(func() {
				st.Buffer.MarkSaved()
				rev.Set(1)
				if method == "space" {
					tt.KeyRelease(0, ui.KeySpace)
				} else {
					tt.Release(closeAt)
				}
			})
			tt.Frame()
			if _, open := tt.AccessByRole(ui.RoleDialog, "Go to line"); !open || rev.Peek() != 1 {
				t.Fatal("stale press closed the line panel")
			}
			if method == "space" {
				tt.Key(0, ui.KeySpace)
			} else {
				tt.ClickAt(closeAt)
			}
			if _, open := tt.AccessByRole(ui.RoleDialog, "Go to line"); open {
				t.Fatal("fresh press failed to close the line panel")
			}
		})
	}
}

func TestPanelFieldSurvivesOutsideRelease(t *testing.T) {
	for _, panel := range []struct{ open, field, button string }{
		{"Find and replace", "Replacement text", "Replace all"},
		{"Go to line", "Go to line", "Close go to line"},
	} {
		for _, target := range []string{panel.field, panel.button} {
			for _, end := range []string{"release", "cancel"} {
				t.Run(target+"/"+end, func(t *testing.T) {
					const source = "cat\ncat"
					st := editor.State{Buffer: editor.NewBuffer(source)}
					rev := ui.NewSignal(uint64(0))
					tt := testkit.New(t, func() {
						ui.Column().Style(s.Size(s.Fill)).Children(func() {
							ui.Button("Outside")
							codeeditor.CodeEditor(&st, codeeditor.Options{Controls: true, Revision: rev.Get})
						})
					}, testkit.WithSize(720, 580))
					tt.SetLocale("en")
					tt.ClickAt(toolPoint(t, tt, panel.open))
					if panel.field == "Replacement text" {
						tt.Type("cat")
						tt.Key(0, ui.KeyTab)
					}
					field, ok := tt.AccessByRole(ui.RoleTextField, panel.field)
					if !ok || !field.Focused {
						t.Fatal("missing focused field")
					}
					start := field.Bounds.Center()
					if target == panel.button {
						start = toolPoint(t, tt, panel.button)
					}
					outside := toolPoint(t, tt, "Outside")
					tt.Press(start, 0)
					tt.MoveTo(outside)
					if end == "cancel" {
						tt.CancelPress()
					} else {
						tt.Release(outside)
					}
					if !tt.Focused(panel.field) || st.Buffer.String() != source {
						t.Fatal("abandoned press activated the panel button or moved focus")
					}
					checkFieldRevision(t, tt, panel.field, rev)
					if st.Buffer.String() != source {
						t.Fatalf("field edits reached the document: %q", st.Buffer.String())
					}
					tt.Type("2")
					tt.ClickAt(toolPoint(t, tt, panel.button))
					if panel.button == "Replace all" {
						if st.Buffer.String() != "2\n2" {
							t.Fatal("fresh replacement failed")
						}
					} else if _, open := tt.AccessByRole(ui.RoleDialog, "Go to line"); open {
						t.Fatal("fresh close failed")
					}
				})
			}
		}
	}
}

func checkFieldRevision(t *testing.T, tt *testkit.Harness, field string, rev *ui.Signal[uint64]) {
	t.Helper()
	tt.Type("2")
	tt.Compose("ni", 2)
	client := tt.TextInputState().Client
	if client == nil {
		t.Fatal("no input client")
	}
	mark, active := client.MarkedRange()
	if !active {
		t.Fatal("composition did not start")
	}
	rev.Set(1)
	tt.Frame()
	current := tt.TextInputState().Client
	if current != client || !tt.Focused(field) {
		t.Errorf("same input client = %t, focused = %t", current == client, tt.Focused(field))
	}
	if current == nil {
		t.Fatal("host revision removed the active text input")
	}
	if got, ok := current.MarkedRange(); !ok || got != mark {
		t.Errorf("composition after revision = %v, %t, want %v", got, ok, mark)
	}
	tt.Type("你")
	if got := tt.TextInputState().Text; got != "2你" {
		t.Fatalf("composition committed %q", got)
	}
	for _, want := range []string{"2", ""} {
		if !tt.Command("undo") || tt.TextInputState().Text != want {
			t.Fatalf("native field undo produced %q, want %q", tt.TextInputState().Text, want)
		}
	}
}

func TestPanelButtonKeyboardActivation(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer("cat CAT")}
	tt := testkit.New(t, func() { codeeditor.CodeEditor(&st, codeeditor.Options{Controls: true}) })
	tt.SetLocale("en")
	tt.UseScreenReader()
	for _, key := range []ui.Key{ui.KeySpace, ui.KeyEnter} {
		tt.ClickAt(toolPoint(t, tt, "Find in code"))
		tt.Type("cat")
		if err := tt.Focus("Match case"); err != nil {
			t.Fatal(err)
		}
		before, ok := tt.AccessByRole(ui.RoleToggleButton, "Match case")
		if !ok || !before.Focused || !before.Focusable || before.Disabled {
			t.Fatalf("toggle unavailable: %+v", before)
		}
		tt.Key(0, key)
		if after, ok := tt.AccessByRole(ui.RoleToggleButton, "Match case"); !ok || after.Checked == before.Checked || !after.Focused {
			t.Fatalf("toggle did not change: %+v", after)
		}
		if err := tt.Focus("Close find"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, key)
		if tt.HasText("Find text") || !st.Focused() || st.Buffer.String() != "cat CAT" {
			t.Fatalf("panel activation leaked to text or failed for %v", key)
		}
	}
}
