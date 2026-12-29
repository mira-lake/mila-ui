package composer_test

import (
	"math"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestPendingImageAfterOverwrite(t *testing.T) {
	f := newCompletionInputTest(t)
	f.opts.Attachments = composer.AttachmentOptions{Enabled: prop.True, InlineAnchors: prop.True}
	f.state.ReplaceDraft("A cat B cat C")
	f.remount()
	click(t, f.Harness, "Message composer")
	f.editor.SetTextSelection(2, 5)
	f.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, tinyTestPNG(t)))))
	f.batch(func() { f.Key(ui.Cmd, ui.KeyV) }, func() { f.Type("cats") })
	f.state.FlushAttachments()
	f.Frame()
	f.Frame()
	if f.state.Text != "A cats[Image 1] B cat C" {
		t.Fatalf("after delivery %q", f.state.Text)
	}
}

func TestPendingSelectionOnHostWrite(t *testing.T) {
	for _, mode := range []string{"backspace", "cut"} {
		t.Run(mode, func(t *testing.T) {
			f := newCompletionInputTest(t)
			f.opts.VerbatimWrap = prop.True
			f.state.ReplaceDraft("[[foo]] x")
			f.remount()
			click(t, f.Harness, "Message composer")
			f.Key(ui.Cmd, ui.KeyEnd)
			del := func() { f.KeyRepeat(0, ui.KeyBackspace) }
			f.batch(del, del, del, func() {
				a, b := f.state.TextSelection()
				if a != 0 || b != 7 {
					t.Errorf("pending selection %d..%d text %q", a, b, f.state.Text)
				}
				f.state.Text = "newtext"
				f.state.Refresh()
			}, func() {
				if mode == "cut" {
					f.Command("cut")
				} else {
					del()
				}
			})
			if f.state.Text != "newtext" {
				t.Fatalf("host text %q", f.state.Text)
			}
		})
	}
}

func TestVisualSelectionWithDistantPill(t *testing.T) {
	for _, mode := range []string{"cut", "key", "copy"} {
		t.Run(mode, func(t *testing.T) {
			f := newCompletionInputTest(t)
			f.opts.VerbatimWrap = prop.True
			f.state.ReplaceDraft("abc אבג def [[x]]")
			f.remount()
			click(t, f.Harness, "Message composer")
			f.editor.SetTextSelection(6, 6)
			f.Frame()
			for range 3 {
				f.Key(ui.Shift, ui.KeyRight)
			}
			if mode == "key" {
				f.Key(ui.Cmd, ui.KeyX)
			} else {
				f.Command(mode)
			}
			want := "abc גdef [[x]]"
			if mode == "copy" {
				f.Type("Z")
				want = "abc Zגdef [[x]]"
			}
			f.Frame()
			if f.Clipboard() != "אב " || f.state.Text != want {
				t.Fatalf("clipboard %q text %q", f.Clipboard(), f.state.Text)
			}
		})
	}
}

func TestDuplicatePillAuthoredSpaces(t *testing.T) {
	f := newCompletionInputTest(t)
	f.opts.VerbatimWrap = prop.True
	var changed string
	f.opts.OnTextChange = func(text string) { changed = text }
	f.state.ReplaceDraft("Hello[[name]]! Please keep [[name]] here")
	f.remount()
	f.editor.ReplaceText(0, math.MaxInt, "Please keep \u00a0[[name]]\u00a0 there")
	f.Frame()
	if f.state.Text != "Please keep [[name]] there" || changed != f.state.Text {
		t.Fatalf("text %q callback %q", f.state.Text, changed)
	}
}

func TestVerbatimSelectionInMixedDraft(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)

	st.ReplaceDraft("שלום\nProtect [[data]]")

	h := testkit.NewToolbar(t, 780, 480, false, func() {
		composer.Composer(st, composer.Options{
			VerbatimWrap: prop.True,
		})
	})

	h.MustFocus("Message composer")
	h.Key(ui.Cmd, ui.KeyEnd)
	h.Key(0, ui.KeyBackspace)

	a, b := st.TextSelection()
	if a != 13 || b != 21 {
		t.Fatal(a, b)
	}

	h.Key(ui.Alt, ui.KeyDown)
	h.Frame()

	if st.DraftSlotIndex() != 1 {
		t.Fatal("switch")
	}

	h.Key(ui.Alt, ui.KeyUp)
	h.Frame()

	c, d := st.TextSelection()
	h.Type("X")

	if c != a || d != b || st.Text != "שלום\nProtect X" {
		t.Fatalf("selection=%d..%d text=%q", c, d, st.Text)
	}
}

func TestVerbatimWrapperBeforeDeletedLine(t *testing.T) {
	for _, tc := range []struct{ draft, suffix, want string }{
		{"v[[1]]\n[[2]] end", "", "[[1]] v[[1]]"},
		{"[[1]]\nv[[2]] end", "", "[[1]] [[1]]"},
		{"v[[1]]\n[[2]]x", " y", "[[1]] v[[1]] y"},
	} {
		t.Run(tc.draft, func(t *testing.T) {
			s := composer.NewState()
			t.Cleanup(s.Close)
			s.ReplaceDraft(tc.draft)

			var changed []string
			h := testkit.NewToolbar(t, 800, 480, false, func() {
				composer.Composer(s, composer.Options{
					VerbatimWrap: prop.True,
					OnTextChange: func(text string) {
						changed = append(changed, text)
					},
					OnEditor: func(ed *ui.TextAreaElement) {
						ed.OnTextKey(func(k ui.TextKey) bool {
							if k.Key != ui.KeyK || k.Mods != ui.Ctrl {
								return false
							}

							text := k.Text()
							first, _, _ := strings.Cut(text, "\n")
							ed.ReplaceText(
								0,
								utf8.RuneCountInString(text),
								"[[1]] "+first+tc.suffix,
							)
							return true
						})
					},
				})
			})

			h.MustFocus("Message composer")
			h.Key(ui.Ctrl, ui.KeyK)

			want := tc.want
			if s.Text != want ||
				len(changed) != 1 ||
				changed[0] != want {
				t.Fatalf("draft %q, changes %q", s.Text, changed)
			}
		})
	}
}
