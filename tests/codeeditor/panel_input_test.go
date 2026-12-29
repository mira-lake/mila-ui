package codeeditor_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestFindPanelWhitespace(t *testing.T) {
	source := strings.Repeat("match this line\n", 16)
	state := editor.State{Buffer: editor.NewBuffer(source)}
	tt := testkit.New(t, func() {
		codeeditor.CodeEditor(&state, codeeditor.Options{Title: prop.Str("Source"), Controls: true, Height: 420})
	}, testkit.WithSize(700, 640))
	tt.SetLocale("en")
	if err := tt.Click("Find and replace"); err != nil {
		t.Fatal(err)
	}
	bounds := func(role ui.AccessRole, name string) ui.Rect {
		t.Helper()
		a, ok := tt.AccessByRole(role, name)
		if !ok {
			t.Fatalf("missing %q", name)
		}
		return a.Bounds
	}
	panel := bounds(ui.RoleGroup, "Find")
	query := bounds(ui.RoleTextField, "Find text")
	replace := bounds(ui.RoleTextField, "Replacement text")
	action := bounds(ui.RoleButton, "Replace all")
	outsideX := panel.X - 20
	if outsideX < 10 {
		outsideX = panel.X + panel.W + 20
	}
	for _, point := range []struct {
		name string
		x, y float32
	}{
		{"padding", panel.X + 3, query.Y + query.H/2},
		{"row gap", query.X + query.W/2, query.Y + query.H + 2},
		{"action row", replace.X + replace.W - 8, action.Y + action.H/2},
	} {
		tt.ClickAt(ui.Point{X: outsideX, Y: point.y})
		tt.Key(0, ui.KeyHome)
		before := state.Selection()
		tt.ClickAt(ui.Point{X: point.x, Y: point.y})
		tt.Key(0, ui.KeyEnd)
		tt.Key(0, ui.KeyEnter)
		tt.Type("marker")
		if state.Focused() || state.Selection() != before || state.Buffer.String() != source {
			t.Fatalf("%s sent input to the document: focused=%t selection=%v text=%q", point.name, state.Focused(), state.Selection(), state.Buffer.String())
		}
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Find text") || state.Buffer.String() != source {
		t.Fatalf("Tab failed to enter query cleanly: %q", state.Buffer.String())
	}
	tt.Type("match")
	if n, _ := state.FindMatches(); n != 16 {
		t.Fatalf("query after Tab found %d matches", n)
	}
	tt.ClickAt(ui.Point{X: outsideX, Y: replace.Y + replace.H/2})
	tt.Type("outside")
	if !strings.Contains(state.Buffer.String(), "outside") {
		t.Fatal("click beside the open panel did not allow editing")
	}
}

func TestGoToLinePanelWhitespace(t *testing.T) {
	const source = "first line\nsecond line\n"
	state := editor.State{Buffer: editor.NewBuffer(source)}
	tt := testkit.New(t, func() {
		codeeditor.CodeEditor(&state, codeeditor.Options{Title: prop.Str("Source")})
	}, testkit.WithSize(700, 480))
	tt.SetLocale("en")
	focusNativeCode(t, tt.Tester, "Source")
	tt.Key(ui.Ctrl, ui.KeyG)
	panel, ok := tt.AccessByRole(ui.RoleDialog, "Go to line")
	if !ok {
		t.Fatal("missing go-to-line panel")
	}
	tt.ClickAt(ui.Point{X: panel.Bounds.X + panel.Bounds.W + 12, Y: panel.Bounds.Y + panel.Bounds.H/2})
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Type("outside")
	if got := state.Buffer.String(); got != source+"outside" {
		t.Fatalf("editing beside the open panel produced %q", got)
	}
	tt.Key(0, ui.KeyHome)
	before := state.Selection()
	tt.ClickAt(ui.Point{X: panel.Bounds.X + 3, Y: panel.Bounds.Y + panel.Bounds.H/2})
	tt.Key(0, ui.KeyEnd)
	tt.Type("marker")
	if state.Focused() || state.Selection() != before || state.Buffer.String() != source+"outside" {
		t.Fatal("go-to-line padding sent input to the document")
	}
	tt.Key(0, ui.KeyEscape)
	if _, open := tt.AccessByRole(ui.RoleDialog, "Go to line"); open || !state.Focused() {
		t.Fatal("Escape from the panel did not close it and return focus to the document")
	}
}

func TestFindBarReplaceToggleFocusAndTabOrder(t *testing.T) {
	const source = "alpha beta\nalpha gamma\n"
	state := editor.State{Buffer: editor.NewBuffer(source)}
	tt := testkit.New(t, func() {
		codeeditor.CodeEditor(&state, codeeditor.Options{Title: prop.Str("Source"), Controls: true, Height: 360})
	}, testkit.WithSize(700, 520))
	tt.SetLocale("en")
	if err := tt.Click("Find in code"); err != nil {
		t.Fatal(err)
	}
	query, ok := tt.AccessByRole(ui.RoleTextField, "Find text")
	if !ok || !query.Focused {
		t.Fatalf("Find did not focus query input: %+v", query)
	}
	tt.Type("alpha")
	clickInlineReplaceToggle := func() {
		t.Helper()
		panel, ok := tt.AccessByRole(ui.RoleGroup, "Find")
		if !ok {
			t.Fatal("missing Find panel")
		}
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleButton && a.Name == "Find and replace" &&
				a.Bounds.X >= panel.Bounds.X && a.Bounds.Y >= panel.Bounds.Y &&
				a.Bounds.X+a.Bounds.W <= panel.Bounds.X+panel.Bounds.W+1 &&
				a.Bounds.Y+a.Bounds.H <= panel.Bounds.Y+panel.Bounds.H+1 {
				tt.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
				return
			}
		}
		t.Fatal("missing inline Replace toggle inside Find panel")
	}
	clickInlineReplaceToggle()
	replace, ok := tt.AccessByRole(ui.RoleTextField, "Replacement text")
	if !ok || !replace.Focused {
		t.Fatalf("toggling Replace row did not focus replacement input: %+v", replace)
	}
	tt.Type("替换🙂")
	if replace, ok = tt.AccessByRole(ui.RoleTextField, "Replacement text"); !ok || replace.Value != "替换🙂" {
		t.Fatalf("typing after opening Replace did not reach replacement input: %+v", replace)
	}
	if state.Buffer.String() != source {
		t.Fatal("typing in replacement input leaked into the document")
	}

	// Shift+Tab returns directly to Find, and Tab moves directly back to Replace.
	tt.Key(ui.Shift, ui.KeyTab)
	if query, ok = tt.AccessByRole(ui.RoleTextField, "Find text"); !ok || !query.Focused {
		t.Fatalf("Shift+Tab from Replace did not focus Find: %+v", query)
	}
	tt.Key(0, ui.KeyTab)
	if replace, ok = tt.AccessByRole(ui.RoleTextField, "Replacement text"); !ok || !replace.Focused {
		t.Fatalf("Tab from Find did not focus Replace: %+v", replace)
	}

	// Collapsing Replace returns keyboard focus cleanly to Find.
	clickInlineReplaceToggle()
	if _, open := tt.AccessByRole(ui.RoleTextField, "Replacement text"); open {
		t.Fatal("Replace row remained open after second toggle")
	}
	if query, ok = tt.AccessByRole(ui.RoleTextField, "Find text"); !ok || !query.Focused {
		t.Fatalf("collapsing Replace did not return focus to Find: %+v", query)
	}

	// Re-expanding Replace focuses and selects the existing Unicode replacement text so typing overwrites it.
	clickInlineReplaceToggle()
	if replace, ok = tt.AccessByRole(ui.RoleTextField, "Replacement text"); !ok || !replace.Focused {
		t.Fatalf("re-expanding Replace did not focus replacement input: %+v", replace)
	}
	tt.Type("新值")
	if replace, ok = tt.AccessByRole(ui.RoleTextField, "Replacement text"); !ok || replace.Value != "新值" {
		t.Fatalf("typing after re-expanding Replace did not overwrite selected Unicode text: %+v", replace)
	}
}

func TestEditorPanelFocusAfterUpdate(t *testing.T) {
	for _, panel := range []string{"find", "outside", "buffer", "buffer-outside", "line"} {
		t.Run(panel, func(t *testing.T) {
			st := editor.State{Buffer: editor.NewBuffer("text")}
			ro := ui.NewSignal(false)
			rev := ui.NewSignal(uint64(0))
			var input ui.Element
			h := testkit.New(t, func() {
				input = codeeditor.CodeEditor(&st, codeeditor.Options{ReadOnly: ro.Get, Revision: rev.Get, Controls: true})
			}, testkit.WithSize(720, 480))
			h.SetLocale("en")
			h.Frame()
			input.Focus()
			if panel != "line" {
				h.Key(ui.Cmd, ui.KeyH)
				h.Type("query")
				h.Key(ui.Shift, ui.KeyLeft)
				before := h.MustAccessByRole(ui.RoleTextField, "Find text")
				h.Key(0, ui.KeyTab)
				if !h.Focused("Replacement text") {
					t.Fatal("missing replacement focus")
				}
				if strings.HasSuffix(panel, "outside") {
					input.Focus()
				}
				if strings.HasPrefix(panel, "buffer") {
					st.Buffer = editor.NewBuffer("new")
					rev.Set(1)
				} else {
					ro.Set(true)
				}
				h.SettleFrames(3)
				if strings.HasSuffix(panel, "outside") {
					if !input.Focused() {
						t.Error("panel update stole document focus")
					}
					return
				}
				after := h.MustAccessByRole(ui.RoleTextField, "Find text")
				if !after.Focused || after.Value != before.Value || after.SelStart != before.SelStart || after.SelEnd != before.SelEnd {
					t.Errorf("panel update: focused=%t, query=%q, selection=%d..%d, want %q %d..%d", after.Focused, after.Value, after.SelStart, after.SelEnd, before.Value, before.SelStart, before.SelEnd)
				}
			} else {
				h.Key(ui.Cmd, ui.KeyG)
				if _, ok := h.AccessByRole(ui.RoleDialog, "Go to line"); !ok {
					t.Fatal("missing line panel")
				}
				st.Buffer = editor.NewBuffer("new")
				rev.Set(1)
				h.SettleFrames(3)
				if !st.Focused() {
					t.Error("buffer change lost document focus")
				}
			}
		})
	}
}

func TestEditorDisabledToolReturnsKeyboardFocus(t *testing.T) {
	for _, name := range []string{"Undo edit", "Redo edit", "Save edited text"} {
		t.Run(name, func(t *testing.T) {
			st := editor.State{Buffer: editor.NewBuffer("text")}
			rev := ui.NewSignal(uint64(0))
			var input ui.Element
			h := testkit.New(t, func() {
				input = codeeditor.CodeEditor(&st, codeeditor.Options{Controls: true, Revision: rev.Get, OnSave: func() { st.Buffer.MarkSaved(); rev.Set(1) }})
			}, testkit.WithSize(720, 480))
			h.SetLocale("en")
			h.Frame()
			input.Focus()
			h.Type("x")
			if name == "Redo edit" {
				h.Key(ui.Cmd, ui.KeyZ)
			}
			h.Frame()
			if err := h.Focus(name); err != nil {
				t.Fatal(err)
			}
			h.Key(0, ui.KeyEnter)
			h.SettleFrames(3)
			assertButtonDisabled(t, h, name, true)
			if !st.Focused() {
				t.Fatal("disabled tool lost keyboard focus")
			}
			h.Key(ui.Cmd, ui.KeyF)
			if !h.Focused("Find text") {
				t.Error("find shortcut did not reach the document")
			}
		})
	}
}

func TestFindCollapseLeavesDocumentFocused(t *testing.T) {
	for _, mode := range []string{"refresh", "remount", "remount-refresh"} {
		t.Run(mode, func(t *testing.T) {
			st := editor.State{Buffer: editor.NewBuffer("text")}
			ro, show := ui.NewSignal(false), ui.NewSignal(true)
			var input ui.Element
			h := testkit.New(t, func() {
				ui.Show(show, func() {
					var opts codeeditor.Options
					if mode == "remount" {
						opts.ReadOnly = ro.Get
					}
					input = codeeditor.CodeEditor(&st, opts)
				})
			}, testkit.WithSize(720, 480))
			h.SetLocale("en")
			h.Frame()
			input.Focus()
			h.Key(ui.Cmd, ui.KeyH)
			if strings.HasPrefix(mode, "remount") {
				show.Set(false)
				h.Frame()
				show.Set(true)
				h.SettleFrames(3)
			}
			h.MustAccessByRole(ui.RoleTextField, "Replacement text")
			h.MustAccessByRole(ui.RoleButton, "Find and replace")
			input.Focus()
			if !input.Focused() {
				t.Fatal("document did not take focus")
			}
			if mode == "remount" {
				ro.Set(true)
			} else {
				st.ReadOnly = true
				st.Refresh()
			}
			h.SettleFrames(3)
			if !input.Focused() {
				t.Error("collapsing replacement stole focus")
			}
			if _, ok := h.AccessByRole(ui.RoleTextField, "Replacement text"); ok {
				t.Error("replacement still open")
			}
			if _, ok := h.AccessByRole(ui.RoleButton, "Find and replace"); ok {
				t.Error("read-only panel retained replace toggle")
			}
		})
	}
}

func TestEditorToolDisabledAfterActivation(t *testing.T) {
	for _, name := range []string{"Save edited text", "Undo edit", "Find and replace"} {
		t.Run(name, func(t *testing.T) {
			st := editor.State{Buffer: editor.NewBuffer("text")}
			ro := ui.NewSignal(false)
			rev := ui.NewSignal(uint64(0))
			saving := false
			var input ui.Element
			h := testkit.New(t, func() {
				input = codeeditor.CodeEditor(&st, codeeditor.Options{Controls: true, Revision: rev.Get, ReadOnly: ro.Get, OnSave: func() { saving = true }})
			}, testkit.WithSize(720, 480))
			h.SetLocale("en")
			h.Frame()
			input.Focus()
			h.Type("x")
			h.Frame()
			if err := h.Focus(name); err != nil {
				t.Fatal(err)
			}
			if name == "Save edited text" {
				h.Key(0, ui.KeyEnter)
				h.Frame()
				if !saving || !h.Focused(name) {
					t.Fatal("save was not pending with button focused")
				}
				st.Buffer.MarkSaved()
				rev.Set(1)
			} else {
				ro.Set(true)
			}
			h.SettleFrames(3)
			assertButtonDisabled(t, h, name, true)
			if !st.Focused() {
				t.Fatal("disabled tool lost keyboard focus")
			}
			h.Key(ui.Cmd, ui.KeyF)
			if !h.Focused("Find text") {
				t.Error("find shortcut did not reach the document")
			}
		})
	}
}

func TestSaveAfterLeavingSharedBuffer(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer("abc")}
	peer := editor.State{Buffer: st.Buffer}
	rev := ui.NewSignal(uint64(0))
	var input ui.Element
	saves := 0
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			codeeditor.CodeEditor(&st, codeeditor.Options{
				Height:   130,
				Revision: rev.Get,
				OnSave:   func() { saves++ },
			})
			input = codeeditor.CodeEditor(&peer, codeeditor.Options{
				Height: 130,
			})
		})
	}, testkit.WithSize(760, 520))
	h.SetLocale("en")
	h.Frame()
	input.Focus()
	peer.Select(1, 2)
	h.Compose("x", 1)
	h.Frame()
	v := st.Version()
	st.Buffer = editor.NewBuffer("new")
	st.Buffer.Set("new!")
	rev.Set(1)
	h.SettleFrames(3)
	if !peer.Composing() || st.Version() != v ||
		!st.Buffer.Modified() {
		t.Fatal("missing precondition")
	}

	dis := h.MustAccessByRole(ui.RoleButton, "Save edited text").Disabled
	err := h.Click("Save edited text")
	if dis || saves != 1 {
		t.Fatalf("disabled=%t saves=%d click=%v",
			dis, saves, err)
	}
}

func TestSaveRespectsPostedBlur(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer("abc")}
	st.Insert("!")
	locked := ui.NewSignal(false)
	saves, focus, blur := 0, 0, 0
	h := testkit.New(t, func() {
		c := ui.Current()
		input := codeeditor.CodeEditor(&st, codeeditor.Options{
			SaveDisabled: locked.Get,
			OnSave: func() {
				saves++
				locked.Set(true)
				c.Post(func() {
					blur++
					c.Blur()
				})
			},
		})
		input.OnFocus(func(in bool) {
			if in {
				focus++
			}
		})
	})
	h.SetLocale("en")
	h.Frame()
	if err := h.Focus("Save edited text"); err != nil {
		t.Fatal(err)
	}

	h.Key(0, ui.KeyEnter)
	h.SettleFrames(2)
	if blur != 1 || saves != 1 || focus != 0 || st.Focused() {
		t.Fatalf("blur=%d saves=%d focus=%d focused=%t",
			blur, saves, focus, st.Focused())
	}
}

func TestPanelCompositionAcrossBufferSwap(t *testing.T) {
	for _, line := range []bool{true, false} {
		st := editor.State{Buffer: editor.NewBuffer("one\ntwo")}
		rev := ui.NewSignal(uint64(0))
		var input ui.Element
		h := testkit.New(t, func() {
			input = codeeditor.CodeEditor(&st, codeeditor.Options{Revision: rev.Get})
		}, testkit.WithSize(720, 480))
		h.SetLocale("en")
		h.Frame()
		input.Focus()
		if line {
			h.Key(ui.Cmd, ui.KeyG)
			if _, ok := h.AccessByRole(ui.RoleDialog, "Go to line"); !ok {
				t.Fatal("no line panel")
			}
		} else {
			h.Key(ui.Cmd, ui.KeyH)
			h.Type("query")
			h.Key(0, ui.KeyTab)
			if !h.Focused("Replacement text") {
				t.Fatal("no replacement focus")
			}
		}

		h.Compose("2", 1)
		c := h.TextInputState().Client
		if c == nil || st.Focused() {
			t.Fatal("no panel input")
		}
		if _, ok := c.MarkedRange(); !ok {
			t.Fatal("no preedit")
		}

		st.Buffer = editor.NewBuffer("next")
		rev.Set(1)
		st.Select(0, 4)
		st.Refresh()
		h.Frame()
		if line && (st.Selection().Start() != 0 ||
			st.Selection().End() != 4) {
			t.Fatal("selection not restored")
		}

		// Late IME commit from the previous panel input arrives after swap.
		h.Type("2")
		if got := st.Buffer.String(); got != "next" {
			t.Errorf("line=%t document=%q", line, got)
		}

		if !line {
			got := h.MustAccessByRole(ui.RoleTextField, "Find text").Value
			if got != "query" {
				t.Errorf("query=%q", got)
			}
		}
	}
}

func TestReplaceToggleAfterWriteAccessReturns(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer("abc")}
	var el ui.Element
	h := testkit.New(t, func() {
		el = codeeditor.CodeEditor(&st, codeeditor.Options{})
	}, testkit.WithSize(720, 480))
	h.SetLocale("en")
	h.Frame()
	el.Focus()
	h.Key(ui.Cmd, ui.KeyH)
	h.MustAccessByRole(ui.RoleTextField, "Replacement text")
	h.MustAccessByRole(ui.RoleButton, "Find and replace")
	st.ReadOnly = true
	st.Refresh()
	h.SettleFrames(3)
	if _, ok := h.AccessByRole(ui.RoleTextField, "Replacement text"); ok {
		t.Fatal("replacement still open")
	}

	st.ReadOnly = false
	st.Refresh()
	h.SettleFrames(4)
	h.MustAccessByRole(ui.RoleTextField, "Find text")
	if _, ok := h.AccessByRole(ui.RoleButton, "Find and replace"); !ok {
		t.Fatal("replace toggle missing after write permission returns")
	}
	if err := h.Click("Find and replace"); err != nil {
		t.Fatal(err)
	}
	h.MustAccessByRole(ui.RoleTextField, "Replacement text")
}

func TestAsyncSaveDisableRespectsBlur(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer("")}
	st.Insert("x")
	locked := ui.NewSignal(false)
	var c *ui.Context
	h := testkit.New(t, func() {
		c = ui.Current()
		codeeditor.CodeEditor(&st, codeeditor.Options{OnSave: func() {}, SaveDisabled: locked.Get})
	})
	h.SetLocale("en")
	h.Frame()
	h.MustFocus("Save edited text")
	locked.Set(true)
	c.Post(c.Blur)
	h.SettleFrames(3)
	if st.Focused() {
		t.Fatal("editor stole focus after posted blur")
	}
}

func TestFindReadOnlyFocus(t *testing.T) {
	for _, mode := range []string{"toggle", "option", "native"} {
		t.Run(mode, func(t *testing.T) {
			st := editor.State{Buffer: editor.NewBuffer("abc")}
			var el ui.Element
			ro := ui.NewSignal(false)
			var opts codeeditor.Options
			if mode == "option" {
				opts.ReadOnly = ro.Get
			}
			h := testkit.New(t, func() { el = codeeditor.CodeEditor(&st, opts) }, testkit.WithSize(720, 480))
			h.SetLocale("en")
			h.Frame()
			el.Focus()
			if mode == "toggle" {
				h.Key(ui.Cmd, ui.KeyF)
				h.MustFocus("Find and replace")
			} else {
				h.Key(ui.Cmd, ui.KeyH)
				h.Type("query")
				h.Key(0, ui.KeyTab)
				h.Compose("ni", 2)
				if !h.Focused("Replacement text") {
					t.Fatal("missing replacement focus")
				}
			}
			if mode == "option" {
				ro.Set(true)
			} else {
				st.ReadOnly = true
				st.Refresh()
			}
			h.SettleFrames(3)
			if mode == "toggle" {
				if !h.Focused("Find text") {
					t.Fatal("lost focus when replace toggle disappeared")
				}
				return
			}
			h.Type("你")
			if got := h.MustAccessByRole(ui.RoleTextField, "Find text").Value; got != "query" {
				t.Fatalf("late commit changed query to %q", got)
			}
		})
	}
}
