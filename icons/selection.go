package icons

import (
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

// These filled selection derivatives reuse the pinned Lucide path resources.
// Original paths and their license remain in svg/ and LICENSE. Shared SVGs are
// read-only; do not alter the outline resources used by other controls.
var filledHeart = sync.OnceValue(func() *ui.SVG { return filledSelection("heart") })
var filledBookmark = sync.OnceValue(func() *ui.SVG { return filledSelection("bookmark") })

func filledSelection(name string) *ui.SVG {
	data, err := sources.ReadFile("svg/" + name + ".svg")
	if err != nil {
		panic(err)
	}
	return ui.MustParseSVG([]byte(strings.Replace(string(data), `fill="none"`, `fill="currentColor"`, 1)))
}

// HeartFilled returns a shared filled derivative for a checked favorite.
func HeartFilled() *ui.SVG { return filledHeart() }

// BookmarkFilled returns a shared filled derivative for a checked bookmark.
func BookmarkFilled() *ui.SVG { return filledBookmark() }
