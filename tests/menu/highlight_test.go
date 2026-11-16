package menu_test

import (
	"bytes"
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMenuGlyphPointerAndKeyboardShareHighlightAndSettle(t *testing.T) {
	for _, dark := range []bool{false, true} {
		open, calls, builds := false, 0, 0
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			c.SetTheme(theme.Theme(dark))
			ui.Column(c).Fill().Padding(20).Children(func() {
				menu.DropdownMenu(c, &open, []menu.MenuGroup{{ID: "actions", Items: []menu.MenuEntry{
					{ID: "new", Label: "New", Icon: icons.Plus()},
					{ID: "locked", Label: "Locked", Icon: icons.Plus(), Disabled: true},
				}}}, menu.MenuOptions{Label: "Actions", OnAction: func(string) { calls++ }})
			})
		}, 500, 360)
		menuClick(t, tt, "Actions")
		row := menuAccess(t, tt, ui.RoleMenuItem, "New").Bounds
		// Compare only the decorative icon, away from native row focus outlines.
		region := image.Rect(int(row.X+10), int(row.Y+row.H/2-8), int(row.X+26), int(row.Y+row.H/2+8))
		idle := glyphPixels(tt.Image(), region)
		locked := menuAccess(t, tt, ui.RoleMenuItem, "Locked").Bounds
		lockedRegion := region.Add(image.Pt(int(locked.X-row.X), int(locked.Y-row.Y)))
		lockedIdle := glyphPixels(tt.Image(), lockedRegion)
		tt.Move(row.X+row.W/2, row.Y+row.H/2)
		pointer := glyphPixels(tt.Image(), region)
		if bytes.Equal(idle, pointer) {
			t.Fatal("hover left the glyph unchanged")
		}
		ink := theme.Theme(dark).Text
		// SVG strokes are antialiased: require a substantial move toward ink,
		// rather than an exact opaque pixel or just the row's background change.
		if glyphInkDistance(pointer, ink)*4 >= glyphInkDistance(idle, ink)*3 {
			t.Fatal("highlighted icon did not approach the primary foreground")
		}
		tt.Move(locked.X+locked.W/2, locked.Y+locked.H/2)
		if !bytes.Equal(lockedIdle, glyphPixels(tt.Image(), lockedRegion)) {
			t.Fatal("disabled glyph acquired a hover treatment")
		}
		tt.Key(0, ui.KeyHome)
		keyboard := glyphPixels(tt.Image(), region)
		if !bytes.Equal(pointer, keyboard) {
			t.Fatal("pointer and keyboard glyph highlights differ")
		}
		before := builds
		tt.Advance(time.Second)
		if builds != before || calls != 0 {
			t.Fatal("static glow scheduled frames or dispatched an action")
		}
		tt.Key(0, ui.KeyEnter)
		if open || calls != 1 || !tt.Focused("Actions") {
			t.Fatal("glow altered native dispatch or focus")
		}
	}
}

func glyphPixels(img *image.RGBA, r image.Rectangle) []byte {
	var pixels []byte
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			p := img.RGBAAt(x, y)
			pixels = append(pixels, p.R, p.G, p.B, p.A)
		}
	}
	return pixels
}

func glyphInkDistance(pixels []byte, ink ui.Color) int {
	best := 3 * 255
	for i := 0; i < len(pixels); i += 4 {
		distance := 0
		for j, target := range []byte{ink.R, ink.G, ink.B} {
			delta := int(pixels[i+j]) - int(target)
			if delta < 0 {
				delta = -delta
			}
			distance += delta
		}
		best = min(best, distance)
	}
	return best
}
