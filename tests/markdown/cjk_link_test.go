package markdown_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	native "github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdown"
)

func TestReaderCJKLink(t *testing.T) {
	const spaced, joined = "[甲 乙]: /path", "[甲乙]: /other"
	for _, tc := range []struct{ name, defs, want string }{
		{"spaced", spaced, "/path"},
		{"joined", joined, ""},
		{"both", spaced + "\n" + joined, "/path"},
	} {
		for _, mode := range []string{"native", "preserve", "reader"} {
			t.Run(tc.name+"/"+mode, func(t *testing.T) {
				src := "[甲\n乙]\n\n" + tc.defs
				var st markdown.State
				st.Native.PreserveLineBreaks = mode == "preserve"
				var got string
				calls := 0
				st.Native.OnLink = func(dest string) bool {
					calls++
					got = dest
					return true
				}
				h := testkit.New(t, func() {
					if mode == "native" {
						native.View(src, &st.Native)
					} else {
						markdown.Reader(&st, src, markdown.ReaderOptions{HideHeader: true})
					}
				}, testkit.WithSize(360, 160))
				h.SettleFrames(3)
				a, link := h.AccessByRole(ui.RoleLink, "")
				if link {
					if a.Bounds.Empty() {
						t.Fatal("empty link bounds")
					}
					h.ClickAt(a.Bounds.Center())
				}
				if link != (tc.want != "") || got != tc.want || (link && calls != 1) {
					t.Errorf("link=%t calls=%d dest=%q want=%q text=%q", link, calls, got, tc.want, h.Texts())
				}
			})
		}
	}
}

func TestReaderCJKInlineBreaks(t *testing.T) {
	for _, tc := range []struct{ name, src, text, dest string }{
		{"code", "`[` 甲\n乙", "[ 甲乙", ""},
		{"escape", "`[\\]` 甲\n乙", "[\\] 甲乙", ""},
		{"inline", "[甲\n乙](/a)", "甲乙", "/a"},
		{"punctuation", "[甲，\n乙](/a)", "甲，乙", "/a"},
		{"strong", "[**甲\n乙**](/a)", "甲乙", "/a"},
		{"image", "![甲\n乙](/img)", "甲乙", "/img"},
		{"full", "[甲\n乙][ref]", "甲乙", "/b"},
		{"full image", "![甲\n乙][ref]", "甲乙", "/b"},
		{"plain", "[甲\n乙]", "[甲乙]", ""},
		{"mixed", "前\n言 [甲\n乙] 尾\n声\n\n[甲 乙]: /c", "前言 甲 乙 尾声", "/c"},
		{"same destination", "[甲\n乙]\n\n[甲 乙]: /c\n[甲乙]: /c", "甲乙", "/c"},
		{"label", "[文][甲\n乙]\n\n[甲 乙]: /c", "文", "/c"},
		{"shortcut", "[甲\n乙]\n\n[甲 乙]: /c\n[甲乙]: /d", "甲 乙", "/c"},
		{"collapsed", "[甲\n乙][]\n\n[甲 乙]: /c", "甲 乙", "/c"},
		{"unresolved", "[甲\n乙]\n\n[甲乙]: /d", "[甲 乙]", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var st markdown.State
			var text, dest string
			st.Native.Block = func(d *parser.Document, i int) bool {
				if d.Block(i).Kind == parser.Paragraph {
					in := d.Inlines(i)
					text = parser.PlainText(in)
					for _, x := range in {
						if x.Kind == parser.Link || x.Kind == parser.Image {
							dest = x.Dest
						}
					}
				}
				return false
			}
			h := testkit.New(t, func() { markdown.Reader(&st, tc.src+"\n\n[ref]: /b", markdown.ReaderOptions{HideHeader: true}) })
			h.SettleFrames(3)
			if text != tc.text || dest != tc.dest {
				t.Fatalf("text=%q dest=%q want %q %q", text, dest, tc.text, tc.dest)
			}
		})
	}
}
