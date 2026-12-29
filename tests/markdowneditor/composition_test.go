package markdowneditor_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/richtext"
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
					tt.Frame()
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
	for _, tc := range []struct{ name, want string }{
		{"source", "XYold"}, {"rich", "updated"}, {"load", "new"}, {"lazy", "new"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state markdowneditor.State
			state.SetMarkdown("old")
			doc := state.Document()
			version := doc.Version()
			state.SetMode(markdowneditor.ModeSource)
			state.SourceState().Insert("X")
			testkit.New(t, func() {
				ui.Watch(doc.Version, func(next, _ uint64) {
					if next != version+1 {
						return
					}
					switch tc.name {
					case "source":
						state.SourceState().Insert("Y")
					case "rich":
						doc.SetText(richtext.ParseMarkdown("updated"))
					default:
						state.SetMarkdown("new")
					}
				})
			})
			if tc.name != "lazy" {
				state.SetMode(markdowneditor.ModeRich)
			}
			got := state.Document().Text().PlainText()
			mode := markdowneditor.ModeSource
			if tc.name == "source" || tc.name == "rich" {
				mode = markdowneditor.ModeRich
			}
			if got != tc.want || state.Markdown() != tc.want || state.Dirty() != (tc.want != "new") || state.Mode() != mode {
				t.Fatalf("mode=%v text=%q markdown=%q dirty=%v", state.Mode(), got, state.Markdown(), state.Dirty())
			}
		})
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

func TestRichSameCaretEndsComposition(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("**a**bc")
	var saved string
	tt := mountEditor(t, theme.AppearanceLight, &state, markdowneditor.Options{Label: prop.Str("Draft"), OnSave: func(s string) { saved = s }}, 940, 500)
	focus(t, tt, "Draft")
	doc := state.Document()
	doc.SetSelection(0, 1)
	tt.Compose("zh", 2)
	tt.Frame()
	if !state.Composing() {
		t.Fatal("missing composition")
	}
	doc.SetSelection(doc.Selection())
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyS)
	if _, marked := tt.TextInputState().Client.MarkedRange(); marked || state.Composing() || saved != "bc" {
		t.Errorf("native mark=%v composing=%v saved=%q", marked, state.Composing(), saved)
	}
}

func TestRichDiscardReplacement(t *testing.T) {
	for _, kind := range []string{"cells", "expand", "confirmed"} {
		t.Run(kind, func(t *testing.T) {
			var state markdowneditor.State
			want := "abc"
			if kind == "cells" {
				want = "| a | b |\n| --- | --- |\n| c | d |"
			}
			state.SetMarkdown(want)
			ro := ui.NewSignal(false)
			tt := mountEditor(t, theme.AppearanceLight, &state, markdowneditor.Options{Label: prop.Str("Draft"), ReadOnly: ro.Get}, 940, 500)
			focus(t, tt, "Draft")
			client := tt.TextInputState().Client
			caret := ui.TextInputRange{Start: 1, End: 1}
			switch kind {
			case "cells":
				state.Document().SetSelection(0, 3)
				tt.Compose("x", 1)
			case "expand":
				client.SetMarkedText(&ui.TextInputRange{End: 1}, "x", caret)
				client.SetMarkedText(&ui.TextInputRange{End: 2}, "y", caret)
			case "confirmed":
				client.SetMarkedText(nil, "x", caret)
				client.UnmarkText()
				if state.Markdown() != "xabc" {
					t.Fatal("missing commit")
				}
				client.SetMarkedText(&ui.TextInputRange{Start: 1, End: 2}, "y", caret)
				want = "xabc"
			}
			tt.Frame()
			if !state.Composing() {
				t.Fatal("missing composition")
			}
			ro.Set(true)
			tt.Frame()
			got := state.Markdown()
			if state.Composing() || got != want {
				t.Fatalf("got %q composing=%t want %q", got, state.Composing(), want)
			}
		})
	}
}

func TestSourceCompositionEnd(t *testing.T) {
	for _, end := range []string{"unmark", "unmark-mode", "unmark-readonly", "blur", "replace", "readonly", "load"} {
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
			case "unmark-mode":
				tt.TextInputState().Client.UnmarkText()
				state.SetMode(markdowneditor.ModeRich)
			case "unmark-readonly":
				tt.TextInputState().Client.UnmarkText()
				ro.Set(true)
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

func TestSourcePreservesInterleavedComposition(t *testing.T) {
	for _, preedit := range []string{"zh", "a", "split"} {
		t.Run(preedit, func(t *testing.T) {
			var state markdowneditor.State
			state.SetMode(markdowneditor.ModeSource)
			state.SetMarkdown("abc")
			ro := ui.NewSignal(false)
			var committed []string
			tt := mountEditor(t, theme.AppearanceLight, &state, markdowneditor.Options{Label: prop.Str("Draft"), ReadOnly: ro.Get, OnChange: func(text string) {
				if !state.Composing() {
					committed = append(committed, text)
				}
			}}, 940, 500)
			focus(t, tt, "Draft")
			st := state.SourceState()
			st.Select(0, 1)
			tt.Compose(preedit, len(preedit))
			if preedit == "split" {
				st.Buffer.EndGroup()
				tt.Compose("next", 4)
			} else {
				n := st.Buffer.Len()
				st.Buffer.Edit(editor.Edit{Start: n, End: n, Text: "!"})
			}
			want := state.Markdown()
			ro.Set(true)
			tt.Frame()
			tt.Frame()
			if state.Composing() || state.Markdown() != want || len(committed) != 1 || committed[0] != want {
				t.Fatalf("text=%q committed=%q, want %q once", state.Markdown(), committed, want)
			}
		})
	}
}

func TestRichCompositionReplacementSilent(t *testing.T) {
	for _, action := range []string{"load", "restore", "dismiss", "selection"} {
		t.Run(action, func(t *testing.T) {
			var s markdowneditor.State
			s.SetMarkdown("abc")
			var changes []string
			tt := mountEditor(t, theme.AppearanceLight, &s, markdowneditor.Options{Label: prop.Str("Draft"), OnChange: func(text string) { changes = append(changes, text) }}, 940, 500)
			focus(t, tt, "Draft")
			if action == "selection" {
				tt.Key(ui.Cmd, ui.KeyA)
			}
			tt.Compose("pin", 3)
			tt.Frame()
			changes = nil
			want := "new"
			switch action {
			case "load":
				s.SetMarkdown(want)
			case "restore":
				s.RestoreDraft(want, want)
			case "dismiss", "selection":
				want = "abc"
				s.Dismiss()
			}
			tt.Frame()
			if s.Composing() || s.Dirty() || s.Markdown() != want || len(changes) != 0 {
				t.Fatalf("text=%q changes=%q", s.Markdown(), changes)
			}
		})
	}
}

func TestStandaloneCloseShortcutLeavesCompositionToHost(t *testing.T) {
	for _, mode := range []markdowneditor.Mode{markdowneditor.ModeRich, markdowneditor.ModeSource} {
		t.Run(string(mode), func(t *testing.T) {
			var st markdowneditor.State
			st.SetMode(mode)
			st.SetMarkdown("")
			h := testkit.New(t, func() {
				markdowneditor.MarkdownEditor(&st, markdowneditor.Options{Label: prop.Str("Draft")})
			}, testkit.WithSize(940, 500), testkit.WithReduceMotion(true))
			tt := h.Tester
			tt.Frame()
			focus(t, tt, "Draft")
			tt.Compose("wen", 3)
			tt.Frame()
			tt.Key(ui.Cmd, ui.KeyW)
			tt.Frame()
			if !st.Composing() || tt.TextInputState().Client == nil {
				t.Fatal("shortcut interrupted composition")
			}
			tt.Type("文")
			tt.Frame()
			if st.Markdown() != "文" {
				t.Fatalf("committed %q", st.Markdown())
			}
		})
	}
}

func TestSourceCancelComposition(t *testing.T) {
	for _, action := range []string{"reconversion", "delayed", "transaction"} {
		t.Run(action, func(t *testing.T) {
			var s markdowneditor.State
			s.SetMode(markdowneditor.ModeSource)
			s.SetMarkdown("abc")
			ro := ui.NewSignal(false)
			var final []string
			h := mountEditor(t, theme.AppearanceLight, &s, markdowneditor.Options{
				Label: prop.Str("Draft"), ReadOnly: ro.Get, OnChange: func(v string) {
					if !s.Composing() {
						final = append(final, v)
					}
				},
			}, 940, 500)
			focus(t, h, "Draft")
			st := s.SourceState()
			b := st.Buffer
			want := "abc"
			switch action {
			case "reconversion":
				st.Select(1, 2)
				h.Compose("x", 1)
				h.Frame()
				if !s.Composing() || b.String() != "axc" {
					t.Fatal("first mark")
				}

				st.Buffer.EndGroup()
				h.Compose("b", 1)
				h.Frame()
				if !s.Composing() || b.String() != "abc" {
					t.Fatal("second mark")
				}
			case "delayed":
				busy, resume, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
				first := b.Version() + 1
				defer b.OnEdit(func(_, next editor.Snapshot, _ []editor.Change) {
					if next.Version() == first {
						close(busy)
						<-resume
					}
				})()
				go func() {
					b.Edit(editor.Edit{Start: 3, End: 3, Text: "!"})
					close(done)
				}()
				<-busy
				st.Refresh()
				st.Select(0, 3)
				h.Frame()
				h.Compose("ni", 2)
				h.Frame()
				close(resume)
				<-done
				if !s.Composing() || b.String() != "ni!" {
					t.Fatal("missing preedit")
				}
				want = "abc!"
			case "transaction":
				b.Transact(func() {
					b.Edit(editor.Edit{Start: 3, End: 3, Text: "!"})
					st.Refresh()
					st.Select(0, 0)
					h.Frame()
					h.Compose("ni", 2)
					h.Frame()
				})
				if !s.Composing() || b.String() != "niabc!" {
					t.Fatal("missing preedit")
				}
				want = "niabc!"
			}
			final = nil
			ro.Set(true)
			h.Frame()
			h.Frame()
			if s.Composing() || s.Markdown() != want || s.Dirty() != (action != "reconversion") {
				t.Fatalf("text=%q composing=%v dirty=%v", s.Markdown(), s.Composing(), s.Dirty())
			}
			if action == "transaction" {
				if !b.CanUndo() || len(final) != 1 || final[0] != want {
					t.Fatalf("undo=%v final=%q", b.CanUndo(), final)
				}
			} else if len(final) != 0 {
				t.Fatalf("unexpected changes %q", final)
			}
		})
	}
}
