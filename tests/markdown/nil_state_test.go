package markdown_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"testing"
)

func TestNilStateOmitsView(t *testing.T) {
	ui.NewTester(func(c *ui.Context) {
		if markdown.MarkdownReader(c, nil, "", markdown.MarkdownReaderOptions{}).Valid() {
			t.Fatal("MarkdownReader rendered without state")
		}
		if markdown.FocusRail(c, nil, markdown.FocusRailOptions{}, nil).Valid() {
			t.Fatal("FocusRail rendered without state")
		}
		if markdown.ImagePreviewSurface(c, nil).Valid() {
			t.Fatal("ImagePreviewSurface rendered without state")
		}
	}, 320, 240).Frame()
}
