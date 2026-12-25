package composer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestComposerVerbatimWrapAndExtraction(t *testing.T) {
	st := composer.NewState()
	defer st.Close()
	var editor *ui.TextAreaElement
	var submitted composer.SubmitEvent

	h := testkit.New(t, func() {
		composer.Composer(st, composer.Options{
			SubmitShortcut: composer.SubmitEnter,
			VerbatimWrap:   prop.True,
			OnEditor:       func(ed *ui.TextAreaElement) { editor = ed },
			Toolbar: composer.ToolbarOptions{
				Actions: func() []composer.ToolbarAction {
					return []composer.ToolbarAction{
						composer.KeepVerbatimAction("Translation"),
					}
				},
			},
			OnSubmit: func(ev composer.SubmitEvent) {
				submitted = ev
			},
		}).Key("verbatim-test-composer")
	}, testkit.WithSize(720, 480))
	tt := h.Tester
	tt.SetLocale("zh-Hans")

	if editor == nil {
		t.Fatal("OnEditor was not invoked")
	}

	// Inserting an empty verbatim block places caret between [[ and ]].
	st.Text = "把标题改成 "
	st.Refresh()
	tt.Frame()
	n := len([]rune(st.Text))
	editor.SetTextSelection(n, n)
	tt.Frame()

	st.WrapSelectionVerbatim()
	tt.Frame()
	if st.Text != "把标题改成 [[]]" {
		t.Fatalf("Text after WrapSelectionVerbatim = %q, want %q", st.Text, "把标题改成 [[]]")
	}
	lo, hi := st.TextSelection()
	if lo != 8 || hi != 8 {
		t.Fatalf("caret after WrapSelectionVerbatim = (%d, %d), want (8, 8)", lo, hi)
	}

	// Selecting existing text wraps it and places caret after closing ]].
	st.Text = "把按钮改成确认删除即可"
	st.Refresh()
	tt.Frame()
	editor.SetTextSelection(5, 9)
	tt.Frame()
	st.WrapSelectionVerbatim()
	tt.Frame()
	if st.Text != "把按钮改成[[确认删除]]即可" {
		t.Fatalf("Text after wrapping selection = %q", st.Text)
	}

	plain, spans := composer.ExtractVerbatimSpans(st.Text)
	if plain != "把按钮改成确认删除即可" {
		t.Fatalf("plain = %q", plain)
	}
	if len(spans) != 1 || spans[0].Content != "确认删除" || plain[spans[0].PlainStart:spans[0].PlainEnd] != "确认删除" {
		t.Fatalf("unexpected extracted spans: %+v", spans)
	}

	// Verify real live typing of "[[" auto-pairs into "[[]]" with caret inside.
	st.Text = ""
	st.Refresh()
	tt.Frame()
	editor.Focus()
	tt.Frame()
	tt.Type("改成[[")
	tt.Frame()
	if st.Text != "改成[[]]" {
		t.Fatalf("Text after typing [[ = %q, want %q", st.Text, "改成[[]]")
	}
	lo, hi = st.TextSelection()
	if lo != 4 || hi != 4 {
		t.Fatalf("caret after typing [[ = (%d, %d), want (4, 4)", lo, hi)
	}
	tt.Type("确认删除")
	tt.Frame()
	if st.Text != "改成[[确认删除]]" {
		t.Fatalf("Text after typing inside auto-paired block = %q, want %q", st.Text, "改成[[确认删除]]")
	}

	// Move cursor past closing brackets and continue typing normal text.
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	tt.Type("即可")
	tt.Frame()
	if st.Text != "改成[[确认删除]]即可" {
		t.Fatalf("Text after moving past ]] = %q, want %q", st.Text, "改成[[确认删除]]即可")
	}

	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if submitted.Text != "改成[[确认删除]]即可" {
		t.Fatalf("submitted.Text = %q, want %q", submitted.Text, "改成[[确认删除]]即可")
	}
}
