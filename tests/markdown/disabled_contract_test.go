package markdown_test

import (
	"image"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdown"
)

func TestMarkdownDisabledContract(t *testing.T) {
	t.Run("MarkdownReader", func(t *testing.T) {
		var st *markdown.State
		toggled := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				st = &markdown.State{}
				return markdown.MarkdownReader(st, "# Title\n\n```go\nwork()\n```\n", markdown.MarkdownReaderOptions{
					Controls:   true,
					CopySource: true,
					Find:       true,
					Height:     160,
				})
			},
			Trigger: func(h *testkit.Harness) {
				if st == nil {
					return
				}
				before := ui.Untrack(st.WrapCode)
				for _, label := range []string{"Wrap code lines", "代码自动换行"} {
					if btn, ok := h.AccessByRole(ui.RoleButton, label); ok && !btn.Bounds.Empty() {
						h.ClickRect(btn.Bounds)
						if ui.Untrack(st.WrapCode) != before {
							toggled++
						}
						return
					}
				}
			},
			Fires: func() int { return toggled },
		})
	})

	t.Run("FocusRail", func(t *testing.T) {
		clicks := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				var st markdown.FocusRailState
				return markdown.FocusRail(&st, markdown.FocusRailOptions{Height: 160}, func(sc *markdown.FocusRailScope) {
					sc.Track("item-1", func() {
						ui.Button("Rail item").OnClick(func() { clicks++ })
					})
				})
			},
			Trigger: func(h *testkit.Harness) {
				if btn, ok := h.AccessByRole(ui.RoleButton, "Rail item"); ok && !btn.Bounds.Empty() {
					h.ClickRect(btn.Bounds)
				}
			},
			Fires: func() int { return clicks },
		})
	})

	t.Run("MediaCard", func(t *testing.T) {
		pic := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 64, 48)))
		previews := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return markdown.MediaCard(markdown.MediaItem{
					Ref:        markdown.MediaRef{Position: "p1"},
					Name:       "Diagram.png",
					Picture:    pic,
					Preview:    func(markdown.MediaRef) { previews++ },
					OnDownload: func(markdown.MediaRef) {},
				})
			},
			Trigger: func(h *testkit.Harness) {
				for _, label := range []string{"Preview", "预览"} {
					if btn, ok := h.AccessByRole(ui.RoleButton, label); ok && !btn.Bounds.Empty() {
						h.ClickRect(btn.Bounds)
						return
					}
				}
			},
			Fires: func() int { return previews },
		})
	})
}
