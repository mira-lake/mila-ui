package markdown_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	native "github.com/egoist/mygo/ui/markdown"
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
