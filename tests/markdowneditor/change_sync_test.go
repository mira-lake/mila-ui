package markdowneditor_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSourceChangeAbsorbsHostReset(t *testing.T) {
	var state markdowneditor.State
	state.SetMode(markdowneditor.ModeSource)
	state.SetMarkdown("abc")
	calls := 0
	tt := mountEditor(t, theme.AppearanceLight, &state, markdowneditor.Options{Label: prop.Str("Document"), OnChange: func(md string) {
		calls++
		if calls < 5 {
			state.SourceState().Buffer.Reset(md)
		}
	}}, 940, 500)
	focus(t, tt, "Document")
	tt.Type("X")
	tt.Frame()
	if calls != 1 || state.Markdown() != "Xabc" {
		t.Fatalf("changes %d, text %q", calls, state.Markdown())
	}
}

func TestRichChangeFollowsShortcut(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("abc")
	calls := 0
	tt := mountEditor(t, theme.AppearanceLight, &state, markdowneditor.Options{Label: prop.Str("Document"), OnChange: func(md string) {
		calls++
		if calls == 2 {
			d := state.Document()
			d.SetSelection(0, d.Text().Len())
			d.InsertText("NEW")
		}
	}}, 940, 500)
	focus(t, tt, "Document")
	tt.Type("#")
	tt.Frame()
	tt.Type(" ")
	tt.Frame()
	if got := state.Document().Text().PlainText(); got != "NEW" {
		t.Fatalf("changes %d, text %q", calls, got)
	}
}

func TestSourceObservesReplacementAfterRetries(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("abc")
	old := state.Document()
	state.SetMode(markdowneditor.ModeSource)
	tt := mountEditor(t, theme.AppearanceLight, &state, markdowneditor.Options{Label: prop.Str("Document"), Leading: func() {
		ui.Watch(old.Version, func(_, _ uint64) { state.SourceState().Insert("y") })
	}}, 940, 500)
	src := state.SourceState()
	src.Insert("X")
	current := state.Document()
	if current == old {
		t.Fatal("expected document replacement")
	}
	tt.Frame()
	state.Document().InsertText("Z")
	tt.Frame()
	src.Insert("K")
	if got := state.Markdown(); !strings.Contains(got, "Z") || !strings.Contains(got, "K") {
		t.Fatalf("lost host edit: %q", got)
	}
}

func TestRichInputBeforeNextFrame(t *testing.T) {
	testRichChangeDelivery(t, false, "mode", "readonly", "blur", "programmatic", "second")
}

func TestRichEditWithinHostBatch(t *testing.T) {
	testRichChangeDelivery(t, true, "mode", "programmatic", "second")
}

func testRichChangeDelivery(t *testing.T, batch bool, actions ...string) {
	for _, action := range actions {
		t.Run(action, func(t *testing.T) {
			var state markdowneditor.State
			ro := ui.NewSignal(false)
			var changes []string
			var c *ui.Context
			tt := mountEditor(t, theme.AppearanceLight, &state, markdowneditor.Options{
				Label: prop.Str("Document"), ReadOnly: ro.Get,
				Leading:  func() { c = ui.Current() },
				OnChange: func(md string) { changes = append(changes, md) },
			}, 940, 500)
			focus(t, tt, "Document")
			client := tt.TextInputState().Client
			act := func() {
				client.ReplaceText(nil, "A")
				switch action {
				case "mode":
					state.SetMode(markdowneditor.ModeSource)
				case "readonly":
					ro.Set(true)
				case "blur":
					tt.SetWindowActive(false)
				case "programmatic":
					state.Document().InsertText("B")
				case "second":
					client.ReplaceText(nil, "B")
				}
			}
			if batch {
				c.Post(act)
			} else {
				act()
			}
			tt.Frame()
			want := 1
			if action == "second" {
				want = 2
			}
			if len(changes) != want || changes[0] != "A" || action == "second" && changes[1] != "AB" {
				t.Fatalf("notifications %q", changes)
			}
		})
	}
}

func TestSlashBeforeNextFrame(t *testing.T) {
	for name, key := range map[string]ui.Key{"enter": ui.KeyEnter, "down": ui.KeyDown, "escape": ui.KeyEscape} {
		t.Run(name, func(t *testing.T) {
			var state markdowneditor.State
			tt := mountEditor(t, theme.AppearanceLight, &state, markdowneditor.Options{Label: prop.Str("Document")}, 940, 500)
			focus(t, tt, "Document")
			tt.TextInputState().Client.ReplaceText(nil, "/")
			tt.Key(0, key)
			if key == ui.KeyEscape {
				if tt.HasText("Heading 1") {
					t.Fatal("dismissed menu reopened")
				}
				return
			}
			want := "# x"
			if key == ui.KeyDown {
				tt.Key(0, ui.KeyEnter)
				want = "## x"
			}
			tt.Type("x")
			if got := state.Markdown(); got != want {
				t.Fatalf("after command %q, want %q", got, want)
			}
		})
	}
}

func TestSourceHostResetRefreshesBindings(t *testing.T) {
	var state markdowneditor.State
	state.SetMode(markdowneditor.ModeSource)
	var observed string
	var words, calls int
	var dirty bool
	tt := mountEditor(t, theme.AppearanceLight, &state, markdowneditor.Options{Label: prop.Str("Document"), Leading: func() {
		ui.Effect(func() { observed = state.Markdown(); words = state.WordCount(); dirty = state.Dirty() })
	}, OnChange: func(md string) {
		if state.Composing() {
			return
		}
		calls++
		ui.Flush()
		state.SourceState().Buffer.Reset("")
	}}, 940, 500)
	focus(t, tt, "Document")
	tt.Compose("pin", 3)
	tt.TextInputState().Client.UnmarkText()
	tt.Frame()
	if calls != 1 || observed != "" || words != 0 || dirty || state.Markdown() != "" {
		t.Fatalf("calls %d observed %q words %d dirty %v text %q", calls, observed, words, dirty, state.Markdown())
	}
}

func TestSourceChangesAcrossMounts(t *testing.T) {
	var state markdowneditor.State
	state.SetMode(markdowneditor.ModeSource)
	state.SetMarkdown("abc")
	state.SourceState().Insert("X")
	visible := ui.NewSignal(true)
	var changes []string
	tt := testkit.New(t, func() {
		ui.Show(visible.Get, func() {
			markdowneditor.MarkdownEditor(&state, markdowneditor.Options{Label: prop.Str("Draft"), OnChange: func(text string) { changes = append(changes, text) }})
		})
	}, testkit.WithSize(940, 500)).Tester
	tt.SetLocale("en")
	tt.Frame()
	check := func(stage, want string) {
		t.Helper()
		tt.Frame()
		if got := state.Markdown(); got != want {
			t.Errorf("%s left %q, want %q", stage, got, want)
		}
		if len(changes) != 0 {
			t.Errorf("%s notified %q", stage, changes)
			changes = nil
		}
	}
	check("mount", "Xabc")
	visible.Set(false)
	tt.Frame()
	state.SourceState().Insert("Y")
	visible.Set(true)
	check("remount", "XYabc")
	focus(t, tt, "Draft")
	tt.Type("Z")
	tt.Frame()
	if len(changes) != 1 || changes[0] != "XYZabc" {
		t.Fatalf("typing notified %q", changes)
	}
	if err := tt.Click("Undo"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(changes) != 2 || changes[1] != state.Markdown() {
		t.Fatalf("toolbar undo notified %q", changes)
	}
}

func TestHostHistoryPublishesDraft(t *testing.T) {
	for _, mode := range []markdowneditor.Mode{markdowneditor.ModeRich, markdowneditor.ModeSource} {
		t.Run(string(mode), func(t *testing.T) {
			var state markdowneditor.State
			state.SetMode(mode)
			state.SetMarkdown("abc")
			draft := "abc"
			calls := 0
			tt := mountEditor(t, theme.AppearanceLight, &state, markdowneditor.Options{
				Label:    prop.Str("Draft"),
				OnChange: func(md string) { draft = md; calls++ },
			}, 940, 500)
			check := func(action, want string, count int) {
				t.Helper()
				tt.Frame()
				if got := state.Markdown(); got != want || draft != got || calls != count {
					t.Errorf("%s: text %q, draft %q, calls %d, want %q and %d calls", action, got, draft, calls, want, count)
				}
				calls = 0
			}
			state.Undo()
			check("empty undo", "abc", 0)
			focus(t, tt, "Draft")
			tt.Type("X")
			check("typing", "Xabc", 1)
			state.Undo()
			check("host undo", "abc", 1)
			state.Redo()
			check("host redo", "Xabc", 1)
			state.Redo()
			check("empty redo", "Xabc", 0)
			if err := tt.Click("Undo"); err != nil {
				t.Fatal(err)
			}
			check("toolbar undo", "abc", 1)
			if err := tt.Click("Redo"); err != nil {
				t.Fatal(err)
			}
			check("toolbar redo", "Xabc", 1)
		})
	}
}

func TestHistoryDuringComposition(t *testing.T) {
	for _, tc := range []struct {
		mode   markdowneditor.Mode
		action string
		want   []string
	}{
		{markdowneditor.ModeRich, "shortcut undo", nil},
		{markdowneditor.ModeRich, "host undo", nil},
		{markdowneditor.ModeRich, "toolbar undo", nil},
		{markdowneditor.ModeRich, "shortcut redo", []string{"niabc"}},
		{markdowneditor.ModeRich, "host redo", []string{"niabc"}},
		{markdowneditor.ModeRich, "toolbar redo", []string{"niabc"}},
		{markdowneditor.ModeSource, "undo redo", []string{"Xabc", "Xniabc"}},
		{markdowneditor.ModeSource, "undo twice", []string{"Xabc", "abc"}},
		{markdowneditor.ModeSource, "toolbar undo", []string{"abc"}},
	} {
		t.Run(string(tc.mode)+"/"+tc.action, func(t *testing.T) {
			var state markdowneditor.State
			state.SetMode(tc.mode)
			state.SetMarkdown("abc")
			var changes []string
			var ctx *ui.Context
			tt := mountEditor(t, theme.AppearanceLight, &state, markdowneditor.Options{
				Label:          prop.Str("Draft"),
				LeadingActions: func() { ctx = ui.Current() },
				OnChange: func(md string) {
					if state.Composing() {
						md = "composing:" + md
					}
					changes = append(changes, md)
				},
			}, 940, 500)
			focus(t, tt, "Draft")
			tt.Type("X")
			if tc.mode == markdowneditor.ModeRich && strings.HasSuffix(tc.action, "redo") {
				state.Undo()
				tt.Frame()
			}
			if tc.mode == markdowneditor.ModeSource && tc.action == "toolbar undo" {
				// Reconversion of unchanged text adds no undo step.
				tt.TextInputState().Client.SetMarkedText(&ui.TextInputRange{End: 1}, "X", ui.TextInputRange{Start: 1, End: 1})
			} else {
				tt.Compose("ni", 2)
			}
			tt.Frame()
			if !state.Composing() {
				t.Fatal("no composition")
			}
			changes = nil
			switch tc.action {
			case "shortcut undo":
				tt.Key(ui.Ctrl, ui.KeyZ)
			case "shortcut redo":
				tt.Key(ui.Ctrl|ui.Shift, ui.KeyZ)
			case "host undo":
				ctx.Post(state.Undo)
			case "host redo":
				ctx.Post(state.Redo)
			case "toolbar undo", "toolbar redo":
				label := "Undo"
				if tc.action == "toolbar redo" {
					label = "Redo"
				}
				if err := tt.Click(label); err != nil {
					t.Fatal(err)
				}
			case "undo redo":
				state.Undo()
				state.Redo()
			case "undo twice":
				state.Undo()
				state.Undo()
			}
			tt.Frame()
			tt.Frame()
			wantText := "Xabc"
			if len(tc.want) > 0 {
				wantText = tc.want[len(tc.want)-1]
			} else {
				if !state.CanUndo() || !state.CanRedo() || !state.Dirty() || access(t, tt, "Undo").Disabled || access(t, tt, "Redo").Disabled {
					t.Fatal("history or dirty state did not update after composition")
				}
			}
			if state.Composing() || !slices.Equal(changes, tc.want) || state.Markdown() != wantText {
				t.Errorf("text %q composing %v changes %q, want %q", state.Markdown(), state.Composing(), changes, tc.want)
			}
		})
	}
}

func TestHostUndoAfterPendingEdit(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("abc")
	var changes []string
	var ctx *ui.Context
	tt := mountEditor(t, theme.AppearanceLight, &state, markdowneditor.Options{
		Label: prop.Str("Draft"), Leading: func() { ctx = ui.Current() },
		OnChange: func(md string) { changes = append(changes, md) },
	}, 940, 500)
	focus(t, tt, "Draft")
	client := tt.TextInputState().Client
	ctx.Post(func() {
		client.ReplaceText(nil, " ")
		state.Undo()
	})
	tt.Frame()
	if len(changes) != 2 || changes[0] != "&#32;abc" || changes[1] != "abc" {
		t.Fatalf("changes %q", changes)
	}
}

func TestUndoJoinedRichCompositionReportsFinalText(t *testing.T) {
	var st markdowneditor.State
	st.SetMarkdown("abc")
	var changes []string
	tt := mountEditor(t, theme.AppearanceLight, &st, markdowneditor.Options{Label: prop.Str("Draft"), OnChange: func(s string) { changes = append(changes, s) }}, 940, 500)
	focus(t, tt, "Draft")
	client := tt.TextInputState().Client
	caret := ui.TextInputRange{Start: 1, End: 1}
	client.SetMarkedText(nil, "X", caret)
	client.UnmarkText()
	tt.Frame()
	client.SetMarkedText(&ui.TextInputRange{Start: 1, End: 2}, "Y", caret)
	tt.Frame()
	st.Undo()
	tt.Frame()
	if st.Markdown() != "abc" || st.Dirty() || !slices.Equal(changes, []string{"Xabc", "abc"}) {
		t.Fatalf("after undo: %q dirty=%t changes=%q", st.Markdown(), st.Dirty(), changes)
	}
}
