package diffviewer_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
)

func TestPatchGutterFollowsOriginalLineNumbers(t *testing.T) {
	for _, line := range []int{1, 12345} {
		raw := fmt.Sprintf("--- a/a\n+++ b/a\n@@ -%d,1 +%d,1 @@\n-x = before %s\n+x = after %s\n", line, line, strings.Repeat("a", 100), strings.Repeat("a", 100))
		patch, err := editor.ParsePatch(raw)
		if err != nil {
			t.Fatal(err)
		}
		d := editor.DiffState{Indicators: editor.DiffClassic}
		d.SetPatch(patch[0])
		tt := tester(t, func() {
			diffviewer.DiffViewer(&d, diffviewer.Options{Height: 160, HideHeader: true, HideStatus: true, Frameless: true})
		}, 800, 240)
		tt.Frame()
		im := tt.Image()
		y := int(d.LineTop(editor.DiffOld, 0)) + 2
		// The tint should run to the end of the gutter, even when the
		// native editor reserves more digits than fit in the patch buffer.
		if got, want := im.RGBAAt(52, y), im.RGBAAt(8, y); line > 10000 && got != want {
			t.Errorf("partial patch gutter tint ended before the fifth digit: %v vs %v", got, want)
		}
	}
}
