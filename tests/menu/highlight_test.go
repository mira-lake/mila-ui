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

func TestActionMenuLeadingIconHighlightAndLegacyPrecedence(t *testing.T) {
	for _, dark := range []bool{false, true} {
		state := menu.ActionMenuState{}
		legacyCalls, actions := 0, 0
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(dark))
			ui.Column(c).Padding(20).Children(func() {
				menu.ActionMenu(c, &state, menu.ActionMenuOptions{
					ObjectID: "original", TriggerLabel: "Actions",
					Actions: []menu.ActionItem{{
						ID: "new", Label: "New", LeadingIcon: icons.Plus(),
						Icon: func(c *ui.Context) { legacyCalls++; ui.Icon(c, icons.Square()) },
						Invoke: func(id string) {
							if id != "original" {
								t.Fatal("icon changed action ownership")
							}
							actions++
						},
					}},
				}, ui.Element{})
			})
		}, 500, 360)
		menuClick(t, tt, "Actions")
		row := menuAccess(t, tt, ui.RoleMenuItem, "New").Bounds
		region := image.Rect(int(row.X+10), int(row.Y+row.H/2-8), int(row.X+26), int(row.Y+row.H/2+8))
		idle := glyphPixels(tt.Image(), region)
		tt.Move(row.X+row.W/2, row.Y+row.H/2)
		pointer := glyphPixels(tt.Image(), region)
		if bytes.Equal(idle, pointer) || legacyCalls != 0 {
			t.Fatal("typed icon did not highlight or also invoked legacy content")
		}
		tt.Move(450, 300)
		tt.Key(0, ui.KeyHome)
		if !bytes.Equal(pointer, glyphPixels(tt.Image(), region)) {
			t.Fatal("typed action icon has different pointer and keyboard highlights")
		}
		tt.Advance(time.Second)
		if tt.FramePending() || actions != 0 {
			t.Fatal("static action glyph keeps scheduling or dispatched on highlight")
		}
		tt.Key(0, ui.KeyEnter)
		if state.Open || actions != 1 || !tt.Focused("Actions") {
			t.Fatal("typed icon changed activation or focus return")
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

func TestDropdownMenuUsesLeadingSlotOnlyForDecoratedPanels(t *testing.T) {
	open, decorated, checked := true, false, false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(20).Children(func() {
			first := menu.MenuEntry{ID: "toggle", Label: "Show time", KeepOpen: true}
			if decorated {
				first.Checked = &checked
			}
			menu.DropdownMenu(c, &open, []menu.MenuGroup{
				{ID: "view", Items: []menu.MenuEntry{first}},
				{ID: "edit", Items: []menu.MenuEntry{{ID: "rename", Label: "Rename"}}},
			}, menu.MenuOptions{Label: "Actions", OnAction: func(string) {}})
		})
	}, 390, 260)
	leadingRegion := func(row ui.Rect) image.Rectangle {
		return image.Rect(int(row.X+10), int(row.Y+row.H/2-8), int(row.X+26), int(row.Y+row.H/2+8))
	}
	rename := menuAccess(t, tt, ui.RoleMenuItem, "Rename").Bounds
	ink := theme.Theme(true).Text
	if d := glyphInkDistance(glyphPixels(tt.Image(), leadingRegion(rename)), ink); d > 125 {
		t.Error("text-only panel keeps a blank leading slot")
	}

	decorated = true
	tt.Frame()
	rename = menuAccess(t, tt, ui.RoleMenuItem, "Rename").Bounds
	if d := glyphInkDistance(glyphPixels(tt.Image(), leadingRegion(rename)), ink); d <= 125 {
		t.Error("plain items no longer reserve the leading slot in a mixed panel")
	}
	row := menuAccess(t, tt, ui.RoleMenuItemCheckBox, "Show time").Bounds
	ink = theme.Theme(true).TextMuted
	if d := glyphInkDistance(glyphPixels(tt.Image(), leadingRegion(row)), ink); d > 125 {
		t.Errorf("unchecked item has no visible affordance: ink distance %d", d)
	}
	menuClick(t, tt, "Show time")
	if !checked || !open {
		t.Fatal("check affordance changed native toggle or keep-open semantics")
	}
}
