package expandabletext_test

import (
	"bytes"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/expandabletext"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestExpandableTextInheritedNoWrap(t *testing.T) {
	for _, mode := range []string{"wrap", "static", "dynamic"} {
		t.Run(mode, func(t *testing.T) {
			open := ui.NewSignal(false)
			nowrap := ui.NewSignal(true)
			text := ui.NewSignal(strings.Repeat("hello world ", 6))
			h := testkit.New(t, func() {
				col := ui.Column().Style(s.Width(160))
				if mode == "static" {
					col.Style(s.NoWrap(true))
				}
				if mode == "dynamic" {
					col.Style(s.Dynamic(func() s.Attr {
						return s.NoWrap(nowrap.Get())
					}))
				}
				col.Children(func() {
					o := expandabletext.Options{Lines: 1, FontSize: 16, LineHeight: 1.5, MoreLabel: prop.Str("More")}
					if mode == "static" {
						expandabletext.Text(open, text.Peek(), o)
					} else {
						expandabletext.Text(open, text.Get, o)
					}
				})
			}, testkit.WithSize(160, 400))
			h.SettleMotion(0)
			h.MustClickRole(ui.RoleButton, "More")
			h.SettleMotion(0)
			if !open.Peek() {
				t.Fatal("did not open")
			}
			r := h.MustFind(text.Peek())
			if r.H <= 24 {
				t.Error("still one line")
			}
			if mode == "static" {
				return
			}
			before := bytes.Clone(h.Image().Pix)
			text.Set(strings.Repeat("hello world ", 5) + "hello XXXXX ")
			h.SettleMotion(0)
			h.MustFind(text.Peek())
			if bytes.Equal(before, h.Image().Pix) {
				t.Error("tail invisible")
			}
			if mode == "dynamic" {
				nowrap.Set(false)
				h.SettleMotion(0)
				if h.MustFind(text.Peek()).H != r.H || !open.Peek() {
					t.Fatal("ancestor wrap changed the expanded layout")
				}
			}
		})
	}
}
