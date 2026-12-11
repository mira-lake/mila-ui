package markdown_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdown"
)

func TestNilStateSemantics(t *testing.T) {
	var (
		readerValid  bool
		railValid    bool
		previewValid bool
	)
	h := testkit.New(t, func() {
		readerValid = markdown.MarkdownReader(nil, "Fallback content.", markdown.MarkdownReaderOptions{}).Valid()
		railValid = markdown.FocusRail(nil, markdown.FocusRailOptions{Enabled: true}, nil).Valid()
		previewValid = markdown.ImagePreviewSurface(nil).Valid()
	}, testkit.WithSize(320, 240))
	h.Frame()

	if !readerValid {
		t.Fatal("MarkdownReader(nil, ...) did not mount local fallback state")
	}
	if !railValid {
		t.Fatal("FocusRail(nil, ...) did not mount local fallback state")
	}
	if previewValid {
		t.Fatal("ImagePreviewSurface(nil) rendered without preview state")
	}
	if !h.HasText("Fallback content.") {
		t.Fatalf("local fallback MarkdownReader omitted text: %v", h.Texts())
	}
}
