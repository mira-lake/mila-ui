package icons

import (
	"bytes"
	"image/color"
	"testing"
)

func TestFilledSelectionShapesDoNotChangeSharedOutlines(t *testing.T) {
	for _, name := range []string{"heart", "bookmark"} {
		outline := mustLoad(name)
		before := bytes.Clone(outline.Image(24, 24, color.White).Pix)
		filled := HeartFilled()
		if name == "bookmark" {
			filled = BookmarkFilled()
		}
		count := func(pix []byte) int {
			n := 0
			for i := 3; i < len(pix); i += 4 {
				if pix[i] > 127 {
					n++
				}
			}
			return n
		}
		if count(filled.Image(24, 24, color.White).Pix) <= count(before) {
			t.Fatal("selection derivative is not filled")
		}
		if !bytes.Equal(before, outline.Image(24, 24, color.White).Pix) {
			t.Fatal("shared outline mutated")
		}
	}
}
