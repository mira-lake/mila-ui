package markdown_test

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestReadingEntrypointsShareProseTypography(t *testing.T) {
	const source = "# 阅读节奏 Reading rhythm\n\n正文与 **重点** 保持连续。\n\n## 第二层\n\n- 第一项\n- 第二项\n\n### 第三层\n\n#### 第四层\n\n##### 第五层\n\n###### 第六层\n"
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			legacy := markdownui.ReadingMarkdown()
			var reader markdownui.MarkdownState
			view := func(modern bool) func(*ui.Context) {
				return func(c *ui.Context) {
					c.SetTheme(theme.Theme(dark))
					ui.Column(c).Fill().Background(c.Theme().Background).Padding(20).Children(func() {
						if modern {
							markdownui.MarkdownReader(c, &reader, source, markdownui.MarkdownReaderOptions{HideHeader: true})
						} else {
							nativemd.View(c, source, &legacy).FillWidth().MinWidth(0)
						}
					})
				}
			}
			first, second := ui.NewTester(view(false), 620, 800), ui.NewTester(view(true), 620, 800)
			if !bytes.Equal(first.Image().Pix, second.Image().Pix) {
				t.Fatal("compact and composed readers rendered different prose, heading or list rhythms")
			}
		})
	}
}
