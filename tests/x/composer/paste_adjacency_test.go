package composer_test

import (
	"fmt"
	"image/color"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func expandSubmittedText(text string, refs []composer.Reference, snippets []composer.PastedSnippet) string {
	byID := make(map[string]string, len(snippets))
	for _, sn := range snippets {
		byID[sn.ID] = sn.Text
	}
	runes := []rune(text)
	var out strings.Builder
	cursor := 0
	for _, ref := range refs {
		if ref.Trigger != composer.TriggerAttachment || ref.RuneStart < cursor || ref.RuneEnd > len(runes) {
			continue
		}
		body, ok := byID[ref.ID]
		if !ok {
			continue
		}
		out.WriteString(string(runes[cursor:ref.RuneStart]))
		out.WriteString(body)
		cursor = ref.RuneEnd
	}
	out.WriteString(string(runes[cursor:]))
	return out.String()
}

func makePastePayload(prefix string, lines int) string {
	var b strings.Builder
	for i := range lines {
		fmt.Fprintf(&b, "%s_line_%02d\n", prefix, i+1)
	}
	return b.String()
}

func TestAdjacentPasteFidelityFrameAndBatch(t *testing.T) {
	pythonPart1 := "def compute(items):\n" +
		"    total = 0\n" +
		"    for item in items:\n" +
		"        if item > 0:\n" +
		"            total += item\n" +
		"            # keep indent\n" +
		"            # line 7\n" +
		"            # line 8\n" +
		"            # line 9\n" +
		"            # line 10\n"
	pythonPart2 := "        else:\n" +
		"            total -= 1\n" +
		"    return total\n" +
		"# tail 4\n# tail 5\n# tail 6\n# tail 7\n# tail 8\n# tail 9\n# tail 10\n"

	yamlPart1 := "services:\n" +
		"  worker:\n" +
		"    image: alpine:3.20\n" +
		"    environment:\n" +
		"      - MODE=strict\n" +
		"      - LOG=info\n" +
		"      - RETRY=3\n" +
		"      - QUEUE=main\n" +
		"      - TRACE=0\n" +
		"      - PORT=8080\n"
	yamlPart2 := "    volumes:\n" +
		"      - ./data:/data\n" +
		"      - ./cfg:/cfg\n" +
		"      - ./tmp:/tmp\n" +
		"      - ./log:/log\n" +
		"      - ./bin:/bin\n" +
		"      - ./run:/run\n" +
		"      - ./var:/var\n" +
		"      - ./opt:/opt\n" +
		"      - ./etc:/etc\n"

	for _, locale := range []struct {
		code   string
		editor string
		tokens func(n int) string
	}{
		{"zh", "消息输入框", func(n int) string {
			var b strings.Builder
			for i := 1; i <= n; i++ {
				fmt.Fprintf(&b, "[粘贴%d]", i)
			}
			return b.String()
		}},
		{"en", "Message composer", func(n int) string {
			var b strings.Builder
			for i := 1; i <= n; i++ {
				fmt.Fprintf(&b, "[Paste %d]", i)
			}
			return b.String()
		}},
	} {
		t.Run(locale.code+"/two_pastes_per_frame_python", func(t *testing.T) {
			st := composer.NewState()
			var sent composer.SubmitEvent
			tt := attachHarness(t, st, composer.Options{
				SubmitShortcut: composer.SubmitEnter,
				OnSubmit:       func(ev composer.SubmitEvent) { sent = ev },
			})
			tt.SetLocale(locale.code)
			tt.Frame()

			click(t, tt, locale.editor)
			tt.SetClipboard(pythonPart1)
			tt.Key(ui.Cmd, ui.KeyV)
			tt.Frame()
			tt.SetClipboard(pythonPart2)
			tt.Key(ui.Cmd, ui.KeyV)
			tt.Frame()

			wantText := locale.tokens(2)
			if st.Text != wantText {
				t.Fatalf("canonical text = %q, want %q", st.Text, wantText)
			}
			if a, b := st.TextSelection(); a != b || b != utf8.RuneCountInString(wantText) {
				t.Fatalf("caret = [%d,%d], want %d", a, b, utf8.RuneCountInString(wantText))
			}

			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			expanded := expandSubmittedText(sent.Text, sent.References, sent.PastedSnippets)
			if want := pythonPart1 + pythonPart2; expanded != want {
				t.Fatalf("expanded Python mismatch:\ngot:\n%q\nwant:\n%q", expanded, want)
			}
		})

		t.Run(locale.code+"/two_pastes_same_frame_batch_yaml", func(t *testing.T) {
			st := composer.NewState()
			tt := attachHarness(t, st, composer.Options{})
			tt.SetLocale(locale.code)
			tt.Frame()

			s1 := st.AddPastedSnippet(yamlPart1)
			s2 := st.AddPastedSnippet(yamlPart2)
			st.QueueAttachmentAnchor(s1.ID, "paste", s1.Preview)
			st.QueueAttachmentAnchor(s2.ID, "paste", s2.Preview)
			tt.Frame()

			wantText := locale.tokens(2)
			if st.Text != wantText {
				t.Fatalf("same-frame batch text = %q, want %q", st.Text, wantText)
			}
			expanded := expandSubmittedText(st.Text, st.References(), st.PastedSnippets())
			if want := yamlPart1 + yamlPart2; expanded != want {
				t.Fatalf("expanded YAML mismatch:\ngot:\n%q\nwant:\n%q", expanded, want)
			}
		})

		t.Run(locale.code+"/ten_pastes_per_frame_and_batch", func(t *testing.T) {
			for _, batched := range []bool{false, true} {
				mode := "per_frame"
				if batched {
					mode = "same_frame_batch"
				}
				t.Run(mode, func(t *testing.T) {
					st := composer.NewState()
					tt := attachHarness(t, st, composer.Options{})
					tt.SetLocale(locale.code)
					tt.Frame()
					click(t, tt, locale.editor)

					var wantExpanded strings.Builder
					for i := 1; i <= 10; i++ {
						body := makePastePayload(fmt.Sprintf("chunk_%02d", i), 10)
						wantExpanded.WriteString(body)
						if batched {
							sn := st.AddPastedSnippet(body)
							st.QueueAttachmentAnchor(sn.ID, "paste", sn.Preview)
						} else {
							tt.SetClipboard(body)
							tt.Key(ui.Cmd, ui.KeyV)
							tt.Frame()
						}
					}
					if batched {
						tt.Frame()
					}

					wantText := locale.tokens(10)
					if st.Text != wantText {
						t.Fatalf("10 pastes canonical text = %q, want %q", st.Text, wantText)
					}
					if got := len(st.References()); got != 10 {
						t.Fatalf("references len = %d, want 10", got)
					}
					if got := len(st.PastedSnippets()); got != 10 {
						t.Fatalf("snippets len = %d, want 10", got)
					}
					if a, b := st.TextSelection(); a != b || b != utf8.RuneCountInString(wantText) {
						t.Fatalf("caret = [%d,%d], want %d", a, b, utf8.RuneCountInString(wantText))
					}
					if expanded := expandSubmittedText(st.Text, st.References(), st.PastedSnippets()); expanded != wantExpanded.String() {
						t.Fatalf("10-paste expanded content mismatch (len got=%d want=%d)", len(expanded), wantExpanded.Len())
					}
				})
			}
		})
	}
}

func TestAdjacentPastePairwiseEdgeRulesAndMixedCombinations(t *testing.T) {
	t.Run("left_right_middle_and_legacy_meta_paste", func(t *testing.T) {
		st := composer.NewState()
		t.Cleanup(st.Close)

		// Existing paste ref with Category="" and Meta["anchor_kind"]="paste".
		st.ReplaceDraftWithReferences("[Paste 1][Paste 2]", []composer.Reference{
			{
				ID: "p1", Trigger: composer.TriggerAttachment, Category: "",
				Token: "[Paste 1]", Meta: map[string]string{"anchor_kind": "paste", "anchor_seq": "1"},
				RuneStart: 0, RuneEnd: len("[Paste 1]"),
			},
			{
				ID: "p2", Trigger: composer.TriggerAttachment, Category: "",
				Token: "[Paste 2]", Meta: map[string]string{"anchor_kind": "paste", "anchor_seq": "2"},
				RuneStart: len("[Paste 1]"), RuneEnd: len("[Paste 1][Paste 2]"),
			},
		})
		// Insert between two legacy-meta paste refs: neither leading nor trailing space.
		mid := len("[Paste 1]")
		st.InsertAttachmentAnchor("p3", "paste", "mid", "[Paste 3]", "Paste 3", mid, mid)
		if st.Text != "[Paste 1][Paste 3][Paste 2]" {
			t.Fatalf("middle paste insert = %q, want %q", st.Text, "[Paste 1][Paste 3][Paste 2]")
		}
		if a, b := st.TextSelection(); a != b || b != len("[Paste 1][Paste 3]") {
			t.Fatalf("caret after middle paste = [%d,%d], want %d", a, b, len("[Paste 1][Paste 3]"))
		}

		// Insert paste right before leading paste ref: no trailing space.
		st.InsertAttachmentAnchor("p0", "paste", "head", "[Paste 0]", "Paste 0", 0, 0)
		if st.Text != "[Paste 0][Paste 1][Paste 3][Paste 2]" {
			t.Fatalf("leading paste insert = %q", st.Text)
		}

		// Insert paste right after trailing paste ref: no leading space.
		st.InsertAttachmentAnchor("p4", "paste", "tail", "[Paste 4]", "Paste 4", -1, -1)
		if st.Text != "[Paste 0][Paste 1][Paste 3][Paste 2][Paste 4]" {
			t.Fatalf("trailing paste insert = %q", st.Text)
		}
	})

	t.Run("mixed_batches_and_non_paste_refs_keep_spaces", func(t *testing.T) {
		st := composer.NewState()
		files := dropzone.NewState()
		t.Cleanup(files.Close)
		tt := attachHarness(t, st, composer.Options{
			Attachments: composer.AttachmentOptions{Files: files},
		})
		tt.SetLocale("en")
		tt.Frame()

		// Ordinary refs (@, #, $, /) still get separating space next to paste.
		st.ReplaceDraftWithReferences("@main.go", []composer.Reference{
			{ID: "m1", Trigger: composer.TriggerMention, Category: "paste", Token: "@main.go", RuneStart: 0, RuneEnd: len("@main.go")},
		})
		st.InsertAttachmentAnchor("p1", "paste", "log", "[Paste 1]", "Paste 1", -1, -1)
		if st.Text != "@main.go [Paste 1]" {
			t.Fatalf("mention+paste = %q, want %q", st.Text, "@main.go [Paste 1]")
		}

		st.ReplaceDraftWithReferences("#model", []composer.Reference{
			{ID: "e1", Trigger: composer.TriggerEntity, Token: "#model", RuneStart: 0, RuneEnd: len("#model")},
		})
		st.InsertAttachmentAnchor("p2", "paste", "log", "[Paste 2]", "Paste 2", -1, -1)
		if st.Text != "#model [Paste 2]" {
			t.Fatalf("entity+paste = %q, want %q", st.Text, "#model [Paste 2]")
		}

		// Mixed same-frame batch: [paste, paste, image, paste, paste, file].
		st.ClearDraft()
		tt.Frame()
		pA := st.AddPastedSnippet("a\nb")
		pB := st.AddPastedSnippet("c\nd")
		img, ok := files.AddPNGBytes("shot.png", makeTestPNG(t, 12, 12, color.RGBA{R: 120, A: 255}))
		if !ok {
			t.Fatal("AddPNGBytes failed")
		}
		pC := st.AddPastedSnippet("e\nf")
		pD := st.AddPastedSnippet("g\nh")
		doc := files.AddCandidates([]dropzone.Candidate{{Name: "spec.md", Data: []byte("spec")}})[0]

		st.QueueAttachmentAnchor(pA.ID, "paste", pA.Preview)
		st.QueueAttachmentAnchor(pB.ID, "paste", pB.Preview)
		st.QueueAttachmentAnchor(img.ID, "image", img.Name)
		st.QueueAttachmentAnchor(pC.ID, "paste", pC.Preview)
		st.QueueAttachmentAnchor(pD.ID, "paste", pD.Preview)
		st.QueueAttachmentAnchor(doc.ID, "file", doc.Name)
		tt.Frame()

		want := "[Paste 1][Paste 2] [Image 1] [Paste 3][Paste 4] [File 1]"
		if st.Text != want {
			t.Fatalf("mixed batch = %q, want %q", st.Text, want)
		}

		// User-typed space before paste is preserved verbatim.
		st.ReplaceDraft("")
		pX := st.AddPastedSnippet("x\ny")
		pY := st.AddPastedSnippet("z\nw")
		st.InsertAttachmentAnchor(pX.ID, "paste", pX.Preview, "[Paste 1]", "Paste 1", 0, 0)
		st.Text += " "
		st.InsertAttachmentAnchor(pY.ID, "paste", pY.Preview, "[Paste 2]", "Paste 2", -1, -1)
		if st.Text != "[Paste 1] [Paste 2]" {
			t.Fatalf("user space lost: %q", st.Text)
		}

		// Existing persisted draft with space between paste anchors is never scrubbed.
		persisted := "[Paste 1] [Paste 2]"
		st.ReplaceDraftWithReferences(persisted, []composer.Reference{
			{ID: pX.ID, Trigger: composer.TriggerAttachment, Category: "paste", Token: "[Paste 1]", RuneStart: 0, RuneEnd: 9},
			{ID: pY.ID, Trigger: composer.TriggerAttachment, Category: "paste", Token: "[Paste 2]", RuneStart: 10, RuneEnd: 19},
		})
		tt.Frame()
		if st.Text != persisted {
			t.Fatalf("persisted spaced draft mutated: %q", st.Text)
		}
	})
}

func TestAdjacentPasteEditingNavigationAndSelection(t *testing.T) {
	for _, tc := range []struct {
		locale string
		editor string
		tok1   string
		tok2   string
		insert string
	}{
		{"zh", "消息输入框", "[粘贴1]", "[粘贴2]", "中"},
		{"en", "Message composer", "[Paste 1]", "[Paste 2]", "mid"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			f := newCompletionInputTest(t)
			f.opts.Attachments.Enabled = prop.True
			f.opts.Attachments.InlineAnchors = prop.True
			f.remount()
			f.SetLocale(tc.locale)
			f.Frame()

			click(t, f.Harness, tc.editor)
			f.SetClipboard(makePastePayload("first", 10))
			f.Key(ui.Cmd, ui.KeyV)
			f.Frame()
			f.SetClipboard(makePastePayload("second", 10))
			f.Key(ui.Cmd, ui.KeyV)
			f.Frame()

			wantBoth := tc.tok1 + tc.tok2
			if f.state.Text != wantBoth {
				t.Fatalf("initial text = %q, want %q", f.state.Text, wantBoth)
			}
			r1 := utf8.RuneCountInString(tc.tok1)
			r2 := utf8.RuneCountInString(tc.tok2)
			if a, b := f.state.TextSelection(); a != r1+r2 || b != r1+r2 {
				t.Fatalf("caret after paste = [%d,%d], want %d", a, b, r1+r2)
			}

			// Move left across [Paste 2] / [粘贴2] until canonical caret reaches boundary r1.
			reachedBoundary := false
			for range r2 + 8 {
				f.Key(0, ui.KeyLeft)
				f.Frame()
				a, b := f.state.TextSelection()
				if a == r1 && b == r1 {
					reachedBoundary = true
					break
				}
			}
			if !reachedBoundary {
				a, b := f.state.TextSelection()
				t.Fatalf("failed to reach boundary %d moving left, stuck at [%d,%d]", r1, a, b)
			}

			// Continue left to start (0), then right back to boundary r1 and end.
			reachedZero := false
			for range r1 + 8 {
				f.Key(0, ui.KeyLeft)
				f.Frame()
				if a, b := f.state.TextSelection(); a == 0 && b == 0 {
					reachedZero = true
					break
				}
			}
			if !reachedZero {
				a, b := f.state.TextSelection()
				t.Fatalf("failed to reach start 0 moving left, stuck at [%d,%d]", a, b)
			}

			// Forward selection with Shift+Right from 0 across first pill to boundary r1.
			f.Key(ui.Shift, ui.KeyRight)
			f.Frame()
			if a, b := f.state.TextSelection(); a != 0 || b != r1 {
				t.Fatalf("forward Shift+Right selection = [%d,%d], want [0,%d]", a, b, r1)
			}
			// Extend forward selection across second pill.
			for range 3 {
				if a, b := f.state.TextSelection(); a == 0 && b == r1+r2 {
					break
				}
				f.Key(ui.Shift, ui.KeyRight)
				f.Frame()
			}
			if a, b := f.state.TextSelection(); a != 0 || b != r1+r2 {
				t.Fatalf("extended forward selection = [%d,%d], want [0,%d]", a, b, r1+r2)
			}

			// Collapse to end, then backward selection with Shift+Left across second pill.
			f.Key(0, ui.KeyRight)
			f.Frame()
			f.Key(ui.Shift, ui.KeyLeft)
			f.Frame()
			if a, b := f.state.TextSelection(); a != r1 || b != r1+r2 {
				t.Fatalf("backward Shift+Left selection = [%d,%d], want [%d,%d]", a, b, r1, r1+r2)
			}

			// Collapse to boundary r1 (Left from selection [r1, r1+r2]) and type between the two pills.
			f.Key(0, ui.KeyLeft)
			f.Frame()
			if a, b := f.state.TextSelection(); a != r1 || b != r1 {
				t.Fatalf("caret before typing between pills = [%d,%d], want %d", a, b, r1)
			}
			f.Type(tc.insert)
			f.Frame()
			wantEdited := tc.tok1 + tc.insert + tc.tok2
			if f.state.Text != wantEdited {
				t.Fatalf("typed between pills = %q, want %q", f.state.Text, wantEdited)
			}
			if len(f.state.References()) != 2 || len(f.state.PastedSnippets()) != 2 {
				t.Fatalf("refs=%d snippets=%d after typing between pills", len(f.state.References()), len(f.state.PastedSnippets()))
			}
		})
	}
}

func TestAdjacentPasteSameDisplaySpaceUndoRedo(t *testing.T) {
	body1 := makePastePayload("alpha", 10)
	body2 := makePastePayload("beta", 10)
	const tight = "[Paste 1][Paste 2]"
	const spaced = "[Paste 1] [Paste 2]"

	t.Run("tight_paste_undo_redo_no_extra_space", func(t *testing.T) {
		f := newCompletionInputTest(t)
		f.opts.Attachments.Enabled = prop.True
		f.opts.Attachments.InlineAnchors = prop.True
		f.remount()
		f.SetLocale("en")
		f.Frame()

		click(t, f.Harness, "Message composer")
		f.SetClipboard(body1)
		f.Key(ui.Cmd, ui.KeyV)
		f.Frame()
		f.SetClipboard(body2)
		f.Key(ui.Cmd, ui.KeyV)
		f.Frame()
		if f.state.Text != tight || len(f.state.PastedSnippets()) != 2 {
			t.Fatalf("setup = %q snippets=%d", f.state.Text, len(f.state.PastedSnippets()))
		}

		f.Key(ui.Cmd, ui.KeyZ)
		f.Frame()
		if f.state.Text != "[Paste 1]" || len(f.state.PastedSnippets()) != 1 || f.state.PastedSnippets()[0].Text != body1 {
			t.Fatalf("undo paste 2: text=%q snippets=%d", f.state.Text, len(f.state.PastedSnippets()))
		}

		f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		f.Frame()
		snips := f.state.PastedSnippets()
		if f.state.Text != tight || len(snips) != 2 || snips[0].Text != body1 || snips[1].Text != body2 || len(f.state.References()) != 2 {
			t.Fatalf("redo paste 2: text=%q snippets=%d refs=%d", f.state.Text, len(snips), len(f.state.References()))
		}
	})

	t.Run("user_space_before_second_paste_preserved_across_undo_redo", func(t *testing.T) {
		f := newCompletionInputTest(t)
		f.opts.Attachments.Enabled = prop.True
		f.opts.Attachments.InlineAnchors = prop.True
		f.remount()
		f.SetLocale("en")
		f.Frame()

		click(t, f.Harness, "Message composer")
		f.SetClipboard(body1)
		f.Key(ui.Cmd, ui.KeyV)
		f.Frame()
		f.Type(" ")
		f.Frame()
		f.SetClipboard(body2)
		f.Key(ui.Cmd, ui.KeyV)
		f.Frame()
		if f.state.Text != spaced || len(f.state.PastedSnippets()) != 2 {
			t.Fatalf("setup spaced = %q snippets=%d", f.state.Text, len(f.state.PastedSnippets()))
		}

		// Undo second paste keeps the user-typed space.
		f.Key(ui.Cmd, ui.KeyZ)
		f.Frame()
		if f.state.Text != "[Paste 1] " || len(f.state.PastedSnippets()) != 1 || len(f.state.References()) != 1 {
			t.Fatalf("undo spaced paste 2: text=%q snippets=%d refs=%d", f.state.Text, len(f.state.PastedSnippets()), len(f.state.References()))
		}

		// Redo second paste restores spaced canonical text and both snippets.
		f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		f.Frame()
		snips := f.state.PastedSnippets()
		if f.state.Text != spaced || len(snips) != 2 || snips[0].Text != body1 || snips[1].Text != body2 || len(f.state.References()) != 2 {
			t.Fatalf("redo spaced paste 2: text=%q snippets=%d refs=%d", f.state.Text, len(snips), len(f.state.References()))
		}
	})

	type wantRefSpec struct {
		id    string
		token string
		start int
		end   int
	}
	type wantSnippetSpec struct {
		id   string
		text string
	}
	assertDraft := func(t *testing.T, step string, st *composer.State, wantText string, wantSelStart, wantSelEnd int, wantRefs []wantRefSpec, wantSnips []wantSnippetSpec) {
		t.Helper()
		if st.Text != wantText {
			t.Fatalf("%s: text = %q, want %q", step, st.Text, wantText)
		}
		if strings.ContainsRune(st.Text, '\u00a0') {
			t.Fatalf("%s: canonical text leaked NBSP: %q", step, st.Text)
		}
		if wantSelStart >= 0 {
			if a, b := st.TextSelection(); a != wantSelStart || b != wantSelEnd {
				t.Fatalf("%s: selection = [%d,%d], want [%d,%d]", step, a, b, wantSelStart, wantSelEnd)
			}
		}
		refs := st.References()
		if len(refs) != len(wantRefs) {
			t.Fatalf("%s: refs len = %d (%+v), want %d", step, len(refs), refs, len(wantRefs))
		}
		for i, wr := range wantRefs {
			got := refs[i]
			if got.ID != wr.id || got.Token != wr.token || got.RuneStart != wr.start || got.RuneEnd != wr.end {
				t.Fatalf("%s: ref[%d] = %+v, want {ID:%q Token:%q [%d,%d]}", step, i, got, wr.id, wr.token, wr.start, wr.end)
			}
		}
		snips := st.PastedSnippets()
		if len(snips) != len(wantSnips) {
			t.Fatalf("%s: snippets len = %d (%+v), want %d", step, len(snips), snips, len(wantSnips))
		}
		for i, ws := range wantSnips {
			if snips[i].ID != ws.id || snips[i].Text != ws.text {
				t.Fatalf("%s: snippet[%d] = {ID:%q len:%d}, want {ID:%q len:%d}", step, i, snips[i].ID, len(snips[i].Text), ws.id, len(ws.text))
			}
		}
	}

	t.Run("delete_middle_then_space_undo_redo", func(t *testing.T) {
		f := newCompletionInputTest(t)
		f.opts.Attachments.Enabled = prop.True
		f.opts.Attachments.InlineAnchors = prop.True
		f.remount()
		f.SetLocale("en")
		f.Frame()

		bodyA := strings.Repeat("A\n", 12)
		bodyB := strings.Repeat("B\n", 12)
		bodyC := strings.Repeat("C\n", 12)

		click(t, f.Harness, "Message composer")
		for _, body := range []string{bodyA, bodyB, bodyC} {
			f.SetClipboard(body)
			f.Key(ui.Cmd, ui.KeyV)
			f.Frame()
		}
		initSnips := f.state.PastedSnippets()
		if len(initSnips) != 3 {
			t.Fatalf("expected 3 snippets, got %d", len(initSnips))
		}
		idA, idB, idC := initSnips[0].ID, initSnips[1].ID, initSnips[2].ID
		allThreeRefs := []wantRefSpec{
			{idA, "[Paste 1]", 0, 9},
			{idB, "[Paste 2]", 9, 18},
			{idC, "[Paste 3]", 18, 27},
		}
		allThreeSnips := []wantSnippetSpec{
			{idA, bodyA},
			{idB, bodyB},
			{idC, bodyC},
		}
		tightACRefs := []wantRefSpec{
			{idA, "[Paste 1]", 0, 9},
			{idC, "[Paste 3]", 9, 18},
		}
		spacedACRefs := []wantRefSpec{
			{idA, "[Paste 1]", 0, 9},
			{idC, "[Paste 3]", 10, 19},
		}
		snipsAC := []wantSnippetSpec{
			{idA, bodyA},
			{idC, bodyC},
		}
		assertDraft(t, "start", &f.state, "[Paste 1][Paste 2][Paste 3]", 27, 27, allThreeRefs, allThreeSnips)

		// Move caret left until positioned right before [Paste 3] (canonical 18).
		target := f.state.References()[2].RuneStart
		for range 20 {
			if a, b := f.state.TextSelection(); a == target && b == target {
				break
			}
			f.Key(0, ui.KeyLeft)
			f.Frame()
		}
		if a, b := f.state.TextSelection(); a != target || b != target {
			t.Fatalf("failed to position caret at %d, got [%d,%d]", target, a, b)
		}

		// Backspace twice deletes [Paste 2].
		f.Key(0, ui.KeyBackspace)
		f.Frame()
		f.Key(0, ui.KeyBackspace)
		f.Frame()
		assertDraft(t, "after_delete_B", &f.state, "[Paste 1][Paste 3]", 9, 9, tightACRefs, snipsAC)

		// Type a single ASCII space in place between [Paste 1] and [Paste 3].
		f.Type(" ")
		f.Frame()
		assertDraft(t, "after_space", &f.state, "[Paste 1] [Paste 3]", 10, 10, spacedACRefs, snipsAC)

		// Undo #1 restores tight [Paste 1][Paste 3] with caret at 9 and A/C intact.
		f.Key(ui.Cmd, ui.KeyZ)
		f.Frame()
		assertDraft(t, "undo_1_space", &f.state, "[Paste 1][Paste 3]", 9, 9, tightACRefs, snipsAC)

		// Undo #2 restores [Paste 1][Paste 2][Paste 3] with A/B/C intact and zero NBSP.
		f.Key(ui.Cmd, ui.KeyZ)
		f.Frame()
		assertDraft(t, "undo_2_delete_B", &f.state, "[Paste 1][Paste 2][Paste 3]", 18, 18, allThreeRefs, allThreeSnips)

		// Redo #1 re-applies deletion of B -> tight [Paste 1][Paste 3].
		f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		f.Frame()
		assertDraft(t, "redo_1_delete_B", &f.state, "[Paste 1][Paste 3]", 9, 9, tightACRefs, snipsAC)

		// Redo #2 re-applies the manual space -> spaced [Paste 1] [Paste 3].
		f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		f.Frame()
		assertDraft(t, "redo_2_space", &f.state, "[Paste 1] [Paste 3]", 10, 10, spacedACRefs, snipsAC)
	})

	t.Run("delete_middle_then_coalesced_space_space_x_undo_redo", func(t *testing.T) {
		for _, tc := range []struct {
			name        string
			useAPI      bool
			restoredSel int
		}{
			{"keyboard_backspace", false, 18},
			{"remove_snippet_api", true, 27},
		} {
			for _, bounceFirstUndo := range []bool{false, true} {
				sub := tc.name
				if bounceFirstUndo {
					sub += "_undo_redo_undo3"
				}
				t.Run(sub, func(t *testing.T) {
					f := newCompletionInputTest(t)
					f.opts.Attachments.Enabled = prop.True
					f.opts.Attachments.InlineAnchors = prop.True
					f.remount()
					f.SetLocale("en")
					f.Frame()

					bodyA := strings.Repeat("A\n", 12)
					bodyB := strings.Repeat("B\n", 12)
					bodyC := strings.Repeat("C\n", 12)

					click(t, f.Harness, "Message composer")
					for _, body := range []string{bodyA, bodyB, bodyC} {
						f.SetClipboard(body)
						f.Key(ui.Cmd, ui.KeyV)
						f.Frame()
					}
					initSnips := f.state.PastedSnippets()
					if len(initSnips) != 3 {
						t.Fatalf("expected 3 snippets, got %d", len(initSnips))
					}
					idA, idB, idC := initSnips[0].ID, initSnips[1].ID, initSnips[2].ID
					allThreeRefs := []wantRefSpec{
						{idA, "[Paste 1]", 0, 9},
						{idB, "[Paste 2]", 9, 18},
						{idC, "[Paste 3]", 18, 27},
					}
					allThreeSnips := []wantSnippetSpec{
						{idA, bodyA},
						{idB, bodyB},
						{idC, bodyC},
					}
					tightACRefs := []wantRefSpec{
						{idA, "[Paste 1]", 0, 9},
						{idC, "[Paste 3]", 9, 18},
					}
					spaced1ACRefs := []wantRefSpec{
						{idA, "[Paste 1]", 0, 9},
						{idC, "[Paste 3]", 10, 19},
					}
					spaced2ACRefs := []wantRefSpec{
						{idA, "[Paste 1]", 0, 9},
						{idC, "[Paste 3]", 11, 20},
					}
					finalACRefs := []wantRefSpec{
						{idA, "[Paste 1]", 0, 9},
						{idC, "[Paste 3]", 12, 21},
					}
					snipsAC := []wantSnippetSpec{
						{idA, bodyA},
						{idC, bodyC},
					}
					assertDraft(t, "start", &f.state, "[Paste 1][Paste 2][Paste 3]", 27, 27, allThreeRefs, allThreeSnips)

					if tc.useAPI {
						if !f.state.RemovePastedSnippet(idB) {
							t.Fatal("RemovePastedSnippet(B) failed")
						}
						f.Frame()
					} else {
						target := f.state.References()[2].RuneStart
						for range 20 {
							if a, b := f.state.TextSelection(); a == target && b == target {
								break
							}
							f.Key(0, ui.KeyLeft)
							f.Frame()
						}
						if a, b := f.state.TextSelection(); a != target || b != target {
							t.Fatalf("failed to position caret at %d, got [%d,%d]", target, a, b)
						}
						f.Key(0, ui.KeyBackspace)
						f.Frame()
						f.Key(0, ui.KeyBackspace)
						f.Frame()
					}
					assertDraft(t, "after_delete_B", &f.state, "[Paste 1][Paste 3]", 9, 9, tightACRefs, snipsAC)

					// Type space, space, x as individual keystrokes without pausing so
					// the second space and x coalesce into a single native undo step.
					f.Type(" ")
					f.Frame()
					assertDraft(t, "after_space_1", &f.state, "[Paste 1] [Paste 3]", 10, 10, spaced1ACRefs, snipsAC)

					f.Type(" ")
					f.Frame()
					assertDraft(t, "after_space_2", &f.state, "[Paste 1]  [Paste 3]", 11, 11, spaced2ACRefs, snipsAC)

					f.Type("x")
					f.Frame()
					assertDraft(t, "after_x", &f.state, "[Paste 1]  x[Paste 3]", 12, 12, finalACRefs, snipsAC)

					if bounceFirstUndo {
						f.Key(ui.Cmd, ui.KeyZ)
						f.Frame()
						assertDraft(t, "bounce_undo_1", &f.state, "[Paste 1] [Paste 3]", 10, 10, spaced1ACRefs, snipsAC)

						f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
						f.Frame()
						assertDraft(t, "bounce_redo_1", &f.state, "[Paste 1]  x[Paste 3]", 12, 12, finalACRefs, snipsAC)
					}

					// Undo #1 jumps straight back to the coalesced step's reachable start: "[Paste 1] [Paste 3]".
					f.Key(ui.Cmd, ui.KeyZ)
					f.Frame()
					assertDraft(t, "undo_1_coalesced_space2_x", &f.state, "[Paste 1] [Paste 3]", 10, 10, spaced1ACRefs, snipsAC)

					// Undo #2 reverts the same-display first space -> tight "[Paste 1][Paste 3]".
					f.Key(ui.Cmd, ui.KeyZ)
					f.Frame()
					assertDraft(t, "undo_2_space_1", &f.state, "[Paste 1][Paste 3]", 9, 9, tightACRefs, snipsAC)

					// Undo #3 restores all three pastes A, B, C with exact bodies and zero NBSP.
					f.Key(ui.Cmd, ui.KeyZ)
					f.Frame()
					assertDraft(t, "undo_3_restore_ABC", &f.state, "[Paste 1][Paste 2][Paste 3]", tc.restoredSel, tc.restoredSel, allThreeRefs, allThreeSnips)

					// Redo all the way back to the final state step-by-step.
					f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
					f.Frame()
					assertDraft(t, "redo_1_delete_B", &f.state, "[Paste 1][Paste 3]", 9, 9, tightACRefs, snipsAC)

					f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
					f.Frame()
					assertDraft(t, "redo_2_space_1", &f.state, "[Paste 1] [Paste 3]", 10, 10, spaced1ACRefs, snipsAC)

					f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
					f.Frame()
					assertDraft(t, "redo_3_coalesced_space2_x", &f.state, "[Paste 1]  x[Paste 3]", 12, 12, finalACRefs, snipsAC)
				})
			}
		}
	})

	t.Run("delete_middle_then_noop_between_coalesced_space_space_x_undo_redo", func(t *testing.T) {
		for _, tc := range []struct {
			name        string
			useAPI      bool
			restoredSel int
		}{
			{"keyboard_backspace", false, 18},
			{"remove_snippet_api", true, 27},
		} {
			for _, noop := range []struct {
				name           string
				separateStep   bool
				run            func(f *completionInputTest)
				skipFinalTypeX bool
			}{
				{
					name: "cmd_c_collapsed",
					run: func(f *completionInputTest) {
						f.Key(ui.Cmd, ui.KeyC)
						f.Frame()
					},
				},
				{
					name: "command_copy_collapsed",
					run: func(f *completionInputTest) {
						f.Command("copy")
						f.Frame()
					},
				},
				{
					name: "empty_redo",
					run: func(f *completionInputTest) {
						f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
						f.Frame()
					},
				},
				{
					name: "command_empty_redo",
					run: func(f *completionInputTest) {
						f.Command("redo")
						f.Frame()
					},
				},
				{
					name: "escape",
					run: func(f *completionInputTest) {
						f.Key(0, ui.KeyEscape)
						f.Frame()
					},
				},
				{
					// Collapsing Expanded calls SetTextSelection to reveal the caret,
					// so native history starts a separate step for the following edit.
					name:         "escape_collapse_expanded",
					separateStep: true,
					run: func(f *completionInputTest) {
						f.state.SetExpanded(true)
						f.Frame()
						f.Key(0, ui.KeyEscape)
						f.Frame()
					},
				},
				{
					// Shift+Tab toggles PlanMode via OnTextKey without touching editor state.
					name: "shift_tab_plan_mode",
					run: func(f *completionInputTest) {
						f.Key(ui.Shift, ui.KeyTab)
						f.Frame()
					},
				},
				{
					name: "cancelled_preedit",
					run: func(f *completionInputTest) {
						f.Compose("x", 1)
						f.Frame()
						f.Compose("", 0)
						f.Frame()
					},
				},
				{
					name: "cmd_x_collapsed",
					run: func(f *completionInputTest) {
						f.Key(ui.Cmd, ui.KeyX)
						f.Frame()
					},
				},
				{
					name: "empty_paste",
					run: func(f *completionInputTest) {
						f.SetClipboard("")
						f.Key(ui.Cmd, ui.KeyV)
						f.Frame()
					},
				},
				{
					name: "right_click_close_menu",
					run: func(f *completionInputTest) {
						p, ok := f.TextCaret()
						if !ok {
							t.Fatal("missing text caret before right-click")
						}
						f.RightClickAt(p.Center())
						f.Frame()
						items := f.Menu()
						for _, want := range []string{"Cut", "Copy", "Paste", "Select All"} {
							found := false
							for _, item := range items {
								if item == want {
									found = true
									break
								}
							}
							if !found {
								t.Fatalf("context menu missing %q in %v", want, items)
							}
						}
						f.CloseMenu()
						f.Frame()
					},
				},
				{
					name: "right_click_escape",
					run: func(f *completionInputTest) {
						p, ok := f.TextCaret()
						if !ok {
							t.Fatal("missing text caret before right-click")
						}
						f.RightClickAt(p.Center())
						f.Frame()
						f.Key(0, ui.KeyEscape)
						f.Frame()
					},
				},
				{
					name: "middle_click_no_paste",
					run: func(f *completionInputTest) {
						p, ok := f.TextCaret()
						if !ok {
							t.Fatal("missing text caret before middle-click")
						}
						f.PressButton(p.Center(), 2, 1)
						f.Frame()
						f.ReleaseButton(p.Center(), 2)
						f.Frame()
					},
				},
				{
					// Primary click at the caret calls moved() and breaks the native burst.
					name:         "primary_click_breaks_burst",
					separateStep: true,
					run: func(f *completionInputTest) {
						p, ok := f.TextCaret()
						if !ok {
							t.Fatal("missing text caret before primary click")
						}
						f.ClickAt(p.Center())
						f.Frame()
					},
				},
				{
					// Real IME commit uses editComposing, starting its own native undo step.
					name:           "committed_preedit_breaks_burst",
					separateStep:   true,
					skipFinalTypeX: true,
					run: func(f *completionInputTest) {
						f.Compose("x", 1)
						f.Frame()
						f.Type("x")
						f.Frame()
					},
				},
			} {
				t.Run(tc.name+"/"+noop.name, func(t *testing.T) {
					f := newCompletionInputTest(t)
					f.opts.Attachments.Enabled = prop.True
					f.opts.Attachments.InlineAnchors = prop.True
					f.remount()
					f.SetLocale("en")
					f.Frame()

					bodyA := strings.Repeat("A\n", 12)
					bodyB := strings.Repeat("B\n", 12)
					bodyC := strings.Repeat("C\n", 12)

					click(t, f.Harness, "Message composer")
					for _, body := range []string{bodyA, bodyB, bodyC} {
						f.SetClipboard(body)
						f.Key(ui.Cmd, ui.KeyV)
						f.Frame()
					}
					initSnips := f.state.PastedSnippets()
					if len(initSnips) != 3 {
						t.Fatalf("expected 3 snippets, got %d", len(initSnips))
					}
					idA, idB, idC := initSnips[0].ID, initSnips[1].ID, initSnips[2].ID
					allThreeRefs := []wantRefSpec{
						{idA, "[Paste 1]", 0, 9},
						{idB, "[Paste 2]", 9, 18},
						{idC, "[Paste 3]", 18, 27},
					}
					allThreeSnips := []wantSnippetSpec{
						{idA, bodyA},
						{idB, bodyB},
						{idC, bodyC},
					}
					tightACRefs := []wantRefSpec{
						{idA, "[Paste 1]", 0, 9},
						{idC, "[Paste 3]", 9, 18},
					}
					spaced1ACRefs := []wantRefSpec{
						{idA, "[Paste 1]", 0, 9},
						{idC, "[Paste 3]", 10, 19},
					}
					spaced2ACRefs := []wantRefSpec{
						{idA, "[Paste 1]", 0, 9},
						{idC, "[Paste 3]", 11, 20},
					}
					finalACRefs := []wantRefSpec{
						{idA, "[Paste 1]", 0, 9},
						{idC, "[Paste 3]", 12, 21},
					}
					snipsAC := []wantSnippetSpec{
						{idA, bodyA},
						{idC, bodyC},
					}

					if tc.useAPI {
						if !f.state.RemovePastedSnippet(idB) {
							t.Fatal("RemovePastedSnippet(B) failed")
						}
						f.Frame()
					} else {
						target := f.state.References()[2].RuneStart
						for range 20 {
							if a, b := f.state.TextSelection(); a == target && b == target {
								break
							}
							f.Key(0, ui.KeyLeft)
							f.Frame()
						}
						f.Key(0, ui.KeyBackspace)
						f.Frame()
						f.Key(0, ui.KeyBackspace)
						f.Frame()
					}
					assertDraft(t, "after_delete_B", &f.state, "[Paste 1][Paste 3]", 9, 9, tightACRefs, snipsAC)

					f.Type(" ")
					f.Frame()
					assertDraft(t, "after_space_1", &f.state, "[Paste 1] [Paste 3]", 10, 10, spaced1ACRefs, snipsAC)

					f.Type(" ")
					f.Frame()
					assertDraft(t, "after_space_2", &f.state, "[Paste 1]  [Paste 3]", 11, 11, spaced2ACRefs, snipsAC)

					noop.run(f)
					if !noop.skipFinalTypeX {
						assertDraft(t, "after_noop", &f.state, "[Paste 1]  [Paste 3]", 11, 11, spaced2ACRefs, snipsAC)
						f.Type("x")
						f.Frame()
					}
					assertDraft(t, "after_x", &f.state, "[Paste 1]  x[Paste 3]", 12, 12, finalACRefs, snipsAC)

					if noop.separateStep {
						f.Key(ui.Cmd, ui.KeyZ)
						f.Frame()
						assertDraft(t, "undo_1_commit", &f.state, "[Paste 1]  [Paste 3]", 11, 11, spaced2ACRefs, snipsAC)
					}

					f.Key(ui.Cmd, ui.KeyZ)
					f.Frame()
					assertDraft(t, "undo_to_space_1", &f.state, "[Paste 1] [Paste 3]", 10, 10, spaced1ACRefs, snipsAC)

					f.Key(ui.Cmd, ui.KeyZ)
					f.Frame()
					assertDraft(t, "undo_to_tight_AC", &f.state, "[Paste 1][Paste 3]", 9, 9, tightACRefs, snipsAC)

					f.Key(ui.Cmd, ui.KeyZ)
					f.Frame()
					assertDraft(t, "undo_to_ABC", &f.state, "[Paste 1][Paste 2][Paste 3]", tc.restoredSel, tc.restoredSel, allThreeRefs, allThreeSnips)

					// Redo all the way back to the final state.
					f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
					f.Frame()
					assertDraft(t, "redo_1_delete_B", &f.state, "[Paste 1][Paste 3]", 9, 9, tightACRefs, snipsAC)

					f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
					f.Frame()
					assertDraft(t, "redo_2_space_1", &f.state, "[Paste 1] [Paste 3]", 10, 10, spaced1ACRefs, snipsAC)

					if noop.separateStep {
						f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
						f.Frame()
						assertDraft(t, "redo_3_space_2", &f.state, "[Paste 1]  [Paste 3]", 11, 11, spaced2ACRefs, snipsAC)
					}

					f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
					f.Frame()
					assertDraft(t, "redo_final_x", &f.state, "[Paste 1]  x[Paste 3]", 12, 12, finalACRefs, snipsAC)
				})
			}
		}
	})

	t.Run("delete_middle_then_expand_collapse_burst_sync_undo_redo", func(t *testing.T) {
		for _, tc := range []struct {
			name        string
			useAPI      bool
			restoredSel int
		}{
			{"keyboard_backspace", false, 18},
			{"remove_snippet_api", true, 27},
		} {
			t.Run(tc.name+"/collapse_during_composing_then_cancel", func(t *testing.T) {
				f := newCompletionInputTest(t)
				f.opts.Attachments.Enabled = prop.True
				f.opts.Attachments.InlineAnchors = prop.True
				f.remount()
				f.SetLocale("en")
				f.Frame()

				bodyA := strings.Repeat("A\n", 12)
				bodyB := strings.Repeat("B\n", 12)
				bodyC := strings.Repeat("C\n", 12)

				click(t, f.Harness, "Message composer")
				for _, body := range []string{bodyA, bodyB, bodyC} {
					f.SetClipboard(body)
					f.Key(ui.Cmd, ui.KeyV)
					f.Frame()
				}
				initSnips := f.state.PastedSnippets()
				idA, idB, idC := initSnips[0].ID, initSnips[1].ID, initSnips[2].ID
				allThreeRefs := []wantRefSpec{{idA, "[Paste 1]", 0, 9}, {idB, "[Paste 2]", 9, 18}, {idC, "[Paste 3]", 18, 27}}
				allThreeSnips := []wantSnippetSpec{{idA, bodyA}, {idB, bodyB}, {idC, bodyC}}
				tightACRefs := []wantRefSpec{{idA, "[Paste 1]", 0, 9}, {idC, "[Paste 3]", 9, 18}}
				spaced1ACRefs := []wantRefSpec{{idA, "[Paste 1]", 0, 9}, {idC, "[Paste 3]", 10, 19}}
				spaced2ACRefs := []wantRefSpec{{idA, "[Paste 1]", 0, 9}, {idC, "[Paste 3]", 11, 20}}
				finalACRefs := []wantRefSpec{{idA, "[Paste 1]", 0, 9}, {idC, "[Paste 3]", 12, 21}}
				snipsAC := []wantSnippetSpec{{idA, bodyA}, {idC, bodyC}}

				if tc.useAPI {
					if !f.state.RemovePastedSnippet(idB) {
						t.Fatal("RemovePastedSnippet(B) failed")
					}
					f.Frame()
				} else {
					target := f.state.References()[2].RuneStart
					for range 20 {
						if a, b := f.state.TextSelection(); a == target && b == target {
							break
						}
						f.Key(0, ui.KeyLeft)
						f.Frame()
					}
					f.Key(0, ui.KeyBackspace)
					f.Frame()
					f.Key(0, ui.KeyBackspace)
					f.Frame()
				}
				assertDraft(t, "after_delete_B", &f.state, "[Paste 1][Paste 3]", 9, 9, tightACRefs, snipsAC)

				f.state.SetExpanded(true)
				f.Frame()
				f.Advance(350 * time.Millisecond)
				f.Frame()

				f.Type(" ")
				f.Frame()
				assertDraft(t, "after_space_1", &f.state, "[Paste 1] [Paste 3]", 10, 10, spaced1ACRefs, snipsAC)

				f.Type(" ")
				f.Frame()
				assertDraft(t, "after_space_2", &f.state, "[Paste 1]  [Paste 3]", 11, 11, spaced2ACRefs, snipsAC)

				// Collapse finishes while composing; SetTextSelection is skipped, so native burst remains active.
				f.Compose("x", 1)
				f.Frame()
				f.state.SetExpanded(false)
				f.Frame()
				f.Advance(300 * time.Millisecond)
				f.Frame()
				f.Compose("", 0)
				f.Frame()

				f.Type("x")
				f.Frame()
				assertDraft(t, "after_x", &f.state, "[Paste 1]  x[Paste 3]", 12, 12, finalACRefs, snipsAC)

				// Undo #1 jumps straight back to "[Paste 1] [Paste 3]" across coalesced space2+x.
				f.Key(ui.Cmd, ui.KeyZ)
				f.Frame()
				assertDraft(t, "undo_1_space_1", &f.state, "[Paste 1] [Paste 3]", 10, 10, spaced1ACRefs, snipsAC)

				// Undo #2 reverts the same-display first space -> tight "[Paste 1][Paste 3]".
				f.Key(ui.Cmd, ui.KeyZ)
				f.Frame()
				assertDraft(t, "undo_2_tight_AC", &f.state, "[Paste 1][Paste 3]", 9, 9, tightACRefs, snipsAC)

				// Undo #3 restores all three pastes A, B, C with exact bodies and zero NBSP.
				f.Key(ui.Cmd, ui.KeyZ)
				f.Frame()
				assertDraft(t, "undo_3_ABC", &f.state, "[Paste 1][Paste 2][Paste 3]", tc.restoredSel, tc.restoredSel, allThreeRefs, allThreeSnips)

				// Redo all the way back to "[Paste 1]  x[Paste 3]".
				f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
				f.Frame()
				assertDraft(t, "redo_1_delete_B", &f.state, "[Paste 1][Paste 3]", 9, 9, tightACRefs, snipsAC)

				f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
				f.Frame()
				assertDraft(t, "redo_2_space_1", &f.state, "[Paste 1] [Paste 3]", 10, 10, spaced1ACRefs, snipsAC)

				f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
				f.Frame()
				assertDraft(t, "redo_3_x", &f.state, "[Paste 1]  x[Paste 3]", 12, 12, finalACRefs, snipsAC)
			})

			t.Run(tc.name+"/collapse_mid_animation_breaks_burst", func(t *testing.T) {
				f := newCompletionInputTest(t)
				f.opts.Attachments.Enabled = prop.True
				f.opts.Attachments.InlineAnchors = prop.True
				f.remount()
				f.SetLocale("en")
				f.Frame()

				bodyA := strings.Repeat("A\n", 12)
				bodyB := strings.Repeat("B\n", 12)
				bodyC := strings.Repeat("C\n", 12)

				click(t, f.Harness, "Message composer")
				for _, body := range []string{bodyA, bodyB, bodyC} {
					f.SetClipboard(body)
					f.Key(ui.Cmd, ui.KeyV)
					f.Frame()
				}
				initSnips := f.state.PastedSnippets()
				idA, idB, idC := initSnips[0].ID, initSnips[1].ID, initSnips[2].ID
				allThreeRefs := []wantRefSpec{{idA, "[Paste 1]", 0, 9}, {idB, "[Paste 2]", 9, 18}, {idC, "[Paste 3]", 18, 27}}
				allThreeSnips := []wantSnippetSpec{{idA, bodyA}, {idB, bodyB}, {idC, bodyC}}
				tightACRefs := []wantRefSpec{{idA, "[Paste 1]", 0, 9}, {idC, "[Paste 3]", 9, 18}}
				spaced1ACRefs := []wantRefSpec{{idA, "[Paste 1]", 0, 9}, {idC, "[Paste 3]", 10, 19}}
				spaced2ACRefs := []wantRefSpec{{idA, "[Paste 1]", 0, 9}, {idC, "[Paste 3]", 11, 20}}
				finalACRefs := []wantRefSpec{{idA, "[Paste 1]", 0, 9}, {idC, "[Paste 3]", 12, 21}}
				snipsAC := []wantSnippetSpec{{idA, bodyA}, {idC, bodyC}}

				if tc.useAPI {
					if !f.state.RemovePastedSnippet(idB) {
						t.Fatal("RemovePastedSnippet(B) failed")
					}
					f.Frame()
				} else {
					target := f.state.References()[2].RuneStart
					for range 20 {
						if a, b := f.state.TextSelection(); a == target && b == target {
							break
						}
						f.Key(0, ui.KeyLeft)
						f.Frame()
					}
					f.Key(0, ui.KeyBackspace)
					f.Frame()
					f.Key(0, ui.KeyBackspace)
					f.Frame()
				}
				assertDraft(t, "after_delete_B", &f.state, "[Paste 1][Paste 3]", 9, 9, tightACRefs, snipsAC)

				f.state.SetExpanded(true)
				f.Frame()
				f.Advance(350 * time.Millisecond)
				f.Frame()

				// Type first space, then start collapsing and tick one frame while still shrinking.
				f.Type(" ")
				f.Frame()
				assertDraft(t, "after_space_1", &f.state, "[Paste 1] [Paste 3]", 10, 10, spaced1ACRefs, snipsAC)

				f.state.SetExpanded(false)
				f.Frame()

				// Type second space during the shrink animation; the following shrink frame
				// calls SetTextSelection and breaks the native typing burst before 'x'.
				f.Type(" ")
				f.Frame()
				assertDraft(t, "after_space_2", &f.state, "[Paste 1]  [Paste 3]", 11, 11, spaced2ACRefs, snipsAC)

				f.Frame()
				f.Type("x")
				f.Frame()
				assertDraft(t, "after_x", &f.state, "[Paste 1]  x[Paste 3]", 12, 12, finalACRefs, snipsAC)

				// Four distinct Undo steps: x -> space2 -> space1 -> tight AC -> ABC.
				f.Key(ui.Cmd, ui.KeyZ)
				f.Frame()
				assertDraft(t, "undo_1_space_2", &f.state, "[Paste 1]  [Paste 3]", 11, 11, spaced2ACRefs, snipsAC)

				f.Key(ui.Cmd, ui.KeyZ)
				f.Frame()
				assertDraft(t, "undo_2_space_1", &f.state, "[Paste 1] [Paste 3]", 10, 10, spaced1ACRefs, snipsAC)

				f.Key(ui.Cmd, ui.KeyZ)
				f.Frame()
				assertDraft(t, "undo_3_tight_AC", &f.state, "[Paste 1][Paste 3]", 9, 9, tightACRefs, snipsAC)

				f.Key(ui.Cmd, ui.KeyZ)
				f.Frame()
				assertDraft(t, "undo_4_ABC", &f.state, "[Paste 1][Paste 2][Paste 3]", tc.restoredSel, tc.restoredSel, allThreeRefs, allThreeSnips)

				// Redo all four steps back to "[Paste 1]  x[Paste 3]".
				f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
				f.Frame()
				assertDraft(t, "redo_1_delete_B", &f.state, "[Paste 1][Paste 3]", 9, 9, tightACRefs, snipsAC)

				f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
				f.Frame()
				assertDraft(t, "redo_2_space_1", &f.state, "[Paste 1] [Paste 3]", 10, 10, spaced1ACRefs, snipsAC)

				f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
				f.Frame()
				assertDraft(t, "redo_3_space_2", &f.state, "[Paste 1]  [Paste 3]", 11, 11, spaced2ACRefs, snipsAC)

				f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
				f.Frame()
				assertDraft(t, "redo_4_x", &f.state, "[Paste 1]  x[Paste 3]", 12, 12, finalACRefs, snipsAC)
			})

			t.Run(tc.name+"/collapse_mid_animation_breaks_delete_burst", func(t *testing.T) {
				f := newCompletionInputTest(t)
				f.opts.Attachments.Enabled = prop.True
				f.opts.Attachments.InlineAnchors = prop.True
				f.remount()
				f.SetLocale("en")
				f.Frame()

				bodyA := strings.Repeat("A\n", 12)
				bodyB := strings.Repeat("B\n", 12)

				click(t, f.Harness, "Message composer")
				f.Type("a  ")
				f.Frame()
				f.SetClipboard(bodyA)
				f.Key(ui.Cmd, ui.KeyV)
				f.Frame()
				f.SetClipboard(bodyB)
				f.Key(ui.Cmd, ui.KeyV)
				f.Frame()
				initSnips := f.state.PastedSnippets()
				idA, idB := initSnips[0].ID, initSnips[1].ID
				tightRefs := []wantRefSpec{{idA, "[Paste 1]", 1, 10}}
				spaced1Refs := []wantRefSpec{{idA, "[Paste 1]", 2, 11}}
				spaced2Refs := []wantRefSpec{{idA, "[Paste 1]", 3, 12}}
				snipsA := []wantSnippetSpec{{idA, bodyA}}

				if tc.useAPI {
					if !f.state.RemovePastedSnippet(idB) {
						t.Fatal("RemovePastedSnippet(B) failed")
					}
					f.Frame()
				} else {
					f.Key(0, ui.KeyBackspace)
					f.Frame()
					f.Key(0, ui.KeyBackspace)
					f.Frame()
				}
				assertDraft(t, "start_two_spaces", &f.state, "a  [Paste 1]", 12, 12, spaced2Refs, snipsA)

				for range 16 {
					if a, b := f.state.TextSelection(); a == 3 && b == 3 {
						break
					}
					f.Key(0, ui.KeyLeft)
					f.Frame()
				}
				if a, b := f.state.TextSelection(); a != 3 || b != 3 {
					t.Fatalf("caret = [%d,%d], want [3,3]", a, b)
				}

				f.state.SetExpanded(true)
				f.Frame()
				f.Advance(350 * time.Millisecond)
				f.Frame()

				// Start collapsing, delete one space mid-shrink, tick shrink animation
				// (which calls SetTextSelection and breaks the native delete burst),
				// then delete the remaining real space (a standalone same-display step).
				f.state.SetExpanded(false)
				f.Frame()

				f.Key(0, ui.KeyBackspace)
				f.Frame()
				assertDraft(t, "after_bs_1", &f.state, "a [Paste 1]", 2, 2, spaced1Refs, snipsA)

				f.Frame()
				f.Key(0, ui.KeyBackspace)
				f.Frame()
				assertDraft(t, "after_bs_2", &f.state, "a[Paste 1]", 1, 1, tightRefs, snipsA)

				// Undo #1 must restore "a [Paste 1]" (standalone same-display step).
				f.Key(ui.Cmd, ui.KeyZ)
				f.Frame()
				assertDraft(t, "undo_1_space_1", &f.state, "a [Paste 1]", 2, 2, spaced1Refs, snipsA)

				// Undo #2 must restore "a  [Paste 1]".
				f.Key(ui.Cmd, ui.KeyZ)
				f.Frame()
				assertDraft(t, "undo_2_space_2", &f.state, "a  [Paste 1]", 3, 3, spaced2Refs, snipsA)

				// Redo both steps back to tight "a[Paste 1]".
				f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
				f.Frame()
				assertDraft(t, "redo_1_space_1", &f.state, "a [Paste 1]", 2, 2, spaced1Refs, snipsA)

				f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
				f.Frame()
				assertDraft(t, "redo_2_tight", &f.state, "a[Paste 1]", 1, 1, tightRefs, snipsA)
			})
		}
	})

	t.Run("rejected_wrap_verbatim_in_place_selection_breaks_delete_burst", func(t *testing.T) {
		f := newCompletionInputTest(t)
		f.opts.Attachments.Enabled = prop.True
		f.opts.Attachments.InlineAnchors = prop.True
		f.remount()
		f.SetLocale("en")
		f.Frame()

		bodyA := strings.Repeat("A\n", 12)
		click(t, f.Harness, "Message composer")
		f.Type("[[a  ")
		f.Frame()
		f.SetClipboard(bodyA)
		f.Key(ui.Cmd, ui.KeyV)
		f.Frame()
		f.Type("z]]")
		f.Frame()

		initSnips := f.state.PastedSnippets()
		if len(initSnips) != 1 {
			t.Fatalf("expected 1 snippet, got %d", len(initSnips))
		}
		idA := initSnips[0].ID
		snipsA := []wantSnippetSpec{{idA, bodyA}}
		twoSpaceRefs := []wantRefSpec{{idA, "[Paste 1]", 5, 14}}
		oneSpaceRefs := []wantRefSpec{{idA, "[Paste 1]", 4, 13}}
		tightRefs := []wantRefSpec{{idA, "[Paste 1]", 3, 12}}

		for range 20 {
			if a, b := f.state.TextSelection(); a == 5 && b == 5 {
				break
			}
			f.Key(0, ui.KeyLeft)
			f.Frame()
		}
		assertDraft(t, "initial", &f.state, "[[a  [Paste 1]z]]", 5, 5, twoSpaceRefs, snipsA)

		// Delete first space -> single space at canonical 4.
		f.Key(0, ui.KeyBackspace)
		f.Frame()
		assertDraft(t, "after_bs_1", &f.state, "[[a [Paste 1]z]]", 4, 4, oneSpaceRefs, snipsA)

		// Rejected nested WrapSelectionVerbatim re-applies the selection in place
		// via SetTextSelection, breaking the native delete burst.
		f.state.WrapSelectionVerbatim()
		f.Frame()
		assertDraft(t, "after_rejected_wrap", &f.state, "[[a [Paste 1]z]]", 4, 4, oneSpaceRefs, snipsA)

		// Second Backspace deletes the remaining real space as a standalone same-display step.
		f.Key(0, ui.KeyBackspace)
		f.Frame()
		assertDraft(t, "after_bs_2", &f.state, "[[a[Paste 1]z]]", 3, 3, tightRefs, snipsA)

		// Undo #1 must stop at the single-space state (canonical 4).
		f.Key(ui.Cmd, ui.KeyZ)
		f.Frame()
		assertDraft(t, "undo_1_single_space", &f.state, "[[a [Paste 1]z]]", 4, 4, oneSpaceRefs, snipsA)

		// Undo #2 restores the two-space state (canonical 5).
		f.Key(ui.Cmd, ui.KeyZ)
		f.Frame()
		assertDraft(t, "undo_2_two_spaces", &f.state, "[[a  [Paste 1]z]]", 5, 5, twoSpaceRefs, snipsA)

		// Redo #1 must stop at the single-space state (canonical 4).
		f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		f.Frame()
		assertDraft(t, "redo_1_single_space", &f.state, "[[a [Paste 1]z]]", 4, 4, oneSpaceRefs, snipsA)

		// Redo #2 restores the tight state (canonical 3).
		f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		f.Frame()
		assertDraft(t, "redo_2_tight", &f.state, "[[a[Paste 1]z]]", 3, 3, tightRefs, snipsA)
	})

	t.Run("typing_char_directly_between_tight_pills_undo_redo", func(t *testing.T) {
		for _, spaceFirst := range []bool{false, true} {
			name := "direct_x"
			if spaceFirst {
				name = "space_undo_then_x"
			}
			t.Run(name, func(t *testing.T) {
				f := newCompletionInputTest(t)
				f.opts.Attachments.Enabled = prop.True
				f.opts.Attachments.InlineAnchors = prop.True
				f.remount()
				f.SetLocale("en")
				f.Frame()

				click(t, f.Harness, "Message composer")
				f.SetClipboard(body1)
				f.Key(ui.Cmd, ui.KeyV)
				f.Frame()
				f.SetClipboard(body2)
				f.Key(ui.Cmd, ui.KeyV)
				f.Frame()

				snips := f.state.PastedSnippets()
				id1, id2 := snips[0].ID, snips[1].ID
				tightRefs := []wantRefSpec{{id1, "[Paste 1]", 0, 9}, {id2, "[Paste 2]", 9, 18}}
				spacedRefs := []wantRefSpec{{id1, "[Paste 1]", 0, 9}, {id2, "[Paste 2]", 10, 19}}
				withXRefs := []wantRefSpec{{id1, "[Paste 1]", 0, 9}, {id2, "[Paste 2]", 10, 19}}
				bothSnips := []wantSnippetSpec{{id1, body1}, {id2, body2}}
				assertDraft(t, "start_tight", &f.state, tight, 18, 18, tightRefs, bothSnips)

				for range 16 {
					if a, b := f.state.TextSelection(); a == 9 && b == 9 {
						break
					}
					f.Key(0, ui.KeyLeft)
					f.Frame()
				}
				if a, b := f.state.TextSelection(); a != 9 || b != 9 {
					t.Fatalf("caret = [%d,%d], want [9,9]", a, b)
				}

				if spaceFirst {
					f.Type(" ")
					f.Frame()
					assertDraft(t, "after_space", &f.state, spaced, 10, 10, spacedRefs, bothSnips)
					f.Key(ui.Cmd, ui.KeyZ)
					f.Frame()
					assertDraft(t, "undo_space", &f.state, tight, 9, 9, tightRefs, bothSnips)
				}

				// Split shared outer pad into two independent outer pads by typing 'x'.
				f.Type("x")
				f.Frame()
				assertDraft(t, "after_x", &f.state, "[Paste 1]x[Paste 2]", 10, 10, withXRefs, bothSnips)

				// Undo merges back to the shared outer pad -> "[Paste 1][Paste 2]".
				f.Key(ui.Cmd, ui.KeyZ)
				f.Frame()
				assertDraft(t, "undo_x", &f.state, tight, 9, 9, tightRefs, bothSnips)

				// Redo must restore "[Paste 1]x[Paste 2]" verbatim without inventing a space.
				f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
				f.Frame()
				assertDraft(t, "redo_x", &f.state, "[Paste 1]x[Paste 2]", 10, 10, withXRefs, bothSnips)

				// Reverse path: deleting 'x' back to shared outer pad also round-trips cleanly.
				f.Key(0, ui.KeyBackspace)
				f.Frame()
				assertDraft(t, "delete_x", &f.state, tight, 9, 9, tightRefs, bothSnips)

				f.Key(ui.Cmd, ui.KeyZ)
				f.Frame()
				assertDraft(t, "undo_delete_x", &f.state, "[Paste 1]x[Paste 2]", 10, 10, withXRefs, bothSnips)

				f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
				f.Frame()
				assertDraft(t, "redo_delete_x", &f.state, tight, 9, 9, tightRefs, bothSnips)
			})
		}
	})

	t.Run("remove_snippet_then_space_undo_redo", func(t *testing.T) {
		f := newCompletionInputTest(t)
		f.opts.Attachments.Enabled = prop.True
		f.opts.Attachments.InlineAnchors = prop.True
		f.remount()
		f.SetLocale("en")
		f.Frame()

		bodyA := strings.Repeat("A\n", 12)
		bodyB := strings.Repeat("B\n", 12)
		bodyC := strings.Repeat("C\n", 12)

		click(t, f.Harness, "Message composer")
		for _, body := range []string{bodyA, bodyB, bodyC} {
			f.SetClipboard(body)
			f.Key(ui.Cmd, ui.KeyV)
			f.Frame()
		}
		initSnips := f.state.PastedSnippets()
		idA, idB, idC := initSnips[0].ID, initSnips[1].ID, initSnips[2].ID
		allThreeRefs := []wantRefSpec{
			{idA, "[Paste 1]", 0, 9},
			{idB, "[Paste 2]", 9, 18},
			{idC, "[Paste 3]", 18, 27},
		}
		allThreeSnips := []wantSnippetSpec{
			{idA, bodyA},
			{idB, bodyB},
			{idC, bodyC},
		}
		tightACRefs := []wantRefSpec{
			{idA, "[Paste 1]", 0, 9},
			{idC, "[Paste 3]", 9, 18},
		}
		spacedACRefs := []wantRefSpec{
			{idA, "[Paste 1]", 0, 9},
			{idC, "[Paste 3]", 10, 19},
		}
		snipsAC := []wantSnippetSpec{
			{idA, bodyA},
			{idC, bodyC},
		}

		if !f.state.RemovePastedSnippet(idB) {
			t.Fatal("RemovePastedSnippet(B) failed")
		}
		f.Frame()
		assertDraft(t, "after_remove_B", &f.state, "[Paste 1][Paste 3]", 9, 9, tightACRefs, snipsAC)

		f.Type(" ")
		f.Frame()
		assertDraft(t, "after_space", &f.state, "[Paste 1] [Paste 3]", 10, 10, spacedACRefs, snipsAC)

		f.Key(ui.Cmd, ui.KeyZ)
		f.Frame()
		assertDraft(t, "undo_1_space", &f.state, "[Paste 1][Paste 3]", 9, 9, tightACRefs, snipsAC)

		f.Key(ui.Cmd, ui.KeyZ)
		f.Frame()
		assertDraft(t, "undo_2_remove_B", &f.state, "[Paste 1][Paste 2][Paste 3]", 27, 27, allThreeRefs, allThreeSnips)

		f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		f.Frame()
		assertDraft(t, "redo_1_remove_B", &f.state, "[Paste 1][Paste 3]", 9, 9, tightACRefs, snipsAC)

		f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		f.Frame()
		assertDraft(t, "redo_2_space", &f.state, "[Paste 1] [Paste 3]", 10, 10, spacedACRefs, snipsAC)
	})

	t.Run("prose_prefix_same_display_space_undo_redo", func(t *testing.T) {
		f := newCompletionInputTest(t)
		f.opts.Attachments.Enabled = prop.True
		f.opts.Attachments.InlineAnchors = prop.True
		f.remount()
		f.SetLocale("en")
		f.Frame()

		click(t, f.Harness, "Message composer")
		f.Type("甲")
		f.Frame()
		f.SetClipboard(body1)
		f.Key(ui.Cmd, ui.KeyV)
		f.Frame()

		id1 := f.state.PastedSnippets()[0].ID
		tightRefs := []wantRefSpec{{id1, "[Paste 1]", 1, 10}}
		spacedRefs := []wantRefSpec{{id1, "[Paste 1]", 2, 11}}
		snips1 := []wantSnippetSpec{{id1, body1}}
		assertDraft(t, "start", &f.state, "甲[Paste 1]", 10, 10, tightRefs, snips1)

		for range 16 {
			if a, b := f.state.TextSelection(); a == 1 && b == 1 {
				break
			}
			f.Key(0, ui.KeyLeft)
			f.Frame()
		}
		f.Type(" ")
		f.Frame()
		assertDraft(t, "after_space", &f.state, "甲 [Paste 1]", 2, 2, spacedRefs, snips1)

		f.Key(ui.Cmd, ui.KeyZ)
		f.Frame()
		assertDraft(t, "undo_1_space", &f.state, "甲[Paste 1]", 1, 1, tightRefs, snips1)

		f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		f.Frame()
		assertDraft(t, "redo_1_space", &f.state, "甲 [Paste 1]", 2, 2, spacedRefs, snips1)

		f.Key(ui.Cmd, ui.KeyZ)
		f.Frame()
		assertDraft(t, "undo_again_space", &f.state, "甲[Paste 1]", 1, 1, tightRefs, snips1)

		f.Key(ui.Cmd, ui.KeyZ)
		f.Frame()
		assertDraft(t, "undo_paste", &f.state, "甲", 1, 1, nil, nil)

		f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		f.Frame()
		assertDraft(t, "redo_paste", &f.state, "甲[Paste 1]", -1, -1, tightRefs, snips1)

		f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		f.Frame()
		assertDraft(t, "redo_space_final", &f.state, "甲 [Paste 1]", 2, 2, spacedRefs, snips1)
	})

	t.Run("two_pastes_immediate_space_undo_redo", func(t *testing.T) {
		for _, useCommand := range []bool{false, true} {
			mode := "keyboard"
			if useCommand {
				mode = "command"
			}
			t.Run(mode, func(t *testing.T) {
				f := newCompletionInputTest(t)
				f.opts.Attachments.Enabled = prop.True
				f.opts.Attachments.InlineAnchors = prop.True
				f.remount()
				f.SetLocale("en")
				f.Frame()

				click(t, f.Harness, "Message composer")
				f.SetClipboard(body1)
				f.Key(ui.Cmd, ui.KeyV)
				f.Frame()
				f.SetClipboard(body2)
				f.Key(ui.Cmd, ui.KeyV)
				f.Frame()

				snips := f.state.PastedSnippets()
				id1, id2 := snips[0].ID, snips[1].ID
				tightRefs := []wantRefSpec{{id1, "[Paste 1]", 0, 9}, {id2, "[Paste 2]", 9, 18}}
				spacedRefs := []wantRefSpec{{id1, "[Paste 1]", 0, 9}, {id2, "[Paste 2]", 10, 19}}
				onlyOneRefs := []wantRefSpec{{id1, "[Paste 1]", 0, 9}}
				bothSnips := []wantSnippetSpec{{id1, body1}, {id2, body2}}
				oneSnip := []wantSnippetSpec{{id1, body1}}

				boundary := len("[Paste 1]")
				for range 16 {
					if a, b := f.state.TextSelection(); a == boundary && b == boundary {
						break
					}
					f.Key(0, ui.KeyLeft)
					f.Frame()
				}
				f.Type(" ")
				f.Frame()
				assertDraft(t, "after_space", &f.state, spaced, 10, 10, spacedRefs, bothSnips)

				undo := func() {
					if useCommand {
						f.Command("undo")
					} else {
						f.Key(ui.Cmd, ui.KeyZ)
					}
					f.Frame()
				}
				redo := func() {
					if useCommand {
						f.Command("redo")
					} else {
						f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
					}
					f.Frame()
				}

				// First Undo reverts the space immediately back to tight [Paste 1][Paste 2].
				undo()
				assertDraft(t, "undo_1_space", &f.state, tight, 9, 9, tightRefs, bothSnips)

				// Second Undo reverts the second paste back to [Paste 1].
				undo()
				assertDraft(t, "undo_2_paste2", &f.state, "[Paste 1]", 9, 9, onlyOneRefs, oneSnip)

				// Redo #1 restores tight [Paste 1][Paste 2].
				redo()
				assertDraft(t, "redo_1_paste2", &f.state, tight, 9, 9, tightRefs, bothSnips)

				// Redo #2 restores the manual space -> [Paste 1] [Paste 2].
				redo()
				assertDraft(t, "redo_2_space", &f.state, spaced, 10, 10, spacedRefs, bothSnips)
			})
		}
	})

	t.Run("space_then_trailing_prose_and_coalesced_burst_undo_redo", func(t *testing.T) {
		// 1. Same-display space followed by prose that does not change pill outer padding.
		f := newCompletionInputTest(t)
		f.opts.Attachments.Enabled = prop.True
		f.opts.Attachments.InlineAnchors = prop.True
		f.remount()
		f.SetLocale("en")
		f.Frame()

		click(t, f.Harness, "Message composer")
		f.SetClipboard(body1)
		f.Key(ui.Cmd, ui.KeyV)
		f.Frame()
		f.SetClipboard(body2)
		f.Key(ui.Cmd, ui.KeyV)
		f.Frame()
		snips := f.state.PastedSnippets()
		id1, id2 := snips[0].ID, snips[1].ID
		tightRefs := []wantRefSpec{{id1, "[Paste 1]", 0, 9}, {id2, "[Paste 2]", 9, 18}}
		spacedRefs := []wantRefSpec{{id1, "[Paste 1]", 0, 9}, {id2, "[Paste 2]", 10, 19}}
		bothSnips := []wantSnippetSpec{{id1, body1}, {id2, body2}}

		for range 16 {
			if a, b := f.state.TextSelection(); a == 9 && b == 9 {
				break
			}
			f.Key(0, ui.KeyLeft)
			f.Frame()
		}
		f.Type(" ")
		f.Frame()
		f.Key(ui.Cmd, ui.KeyEnd)
		f.Frame()
		f.Type(" hello")
		f.Frame()
		assertDraft(t, "with_trailing_prose", &f.state, "[Paste 1] [Paste 2] hello", 25, 25, spacedRefs, bothSnips)

		// Undo trailing prose must NOT swallow the manual space between [Paste 1] and [Paste 2].
		f.Key(ui.Cmd, ui.KeyZ)
		f.Frame()
		assertDraft(t, "undo_trailing_prose", &f.state, spaced, -1, -1, spacedRefs, bothSnips)

		// Next Undo reverts the manual space cleanly to tight [Paste 1][Paste 2].
		f.Key(ui.Cmd, ui.KeyZ)
		f.Frame()
		assertDraft(t, "undo_middle_space", &f.state, tight, 9, 9, tightRefs, bothSnips)

		// Redo both steps back to "[Paste 1] [Paste 2] hello" (native redo restores
		// the end-of-draft caret captured right before undo_middle_space).
		f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		f.Frame()
		assertDraft(t, "redo_middle_space", &f.state, spaced, 19, 19, spacedRefs, bothSnips)
		f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		f.Frame()
		assertDraft(t, "redo_trailing_prose", &f.state, "[Paste 1] [Paste 2] hello", 25, 25, spacedRefs, bothSnips)

		// 2. Typing "b" immediately before a pill rewrites its outer pad, so "b"
		// and a following " " form separate native undo steps above a deleted pill.
		f2 := newCompletionInputTest(t)
		f2.opts.Attachments.Enabled = prop.True
		f2.opts.Attachments.InlineAnchors = prop.True
		f2.remount()
		f2.SetLocale("en")
		f2.Frame()

		click(t, f2.Harness, "Message composer")
		f2.Type("a")
		f2.Frame()
		f2.SetClipboard(body1)
		f2.Key(ui.Cmd, ui.KeyV)
		f2.Frame()
		f2.SetClipboard(body2)
		f2.Key(ui.Cmd, ui.KeyV)
		f2.Frame()
		snips2 := f2.state.PastedSnippets()
		idA, idB := snips2[0].ID, snips2[1].ID

		// Delete [Paste 2] so its snapshot sits right beneath the edits in refArchive.
		f2.Key(0, ui.KeyBackspace)
		f2.Frame()
		f2.Key(0, ui.KeyBackspace)
		f2.Frame()
		assertDraft(t, "burst_after_del", &f2.state, "a[Paste 1]", 10, 10,
			[]wantRefSpec{{idA, "[Paste 1]", 1, 10}}, []wantSnippetSpec{{idA, body1}})

		for range 16 {
			if a, b := f2.state.TextSelection(); a == 1 && b == 1 {
				break
			}
			f2.Key(0, ui.KeyLeft)
			f2.Frame()
		}
		f2.Type("b")
		f2.Frame()
		f2.Type(" ")
		f2.Frame()
		assertDraft(t, "burst_after_b_space", &f2.state, "ab [Paste 1]", 3, 3,
			[]wantRefSpec{{idA, "[Paste 1]", 3, 12}}, []wantSnippetSpec{{idA, body1}})

		// Undo #1 reverts the manual space -> "ab[Paste 1]".
		f2.Key(ui.Cmd, ui.KeyZ)
		f2.Frame()
		assertDraft(t, "burst_undo_1_space", &f2.state, "ab[Paste 1]", 2, 2,
			[]wantRefSpec{{idA, "[Paste 1]", 2, 11}}, []wantSnippetSpec{{idA, body1}})

		// Undo #2 reverts "b" -> "a[Paste 1]".
		f2.Key(ui.Cmd, ui.KeyZ)
		f2.Frame()
		assertDraft(t, "burst_undo_2_b", &f2.state, "a[Paste 1]", 1, 1,
			[]wantRefSpec{{idA, "[Paste 1]", 1, 10}}, []wantSnippetSpec{{idA, body1}})

		// Undo #3 reaches the archived deletion and restores [Paste 2] intact.
		f2.Key(ui.Cmd, ui.KeyZ)
		f2.Frame()
		assertDraft(t, "burst_undo_3_del", &f2.state, "a[Paste 1][Paste 2]", 19, 19,
			[]wantRefSpec{{idA, "[Paste 1]", 1, 10}, {idB, "[Paste 2]", 10, 19}},
			[]wantSnippetSpec{{idA, body1}, {idB, body2}})

		// Redo step-by-step restores "a[Paste 1]", "ab[Paste 1]", and "ab [Paste 1]".
		f2.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		f2.Frame()
		assertDraft(t, "burst_redo_1_del", &f2.state, "a[Paste 1]", 1, 1,
			[]wantRefSpec{{idA, "[Paste 1]", 1, 10}}, []wantSnippetSpec{{idA, body1}})
		f2.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		f2.Frame()
		assertDraft(t, "burst_redo_2_b", &f2.state, "ab[Paste 1]", 2, 2,
			[]wantRefSpec{{idA, "[Paste 1]", 2, 11}}, []wantSnippetSpec{{idA, body1}})
		f2.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		f2.Frame()
		assertDraft(t, "burst_redo_3_space", &f2.state, "ab [Paste 1]", 3, 3,
			[]wantRefSpec{{idA, "[Paste 1]", 3, 12}}, []wantSnippetSpec{{idA, body1}})

		// 3. True native coalescing in both typing and deleting directions without
		// a preceding same-display entry: a single Undo jumps to the burst start
		// without leaving an unreachable intermediate snapshot on refArchive.
		f3 := newCompletionInputTest(t)
		f3.opts.Attachments.Enabled = prop.True
		f3.opts.Attachments.InlineAnchors = prop.True
		f3.remount()
		f3.SetLocale("en")
		f3.Frame()

		click(t, f3.Harness, "Message composer")
		f3.Type("a ")
		f3.Frame()
		f3.SetClipboard(body1)
		f3.Key(ui.Cmd, ui.KeyV)
		f3.Frame()
		f3.SetClipboard(body2)
		f3.Key(ui.Cmd, ui.KeyV)
		f3.Frame()
		snips3 := f3.state.PastedSnippets()
		id3A, id3B := snips3[0].ID, snips3[1].ID

		// Delete [Paste 2] so its archive entry sits right beneath the coalesced burst.
		f3.Key(0, ui.KeyBackspace)
		f3.Frame()
		f3.Key(0, ui.KeyBackspace)
		f3.Frame()
		assertDraft(t, "true_burst_after_del", &f3.state, "a [Paste 1]", 11, 11,
			[]wantRefSpec{{id3A, "[Paste 1]", 2, 11}}, []wantSnippetSpec{{id3A, body1}})

		// Place caret right before [Paste 1] (canonical 2, after the real space).
		for range 16 {
			if a, b := f3.state.TextSelection(); a == 2 && b == 2 {
				break
			}
			f3.Key(0, ui.KeyLeft)
			f3.Frame()
		}
		// Type " " (no display rewrite) then "x" (adds outer pad, coalesced into the space).
		f3.Type(" ")
		f3.Frame()
		f3.Type("x")
		f3.Frame()
		assertDraft(t, "true_typing_burst", &f3.state, "a  x[Paste 1]", 4, 4,
			[]wantRefSpec{{id3A, "[Paste 1]", 4, 13}}, []wantSnippetSpec{{id3A, body1}})

		// ONE Undo jumps straight back to "a [Paste 1]" (proving native coalescing).
		f3.Key(ui.Cmd, ui.KeyZ)
		f3.Frame()
		assertDraft(t, "true_typing_burst_undo_1", &f3.state, "a [Paste 1]", 2, 2,
			[]wantRefSpec{{id3A, "[Paste 1]", 2, 11}}, []wantSnippetSpec{{id3A, body1}})

		// Next Undo restores [Paste 2] intact with no blocked archive entry.
		f3.Key(ui.Cmd, ui.KeyZ)
		f3.Frame()
		assertDraft(t, "true_typing_burst_undo_2", &f3.state, "a [Paste 1][Paste 2]", 20, 20,
			[]wantRefSpec{{id3A, "[Paste 1]", 2, 11}, {id3B, "[Paste 2]", 11, 20}},
			[]wantSnippetSpec{{id3A, body1}, {id3B, body2}})

		// Redo both steps back to "a  x[Paste 1]".
		f3.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		f3.Frame()
		assertDraft(t, "true_typing_burst_redo_1", &f3.state, "a [Paste 1]", 2, 2,
			[]wantRefSpec{{id3A, "[Paste 1]", 2, 11}}, []wantSnippetSpec{{id3A, body1}})
		f3.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		f3.Frame()
		assertDraft(t, "true_typing_burst_redo_2", &f3.state, "a  x[Paste 1]", 4, 4,
			[]wantRefSpec{{id3A, "[Paste 1]", 4, 13}}, []wantSnippetSpec{{id3A, body1}})

		// True coalesced deleting burst: "a  [Paste 1]" -> Backspace (no rewrite) ->
		// Backspace (coalesces and creates synthetic outer pad) -> ONE Undo jumps back to "a  [Paste 1]".
		f4 := newCompletionInputTest(t)
		f4.opts.Attachments.Enabled = prop.True
		f4.opts.Attachments.InlineAnchors = prop.True
		f4.remount()
		f4.SetLocale("en")
		f4.Frame()

		click(t, f4.Harness, "Message composer")
		f4.Type("a  ")
		f4.Frame()
		f4.SetClipboard(body1)
		f4.Key(ui.Cmd, ui.KeyV)
		f4.Frame()
		f4.SetClipboard(body2)
		f4.Key(ui.Cmd, ui.KeyV)
		f4.Frame()
		snips4 := f4.state.PastedSnippets()
		id4A, id4B := snips4[0].ID, snips4[1].ID

		f4.Key(0, ui.KeyBackspace)
		f4.Frame()
		f4.Key(0, ui.KeyBackspace)
		f4.Frame()
		assertDraft(t, "del_burst_after_del_B", &f4.state, "a  [Paste 1]", 12, 12,
			[]wantRefSpec{{id4A, "[Paste 1]", 3, 12}}, []wantSnippetSpec{{id4A, body1}})

		for range 16 {
			if a, b := f4.state.TextSelection(); a == 3 && b == 3 {
				break
			}
			f4.Key(0, ui.KeyLeft)
			f4.Frame()
		}
		f4.Key(0, ui.KeyBackspace)
		f4.Frame()
		assertDraft(t, "del_burst_bs_1", &f4.state, "a [Paste 1]", 2, 2,
			[]wantRefSpec{{id4A, "[Paste 1]", 2, 11}}, []wantSnippetSpec{{id4A, body1}})

		f4.Key(0, ui.KeyBackspace)
		f4.Frame()
		assertDraft(t, "del_burst_bs_2", &f4.state, "a[Paste 1]", 1, 1,
			[]wantRefSpec{{id4A, "[Paste 1]", 1, 10}}, []wantSnippetSpec{{id4A, body1}})

		// ONE Undo jumps straight back to "a  [Paste 1]" across the coalesced delete burst.
		f4.Key(ui.Cmd, ui.KeyZ)
		f4.Frame()
		assertDraft(t, "del_burst_undo_1", &f4.state, "a  [Paste 1]", 3, 3,
			[]wantRefSpec{{id4A, "[Paste 1]", 3, 12}}, []wantSnippetSpec{{id4A, body1}})

		// Next Undo restores [Paste 2] intact.
		f4.Key(ui.Cmd, ui.KeyZ)
		f4.Frame()
		assertDraft(t, "del_burst_undo_2", &f4.state, "a  [Paste 1][Paste 2]", 21, 21,
			[]wantRefSpec{{id4A, "[Paste 1]", 3, 12}, {id4B, "[Paste 2]", 12, 21}},
			[]wantSnippetSpec{{id4A, body1}, {id4B, body2}})

		// Redo restores "a  [Paste 1]" then "a[Paste 1]".
		f4.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		f4.Frame()
		assertDraft(t, "del_burst_redo_1", &f4.state, "a  [Paste 1]", 3, 3,
			[]wantRefSpec{{id4A, "[Paste 1]", 3, 12}}, []wantSnippetSpec{{id4A, body1}})
		f4.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		f4.Frame()
		assertDraft(t, "del_burst_redo_2", &f4.state, "a[Paste 1]", 1, 1,
			[]wantRefSpec{{id4A, "[Paste 1]", 1, 10}}, []wantSnippetSpec{{id4A, body1}})

		// 4. Outer-pad-guarded deletion across two adjacent pills ("[Paste 1]xy[Paste 2]"
		// -> Backspace -> Backspace merges independent outer pads into a shared outer pad).
		f5 := newCompletionInputTest(t)
		f5.opts.Attachments.Enabled = prop.True
		f5.opts.Attachments.InlineAnchors = prop.True
		f5.remount()
		f5.SetLocale("en")
		f5.Frame()

		click(t, f5.Harness, "Message composer")
		f5.SetClipboard(body1)
		f5.Key(ui.Cmd, ui.KeyV)
		f5.Frame()
		f5.Type("xy")
		f5.Frame()
		f5.SetClipboard(body2)
		f5.Key(ui.Cmd, ui.KeyV)
		f5.Frame()
		snips5 := f5.state.PastedSnippets()
		id5A, id5B := snips5[0].ID, snips5[1].ID
		assertDraft(t, "xy_start", &f5.state, "[Paste 1]xy[Paste 2]", 20, 20,
			[]wantRefSpec{{id5A, "[Paste 1]", 0, 9}, {id5B, "[Paste 2]", 11, 20}},
			[]wantSnippetSpec{{id5A, body1}, {id5B, body2}})

		// Move caret right after 'y' (canonical 11).
		for range 16 {
			if a, b := f5.state.TextSelection(); a == 11 && b == 11 {
				break
			}
			f5.Key(0, ui.KeyLeft)
			f5.Frame()
		}
		f5.Key(0, ui.KeyBackspace)
		f5.Frame()
		assertDraft(t, "xy_bs_1", &f5.state, "[Paste 1]x[Paste 2]", 10, 10,
			[]wantRefSpec{{id5A, "[Paste 1]", 0, 9}, {id5B, "[Paste 2]", 10, 19}},
			[]wantSnippetSpec{{id5A, body1}, {id5B, body2}})

		f5.Key(0, ui.KeyBackspace)
		f5.Frame()
		assertDraft(t, "xy_bs_2", &f5.state, "[Paste 1][Paste 2]", 9, 9,
			[]wantRefSpec{{id5A, "[Paste 1]", 0, 9}, {id5B, "[Paste 2]", 9, 18}},
			[]wantSnippetSpec{{id5A, body1}, {id5B, body2}})

		// Both Backspaces crossed [Paste 2]'s leading outer pad via ReplaceText,
		// so each Undo/Redo step round-trips cleanly without inventing spaces.
		f5.Key(ui.Cmd, ui.KeyZ)
		f5.Frame()
		assertDraft(t, "xy_undo_1", &f5.state, "[Paste 1]x[Paste 2]", 10, 10,
			[]wantRefSpec{{id5A, "[Paste 1]", 0, 9}, {id5B, "[Paste 2]", 10, 19}},
			[]wantSnippetSpec{{id5A, body1}, {id5B, body2}})
		f5.Key(ui.Cmd, ui.KeyZ)
		f5.Frame()
		assertDraft(t, "xy_undo_2", &f5.state, "[Paste 1]xy[Paste 2]", 11, 11,
			[]wantRefSpec{{id5A, "[Paste 1]", 0, 9}, {id5B, "[Paste 2]", 11, 20}},
			[]wantSnippetSpec{{id5A, body1}, {id5B, body2}})
		f5.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		f5.Frame()
		assertDraft(t, "xy_redo_1", &f5.state, "[Paste 1]x[Paste 2]", 10, 10,
			[]wantRefSpec{{id5A, "[Paste 1]", 0, 9}, {id5B, "[Paste 2]", 10, 19}},
			[]wantSnippetSpec{{id5A, body1}, {id5B, body2}})
		f5.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		f5.Frame()
		assertDraft(t, "xy_redo_2", &f5.state, "[Paste 1][Paste 2]", 9, 9,
			[]wantRefSpec{{id5A, "[Paste 1]", 0, 9}, {id5B, "[Paste 2]", 9, 18}},
			[]wantSnippetSpec{{id5A, body1}, {id5B, body2}})

		// 5. True coalesced forward Delete burst ("[Paste 1] xy[Paste 2]" -> Delete -> Delete
		// drops the outer pad before [Paste 2] inside one native undo step).
		f6 := newCompletionInputTest(t)
		f6.opts.Attachments.Enabled = prop.True
		f6.opts.Attachments.InlineAnchors = prop.True
		f6.remount()
		f6.SetLocale("en")
		f6.Frame()

		click(t, f6.Harness, "Message composer")
		f6.SetClipboard(body1)
		f6.Key(ui.Cmd, ui.KeyV)
		f6.Frame()
		f6.Type(" xy")
		f6.Frame()
		f6.SetClipboard(body2)
		f6.Key(ui.Cmd, ui.KeyV)
		f6.Frame()
		snips6 := f6.state.PastedSnippets()
		id6A, id6B := snips6[0].ID, snips6[1].ID
		for range 16 {
			if a, b := f6.state.TextSelection(); a == 10 && b == 10 {
				break
			}
			f6.Key(0, ui.KeyLeft)
			f6.Frame()
		}
		f6.Key(0, ui.KeyDelete)
		f6.Frame()
		assertDraft(t, "fwd_del_1", &f6.state, "[Paste 1] y[Paste 2]", 10, 10,
			[]wantRefSpec{{id6A, "[Paste 1]", 0, 9}, {id6B, "[Paste 2]", 11, 20}},
			[]wantSnippetSpec{{id6A, body1}, {id6B, body2}})
		f6.Key(0, ui.KeyDelete)
		f6.Frame()
		assertDraft(t, "fwd_del_2", &f6.state, "[Paste 1] [Paste 2]", 10, 10,
			[]wantRefSpec{{id6A, "[Paste 1]", 0, 9}, {id6B, "[Paste 2]", 10, 19}},
			[]wantSnippetSpec{{id6A, body1}, {id6B, body2}})

		// ONE Undo restores "[Paste 1] xy[Paste 2]" (proving native Delete coalescing).
		f6.Key(ui.Cmd, ui.KeyZ)
		f6.Frame()
		assertDraft(t, "fwd_del_undo_1", &f6.state, "[Paste 1] xy[Paste 2]", 10, 10,
			[]wantRefSpec{{id6A, "[Paste 1]", 0, 9}, {id6B, "[Paste 2]", 12, 21}},
			[]wantSnippetSpec{{id6A, body1}, {id6B, body2}})
		f6.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		f6.Frame()
		assertDraft(t, "fwd_del_redo_1", &f6.state, "[Paste 1] [Paste 2]", 10, 10,
			[]wantRefSpec{{id6A, "[Paste 1]", 0, 9}, {id6B, "[Paste 2]", 10, 19}},
			[]wantSnippetSpec{{id6A, body1}, {id6B, body2}})

		// 6. Breaking coalescing with arrow movement or a >=1s pause keeps space2 and x
		// as distinct reachable native undo steps above the same-display space and deleted B.
		for _, breakKind := range []string{"arrow_move", "clock_pause", "three_keys_coalesced"} {
			t.Run(breakKind, func(t *testing.T) {
				fb := newCompletionInputTest(t)
				fb.opts.Attachments.Enabled = prop.True
				fb.opts.Attachments.InlineAnchors = prop.True
				fb.remount()
				fb.SetLocale("en")
				fb.Frame()

				bodyA := strings.Repeat("A\n", 12)
				bodyB := strings.Repeat("B\n", 12)
				bodyC := strings.Repeat("C\n", 12)

				click(t, fb.Harness, "Message composer")
				for _, body := range []string{bodyA, bodyB, bodyC} {
					fb.SetClipboard(body)
					fb.Key(ui.Cmd, ui.KeyV)
					fb.Frame()
				}
				sn := fb.state.PastedSnippets()
				id1, id2, id3 := sn[0].ID, sn[1].ID, sn[2].ID
				allRefs := []wantRefSpec{{id1, "[Paste 1]", 0, 9}, {id2, "[Paste 2]", 9, 18}, {id3, "[Paste 3]", 18, 27}}
				allSnips := []wantSnippetSpec{{id1, bodyA}, {id2, bodyB}, {id3, bodyC}}
				tightRefs := []wantRefSpec{{id1, "[Paste 1]", 0, 9}, {id3, "[Paste 3]", 9, 18}}
				sp1Refs := []wantRefSpec{{id1, "[Paste 1]", 0, 9}, {id3, "[Paste 3]", 10, 19}}
				sp2Refs := []wantRefSpec{{id1, "[Paste 1]", 0, 9}, {id3, "[Paste 3]", 11, 20}}
				acSnips := []wantSnippetSpec{{id1, bodyA}, {id3, bodyC}}

				if !fb.state.RemovePastedSnippet(id2) {
					t.Fatal("RemovePastedSnippet(B) failed")
				}
				fb.Frame()

				fb.Type(" ")
				fb.Frame()
				fb.Type(" ")
				fb.Frame()
				switch breakKind {
				case "arrow_move":
					fb.Key(0, ui.KeyLeft)
					fb.Frame()
					fb.Key(0, ui.KeyRight)
					fb.Frame()
				case "clock_pause":
					fb.Advance(1100 * time.Millisecond)
					fb.Frame()
				case "three_keys_coalesced":
					fb.Type(" ")
					fb.Frame()
				}
				fb.Type("x")
				fb.Frame()

				if breakKind == "three_keys_coalesced" {
					finalRefs := []wantRefSpec{{id1, "[Paste 1]", 0, 9}, {id3, "[Paste 3]", 13, 22}}
					assertDraft(t, "final", &fb.state, "[Paste 1]   x[Paste 3]", 13, 13, finalRefs, acSnips)
					fb.Key(ui.Cmd, ui.KeyZ)
					fb.Frame()
					assertDraft(t, "undo_1", &fb.state, "[Paste 1] [Paste 3]", 10, 10, sp1Refs, acSnips)
					fb.Key(ui.Cmd, ui.KeyZ)
					fb.Frame()
					assertDraft(t, "undo_2", &fb.state, "[Paste 1][Paste 3]", 9, 9, tightRefs, acSnips)
					fb.Key(ui.Cmd, ui.KeyZ)
					fb.Frame()
					assertDraft(t, "undo_3", &fb.state, "[Paste 1][Paste 2][Paste 3]", 27, 27, allRefs, allSnips)
					fb.Key(ui.Cmd|ui.Shift, ui.KeyZ)
					fb.Frame()
					assertDraft(t, "redo_1", &fb.state, "[Paste 1][Paste 3]", 9, 9, tightRefs, acSnips)
					fb.Key(ui.Cmd|ui.Shift, ui.KeyZ)
					fb.Frame()
					assertDraft(t, "redo_2", &fb.state, "[Paste 1] [Paste 3]", 10, 10, sp1Refs, acSnips)
					fb.Key(ui.Cmd|ui.Shift, ui.KeyZ)
					fb.Frame()
					assertDraft(t, "redo_3", &fb.state, "[Paste 1]   x[Paste 3]", 13, 13, finalRefs, acSnips)
					return
				}

				finalRefs := []wantRefSpec{{id1, "[Paste 1]", 0, 9}, {id3, "[Paste 3]", 12, 21}}
				assertDraft(t, "final", &fb.state, "[Paste 1]  x[Paste 3]", 12, 12, finalRefs, acSnips)
				fb.Key(ui.Cmd, ui.KeyZ)
				fb.Frame()
				assertDraft(t, "undo_1_x", &fb.state, "[Paste 1]  [Paste 3]", 11, 11, sp2Refs, acSnips)
				fb.Key(ui.Cmd, ui.KeyZ)
				fb.Frame()
				assertDraft(t, "undo_2_space2", &fb.state, "[Paste 1] [Paste 3]", 10, 10, sp1Refs, acSnips)
				fb.Key(ui.Cmd, ui.KeyZ)
				fb.Frame()
				assertDraft(t, "undo_3_space1", &fb.state, "[Paste 1][Paste 3]", 9, 9, tightRefs, acSnips)
				fb.Key(ui.Cmd, ui.KeyZ)
				fb.Frame()
				assertDraft(t, "undo_4_abc", &fb.state, "[Paste 1][Paste 2][Paste 3]", 27, 27, allRefs, allSnips)
				fb.Key(ui.Cmd|ui.Shift, ui.KeyZ)
				fb.Frame()
				assertDraft(t, "redo_1_delB", &fb.state, "[Paste 1][Paste 3]", 9, 9, tightRefs, acSnips)
				fb.Key(ui.Cmd|ui.Shift, ui.KeyZ)
				fb.Frame()
				assertDraft(t, "redo_2_space1", &fb.state, "[Paste 1] [Paste 3]", 10, 10, sp1Refs, acSnips)
				fb.Key(ui.Cmd|ui.Shift, ui.KeyZ)
				fb.Frame()
				assertDraft(t, "redo_3_space2", &fb.state, "[Paste 1]  [Paste 3]", 11, 11, sp2Refs, acSnips)
				fb.Key(ui.Cmd|ui.Shift, ui.KeyZ)
				fb.Frame()
				assertDraft(t, "redo_4_x", &fb.state, "[Paste 1]  x[Paste 3]", 12, 12, finalRefs, acSnips)
			})
		}

		// 7. Plain-text (no inline pills or refs) coalesced typing undo/redo remains intact.
		fPlain := newCompletionInputTest(t)
		fPlain.remount()
		fPlain.SetLocale("en")
		fPlain.Frame()

		click(t, fPlain.Harness, "Message composer")
		fPlain.Type("a")
		fPlain.Frame()
		fPlain.Type("b")
		fPlain.Frame()
		fPlain.Type("c")
		fPlain.Frame()
		assertDraft(t, "plain_abc", &fPlain.state, "abc", 3, 3, nil, nil)
		fPlain.Key(ui.Cmd, ui.KeyZ)
		fPlain.Frame()
		assertDraft(t, "plain_undo", &fPlain.state, "", 0, 0, nil, nil)
		fPlain.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		fPlain.Frame()
		assertDraft(t, "plain_redo", &fPlain.state, "abc", 3, 3, nil, nil)
	})

	t.Run("space_typed_between_tight_pills_and_full_undo_redo_consistency", func(t *testing.T) {
		f := newCompletionInputTest(t)
		f.opts.Attachments.Enabled = prop.True
		f.opts.Attachments.InlineAnchors = prop.True
		f.remount()
		f.SetLocale("en")
		f.Frame()

		click(t, f.Harness, "Message composer")
		f.SetClipboard(body1)
		f.Key(ui.Cmd, ui.KeyV)
		f.Frame()
		f.SetClipboard(body2)
		f.Key(ui.Cmd, ui.KeyV)
		f.Frame()
		if f.state.Text != tight {
			t.Fatalf("initial text = %q, want %q", f.state.Text, tight)
		}
		snips := f.state.PastedSnippets()
		id1, id2 := snips[0].ID, snips[1].ID
		tightRefs := []wantRefSpec{{id1, "[Paste 1]", 0, 9}, {id2, "[Paste 2]", 9, 18}}
		spacedRefs := []wantRefSpec{{id1, "[Paste 1]", 0, 9}, {id2, "[Paste 2]", 10, 19}}
		withXRefs := []wantRefSpec{{id1, "[Paste 1]", 0, 9}, {id2, "[Paste 2]", 11, 20}}
		onlyOneRefs := []wantRefSpec{{id1, "[Paste 1]", 0, 9}}
		bothSnips := []wantSnippetSpec{{id1, body1}, {id2, body2}}
		oneSnip := []wantSnippetSpec{{id1, body1}}

		// Move caret to exact boundary between [Paste 1] and [Paste 2].
		boundary := len("[Paste 1]")
		for range 16 {
			f.Key(0, ui.KeyLeft)
			f.Frame()
			if a, b := f.state.TextSelection(); a == boundary && b == boundary {
				break
			}
		}
		if a, b := f.state.TextSelection(); a != boundary || b != boundary {
			t.Fatalf("could not place caret at boundary %d, got [%d,%d]", boundary, a, b)
		}

		f.Type(" ")
		f.Frame()
		assertDraft(t, "after_space", &f.state, spaced, 10, 10, spacedRefs, bothSnips)

		f.Type("X")
		f.Frame()
		const withX = "[Paste 1] X[Paste 2]"
		assertDraft(t, "after_X", &f.state, withX, 11, 11, withXRefs, bothSnips)

		// Undo step-by-step: X -> space -> paste 2 -> paste 1.
		f.Key(ui.Cmd, ui.KeyZ)
		f.Frame()
		assertDraft(t, "undo_X", &f.state, spaced, 10, 10, spacedRefs, bothSnips)

		f.Key(ui.Cmd, ui.KeyZ)
		f.Frame()
		assertDraft(t, "undo_space", &f.state, tight, 9, 9, tightRefs, bothSnips)

		f.Key(ui.Cmd, ui.KeyZ)
		f.Frame()
		assertDraft(t, "undo_paste2", &f.state, "[Paste 1]", 9, 9, onlyOneRefs, oneSnip)

		f.Key(ui.Cmd, ui.KeyZ)
		f.Frame()
		assertDraft(t, "undo_paste1", &f.state, "", 0, 0, nil, nil)

		// Redo step-by-step: paste 1 -> paste 2 -> space -> X.
		f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		f.Frame()
		assertDraft(t, "redo_paste1", &f.state, "[Paste 1]", 9, 9, onlyOneRefs, oneSnip)

		f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		f.Frame()
		assertDraft(t, "redo_paste2", &f.state, tight, -1, -1, tightRefs, bothSnips)

		f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		f.Frame()
		assertDraft(t, "redo_space", &f.state, spaced, 10, 10, spacedRefs, bothSnips)

		f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		f.Frame()
		assertDraft(t, "redo_X", &f.state, withX, 11, 11, withXRefs, bothSnips)
	})

	t.Run("delete_canonical_space_between_pills_same_display_undo_redo", func(t *testing.T) {
		f := newCompletionInputTest(t)
		f.opts.Attachments.Enabled = prop.True
		f.opts.Attachments.InlineAnchors = prop.True
		f.remount()
		f.SetLocale("en")
		f.Frame()

		click(t, f.Harness, "Message composer")
		f.SetClipboard(body1)
		f.Key(ui.Cmd, ui.KeyV)
		f.Frame()
		f.Type(" ")
		f.Frame()
		f.SetClipboard(body2)
		f.Key(ui.Cmd, ui.KeyV)
		f.Frame()

		snips := f.state.PastedSnippets()
		id1, id2 := snips[0].ID, snips[1].ID
		tightRefs := []wantRefSpec{{id1, "[Paste 1]", 0, 9}, {id2, "[Paste 2]", 9, 18}}
		spacedRefs := []wantRefSpec{{id1, "[Paste 1]", 0, 9}, {id2, "[Paste 2]", 10, 19}}
		onlyOneRefs := []wantRefSpec{{id1, "[Paste 1]", 0, 9}}
		bothSnips := []wantSnippetSpec{{id1, body1}, {id2, body2}}
		oneSnip := []wantSnippetSpec{{id1, body1}}
		assertDraft(t, "start_spaced", &f.state, spaced, 19, 19, spacedRefs, bothSnips)

		// Move caret to canonical 9 (immediately before the user-typed space) and press Delete.
		for range 20 {
			if a, b := f.state.TextSelection(); a == 9 && b == 9 {
				break
			}
			f.Key(0, ui.KeyLeft)
			f.Frame()
		}
		f.Key(0, ui.KeyDelete)
		f.Frame()
		assertDraft(t, "after_delete_space", &f.state, tight, 9, 9, tightRefs, bothSnips)

		// Undo restores the deleted canonical space.
		f.Key(ui.Cmd, ui.KeyZ)
		f.Frame()
		assertDraft(t, "undo_delete_space", &f.state, spaced, 9, 9, spacedRefs, bothSnips)

		// Redo removes the space again.
		f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		f.Frame()
		assertDraft(t, "redo_delete_space", &f.state, tight, 9, 9, tightRefs, bothSnips)

		// Undo all the way back to empty and verify extra Cmd+Z on empty stack is harmless.
		f.Key(ui.Cmd, ui.KeyZ)
		f.Frame()
		assertDraft(t, "undo_back_to_spaced", &f.state, spaced, 9, 9, spacedRefs, bothSnips)
		f.Key(ui.Cmd, ui.KeyZ)
		f.Frame()
		assertDraft(t, "undo_paste2", &f.state, "[Paste 1] ", 10, 10, onlyOneRefs, oneSnip)
		f.Key(ui.Cmd, ui.KeyZ)
		f.Frame()
		assertDraft(t, "undo_space", &f.state, "[Paste 1]", 9, 9, onlyOneRefs, oneSnip)
		f.Key(ui.Cmd, ui.KeyZ)
		f.Frame()
		assertDraft(t, "undo_paste1", &f.state, "", 0, 0, nil, nil)
		f.Key(ui.Cmd, ui.KeyZ)
		f.Frame()
		assertDraft(t, "extra_undo_empty", &f.state, "", 0, 0, nil, nil)
	})
}

func TestAdjacentPasteDeletionAndRestoration(t *testing.T) {
	t.Run("shared_boundary_backspace_and_delete", func(t *testing.T) {
		for _, tc := range []struct {
			name     string
			key      ui.Key
			wantText string
			wantKept string
		}{
			{"backspace_deletes_left", ui.KeyBackspace, "[Paste 2]", "beta"},
			{"delete_deletes_right", ui.KeyDelete, "[Paste 1]", "alpha"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				f := newCompletionInputTest(t)
				f.opts.Attachments.Enabled = prop.True
				f.opts.Attachments.InlineAnchors = prop.True
				f.remount()
				f.SetLocale("en")
				f.Frame()

				body1 := makePastePayload("alpha", 10)
				body2 := makePastePayload("beta", 10)
				click(t, f.Harness, "Message composer")
				f.SetClipboard(body1)
				f.Key(ui.Cmd, ui.KeyV)
				f.Frame()
				f.SetClipboard(body2)
				f.Key(ui.Cmd, ui.KeyV)
				f.Frame()

				boundary := len("[Paste 1]")
				for range 16 {
					f.Key(0, ui.KeyLeft)
					f.Frame()
					if a, b := f.state.TextSelection(); a == boundary && b == boundary {
						break
					}
				}
				// First key arms atomic selection, second confirms deletion.
				f.Key(0, tc.key)
				f.Frame()
				if f.state.Text != "[Paste 1][Paste 2]" || len(f.state.PastedSnippets()) != 2 {
					t.Fatalf("first %s deleted immediately: %q", tc.name, f.state.Text)
				}
				f.Key(0, tc.key)
				f.Frame()
				if f.state.Text != tc.wantText {
					t.Fatalf("after %s text = %q, want %q", tc.name, f.state.Text, tc.wantText)
				}
				snips := f.state.PastedSnippets()
				if len(snips) != 1 || !strings.HasPrefix(snips[0].Text, tc.wantKept) {
					t.Fatalf("remaining snippets = %+v, want prefix %q", snips, tc.wantKept)
				}
			})
		}
	})

	t.Run("outer_pad_delete_around_adjacent_pastes", func(t *testing.T) {
		f := newCompletionInputTest(t)
		f.opts.Attachments.Enabled = prop.True
		f.opts.Attachments.InlineAnchors = prop.True
		f.remount()
		f.SetLocale("en")
		f.Frame()

		click(t, f.Harness, "Message composer")
		f.Type("a")
		f.Frame()
		f.SetClipboard(makePastePayload("first", 10))
		f.Key(ui.Cmd, ui.KeyV)
		f.Frame()
		f.SetClipboard(makePastePayload("second", 10))
		f.Key(ui.Cmd, ui.KeyV)
		f.Frame()
		f.Type("b")
		f.Frame()
		if f.state.Text != "a[Paste 1][Paste 2]b" {
			t.Fatalf("setup = %q", f.state.Text)
		}

		// Move right after [Paste 2] (before 'b') and press Delete -> deletes 'b' across synthetic outer pad.
		f.Key(0, ui.KeyLeft)
		f.Frame()
		f.Key(0, ui.KeyDelete)
		f.Frame()
		if f.state.Text != "a[Paste 1][Paste 2]" || len(f.state.PastedSnippets()) != 2 {
			t.Fatalf("Delete after [Paste 2] got %q snippets=%d", f.state.Text, len(f.state.PastedSnippets()))
		}

		// Move to canonical offset 1 (between 'a' and [Paste 1]) and press Backspace -> deletes 'a'.
		for range 30 {
			f.Key(0, ui.KeyLeft)
			f.Frame()
			if a, b := f.state.TextSelection(); a == 1 && b == 1 {
				break
			}
		}
		if a, b := f.state.TextSelection(); a != 1 || b != 1 {
			t.Fatalf("caret before [Paste 1] = [%d,%d], want 1", a, b)
		}
		f.Key(0, ui.KeyBackspace)
		f.Frame()
		if f.state.Text != "[Paste 1][Paste 2]" || len(f.state.PastedSnippets()) != 2 {
			t.Fatalf("Backspace before [Paste 1] got %q snippets=%d", f.state.Text, len(f.state.PastedSnippets()))
		}
	})

	t.Run("delete_middle_of_three_and_preserve_user_spaces", func(t *testing.T) {
		f := newCompletionInputTest(t)
		f.opts.Attachments.Enabled = prop.True
		f.opts.Attachments.InlineAnchors = prop.True
		f.remount()
		f.SetLocale("en")
		f.Frame()

		s1 := f.state.AddPastedSnippet("one\ntwo")
		s2 := f.state.AddPastedSnippet("three\nfour")
		s3 := f.state.AddPastedSnippet("five\nsix")
		f.state.QueueAttachmentAnchor(s1.ID, "paste", s1.Preview)
		f.state.QueueAttachmentAnchor(s2.ID, "paste", s2.Preview)
		f.state.QueueAttachmentAnchor(s3.ID, "paste", s3.Preview)
		f.Frame()
		if f.state.Text != "[Paste 1][Paste 2][Paste 3]" {
			t.Fatalf("three pastes = %q", f.state.Text)
		}

		// Delete middle [Paste 2] via backing snippet removal.
		if !f.state.RemovePastedSnippet(s2.ID) {
			t.Fatal("RemovePastedSnippet(s2) failed")
		}
		f.Frame()
		if f.state.Text != "[Paste 1][Paste 3]" {
			t.Fatalf("after removing middle = %q, want %q", f.state.Text, "[Paste 1][Paste 3]")
		}
		if len(f.state.References()) != 2 || len(f.state.PastedSnippets()) != 2 {
			t.Fatalf("refs=%d snippets=%d after middle removal", len(f.state.References()), len(f.state.PastedSnippets()))
		}

		// Deleting "a [P1] b" via Backspace leaves "a b" (does not eat user's space between a and b).
		f.state.ClearDraft()
		f.Frame()
		click(t, f.Harness, "Message composer")
		f.Type("a ")
		f.Frame()
		f.SetClipboard(makePastePayload("mid", 10))
		f.Key(ui.Cmd, ui.KeyV)
		f.Frame()
		f.Type(" b")
		f.Frame()
		if f.state.Text != "a [Paste 1] b" {
			t.Fatalf("setup a [Paste 1] b got %q", f.state.Text)
		}
		// Move caret right after "[Paste 1]" (before " b") and press Backspace twice.
		f.Key(0, ui.KeyLeft) // before 'b'
		f.Key(0, ui.KeyLeft) // before ' '
		f.Frame()
		f.Key(0, ui.KeyBackspace)
		f.Frame()
		f.Key(0, ui.KeyBackspace)
		f.Frame()
		if f.state.Text != "a b" {
			t.Fatalf("deleting [Paste 1] from \"a [Paste 1] b\" = %q, want %q", f.state.Text, "a b")
		}
	})

	t.Run("restore_forward_and_reverse_order", func(t *testing.T) {
		body1 := "    def first():\n        return 1\n"
		body2 := "    def second():\n        return 2\n"
		for _, reverse := range []bool{false, true} {
			name := "forward"
			if reverse {
				name = "reverse"
			}
			t.Run(name, func(t *testing.T) {
				st := composer.NewState()
				tt := attachHarness(t, st, composer.Options{})
				tt.SetLocale("en")
				tt.Frame()

				s1 := st.AddPastedSnippet(body1)
				s2 := st.AddPastedSnippet(body2)
				st.QueueAttachmentAnchor(s1.ID, "paste", s1.Preview)
				st.QueueAttachmentAnchor(s2.ID, "paste", s2.Preview)
				tt.Frame()
				if st.Text != "[Paste 1][Paste 2]" {
					t.Fatalf("setup text = %q", st.Text)
				}
				if reverse {
					if !st.RestorePastedSnippet(s2.ID) || !st.RestorePastedSnippet(s1.ID) {
						t.Fatal("reverse restore failed")
					}
				} else {
					if !st.RestorePastedSnippet(s1.ID) || !st.RestorePastedSnippet(s2.ID) {
						t.Fatal("forward restore failed")
					}
				}
				if st.Text != body1+body2 {
					t.Fatalf("%s restore got:\n%q\nwant:\n%q", name, st.Text, body1+body2)
				}
				if len(st.References()) != 0 || len(st.PastedSnippets()) != 0 {
					t.Fatalf("leftover refs=%d snippets=%d", len(st.References()), len(st.PastedSnippets()))
				}
			})
		}
	})

	t.Run("duplicate_same_id_delete_and_expand", func(t *testing.T) {
		f := newCompletionInputTest(t)
		f.opts.Attachments.Enabled = prop.True
		f.opts.Attachments.InlineAnchors = prop.True
		f.remount()
		f.SetLocale("en")
		f.Frame()

		body := "line1\nline2\nline3"
		sn := f.state.AddPastedSnippet(body)
		f.state.InsertAttachmentAnchor(sn.ID, "paste", sn.Preview, "[Paste 1]", "Paste 1", 0, 0)
		f.state.InsertAttachmentAnchor(sn.ID, "paste", sn.Preview, "[Paste 1]", "Paste 1", -1, -1)
		f.Frame()
		if f.state.Text != "[Paste 1][Paste 1]" {
			t.Fatalf("duplicate same-id paste = %q, want %q", f.state.Text, "[Paste 1][Paste 1]")
		}

		// Deleting one copy keeps the backing snippet alive.
		click(t, f.Harness, "Message composer")
		f.Key(ui.Cmd, ui.KeyEnd)
		f.Key(0, ui.KeyBackspace)
		f.Frame()
		f.Key(0, ui.KeyBackspace)
		f.Frame()
		if f.state.Text != "[Paste 1]" || len(f.state.PastedSnippets()) != 1 || len(f.state.References()) != 1 {
			t.Fatalf("after deleting one duplicate: text=%q snippets=%d refs=%d", f.state.Text, len(f.state.PastedSnippets()), len(f.state.References()))
		}

		// Re-insert second copy and expand: replaces first occurrence and removes extra copy.
		f.state.InsertAttachmentAnchor(sn.ID, "paste", sn.Preview, "[Paste 1]", "Paste 1", -1, -1)
		f.Frame()
		if f.state.Text != "[Paste 1][Paste 1]" {
			t.Fatalf("re-inserted duplicate = %q", f.state.Text)
		}
		if !f.state.RestorePastedSnippet(sn.ID) {
			t.Fatal("RestorePastedSnippet failed")
		}
		if f.state.Text != body || len(f.state.PastedSnippets()) != 0 || len(f.state.References()) != 0 {
			t.Fatalf("expanded duplicate: text=%q snippets=%d refs=%d", f.state.Text, len(f.state.PastedSnippets()), len(f.state.References()))
		}
	})
}

func TestAdjacentPasteNarrowWrapHitTesting(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)

	var lines ui.TextLines
	tt := testkit.NewToolbar(t, 240, 320, false, func() {
		testkit.WithReducedMotion(func() {
			composer.Composer(st, composer.Options{
				MaxLines: 6,
				Attachments: composer.AttachmentOptions{
					Enabled:       prop.True,
					InlineAnchors: prop.True,
				},
				OnEditor: func(e *ui.TextAreaElement) {
					lineSource := e.TrackLines()
					ui.WatchFunc(lineSource.Get, func(v, _ ui.TextLines) { lines = v }, nil)
				},
			})
		})
	})
	tt.SetLocale("en")
	tt.Frame()

	for i := 1; i <= 5; i++ {
		sn := st.AddPastedSnippet(fmt.Sprintf("SnippetTitle%d\nline2\nline3", i))
		st.QueueAttachmentAnchor(sn.ID, "paste", sn.Preview)
	}
	tt.Frame()

	wantText := "[Paste 1][Paste 2][Paste 3][Paste 4][Paste 5]"
	if st.Text != wantText {
		t.Fatalf("narrow wrap text = %q, want %q", st.Text, wantText)
	}
	rows := lines.Rows(0)
	if len(rows) < 2 {
		t.Fatalf("expected adjacent paste pills to soft-wrap across multiple rows in 240px width, got %d rows", len(rows))
	}

	ed, ok := tt.Find("Message composer")
	if !ok {
		t.Fatal("missing editor")
	}
	rowHeight := lines.Top(1) / float32(len(rows))
	if rowHeight <= 0 {
		t.Fatalf("invalid rowHeight %.2f", rowHeight)
	}

	// Verify hover hit-testing finds pills across wrapped rows and clicking on the last wrapped row
	// places caret inside or adjacent to the last pill (not shifted to row 0).
	foundFirst, foundLast := false, false
	var lastHit ui.Point
	for rowIdx := range len(rows) {
		y := ed.Y + (float32(rowIdx)+0.5)*rowHeight - st.EditorScroll().Y
		for dx := float32(4); dx < ed.W-4; dx += 6 {
			p := ui.Point{X: ed.X + dx, Y: y}
			tt.MoveTo(p)
			tt.Frame()
			if n, ok := tt.AccessByRole(ui.RoleTooltip, "[Paste 1] · SnippetTitle1"); ok && !n.Offscreen {
				foundFirst = true
			}
			if n, ok := tt.AccessByRole(ui.RoleTooltip, "[Paste 5] · SnippetTitle5"); ok && !n.Offscreen {
				foundLast = true
				lastHit = p
			}
		}
	}
	if !foundFirst || !foundLast {
		t.Fatalf("narrow wrap hover hit failed: foundFirst=%v foundLast=%v rows=%d", foundFirst, foundLast, len(rows))
	}

	tt.ClickAt(lastHit)
	tt.Frame()
	refs := st.References()
	lastRef := refs[len(refs)-1]
	a, b := st.TextSelection()
	if a != b || a < lastRef.RuneStart || a > lastRef.RuneEnd {
		t.Fatalf("clicking wrapped [Paste 5] landed caret at [%d,%d], want within [%d,%d]", a, b, lastRef.RuneStart, lastRef.RuneEnd)
	}
}
