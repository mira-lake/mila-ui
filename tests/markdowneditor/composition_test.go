package markdowneditor_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRichCompositionTracksFocusAndCaret(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("abc")
	var composing bool
	h := testkit.New(t, func() {
		ui.Watch(state.Composing, func(next, _ bool) { composing = next })
		markdowneditor.MarkdownEditor(&state, markdowneditor.Options{Label: prop.Str("Draft")})
	}, testkit.WithSize(940, 500), testkit.WithReduceMotion(true))
	tt := h.Tester
	check := func(want bool) {
		t.Helper()
		tt.Frame()
		var marked bool
		if client := tt.TextInputState().Client; client != nil {
			_, marked = client.MarkedRange()
		}
		if marked != want || composing != want || state.Composing() != want {
			t.Fatalf("native mark=%v, binding=%v, editor=%v, want %v", marked, composing, state.Composing(), want)
		}
	}
	check(false)
	focus(t, tt, "Draft")
	tt.Compose("ni", 2)
	check(true)
	state.Dismiss()
	check(false)
	focus(t, tt, "Draft")
	tt.Key(ui.Shift, ui.KeyRight)
	tt.Compose("ni", 2)
	check(true)
	tt.ClickAt(access(t, tt, "Draft").Bounds.Center())
	check(false)
	tt.Compose("zh", 2)
	check(true)
	state.SetMarkdown("new")
	check(false)
}

func TestRichCompositionFollowsDocumentAndClient(t *testing.T) {
	for _, action := range []string{"selection", "same-caret", "undo", "client", "client-update", "rebuild"} {
		t.Run(action, func(t *testing.T) {
			var state markdowneditor.State
			state.SetMarkdown("abc")
			placeholder := ui.NewSignal("Write")
			var marked bool
			h := testkit.New(t, func() {
				ui.Watch(state.Composing, func(next, _ bool) { marked = next })
				markdowneditor.MarkdownEditor(&state, markdowneditor.Options{Label: prop.Str("Draft"), Placeholder: placeholder.Get})
			}, testkit.WithSize(940, 500), testkit.WithReduceMotion(true))
			tt := h.Tester
			tt.Frame()
			focus(t, tt, "Draft")
			tt.Type("x")
			tt.Compose("ni", 2)
			tt.Frame()
			if !marked {
				t.Fatal("missing composition")
			}
			switch action {
			case "selection":
				state.Document().SetSelection(0, 0)
			case "same-caret":
				doc := state.Document()
				doc.SetSelection(doc.Selection())
			case "undo":
				state.Undo()
			case "client", "client-update":
				client, ok := tt.TextInputState().Client.(ui.TextInputSelectionSetter)
				if !ok {
					t.Fatal("missing native selection client")
				}
				if action == "client-update" {
					tt.TextInputState().Client.SetMarkedText(nil, "nin", ui.TextInputRange{Start: 3, End: 3})
				}
				client.SetTextSelection(ui.TextInputRange{})
			case "rebuild":
				placeholder.Set("Revised")
			}
			tt.Frame()
			if c := tt.TextInputState().Client; c != nil {
				if _, ok := c.MarkedRange(); ok {
					t.Fatal("native client still composing")
				}
			}
			if state.Composing() || marked {
				t.Fatal("editor retained a mark after the native client released it")
			}
			if writes := tt.OwnedWrites(); len(writes) != 0 {
				t.Fatalf("unexpected writes while replacing the input: %v", writes)
			}
		})
	}
}

func TestSourceCompositionEndsOnUnmount(t *testing.T) {
	var state markdowneditor.State
	state.SetMode(markdowneditor.ModeSource)
	state.SetMarkdown("abc")
	source := state.SourceState()
	source.SoftWrap, source.TabSize, source.NoFolding = false, 8, true
	show := ui.NewSignal(true)
	var marked bool
	h := testkit.New(t, func() {
		ui.Watch(state.Composing, func(next, _ bool) { marked = next })
		ui.Show(show.Get, func() {
			markdowneditor.MarkdownEditor(&state, markdowneditor.Options{Label: prop.Str("Draft")})
		})
	}, testkit.WithSize(940, 500), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.Frame()
	focus(t, tt, "Draft")
	tt.Compose("wen", 3)
	tt.Frame()
	if !marked || !state.Composing() {
		t.Fatal("source composition was not published")
	}
	show.Set(false)
	tt.Frame()
	if marked || state.Composing() {
		t.Error("unmounted source still composing")
	}
	if source.SoftWrap || source.TabSize != 8 || !source.NoFolding || !source.Buffer.CanUndo() {
		t.Error("unmount discarded source options or buffer history")
	}
	state.SetMarkdown("next")
	tt.Frame()
	if marked || state.Composing() {
		t.Error("replacement document inherited composition")
	}
}

func TestRichCompositionReplacingText(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("abc")
	tt := mountEditor(t, theme.AppearanceLight, &state, markdowneditor.Options{Label: prop.Str("Draft")}, 940, 500)
	focus(t, tt, "Draft")
	client := tt.TextInputState().Client
	if client == nil {
		t.Fatal("missing native client")
	}
	r := ui.TextInputRange{Start: 0, End: 2}
	client.SetMarkedText(&r, "x", ui.TextInputRange{Start: 1, End: 1})
	tt.Frame()
	if _, active := client.MarkedRange(); !active || !state.Composing() {
		t.Fatal("replacing a range ended the mark early")
	}
	client.UnmarkText()
	tt.Frame()
	if state.Composing() || state.Markdown() != "xc" {
		t.Fatalf("unexpected replacement result: %q", state.Markdown())
	}
}
