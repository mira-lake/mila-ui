package codeeditor_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func toolPoint(t *testing.T, tt *testkit.Harness, label string) ui.Point {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok || a.Disabled || a.Bounds.W <= 0 {
		t.Fatalf("missing enabled tool %q: %+v", label, a)
	}
	return a.Bounds.Center()
}

func TestToolPressOwnership(t *testing.T) {
	for _, button := range []int{1, 2} {
		st := editor.State{Buffer: editor.NewBuffer("initial")}
		st.Buffer.Set("draft")
		saves := 0
		tt := testkit.New(t, func() {
			codeeditor.CodeEditor(&st, codeeditor.Options{Controls: true, Copy: true, OnSave: func() { saves++ }})
		})
		tt.SetLocale("en")
		tt.SetClipboard("untouched")
		a := toolPoint(t, tt, "Line numbers")
		for _, label := range []string{"Save edited text", "Copy edited text", "Undo edit", "Soft wrap", "Find in code", "Find and replace", "Go to line"} {
			b := toolPoint(t, tt, label)
			tt.PressButton(a, 0, 1)
			tt.PressButton(b, button, 1)
			tt.ReleaseButton(b, 0)
			tt.ReleaseButton(b, button)
			_, lineOpen := tt.AccessByRole(ui.RoleDialog, "Go to line")
			if saves != 0 || tt.Clipboard() != "untouched" || st.Buffer.String() != "draft" ||
				st.SoftWrap || st.LineNumbers != editor.LineNumbersOn || tt.HasText("Find text") || lineOpen {
				t.Fatalf("button %d stole a release on %s", button, label)
			}
		}
		tt.ClickAt(toolPoint(t, tt, "Save edited text"))
		if saves != 1 {
			t.Fatalf("fresh save count %d", saves)
		}
	}
}

func TestNativeDisableLayers(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer("initial")}
	st.Buffer.Set("draft")
	parent, chain := ui.NewSignal(false), ui.NewSignal(false)
	var el ui.Element
	saves := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Disabled(parent).Children(func() {
			el = codeeditor.CodeEditor(&st, codeeditor.Options{Title: prop.Str("document"), Controls: true, Copy: true, OnSave: func() { saves++ }}).Disabled(chain)
		})
	})
	tt.SetLocale("en")
	tt.SetClipboard("untouched")
	for _, disable := range []*ui.Signal[bool]{parent, chain} {
		el.Focus()
		tt.Frame()
		if !el.Focused() {
			t.Fatal("native input did not focus")
		}
		a := toolPoint(t, tt, "Save edited text")
		b := toolPoint(t, tt, "Copy edited text")
		tt.Press(a, 0)
		disable.Set(true)
		tt.Release(a)
		tt.ClickAt(b)
		el.Focus()
		tt.Type("!")
		tt.Compose("pending", 3)
		tt.Key(ui.Ctrl, ui.KeyS)
		tt.Command("undo")
		if saves != 0 || st.Buffer.String() != "draft" || tt.Clipboard() != "untouched" || el.Focused() {
			t.Fatalf("disabled layer leaked input, saves=%d text=%q clipboard=%q", saves, st.Buffer.String(), tt.Clipboard())
		}
		disable.Set(false)
		tt.Frame()
		tt.Frame()
	}
	el.Focus()
	tt.Key(ui.Ctrl, ui.KeyS)
	if saves != 1 {
		t.Fatal("enabling failed to restore the save route")
	}
}

func TestCodeEditorDisabledContract(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer("initial")}
	st.Buffer.Set("draft")
	rev := ui.NewSignal(uint64(0))
	saveBlocked := ui.NewSignal(false)
	saves := 0
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			return codeeditor.CodeEditor(&st, codeeditor.Options{
				Title:        prop.Str("contract"),
				Controls:     true,
				Copy:         true,
				Height:       90,
				Revision:     rev.Get,
				SaveDisabled: saveBlocked.Get,
				OnSave:       func() { saves++ },
			})
		},
		ChurnInternal: func(h *testkit.Harness) {
			rev.Set(rev.Peek() + 1)
			saveBlocked.Set(true)
			h.Frame()
			saveBlocked.Set(false)
		},
		Trigger: func(h *testkit.Harness) {
			for _, label := range []string{"Save edited text", "保存编辑内容"} {
				if btn, ok := h.AccessByRole(ui.RoleButton, label); ok && btn.Bounds.W > 0 && btn.Bounds.H > 0 {
					h.ClickAt(btn.Bounds.Center())
					return
				}
			}
		},
		Fires: func() int { return saves },
	})
}

func TestSourceSwapDuringPendingAction(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer("one"), LineNumbers: editor.LineNumbersRelative}
	st.Buffer.Set("first")
	rev := ui.NewSignal(uint64(0))
	next := editor.NewBuffer("two")
	next.Set("second")
	saves := 0
	var el ui.Element
	tt := testkit.New(t, func() {
		el = codeeditor.CodeEditor(&st, codeeditor.Options{Revision: rev.Get, Controls: true, OnSave: func() { saves++ }})
	})
	tt.SetLocale("en")
	el.Focus()
	pt := toolPoint(t, tt, "Save edited text")
	tt.Press(pt, 0)
	old := st.Buffer
	st.Buffer = next
	rev.Set(1)
	tt.Release(pt)
	if saves != 0 || !el.Focused() {
		t.Fatal("press crossed owner or input lost focus")
	}
	old.Set("late")
	tt.Command("selectAll")
	tt.Type("new")
	if st.Buffer.String() != "new" || old.String() != "late" {
		t.Fatal("new input continued editing previous buffer")
	}
	tt.Command("undo")
	if st.Buffer.String() != "second" {
		t.Fatal("native undo did not target replacement")
	}
	tt.Key(ui.Ctrl, ui.KeyS)
	if saves != 1 {
		t.Fatal("fresh shortcut did not save new owner")
	}
	st.Buffer.MarkSaved()
	rev.Set(2)
	tt.Frame()
	if a, ok := tt.AccessByRole(ui.RoleButton, "Save edited text"); !ok || !a.Disabled || !tt.HasText("Unmodified") {
		t.Fatal("new save baseline not published")
	}
}

func TestDocumentReceiptsUpdateRetainedEditor(t *testing.T) {
	d := fileTestDocument("original")
	defer d.Close()
	var req codeeditor.FileSave
	var el ui.Element
	tt := testkit.New(t, func() {
		el = codeeditor.CodeEditor(&d.Editor, codeeditor.Options{
			Revision: d.Revision, Modified: d.Dirty, ReadOnly: func() bool { return !d.Editable() },
			SaveDisabled: func() bool { d.Revision(); return d.Feedback == status.Saving || d.Feedback == status.SaveUnknown },
			OnSave: func() {
				var ok bool
				req, ok = d.BeginSave()
				if !ok {
					t.Fatal("unexpected save")
				}
			},
		})
	})
	tt.SetLocale("en")
	el.Focus()
	tt.Command("selectAll")
	tt.Type("typed")
	tt.Key(ui.Ctrl, ui.KeyS)
	if req.Text != "typed" {
		t.Fatalf("save payload %q", req.Text)
	}
	if !d.ApplySave(req, codeeditor.FileSaveReply{State: status.SaveUnknown}) {
		t.Fatal("unknown save rejected")
	}
	tt.Key(ui.Ctrl, ui.KeyS)
	if !d.ApplySave(req, codeeditor.FileSaveReply{State: status.Confirmed, Version: "v2"}) {
		t.Fatal("confirmation rejected")
	}
	tt.Frame()
	if !tt.HasText("Unmodified") || !el.Focused() || !d.Editor.Buffer.CanUndo() {
		t.Fatal("receipt lost native state or retained a stale status")
	}
	tt.Command("undo")
	if !d.Dirty() || !tt.HasText("Modified") {
		t.Fatal("undo to original did not diverge from confirmed baseline")
	}
	snapshot := d.Disk
	snapshot.Writable = false
	if !d.ApplyRead(d.BeginRead(), snapshot) {
		t.Fatal("policy change rejected")
	}
	tt.Type("!")
	if !tt.HasText("Read-only") || d.Editor.Buffer.String() != "original" {
		t.Fatalf("read-only change lost: %q %v", d.Editor.Buffer.String(), tt.Texts())
	}
}

func TestNativeCompletionAndInputRouting(t *testing.T) {
	st := editor.State{}
	var input ui.Element
	var last editor.CompletionRequest
	st.OnCompletion = func(q editor.CompletionRequest) {
		last = q
		if q.Explicit {
			st.ShowCompletions(q.Offset-len(q.Prefix), []editor.Completion{{Label: "Println"}})
		}
	}
	commands := 0
	st.OnInput = func(ev editor.InputEvent) bool {
		if ev.Kind == editor.InputCommand {
			commands++
		}
		return false
	}
	tt := testkit.New(t, func() {
		input = codeeditor.CodeEditor(&st, codeeditor.Options{Label: prop.Str("Source")})
	})
	input.Focus()
	tt.Compose("ni", 2)
	tt.Type("你 ")
	tt.Type("Pri")
	tt.Key(ui.Ctrl, ui.KeySpace)
	if !last.Explicit || last.Prefix != "Pri" || last.Version != st.Buffer.Version() || !tt.HasText("Println") {
		t.Fatalf("completion request %+v, texts %v", last, tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if st.Buffer.String() != "你 Println" || !input.Focused() {
		t.Fatalf("completion produced %q", st.Buffer.String())
	}
	tt.Command("selectAll")
	tt.Command("copy")
	if commands != 2 || tt.Clipboard() != st.Buffer.String() {
		t.Fatalf("commands=%d clipboard=%q", commands, tt.Clipboard())
	}
}

func TestLiveAppearanceAndStableInput(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer("alpha")}
	var el ui.Element
	height := ui.NewSignal(float32(180))
	tt := testkit.New(t, func() {
		el = codeeditor.CodeEditor(&st, codeeditor.Options{Controls: true}).Style(s.Height(height.Get))
	}, testkit.WithReduceMotion(true))
	el.Focus()
	tt.Key(ui.Ctrl, ui.KeyA)
	before := el
	for _, mode := range []theme.AppearanceMode{theme.AppearanceBlack, theme.AppearanceDark, theme.AppearanceLight} {
		tt.SetMode(mode)
		height.Set(height.Peek() + 10)
		tt.Frame()
		var resolver codeblock.AppearanceState
		_, want := resolver.ResolveFor(tt.Tokens().Peek(), codeblock.CodeStyleAuto, codeblock.CodeColorAuto, nil)
		if el != before || !before.Focused() || st.SelectedText() != "alpha" || st.Theme.Background != want.Background || el.Bounds().H != height.Peek() {
			t.Fatalf("theme %v lost focus, selection, viewport or inherited color", mode)
		}
	}
}

func TestPanelActionFollowsOriginalPress(t *testing.T) {
	for _, button := range []int{1, 2, 0, -1, -2} {
		st := editor.State{Buffer: editor.NewBuffer("cat cat")}
		revision := ui.NewSignal(uint64(0))
		parent, chain := ui.NewSignal(false), ui.NewSignal(false)
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill)).Disabled(parent).Children(func() {
				codeeditor.CodeEditor(&st, codeeditor.Options{Controls: true, Revision: revision.Get}).Disabled(chain)
			})
		})
		tt.SetLocale("en")
		if err := tt.Click("Find and replace"); err != nil {
			t.Fatal(err)
		}
		tt.Type("cat")
		tt.Key(0, ui.KeyTab)
		tt.Type("dog")
		b := toolPoint(t, tt, "Replace all")
		if button > 0 {
			a := toolPoint(t, tt, "Soft wrap")
			tt.PressButton(a, 0, 1)
			tt.PressButton(b, button, 1)
			tt.ReleaseButton(b, 0)
			tt.ReleaseButton(b, button)
		} else if button < 0 {
			tt.Press(b, 0)
			if button == -1 {
				parent.Set(true)
			} else {
				chain.Set(true)
			}
			tt.Release(b)
		} else {
			tt.Press(b, 0)
			st.Buffer = editor.NewBuffer("cat cat")
			revision.Set(1)
			tt.Release(b)
		}
		if got := st.Buffer.String(); got != "cat cat" {
			t.Errorf("button %d delivered replace all without owning its press: %q", button, got)
		}
	}
}

func TestNativeCompletionRespectsLivePolicy(t *testing.T) {
	for _, mode := range []string{"ancestor", "read only", "source"} {
		t.Run(mode, func(t *testing.T) {
			st := editor.State{}
			var el ui.Element
			st.OnCompletion = func(q editor.CompletionRequest) { st.ShowCompletions(0, []editor.Completion{{Label: "output"}}) }
			disabled, ro := ui.NewSignal(false), ui.NewSignal(false)
			rev := ui.NewSignal(uint64(0))
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
					el = codeeditor.CodeEditor(&st, codeeditor.Options{ReadOnly: ro.Get, Revision: rev.Get})
				})
			})
			el.Focus()
			tt.Key(ui.Ctrl, ui.KeySpace)
			r, ok := tt.Find("output")
			if !ok {
				t.Fatal("missing completion")
			}
			switch mode {
			case "ancestor":
				disabled.Set(true)
			case "read only":
				ro.Set(true)
			case "source":
				st.Buffer = editor.NewBuffer("")
				rev.Set(1)
			}
			tt.ClickAt(r.Center())
			if got := st.Buffer.String(); got != "" {
				t.Fatalf("stale completion wrote %q", got)
			}
		})
	}
}

func TestRawThemeAndReceiptRetirement(t *testing.T) {
	raw := ui.NewSignal(theme.Theme(false))
	show := ui.NewSignal(true)
	custom := &editor.Theme{Background: s.Palette.Background, Text: s.Palette.Text}
	var st editor.State
	tt := testkit.New(t, func() {
		ui.Show(show, func() {
			ui.Themed(raw).Style(s.Size(s.Fill)).Children(func() {
				codeeditor.CodeEditor(&st, codeeditor.Options{Controls: true, Copy: true, Theme: custom})
			})
		})
	}, testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	for _, dark := range []bool{false, true, false} {
		raw.Set(theme.Theme(dark))
		tt.Frame()
		tt.Frame()
		if st.Theme == custom || st.Theme.Background != raw.Peek().Background || !custom.Background.Themed() {
			t.Fatalf("raw theme %t did not resolve without changing caller colors", dark)
		}
	}
	tt.ClickAt(toolPoint(t, tt, "Copy edited text"))
	if tt.Timers() == 0 || !tt.HasText("Edited text copied") {
		t.Fatalf("copy receipt not active: %v", tt.Texts())
	}
	show.Set(false)
	if tt.Timers() != 0 || st.RenderFindBar != nil || st.RenderGoToLine != nil || st.RenderCompletions != nil {
		t.Fatalf("retired view left bindings or %d timers", tt.Timers())
	}
}

func TestRepeatedBufferDoesNotRevivePress(t *testing.T) {
	first := editor.NewBuffer("first")
	st := editor.State{Buffer: first}
	rev := ui.NewSignal(uint64(0))
	var c *ui.Context
	var input ui.Element
	tt := testkit.New(t, func() {
		c = ui.Current()
		input = codeeditor.CodeEditor(&st, codeeditor.Options{Controls: true, Copy: true, Revision: rev.Get})
	})
	tt.SetLocale("en")
	pt := toolPoint(t, tt, "Copy edited text")
	tt.SetClipboard("unchanged")
	swap := func() {
		st.Buffer = editor.NewBuffer("second")
		rev.Set(rev.Peek() + 1)
		st.Buffer = first
		rev.Set(rev.Peek() + 1)
	}
	tt.Press(pt, 0)
	swap()
	tt.Release(pt)
	if tt.Clipboard() != "unchanged" {
		t.Fatal("return to same buffer rearmed a stale press")
	}
	tt.Press(pt, 0)
	c.Post(swap)
	tt.Frame()
	if rev.Peek() != 4 {
		t.Fatal("revision batch did not run")
	}
	tt.Release(pt)
	if tt.Clipboard() != "unchanged" {
		t.Fatal("batched return to same buffer rearmed a stale press")
	}
	input.Focus()
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Press(pt, 0)
	tt.Type("edited")
	tt.Release(pt)
	if tt.Clipboard() != "edited" {
		t.Fatal("ordinary edit canceled an active press")
	}
}

func TestPanelReturnsHostBindings(t *testing.T) {
	host := []editor.Binding{{Key: ui.KeyF9, Command: editor.SelectAll}}
	st := editor.State{Buffer: editor.NewBuffer("alpha beta"), Bindings: host}
	shown := ui.NewSignal(true)
	var input ui.Element
	tt := testkit.New(t, func() {
		ui.Show(shown, func() { input = codeeditor.CodeEditor(&st, codeeditor.Options{Controls: true}) })
	})
	tt.SetLocale("en")
	input.Focus()
	tt.Key(ui.Ctrl, ui.KeyF)
	if !tt.Focused("Find text") {
		t.Fatal("missing query focus")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyF9)
	if !input.Focused() || st.SelectedText() != "alpha beta" || &st.Bindings[0] != &host[0] {
		t.Fatal("panel close lost native command routing")
	}
	tt.Key(ui.Ctrl, ui.KeyG)
	if !tt.Focused("Go to line") {
		t.Fatal("missing line focus")
	}
	shown.Set(false)
	tt.Frame()
	if len(st.Bindings) != 1 || &st.Bindings[0] != &host[0] {
		t.Fatal("unmount lost original bindings")
	}
}

func TestUndoCompositionRespectsHostAndSelection(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer("abc")}
	block := true
	st.OnInput = func(ev editor.InputEvent) bool {
		return block && ev.Kind == editor.InputCommand && ev.Text == "undo"
	}
	var el ui.Element
	tt := testkit.New(t, func() {
		el = codeeditor.CodeEditor(&st, codeeditor.Options{})
	})
	el.Focus()
	st.Select(1, 2)
	tt.Compose("候选", 2)
	client := tt.TextInputState().Client
	if client == nil {
		t.Fatal("missing native input client")
	}
	tt.Command("undo")
	if _, marked := client.MarkedRange(); !marked || st.Buffer.String() != "a候选c" {
		t.Fatal("intercepted command disturbed the composition")
	}
	block = false
	if !tt.Command("undo") || !el.Focused() || st.SelectedText() != "b" {
		t.Fatalf("undo failed to restore selection: %q in %q", st.SelectedText(), st.Buffer.String())
	}
	if _, marked := client.MarkedRange(); marked {
		t.Fatal("native client still targets the undone text")
	}
	tt.Type("!")
	if got := st.Buffer.String(); got != "a!c" {
		t.Fatalf("typing after undo replaced the wrong range: %q", got)
	}
}

func TestUndoCompositionKeepsHostFocusTransfer(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer("abc")}
	var input, target ui.Element
	var c *ui.Context
	tt := testkit.New(t, func() {
		c = ui.Current()
		target = ui.Text("Next").Focusable()
		ui.Column().OnFocusLeave(func() { target.Focus() }).Children(func() {
			input = codeeditor.CodeEditor(&st, codeeditor.Options{})
		})
	})
	input.Focus()
	tt.Compose("候选", 2)
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Frame()
	if !input.Focused() || st.Composing() || st.Buffer.String() != "abc" {
		t.Fatalf("undo should unmark in place, focused=%v composing=%v text=%q", input.Focused(), st.Composing(), st.Buffer.String())
	}
	c.Blur()
	tt.Frame()
	if !target.Focused() || st.Buffer.String() != "abc" {
		t.Fatalf("undo changed host focus, target=%v input=%v text=%q", target.Focused(), input.Focused(), st.Buffer.String())
	}
}

func TestPanelReplaceAllRejectsDisabledReenabledRelease(t *testing.T) {
	for _, layer := range []string{"ancestor", "native"} {
		for _, method := range []string{"pointer", "space"} {
			t.Run(layer+"/"+method, func(t *testing.T) {
				st := editor.State{Buffer: editor.NewBuffer("cat cat")}
				ancDis, nativeDis := ui.NewSignal(false), ui.NewSignal(false)
				tt := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill)).Disabled(ancDis).Children(func() {
						codeeditor.CodeEditor(&st, codeeditor.Options{Controls: true}).Disabled(nativeDis)
					})
				})
				tt.SetLocale("en")
				if err := tt.Click("Find and replace"); err != nil {
					t.Fatal(err)
				}
				tt.Type("cat")
				tt.Key(0, ui.KeyTab)
				tt.Type("dog")
				tt.Frame()

				pt := toolPoint(t, tt, "Replace all")
				if method == "space" {
					if err := tt.Focus("Replace all"); err != nil {
						t.Fatal(err)
					}
					tt.KeyPress(0, ui.KeySpace)
				} else {
					tt.Press(pt, 0)
				}

				targetDis := ancDis
				if layer == "native" {
					targetDis = nativeDis
				}
				targetDis.Set(true)
				tt.Frame()
				targetDis.Set(false)
				tt.Frame()

				if method == "space" {
					tt.KeyRelease(0, ui.KeySpace)
				} else {
					tt.Release(pt)
				}
				tt.Frame()
				if got := st.Buffer.String(); got != "cat cat" {
					t.Fatalf("%s/%s: disabled->re-enabled release mutated buffer to %q", layer, method, got)
				}

				if method == "space" {
					if err := tt.Focus("Replace all"); err != nil {
						t.Fatal(err)
					}
					tt.Key(0, ui.KeySpace)
				} else {
					tt.ClickAt(toolPoint(t, tt, "Replace all"))
				}
				tt.Frame()
				if got := st.Buffer.String(); got != "dog dog" {
					t.Fatalf("%s/%s: subsequent fresh activation got %q, want %q", layer, method, got, "dog dog")
				}
			})
		}
	}
}
