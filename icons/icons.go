// Package icons provides a small, locally embedded Lucide SVG vocabulary.
// Assets use a 24-unit grid, round strokes and inherited text color.
// Returned SVGs are shared read-only resources; no network or runtime package
// is needed. See LICENSE and README.md for the pinned source and attribution.
package icons

import (
	"embed"
	"github.com/egoist/mygo/ui"
)

//go:embed svg/*.svg
var sources embed.FS

func load(name string) *ui.SVG {
	data, err := sources.ReadFile("svg/" + name + ".svg")
	if err != nil {
		panic(err)
	}
	return ui.MustParseSVG(data)
}

var plus = load("plus")

// Plus returns the shared plus glyph. Treat it as read-only.
func Plus() *ui.SVG { return plus }

var copy = load("copy")

// Copy returns the shared copy glyph. Treat it as read-only.
func Copy() *ui.SVG { return copy }

var check = load("check")

// Check returns the shared check glyph. Treat it as read-only.
func Check() *ui.SVG { return check }

var refreshCw = load("refresh-cw")

// RefreshCw returns the shared refresh-cw glyph. Treat it as read-only.
func RefreshCw() *ui.SVG { return refreshCw }

var trash = load("trash")

// Trash returns the shared trash glyph. Treat it as read-only.
func Trash() *ui.SVG { return trash }

var star = load("star")

// Star returns the shared star glyph. Treat it as read-only.
func Star() *ui.SVG { return star }

var chevronDown = load("chevron-down")

// ChevronDown returns the shared chevron-down glyph. Treat it as read-only.
func ChevronDown() *ui.SVG { return chevronDown }

var ellipsis = load("ellipsis")

// Ellipsis returns the shared ellipsis glyph. Treat it as read-only.
func Ellipsis() *ui.SVG { return ellipsis }

var zap = load("zap")

// Zap returns the shared zap glyph. Treat it as read-only.
func Zap() *ui.SVG { return zap }

var lightbulb = load("lightbulb")

// Lightbulb returns the shared lightbulb glyph. Treat it as read-only.
func Lightbulb() *ui.SVG { return lightbulb }

var wrench = load("wrench")

// Wrench returns the shared wrench glyph. Treat it as read-only.
func Wrench() *ui.SVG { return wrench }

var arrowRight = load("arrow-right")

// ArrowRight returns the shared arrow-right glyph. Treat it as read-only.
func ArrowRight() *ui.SVG { return arrowRight }

var download = load("download")

// Download returns the shared download glyph. Treat it as read-only.
func Download() *ui.SVG { return download }

var undo2 = load("undo-2")

// Undo2 returns the shared undo-2 glyph. Treat it as read-only.
func Undo2() *ui.SVG { return undo2 }

var redo2 = load("redo-2")

// Redo2 returns the shared redo-2 glyph. Treat it as read-only.
func Redo2() *ui.SVG { return redo2 }

var loaderCircle = load("loader-circle")

// LoaderCircle returns the shared loader-circle glyph. Treat it as read-only.
func LoaderCircle() *ui.SVG { return loaderCircle }
