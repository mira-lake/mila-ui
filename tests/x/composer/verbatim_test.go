package composer_test

import (
	"strings"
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

	// Verify atomic two-step Backspace deletion + Escape disarm + synthetic outer pad passthrough.
	st.Text = "12312[[1231]]"
	st.Refresh()
	tt.Frame()
	editor.Focus()
	tt.Frame()
	// Place caret at the trailing edge of [[1231]] ("12312 \u00A0[[1231]]\u00A0" = 16 runes).
	editor.SetTextSelection(16, 16)
	tt.Frame()
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	lo, hi = st.TextSelection()
	if lo != 5 || hi != 13 {
		t.Fatalf("1st Backspace did not arm verbatim pill: sel=(%d,%d), want (5,13)", lo, hi)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	lo, hi = st.TextSelection()
	if lo != 13 || hi != 13 {
		t.Fatalf("Escape did not disarm verbatim pill: sel=(%d,%d), want (13,13)", lo, hi)
	}
	// Arm again and press Backspace a second time to delete the entire pill atomically.
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	if st.Text != "12312" {
		t.Fatalf("2nd Backspace did not delete armed verbatim pill: Text=%q, want %q", st.Text, "12312")
	}

	// Backspace immediately before a touching verbatim pill deletes the preceding char cleanly through outer pad.
	st.Text = "12312[[1231]]"
	st.Refresh()
	tt.Frame()
	// Caret after "12312 " (before leading inner pad of [[1231]]): display index 6.
	editor.SetTextSelection(6, 6)
	tt.Frame()
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	if st.Text != "1231[[1231]]" {
		t.Fatalf("Backspace before touching verbatim pill = %q, want %q", st.Text, "1231[[1231]]")
	}

	// Delete immediately after a touching verbatim pill deletes the following char cleanly through outer pad.
	st.Text = "[[1231]]12312"
	st.Refresh()
	tt.Frame()
	// Display is "\u00A0[[1231]]\u00A0 12312": pillRuneEnd is 10, right before synthetic outer space at 10.
	editor.SetTextSelection(10, 10)
	tt.Frame()
	tt.Key(0, ui.KeyDelete)
	tt.Frame()
	if st.Text != "[[1231]]2312" {
		t.Fatalf("Delete after touching verbatim pill = %q, want %q", st.Text, "[[1231]]2312")
	}
}

func TestComposerWrapSelectionVerbatimRejectsInvalidSelections(t *testing.T) {
	st := composer.NewState()
	defer st.Close()
	var editor *ui.TextAreaElement

	h := testkit.New(t, func() {
		composer.Composer(st, composer.Options{
			SubmitShortcut: composer.SubmitEnter,
			VerbatimWrap:   prop.True,
			OnEditor:       func(ed *ui.TextAreaElement) { editor = ed },
		}).Key("verbatim-reject-test-composer")
	}, testkit.WithSize(720, 480))
	tt := h.Tester
	tt.SetLocale("zh-Hans")

	if editor == nil {
		t.Fatal("OnEditor was not invoked")
	}

	setDraftAndDisplaySel := func(t *testing.T, text string, dispLo, dispHi, wantCanonLo, wantCanonHi int) {
		t.Helper()
		st.Text = text
		st.Refresh()
		tt.Frame()
		editor.Focus()
		tt.Frame()
		editor.SetTextSelection(dispLo, dispHi)
		tt.Frame()
		gotLo, gotHi := st.TextSelection()
		if gotLo != wantCanonLo || gotHi != wantCanonHi {
			t.Fatalf("setup selection for %q display(%d,%d) = canon(%d,%d), want (%d,%d)",
				text, dispLo, dispHi, gotLo, gotHi, wantCanonLo, wantCanonHi)
		}
	}

	t.Run("multiline_selection", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			text   string
			lo, hi int
		}{
			{name: "lf", text: "第一行\n第二行", lo: 0, hi: 7},
			{name: "crlf", text: "line1\r\nline2", lo: 2, hi: 10},
			{name: "cr", text: "line1\rline2", lo: 3, hi: 8},
		} {
			t.Run(tc.name, func(t *testing.T) {
				setDraftAndDisplaySel(t, tc.text, tc.lo, tc.hi, tc.lo, tc.hi)
				st.WrapSelectionVerbatim()
				tt.Frame()
				if st.Text != tc.text {
					t.Fatalf("multiline selection mutated Text = %q, want %q", st.Text, tc.text)
				}
				lo, hi := st.TextSelection()
				if lo != tc.lo || hi != tc.hi {
					t.Fatalf("multiline selection changed selection = (%d,%d), want (%d,%d)", lo, hi, tc.lo, tc.hi)
				}
			})
		}

		// A single-line selection within a multiline draft still wraps cleanly.
		setDraftAndDisplaySel(t, "第一行\n第二行", 4, 7, 4, 7)
		st.WrapSelectionVerbatim()
		tt.Frame()
		if st.Text != "第一行\n[[第二行]]" {
			t.Fatalf("single-line selection inside multiline draft = %q, want %q", st.Text, "第一行\n[[第二行]]")
		}
		plain, spans := composer.ExtractVerbatimSpans(st.Text)
		if plain != "第一行\n第二行" || len(spans) != 1 || spans[0].Content != "第二行" {
			t.Fatalf("ExtractVerbatimSpans(%q) = (%q, %+v)", st.Text, plain, spans)
		}
	})

	t.Run("nested_and_delimited_selections", func(t *testing.T) {
		// Display for "把[[确认删除]]改掉":
		// 0:把 1:' ' 2:\u00A0 3:[ 4:[ 5:确 6:认 7:删 8:除 9:] 10:] 11:\u00A0 12:' ' 13:改 14:掉
		const asciiBlock = "把[[确认删除]]改掉"
		for _, tc := range []struct {
			name                string
			text                string
			dispLo, dispHi      int
			wantCanonLo, wantHi int
		}{
			{name: "caret_inside_ascii_block", text: asciiBlock, dispLo: 7, dispHi: 7, wantCanonLo: 5, wantHi: 5},
			{name: "selection_inside_ascii_block", text: asciiBlock, dispLo: 5, dispHi: 7, wantCanonLo: 3, wantHi: 5},
			{name: "selection_overlapping_left", text: asciiBlock, dispLo: 0, dispHi: 7, wantCanonLo: 0, wantHi: 5},
			{name: "selection_overlapping_right", text: asciiBlock, dispLo: 7, dispHi: 15, wantCanonLo: 5, wantHi: 11},
			{name: "selection_enclosing_block", text: asciiBlock, dispLo: 0, dispHi: 15, wantCanonLo: 0, wantHi: 11},
			{name: "caret_inside_fullwidth_block", text: "把【【确认删除】】改掉", dispLo: 7, dispHi: 7, wantCanonLo: 5, wantHi: 5},
			{name: "selection_with_ascii_open", text: "keep [[open token", dispLo: 0, dispHi: 11, wantCanonLo: 0, wantHi: 11},
			{name: "selection_with_ascii_close", text: "keep close]] token", dispLo: 5, dispHi: 12, wantCanonLo: 5, wantHi: 12},
			{name: "selection_with_fullwidth_open", text: "keep 【【open token", dispLo: 0, dispHi: 11, wantCanonLo: 0, wantHi: 11},
			{name: "selection_with_fullwidth_close", text: "keep close】】 token", dispLo: 5, dispHi: 12, wantCanonLo: 5, wantHi: 12},
			{name: "ambiguous_preceding_bracket", text: "arr[0]", dispLo: 4, dispHi: 5, wantCanonLo: 4, wantHi: 5},
			{name: "ambiguous_trailing_bracket", text: "keep a[0] safe", dispLo: 5, dispHi: 9, wantCanonLo: 5, wantHi: 9},
		} {
			t.Run(tc.name, func(t *testing.T) {
				setDraftAndDisplaySel(t, tc.text, tc.dispLo, tc.dispHi, tc.wantCanonLo, tc.wantHi)
				st.WrapSelectionVerbatim()
				tt.Frame()
				if st.Text != tc.text {
					t.Fatalf("invalid wrap mutated Text = %q, want %q", st.Text, tc.text)
				}
				lo, hi := st.TextSelection()
				if lo != tc.wantCanonLo || hi != tc.wantHi {
					t.Fatalf("invalid wrap changed selection = (%d,%d), want (%d,%d)", lo, hi, tc.wantCanonLo, tc.wantHi)
				}
			})
		}

		// Wrapping a disjoint selection next to an existing span succeeds cleanly.
		// Display for "[[alpha]] beta": "\u00A0[[alpha]]\u00A0 beta" (len 16; "beta" at 12..16, canon 10..14).
		setDraftAndDisplaySel(t, "[[alpha]] beta", 12, 16, 10, 14)
		st.WrapSelectionVerbatim()
		tt.Frame()
		if st.Text != "[[alpha]] [[beta]]" {
			t.Fatalf("disjoint wrap = %q, want %q", st.Text, "[[alpha]] [[beta]]")
		}
		plain, spans := composer.ExtractVerbatimSpans(st.Text)
		if plain != "alpha beta" || len(spans) != 2 || spans[0].Content != "alpha" || spans[1].Content != "beta" {
			t.Fatalf("ExtractVerbatimSpans(%q) = (%q, %+v)", st.Text, plain, spans)
		}
	})

	t.Run("fullwidth_and_ascii_empty_block_caret", func(t *testing.T) {
		// Display for "改成[[]]" and "改成【【】】":
		// 0:改 1:成 2:' ' 3:\u00A0 4:open0 5:open1 6:close0 7:close1 8:\u00A0
		// Display index 6 sits between opening and closing delimiters (canon index 4).
		for _, tc := range []struct {
			name string
			text string
		}{
			{name: "ascii_empty", text: "改成[[]]"},
			{name: "fullwidth_empty", text: "改成【【】】"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				setDraftAndDisplaySel(t, tc.text, 6, 6, 4, 4)
				st.WrapSelectionVerbatim()
				tt.Frame()
				if st.Text != tc.text {
					t.Fatalf("empty block caret mutated Text = %q, want %q", st.Text, tc.text)
				}
				lo, hi := st.TextSelection()
				if lo != 4 || hi != 4 {
					t.Fatalf("empty block caret moved to (%d,%d), want (4,4)", lo, hi)
				}
			})
		}
	})
}

func TestComposerVerbatimEditBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name, draft string
		lo, hi      int
		input       string
		paste       bool
		want        string
		caret       int
	}{
		{"paste replacement", "README", 0, 6, "[[README", true, "[[README", 8},
		{"paste insertion", "README", 0, 0, "[[", true, "[[]]README", 2},
		{"paste over padding", "[[x]]", 0, 1, "[[", true, "[[[[x]]", 2},
		{"typed replacement", "README", 0, 6, "[[README", false, "[[README", 8},
		{"partial replacement", "文AA", 1, 2, "A[[", true, "文A[[A", 4},
		{"mixed openers", "[【", 2, 2, "【", false, "[【【", 3},
		{"insert before existing opener", "[abc]", 0, 0, "[", false, "[[abc]", 1},
		{"insert after existing opener", "[abc]", 1, 1, "[", false, "[[]]abc]", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := composer.NewState()
			defer st.Close()
			st.Text = tc.draft
			var editor *ui.TextAreaElement
			tt := testkit.New(t, func() {
				composer.Composer(st, composer.Options{
					VerbatimWrap: prop.True,
					OnEditor:     func(ed *ui.TextAreaElement) { editor = ed },
				})
			}, testkit.WithSize(720, 480)).Tester
			editor.Focus()
			tt.Frame()
			editor.SetTextSelection(tc.lo, tc.hi)
			if tc.paste {
				tt.SetClipboard(tc.input)
				tt.Key(ui.Ctrl, ui.KeyV)
			} else {
				tt.Type(tc.input)
			}
			tt.Frame()
			lo, hi := st.TextSelection()
			if st.Text != tc.want || lo != tc.caret || hi != tc.caret {
				t.Fatalf("draft %q, selection (%d,%d), want %q at %d", st.Text, lo, hi, tc.want, tc.caret)
			}
		})
	}
}

func TestVerbatimContextMenuPasteReplacement(t *testing.T) {
	st := composer.NewState()
	defer st.Close()
	st.ReplaceDraft("README")
	tt := testkit.NewToolbar(t, 640, 360, false, func() {
		composer.Composer(st, composer.Options{VerbatimWrap: prop.True})
	})
	tt.SetClipboard("[[README")
	click(t, tt, "Message composer")
	tt.Key(ui.Cmd, ui.KeyA)
	if err := tt.RightClick("Message composer"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Paste"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if lo, hi := st.TextSelection(); st.Text != "[[README" || lo != 8 || hi != 8 {
		t.Fatalf("paste produced %q with selection (%d,%d)", st.Text, lo, hi)
	}
}

func TestEditorVerbatimCommands(t *testing.T) {
	const text = "12312[[1231]]"
	for _, mode := range []string{"copy", "cut", "block", "edge"} {
		t.Run(mode, func(t *testing.T) {
			f := newCompletionInputTest(t)
			f.opts.VerbatimWrap = prop.True
			f.state.ReplaceDraft(text)
			f.remount()
			click(t, f.Harness, "Message composer")
			switch mode {
			case "copy", "cut":
				f.Key(ui.Cmd, ui.KeyA)
				f.Command(mode)
				if got := f.Clipboard(); got != text {
					t.Fatalf("clipboard %q", got)
				}
				if mode == "copy" {
					f.Frame()
					if lo, hi := f.state.TextSelection(); lo != 0 || hi != len(text) {
						t.Fatalf("copy selection %d..%d", lo, hi)
					}
					return
				}
			case "block":
				f.editor.SetTextSelection(16, 16)
				f.Key(0, ui.KeyBackspace)
				f.Key(0, ui.KeyBackspace)
			case "edge":
				f.editor.SetTextSelection(6, 6)
				f.Key(0, ui.KeyBackspace)
			}
			if f.state.Text == text {
				t.Fatal("no deletion")
			}
			f.Key(ui.Cmd, ui.KeyZ)
			if f.state.Text != text {
				t.Fatalf("undo %q", f.state.Text)
			}
		})
	}
}

func TestVerbatimEditHistory(t *testing.T) {
	for _, tc := range []struct {
		mode, token, text, replacement string
		lo, hi                         int
	}{
		{"long", "", "a[[x]]b", "completely longer replacement text", 0, 11},
		{"equal", "", "a[[x]]b", "1234567890123", 0, 11},
		{"delimiter", "", "a[[x]]", "yyyyy", 7, 8},
		{"mixed", "@alpha.go", "a[[word]]b", "x", 12, 26},
		{"shrink", "@dir/alpha.go", "x[[v]]", "", 18, 18},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			f := newCompletionInputTest(t)
			f.opts.VerbatimWrap = prop.True
			full := ui.NewSignal(tc.mode == "shrink")
			f.opts.Completion.DisableShortRefs = full.Get
			text := tc.text
			var refs []composer.Reference
			if tc.token != "" {
				text = tc.token + " " + text
				refs = []composer.Reference{{ID: "a", Trigger: composer.TriggerMention, Token: tc.token, FullToken: tc.token, RuneEnd: len(tc.token)}}
			}
			f.state.ReplaceDraftWithReferences(text, refs)
			f.remount()
			click(t, f.Harness, "Message composer")
			f.editor.SetTextSelection(tc.lo, tc.hi)
			if tc.mode == "shrink" {
				f.batch(func() { full.Set(false) }, func() { f.Key(0, ui.KeyBackspace) })
			} else {
				f.Type(tc.replacement)
			}
			edited := f.state.Text
			want := tc.replacement
			switch tc.mode {
			case "mixed":
				want = "@alpha.go x"
			case "shrink":
				want = "@alpha.go [[v]]"
			case "delimiter":
				want = "a[[x]yyyyy"
			}
			if edited != want {
				t.Fatalf("edit %q, want %q", edited, want)
			}
			check := func(want string) {
				t.Helper()
				got := f.state.References()
				if f.state.Text != want || len(got) != len(refs) || len(got) > 0 && got[0].ID != "a" {
					t.Fatalf("got %q refs %+v, want %q", f.state.Text, got, want)
				}
				f.Key(ui.Cmd, ui.KeyA)
				f.Key(ui.Cmd, ui.KeyC)
				if f.Clipboard() != want {
					t.Fatalf("clipboard %q", f.Clipboard())
				}
			}
			f.Key(ui.Cmd, ui.KeyZ)
			check(text)
			f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
			check(edited)
			f.Key(ui.Cmd, ui.KeyZ)
			check(text)
		})
	}
}

func TestAtomicReferenceHistory(t *testing.T) {
	f := newCompletionInputTest(t)
	click(t, f.Harness, "Message composer")
	f.Type("@a")
	f.Frame()
	f.Key(0, ui.KeyEnter)
	f.Frame()
	f.Type("tail")
	f.editor.SetTextSelection(12, 12)
	f.Key(0, ui.KeyBackspace)
	f.Frame()
	f.Key(0, ui.KeyBackspace)
	f.Frame()
	check := func(want string, n int) {
		t.Helper()
		if f.state.Text != want || len(f.state.References()) != n {
			t.Fatalf("draft %q refs %v, want %q", f.state.Text, f.state.References(), want)
		}
	}
	check("tail", 0)
	f.Key(ui.Cmd, ui.KeyZ)
	check("@alpha.go tail", 1)
	f.Key(ui.Cmd, ui.KeyZ)
	check("@alpha.go ", 1)
	f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	check("@alpha.go tail", 1)
	f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	check("tail", 0)
}

func TestVerbatimClipboardKeys(t *testing.T) {
	const text = "123[[456]]"
	for _, mode := range []string{"copy", "cut", "readonly"} {
		t.Run(mode, func(t *testing.T) {
			f := newCompletionInputTest(t)
			f.opts.VerbatimWrap = prop.True
			f.opts.ReadOnly = prop.Flag(mode == "readonly")
			f.state.ReplaceDraft(text)
			f.remount()
			click(t, f.Harness, "Message composer")
			f.Key(ui.Cmd, ui.KeyA)
			if mode == "readonly" {
				f.SetClipboard("kept")
				seen := false
				f.editor.ObserveInput(func(ev ui.InputEvent) {
					if ev.Kind == ui.InputCommand {
						seen = true
						if lo, hi := f.editor.TextSelection(); lo == hi {
							t.Error("selection collapsed during cut")
						}
					}
				})
				f.Command("cut")
				if !seen || f.Clipboard() != "kept" || f.state.Text != text {
					t.Fatalf("command %t clipboard %q draft %q", seen, f.Clipboard(), f.state.Text)
				}
				return
			}
			if ui.Cmd != ui.Ctrl {
				t.Skip("CUA shortcuts")
			}
			if mode == "copy" {
				f.Key(ui.Ctrl, ui.KeyInsert)
			} else {
				f.Key(ui.Shift, ui.KeyDelete)
			}
			if f.Clipboard() != text {
				t.Fatalf("clipboard %q", f.Clipboard())
			}
			if mode == "cut" {
				if f.state.Text != "" {
					t.Fatalf("cut %q", f.state.Text)
				}
				f.Key(ui.Cmd, ui.KeyZ)
				if f.state.Text != text {
					t.Fatalf("undo %q", f.state.Text)
				}
			}
		})
	}
}

func TestVerbatimHistoryAcrossProseEdits(t *testing.T) {
	const count = 36
	f := newCompletionInputTest(t)
	f.opts.VerbatimWrap = prop.True
	initial := "a[[x]]b " + strings.Repeat("t", count+1) + "[[v]]"
	f.state.ReplaceDraft(initial)
	f.remount()
	click(t, f.Harness, "Message composer")
	f.editor.SetTextSelection(0, 11)
	f.Type("Q")
	for i := count + 1; i > 1; i-- {
		f.editor.SetTextSelection(i+3, i+3)
		f.Key(0, ui.KeyBackspace)
	}
	if f.state.Text != "Q t[[v]]" {
		t.Fatalf("after deletion %q", f.state.Text)
	}
	for range count + 1 {
		f.Key(ui.Cmd, ui.KeyZ)
	}
	if f.state.Text != initial {
		t.Fatalf("undo %q", f.state.Text)
	}
	for range count + 1 {
		f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	}
	if f.state.Text != "Q t[[v]]" {
		t.Fatalf("redo %q", f.state.Text)
	}
}

func TestDockReferenceHistory(t *testing.T) {
	f := newCompletionInputTest(t)
	f.opts.Dock.ShowReferences = prop.True
	changes := 0
	f.opts.OnTextChange = func(string) { changes++ }
	f.state.ReplaceDraftWithReferences("say @abc now", []composer.Reference{{ID: "abc", Trigger: composer.TriggerMention, Token: "@abc", RuneStart: 4, RuneEnd: 8}})
	f.remount()
	click(t, f.Harness, "Message composer")
	f.Key(ui.Cmd, ui.KeyEnd)
	f.Type("!!")
	f.Frame()
	changes = 0
	click(t, f.Harness, "Remove abc")
	if f.state.Text != "say now!!" || changes != 1 {
		t.Fatalf("after remove %q, changes %d", f.state.Text, changes)
	}
	f.Key(ui.Cmd, ui.KeyZ)
	if f.state.Text != "say @abc now!!" || len(f.state.References()) != 1 {
		t.Fatalf("after undo %q, refs %+v", f.state.Text, f.state.References())
	}
}

func TestDockHistoryAfterVerbatimToggle(t *testing.T) {
	f := newCompletionInputTest(t)
	wrap := ui.NewSignal(false)
	f.opts.VerbatimWrap = wrap.Get
	f.opts.Dock.ShowReferences = prop.True
	var atChange int
	f.opts.OnTextChange = func(text string) {
		if text == "[[keep]]" {
			f.editor.SetTextSelection(0, 100)
			_, atChange = f.editor.TextSelection()
		}
	}
	f.state.ReplaceDraftWithReferences("@abc [[keep]]", []composer.Reference{{ID: "abc", Trigger: composer.TriggerMention, Token: "@abc", RuneEnd: 4}})
	f.remount()
	wrap.Set(true)
	f.Frame()
	click(t, f.Harness, "Remove abc")
	f.editor.SetTextSelection(0, 100)
	if _, end := f.editor.TextSelection(); end != atChange {
		t.Errorf("display length in callback %d, after frame %d", atChange, end)
	}
	f.Key(ui.Cmd, ui.KeyZ)
	if f.state.Text != "@abc [[keep]]" || len(f.state.References()) != 1 {
		t.Fatalf("undo %q", f.state.Text)
	}
	f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	if f.state.Text != "[[keep]]" || len(f.state.References()) != 0 {
		t.Fatalf("redo %q", f.state.Text)
	}
}
