package markdown_test

import (
	"bytes"
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestReadingEntrypointsShareProseTypography(t *testing.T) {
	const source = "# 阅读节奏 Reading rhythm\n\n正文与 **重点** 保持连续。\n\n## 第二层\n\n- 第一项\n- 第二项\n\n### 第三层\n\n#### 第四层\n\n##### 第五层\n\n###### 第六层\n"
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			var reader markdownui.State
			makeView := func(modern bool) func() {
				return func() {
					tokens := theme.TokensOf()
					ui.Column().Style(
						s.Width(s.Fill),
						s.Height(s.Fill),
						s.Padding(20),
						s.Dynamic(func() s.Attr {
							return s.Background(tokens.Get().Surface.Canvas)
						}),
					).Children(func() {
						if modern {
							markdownui.MarkdownReader(&reader, source, markdownui.MarkdownReaderOptions{HideHeader: true})
						} else {
							legacy := markdownui.ReadingMarkdown()
							nativemd.View(source, &legacy).Style(s.Width(s.Fill), s.MinWidth(0))
						}
					})
				}
			}
			first := testkit.New(t, makeView(false), testkit.WithMode(mode), testkit.WithSize(620, 800))
			first.Frame()
			pixFirst := append([]byte(nil), first.Image().Pix...)
			first.Close()

			second := testkit.New(t, makeView(true), testkit.WithMode(mode), testkit.WithSize(620, 800))
			second.Frame()
			if !bytes.Equal(pixFirst, second.Image().Pix) {
				t.Fatal("compact and composed readers rendered different prose, heading or list rhythms")
			}
		})
	}
}
