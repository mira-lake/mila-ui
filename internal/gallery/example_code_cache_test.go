package gallery

import (
	"fmt"
	"strings"
	"testing"
)

func TestExampleCodeCacheKeepsOnlyCurrentSource(t *testing.T) {
	var cache exampleCodeCache
	builds := 0
	build := func() string { builds++; return "source" }
	cache.get("first", build)
	if n := testing.AllocsPerRun(100, func() { cache.get("first", build) }); n != 0 || builds != 1 {
		t.Fatalf("unchanged source regenerated: builds=%d allocs=%g", builds, n)
	}
	cache.get("second", build)
	cache.get("first", build)
	if builds != 3 {
		t.Fatal("cache retained historical configurations")
	}
}

func TestDocumentCodeCollapseHidesBodyAndPreservesFullClipboardCopy(t *testing.T) {
	for _, lines := range []int{1, 7, 8, 9, 64} {
		t.Run(fmt.Sprint(lines), func(t *testing.T) {
			source := strings.Repeat("// original line\n", lines-1) + "// final"
			s := &State{}
			tt := newGalleryTester(t, func() {
				s.documentCode("usage", "Example", source)
			}, 600, 400)
			// Native syntax highlighting splits long code into selectable chunks.
			// Reconstruct their visible text instead of requiring one text node.
			hasWholeSource := func() bool { return strings.Contains(strings.Join(tt.Texts(), "\n"), source) }
			shown := strings.Join(tt.Texts(), "\n")
			if strings.Contains(shown, "// final") || strings.Contains(shown, "// original line") || !tt.HasText("展开") {
				t.Fatal("default collapsed code block leaked source or lost expand button")
			}
			if err := tt.Click("复制"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if tt.Clipboard() != source || !tt.HasText("已复制") {
				t.Fatal("copying while collapsed did not copy full source")
			}
			if err := tt.Click("展开"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !hasWholeSource() || !tt.HasText("收起") {
				t.Fatal("clicking 展开 did not restore full source")
			}
			if err := tt.Click("收起"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			shown = strings.Join(tt.Texts(), "\n")
			if strings.Contains(shown, "// final") || strings.Contains(shown, "// original line") || !tt.HasText("展开") {
				t.Fatal("clicking 收起 did not truly hide the code block")
			}
		})
	}
}
