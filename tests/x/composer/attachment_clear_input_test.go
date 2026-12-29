package composer_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestAttachmentResetPreservesEditing(t *testing.T) {
	for _, op := range []string{"submit", "clear"} {
		for _, check := range []string{"input", "undo"} {
			t.Run(op+"/"+check, func(t *testing.T) {
				files := dropzone.NewStateWithItems([]dropzone.Item{
					{ID: "x", Name: "x.txt"},
				})
				t.Cleanup(files.Close)

				st := composer.NewState()
				t.Cleanup(st.Close)

				sent := 0
				var post func(func())

				h := testkit.NewToolbar(t, 740, 480, false, func() {
					c := ui.Current()
					post = func(fn func()) { c.Post(fn) }

					composer.Composer(st, composer.Options{
						Attachments: composer.AttachmentOptions{
							Enabled: prop.True,
							Files:   files,
						},
						OnSubmit: func(composer.SubmitEvent) { sent++ },
					})
				})

				h.MustFocus("Message composer")
				h.Type("hello")
				h.Key(0, ui.KeyHome)
				h.Type("more ")
				h.Key(0, ui.KeyLeft)

				post(func() {
					if op == "submit" {
						h.Key(ui.Cmd, ui.KeyEnter)
					} else {
						st.ClearAttachments(files)
					}
					if check == "input" {
						h.Type("XYZ")
					}
				})
				h.Frame()

				if op == "submit" && sent != 1 ||
					op == "clear" && files.Len() != 0 {
					t.Fatal("action not applied")
				}

				if check == "input" {
					if st.Text != "moreXYZ hello" {
						t.Fatalf("draft=%q focused=%t",
							st.Text, h.Focused("Message composer"))
					}
					return
				}

				a, b := st.TextSelection()
				h.Key(ui.Cmd, ui.KeyZ)
				if a != 4 || b != 4 || st.Text != "hello" {
					t.Fatalf("caret=%d..%d undo=%q", a, b, st.Text)
				}
			})
		}
	}
}

func TestClearDuringCommandEntry(t *testing.T) {
	st := composer.NewState()
	files := dropzone.NewStateWithItems([]dropzone.Item{
		{ID: "a", Name: "a.txt"},
	})
	t.Cleanup(files.Close)
	t.Cleanup(st.Close)

	var ctx *ui.Context
	var changed, sent []string

	h := testkit.NewToolbar(t, 720, 480, false, func() {
		ctx = ui.Current()
		o := composer.Options{}
		o.Attachments = composer.AttachmentOptions{
			Enabled: prop.True,
			Files:   files,
		}
		o.OnTextChange = func(s string) {
			changed = append(changed, s)
			if s == "/" {
				st.ClearAttachments(files)
			}
		}
		o.OnSubmit = func(e composer.SubmitEvent) {
			sent = append(sent, e.Text)
		}
		composer.Composer(st, o)
	})

	h.MustFocus("Message composer")
	ctx.Post(func() {
		h.Type("/")
		h.Type("总结")
		h.Key(ui.Cmd, ui.KeyEnter)
	})
	h.Frame()
	h.Frame()

	if files.Len() != 0 ||
		st.Text != "/总结" ||
		len(changed) != 2 ||
		changed[1] != "/总结" ||
		len(sent) != 1 ||
		sent[0] != "/总结" {
		t.Fatalf("text=%q changed=%q sent=%q", st.Text, changed, sent)
	}
}

func TestClearAfterExpandingPaste(t *testing.T) {
	f := newCompletionInputTest(t)
	files := mountAttachmentFiles(t, f)
	f.opts.OnTextChange = func(v string) {
		if strings.HasSuffix(v, "/") {
			f.state.ClearAttachments(files)
		}
	}
	f.remount()
	f.MustFocus("Message composer")
	body := strings.Repeat("line\n", 12)
	f.SetClipboard(body)
	f.Key(ui.Cmd, ui.KeyV)
	f.Frame()
	if !f.state.RestorePastedSnippet(f.state.PastedSnippets()[0].ID) {
		t.Fatal("restore")
	}
	f.Frame()
	f.batch(func() { f.Type("/"); f.Type("next") })
	if f.state.Text != body+"/next" {
		t.Fatalf("draft %q", f.state.Text)
	}
}
