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

func TestRichSyncInterruptedByLoad(t *testing.T) {
	for _, switchMode := range []bool{false, true} {
		var state markdowneditor.State
		state.SetMarkdown("old")
		doc := state.Document()
		version := doc.Version()
		state.SetMode(markdowneditor.ModeSource)
		state.SourceState().Insert("X")
		testkit.New(t, func() {
			ui.Watch(doc.Version, func(next, _ uint64) {
				if next != version {
					state.SetMarkdown("new")
				}
			})
		})
		if switchMode {
			state.SetMode(markdowneditor.ModeRich)
		} else {
			state.Document()
		}
		if state.Markdown() != "new" || state.Dirty() || state.Document().Text().PlainText() != "new" || state.Mode() != markdowneditor.ModeSource {
			t.Errorf("switch=%v mode=%v text=%q dirty=%v", switchMode, state.Mode(), state.Markdown(), state.Dirty())
		}
	}
}

func TestRichReplacementOnRebuild(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("abc")
	label := ui.NewSignal("before")
	var change string
	tt := mountEditor(t, theme.AppearanceLight, &state, markdowneditor.Options{Label: prop.Str("Draft"), Placeholder: label.Get, OnChange: func(s string) { change = s }}, 940, 500)
	focus(t, tt, "Draft")
	tt.TextInputState().Client.SetMarkedText(&ui.TextInputRange{End: 2}, "x", ui.TextInputRange{Start: 1, End: 1})
	tt.Frame()
	label.Set("after")
	tt.Frame()
	tt.Frame()
	if state.Markdown() != "xc" || change != "xc" || state.Composing() {
		t.Fatalf("replacement %q change %q", state.Markdown(), change)
	}
	state.Undo()
	if state.Markdown() != "abc" || state.CanUndo() {
		t.Fatal("replacement did not undo as a single edit")
	}
}

func TestRichTypingFormatDuringComposition(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("abc")
	tt := mountEditor(t, theme.AppearanceLight, &state, markdowneditor.Options{Label: prop.Str("Draft"), OnSave: func(s string) { t.Errorf("saved %q", s) }}, 940, 500)
	focus(t, tt, "Draft")
	state.Document().SetSelection(0, 1)
	tt.Compose("zh", 2)
	tt.Frame()
	tt.Frame()
	state.Document().ToggleBold()
	tt.Frame()
	if _, marked := tt.TextInputState().Client.MarkedRange(); !marked || !state.Composing() {
		t.Errorf("native mark=%v composing=%v", marked, state.Composing())
	}
	tt.Key(ui.Cmd, ui.KeyS)
}

func TestSourceCompositionEnd(t *testing.T) {
	for _, end := range []string{"unmark", "blur", "replace", "readonly", "load"} {
		t.Run(end, func(t *testing.T) {
			var state markdowneditor.State
			state.SetMode(markdowneditor.ModeSource)
			state.SetMarkdown("abc")
			ro := ui.NewSignal(false)
			var changes []string
			tt := testkit.New(t, func() {
				ui.Button("Outside")
				markdowneditor.MarkdownEditor(&state, markdowneditor.Options{
					Label: prop.Str("Draft"), ReadOnly: ro.Get,
					OnChange: func(s string) {
						if !state.Composing() {
							changes = append(changes, s)
						}
					},
				})
			}, testkit.WithSize(940, 500)).Tester
			tt.Frame()
			focus(t, tt, "Draft")
			tt.Compose("中", 1)
			tt.Frame()
			want := "中abc"
			switch end {
			case "unmark":
				tt.TextInputState().Client.UnmarkText()
			case "blur":
				tt.TextInputState().Client.UnmarkText()
				focus(t, tt, "Outside")
			case "replace":
				tt.Type("文")
				want = "文abc"
			case "readonly":
				ro.Set(true)
				want = "abc"
			case "load":
				tt.TextInputState().Client.UnmarkText()
				state.SetMarkdown("new")
				want = "new"
			}
			tt.Frame()
			tt.Frame()
			if state.Markdown() != want || state.Composing() {
				t.Fatalf("text=%q, composing=%t", state.Markdown(), state.Composing())
			}
			if end == "readonly" || end == "load" {
				if len(changes) != 0 || state.Dirty() {
					t.Errorf("discarded change %q", changes)
				}
			} else if len(changes) != 1 || changes[0] != want {
				t.Errorf("committed changes %q, want %q once", changes, want)
			}
		})
	}
}
