package gallery

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
)

// iconSource serializes the glyph actually passed to a Gallery control.
func iconSource(glyph *ui.SVG) string {
	if glyph == nil {
		return "nil"
	}
	if name, ok := icons.NameOf(glyph); ok {
		return "icons.Must(" + strconv.Quote(name) + ")"
	}
	if name, ok := brands.NameOf(glyph); ok {
		return "brands.Must(" + strconv.Quote(name) + ")"
	}
	switch glyph {
	case icons.HeartFilled():
		return "icons.HeartFilled()"
	case icons.BookmarkFilled():
		return "icons.BookmarkFilled()"
	}
	panic("missing source for Gallery glyph")
}

// iconFnSource serializes a func() *ui.SVG factory passed to a Gallery control.
func iconFnSource(fn func() *ui.SVG) string {
	if fn == nil {
		return "nil"
	}
	expr := iconSource(fn())
	if expr == "nil" {
		return "nil"
	}
	return "func() *ui.SVG { return " + expr + " }"
}
