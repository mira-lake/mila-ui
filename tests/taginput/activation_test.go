package taginput_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/taginput"
)

func TestChoiceUsesHostDraft(t *testing.T) {
	for _, option := range []string{"x,", "extra"} {
		t.Run(option, func(t *testing.T) {
			state := taginput.NewState("")
			values := ui.NewSignalFunc([]string(nil), nil)
			var changes [][]string
			var reads []string
			h := testkit.New(t, func() {
				taginput.Input(state, values, taginput.Options{
					Label: prop.Str("Tags"),
					Comma: true,
					Suggestions: func() []string {
						d := state.Draft.Get()
						reads = append(reads, d)
						if d == "x" {
							return []string{option}
						}
						return nil
					},
					OnChange: func(v []string) { changes = append(changes, v) },
				})
			}, testkit.WithSize(420, 240))
			h.SetLocale("en")
			h.MustClick("Tags")
			h.Type("x")
			h.MustClick(option)
			h.SettleFrames(2)
			for _, text := range reads {
				if text != "" && text != "x" {
					t.Errorf("directory saw unexpected draft %q", text)
				}
			}
			want := []string{option}
			if !slices.Equal(values.Peek(), want) || len(changes) != 1 || !slices.Equal(changes[0], want) || state.Draft.Peek() != "" {
				t.Fatalf("values=%q changes=%q draft=%q", values.Peek(), changes, state.Draft.Peek())
			}
			h.Command("undo")
			if state.Draft.Peek() != "x" {
				t.Fatalf("undo restored %q, want query", state.Draft.Peek())
			}
			h.Command("redo")
			if state.Draft.Peek() != "" || len(changes) != 1 {
				t.Fatalf("redo restored %q, changes=%q", state.Draft.Peek(), changes)
			}
		})
	}
}

func TestChoiceRespectsHostCallback(t *testing.T) {
	for _, replacement := range []string{"", "e", "fresh"} {
		t.Run("replace-"+replacement, func(t *testing.T) {
			state := taginput.NewState("")
			values := ui.NewSignalFunc([]string(nil), nil)
			calls := 0
			h := testkit.New(t, func() {
				var next ui.Element
				taginput.Input(state, values, taginput.Options{
					Label:       prop.Str("Tags"),
					Suggestions: func() []string { return []string{"beta", "delta"} },
					OnChange: func(v []string) {
						calls++
						if !slices.Equal(v, []string{"beta"}) || state.Draft.Peek() != "" {
							t.Errorf("values=%q draft=%q on selection", v, state.Draft.Peek())
						}
						values.Set(nil)
						state.Draft.Set(replacement)
						next.Focus()
					},
				})
				next = ui.Button("Next")
			}, testkit.WithSize(420, 240))
			h.MustClick("Tags")
			h.Type("e")
			h.Key(0, ui.KeyEnter)
			h.SettleFrames(2)
			if calls != 1 || len(values.Peek()) != 0 || state.Draft.Peek() != replacement || !h.Focused("Next") {
				t.Fatalf("calls=%d values=%q draft=%q focused next=%t", calls, values.Peek(), state.Draft.Peek(), h.Focused("Next"))
			}
			h.MustClick("Tags")
			if !h.Focused("Tags") {
				t.Fatal("click did not return focus to the editor")
			}
			h.Key(0, ui.KeyEnd)
			h.Type("!")
			if got := state.Draft.Peek(); got != replacement+"!" {
				t.Fatalf("editor continued from wrong draft: %q", got)
			}
		})
	}
}

func TestChoiceClosesUntilNewInput(t *testing.T) {
	for _, query := range []string{"e", ""} {
		t.Run("query-"+query, func(t *testing.T) {
			f := newIMEField(t, taginput.Options{Suggestions: func() []string { return []string{"beta", "delta"} }})
			if query != "" {
				f.Type(query)
			} else {
				f.Key(0, ui.KeyDown)
			}
			f.MustClick("beta")
			f.SettleFrames(2)
			f.check(t, "", 1, "alpha", "beta")
			if _, open := f.AccessByRole(ui.RoleList, ""); open || !f.Focused("Tags") {
				t.Errorf("popup open=%t editor focused=%t", open, f.Focused("Tags"))
			}
			f.Key(0, ui.KeyEnter)
			f.check(t, "", 1, "alpha", "beta")
			f.Type("d")
			f.Key(0, ui.KeyEnter)
			f.check(t, "", 2, "alpha", "beta", "delta")
		})
	}
}

func TestNativeCommaComposition(t *testing.T) {
	f := newIMEField(t, taginput.Options{Comma: true})
	f.Type("beta")
	client := f.Tester.TextInputState().Client
	client.SetMarkedText(nil, ",", ui.TextInputRange{Start: 1, End: 1})
	client.ReplaceText(nil, ",")
	f.Frame()
	f.check(t, "beta,", 0, "alpha")
	f.Type(",")
	f.check(t, "", 1, "alpha", "beta,")
}

func TestReplacingDraftDuringComposition(t *testing.T) {
	for _, replacement := range []string{"", "other"} {
		t.Run("replace-"+replacement, func(t *testing.T) {
			f := newIMEField(t, taginput.Options{Comma: true})
			f.Type("x")
			f.Compose("xy", 2)
			f.setDraft(replacement)
			if replacement == "" {
				f.KeyPress(0, ui.KeyBackspace)
				f.KeyRelease(0, ui.KeyBackspace)
				if !f.Focused("Remove alpha") {
					t.Fatal("lost Backspace after host clear")
				}
				f.Key(0, ui.KeyEscape)
			}
			f.Key(0, ui.KeyEnd)
			f.Type("z,")
			f.check(t, "", 1, "alpha", replacement+"z")
		})
	}
}

func TestChipPasteDuringComposition(t *testing.T) {
	for _, cmd := range []string{"paste", "pasteAndMatchStyle"} {
		t.Run(cmd, func(t *testing.T) {
			f := newIMEField(t, taginput.Options{Comma: true})
			f.Key(0, ui.KeyBackspace)
			f.Compose("xy", 2)
			f.SetClipboard("beta,")
			if f.Command(cmd) || !f.Focused("Remove alpha") {
				t.Error("chip took paste during composition")
			}
			f.check(t, "", 0, "alpha")
			f.Compose("", 0)
			if !f.Command(cmd) {
				t.Fatal("chip rejected paste after composition")
			}
			f.check(t, "", 1, "alpha", "beta")
		})
	}
}

func TestChoiceDoesNotReserveUserText(t *testing.T) {
	f := newIMEField(t, taginput.Options{Comma: true, Suggestions: func() []string { return []string{"candidate:x,"} }})
	f.Type("candidate:x,")
	f.Key(0, ui.KeyEnter)
	f.check(t, "", 1, "alpha", "candidate:x,")
	f.Type("create:y,")
	f.Key(0, ui.KeyEnter)
	f.check(t, "", 2, "alpha", "candidate:x,", "create:y,")
	f.suggestionsSig.Set(nil)
	f.Frame()
	f.Type("candidate:free,")
	f.check(t, "", 3, "alpha", "candidate:x,", "create:y,", "candidate:free")
	f.Type("clear")
	f.Command("selectAll")
	f.Key(0, ui.KeyBackspace)
	f.check(t, "", 3, "alpha", "candidate:x,", "create:y,", "candidate:free")
}

func TestChipPressWithParentShortcut(t *testing.T) {
	state := taginput.NewState("")
	values := ui.NewSignalFunc([]string{"alpha"}, nil)
	calls := 0
	h := testkit.New(t, func() {
		var next ui.Element
		ui.Column().OnShortcut(ui.Ctrl, ui.KeyK, func() {
			calls++
			next.Focus()
		}).Children(func() {
			taginput.Input(state, values, taginput.Options{Label: prop.Str("Tags")})
			next = ui.Button("Next")
		})
	}, testkit.WithSize(420, 240))
	h.SetLocale("en")
	p := h.MustAccessByRole(ui.RoleButton, "Remove alpha").Bounds.Center()
	h.Press(p, 0)
	h.Key(ui.Ctrl, ui.KeyK)
	h.Release(p)
	if calls != 1 || !h.Focused("Next") || !slices.Equal(values.Peek(), []string{"alpha"}) {
		t.Fatalf("calls=%d next focused=%t values=%q", calls, h.Focused("Next"), values.Peek())
	}
	h.MustClick("Remove alpha")
	if len(values.Peek()) != 0 || !h.Focused("Tags") {
		t.Fatal("fresh click did not remove the chip and return to editing")
	}
}
