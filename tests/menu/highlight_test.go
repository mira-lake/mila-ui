package menu_test

import (
	"bytes"
	"image"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestOLEDMenuKeepsSelectionMarkSeparateFromPointing(t *testing.T) {
	a := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, PanelMaterial: theme.PanelTranslucent})
	bright := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Tokens().Surface.Canvas
	open := ui.NewSignal(false)
	selected := ui.NewSignal(true)
	actions := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(bright)).Children(func() {
			menu.DropdownMenu(open, []menu.MenuGroup{{ID: "actions", Items: []menu.Entry{
				{ID: "current", Label: "Current", Selected: selected},
				{ID: "remove", Label: "Remove", Danger: true, Highlight: &menu.MenuHighlight{Background: s.RGB(255, 0, 0), Text: s.RGB(0, 255, 0)}},
			}}}, menu.Options{Label: prop.Str("Actions"), OnAction: func(string) { actions++ }})
		})
	}, testkit.WithSize(500, 360), testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceBlack, PanelMaterial: theme.PanelTranslucent}))
	tt := h.Tester
	menuClick(t, tt, "Actions")
	panel := menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds
	if got := tt.Image().RGBAAt(int(panel.X+panel.W/2), int(panel.Y+3)); got != (color.RGBA{A: 255}) {
		t.Fatalf("translucent OLED appearance left a nonblack panel face: %v", got)
	}
	current := menuAccess(t, tt, ui.RoleMenuItemRadio, "Current")
	if !current.Checked {
		t.Fatal("current selection is missing")
	}
	remove := menuAccess(t, tt, ui.RoleMenuItem, "Remove").Bounds
	tt.Key(0, ui.KeyEnd)
	tok := a.Tokens()
	rgbaOf := func(c s.Color) color.RGBA { return color.RGBA{R: c.R, G: c.G, B: c.B, A: 255} }
	checkRow := func(label string, r ui.Rect, wantFill s.Color) {
		t.Helper()
		img := tt.Image()
		want := rgbaOf(wantFill)
		if got := img.RGBAAt(int(r.X+r.W-32), int(r.Y+r.H/2)); got != want {
			t.Fatalf("%s menu row interior = %v, want %v", label, got, want)
		}
		// OLED menu rows use pure grayscale fills without perimeter strokes.
		if got := img.RGBAAt(int(r.X+r.W/2), int(r.Y)); got != want {
			t.Fatalf("%s menu row top edge = %v, want borderless fill %v", label, got, want)
		}
	}
	checkMark := func() {
		t.Helper()
		r := current.Bounds
		mark := image.Rect(int(r.X+r.W-26), int(r.Y+r.H/2-7), int(r.X+r.W-10), int(r.Y+r.H/2+7))
		if glyphInkDistance(glyphPixels(tt.Image(), mark), a.Theme.Text) > 125 {
			t.Fatal("selected check mark is missing")
		}
	}
	// Pointing at danger + custom-highlight Remove uses neutral grayscale Surface.Hover
	// (no red wash, no custom highlight color, no border), keeps danger red ink,
	// while Selected Current keeps its brighter Selection.Surface fill + checkmark.
	checkRow("pointed danger", remove, tok.Surface.Hover)
	checkRow("selected idle", current.Bounds, tok.Selection.Surface)
	checkMark()
	removeText := image.Rect(int(remove.X+10), int(remove.Y+4), int(remove.X+76), int(remove.Y+remove.H-4))
	if d := glyphInkDistance(glyphPixels(tt.Image(), removeText), tok.Action.DangerText); d > 90 {
		t.Fatalf("OLED danger item lost red DangerText ink (distance=%d)", d)
	}
	tt.MoveTo(ui.Point{X: current.Bounds.X + current.Bounds.W/2, Y: current.Bounds.Y + current.Bounds.H/2})
	checkRow("selected pointed", current.Bounds, tok.Selection.SurfaceHover)
	checkRow("idle danger", remove, tok.Surface.Canvas)
	checkMark()
	if actions != 0 || !selected.Peek() || !open.Peek() {
		t.Fatal("pointing changed menu or selection state")
	}
}

func TestMenuGlyphPointerAndKeyboardShareHighlightAndSettle(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		dark := mode == theme.AppearanceDark
		open := ui.NewSignal(false)
		calls := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
				menu.DropdownMenu(open, []menu.MenuGroup{{ID: "actions", Items: []menu.Entry{
					{ID: "new", Label: "New", Icon: icons.Plus()},
					{ID: "locked", Label: "Locked", Icon: icons.Plus(), Disabled: true},
				}}}, menu.Options{Label: prop.Str("Actions"), OnAction: func(string) { calls++ }})
			})
		}, testkit.WithSize(500, 360), testkit.WithMode(mode))
		tt := h.Tester
		menuClick(t, tt, "Actions")
		row := menuAccess(t, tt, ui.RoleMenuItem, "New").Bounds
		// Compare only the decorative icon, away from native row focus outlines.
		region := image.Rect(int(row.X+10), int(row.Y+row.H/2-8), int(row.X+26), int(row.Y+row.H/2+8))
		idle := glyphPixels(tt.Image(), region)
		locked := menuAccess(t, tt, ui.RoleMenuItem, "Locked").Bounds
		lockedRegion := region.Add(image.Pt(int(locked.X-row.X), int(locked.Y-row.Y)))
		lockedIdle := glyphPixels(tt.Image(), lockedRegion)
		tt.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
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
		tt.MoveTo(ui.Point{X: locked.X + locked.W/2, Y: locked.Y + locked.H/2})
		if !bytes.Equal(lockedIdle, glyphPixels(tt.Image(), lockedRegion)) {
			t.Fatal("disabled glyph acquired a hover treatment")
		}
		tt.Key(0, ui.KeyHome)
		keyboard := glyphPixels(tt.Image(), region)
		if !bytes.Equal(pointer, keyboard) {
			t.Fatal("pointer and keyboard glyph highlights differ")
		}
		tt.Advance(time.Second)
		if tt.FrameRequested() || tt.Animating() || calls != 0 {
			t.Fatal("static glow scheduled frames or dispatched an action")
		}
		tt.Key(0, ui.KeyEnter)
		if open.Peek() || calls != 1 || !tt.Focused("Actions") {
			t.Fatal("glow altered native dispatch or focus")
		}
	}
}

func TestActionMenuIconHighlight(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		state := menu.ActionMenuState{}
		actions := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(20)).Children(func() {
				menu.ActionMenu(&state, menu.ActionMenuOptions{
					ObjectID: prop.Str("original"), TriggerLabel: prop.Str("Actions"),
					Actions: func() []menu.ActionItem {
						return []menu.ActionItem{{
							ID: "new", Label: "New", Icon: icons.Plus(),
							OnInvoke: func(id string) {
								if id != "original" {
									t.Fatal("icon changed action ownership")
								}
								actions++
							},
						}}
					},
				}, ui.Element{})
			})
		}, testkit.WithSize(500, 360), testkit.WithMode(mode))
		tt := h.Tester
		menuClick(t, tt, "Actions")
		row := menuAccess(t, tt, ui.RoleMenuItem, "New").Bounds
		region := image.Rect(int(row.X+10), int(row.Y+row.H/2-8), int(row.X+26), int(row.Y+row.H/2+8))
		idle := glyphPixels(tt.Image(), region)
		tt.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
		pointer := glyphPixels(tt.Image(), region)
		if bytes.Equal(idle, pointer) {
			t.Fatal("typed icon did not highlight")
		}
		tt.MoveTo(ui.Point{X: 450, Y: 300})
		tt.Key(0, ui.KeyHome)
		if !bytes.Equal(pointer, glyphPixels(tt.Image(), region)) {
			t.Fatal("typed action icon has different pointer and keyboard highlights")
		}
		tt.Advance(time.Second)
		if tt.FrameRequested() || tt.Animating() || actions != 0 {
			t.Fatal("static action glyph keeps scheduling or dispatched on highlight")
		}
		tt.Key(0, ui.KeyEnter)
		if state.IsOpen() || actions != 1 || !tt.Focused("Actions") {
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

func glyphInkDistance(pixels []byte, ink s.Color) int {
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
	open := ui.NewSignal(true)
	decorated := ui.NewSignal(false)
	checked := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			menu.DropdownMenu(open, func() []menu.MenuGroup {
				first := menu.Entry{ID: "toggle", Label: "Show time", KeepOpen: true}
				if decorated.Get() {
					first.Checked = checked
				}
				return []menu.MenuGroup{
					{ID: "view", Items: []menu.Entry{first}},
					{ID: "edit", Items: []menu.Entry{{ID: "rename", Label: "Rename"}}},
				}
			}, menu.Options{Label: prop.Str("Actions"), OnAction: func(string) {}})
		})
	}, testkit.WithSize(390, 260), testkit.WithMode(theme.AppearanceDark))
	tt := h.Tester
	leadingRegion := func(row ui.Rect) image.Rectangle {
		return image.Rect(int(row.X+10), int(row.Y+row.H/2-8), int(row.X+26), int(row.Y+row.H/2+8))
	}
	rename := menuAccess(t, tt, ui.RoleMenuItem, "Rename").Bounds
	ink := theme.Theme(true).Text
	if d := glyphInkDistance(glyphPixels(tt.Image(), leadingRegion(rename)), ink); d > 125 {
		t.Error("text-only panel keeps a blank leading slot")
	}

	decorated.Set(true)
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
	if !checked.Peek() || !open.Peek() {
		t.Fatal("check affordance changed native toggle or keep-open semantics")
	}
}

func TestSubmenuParentRetainsPathHighlightAcrossModes(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			open := ui.NewSignal(false)
			groups := []menu.MenuGroup{{
				ID: "edit",
				Items: []menu.Entry{
					{ID: "plain", Label: "Plain item"},
					{ID: "other", Label: "Other item"},
					{
						ID:    "find",
						Label: "Find",
						Children: []menu.MenuGroup{{
							ID: "find-grp",
							Items: []menu.Entry{
								{ID: "idle-sub", Label: "Sibling"},
								{
									ID:    "find-in",
									Label: "Find in",
									Children: []menu.MenuGroup{{
										ID:    "scope",
										Items: []menu.Entry{{ID: "workspace", Label: "Workspace"}},
									}},
								},
							},
						}},
					},
				},
			}}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
					menu.DropdownMenu(open, groups, menu.Options{
						Label:    prop.Str("Actions"),
						OnAction: func(string) {},
					})
				})
			}, testkit.WithSize(720, 360), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			tt := h.Tester
			menuClick(t, tt, "Actions")

			// Navigate via keyboard into two nested submenus: Find -> Find in -> Workspace.
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyDown)  // focus Other item
			tt.Key(0, ui.KeyDown)  // focus Find
			tt.Key(0, ui.KeyRight) // open Find submenu
			tt.Key(0, ui.KeyDown)  // focus Find in
			tt.Key(0, ui.KeyRight) // open Find in submenu -> focus Workspace
			if !tt.Focused("Workspace") {
				t.Fatalf("expected Workspace focused in 2nd-level submenu")
			}

			plain := menuAccess(t, tt, ui.RoleMenuItem, "Plain item").Bounds
			find := menuAccess(t, tt, ui.RoleMenuItem, "Find").Bounds
			idleSub := menuAccess(t, tt, ui.RoleMenuItem, "Sibling").Bounds
			findIn := menuAccess(t, tt, ui.RoleMenuItem, "Find in").Bounds
			img := tt.Image()

			isHighlighted := func(active, idle ui.Rect) bool {
				if mode == theme.AppearanceBlack {
					// OLED marks active rows with an edge stroke at the top border.
					return img.RGBAAt(int(active.X+active.W/2), int(active.Y)) != img.RGBAAt(int(idle.X+idle.W/2), int(idle.Y))
				}
				return img.RGBAAt(int(active.X+active.W-28), int(active.Y+active.H/2)) != img.RGBAAt(int(idle.X+idle.W-28), int(idle.Y+idle.H/2))
			}

			if !isHighlighted(find, plain) {
				t.Errorf("mode=%s: root parent 'Find' lost path highlight while descendant submenu is open", mode)
			}
			if !isHighlighted(findIn, idleSub) {
				t.Errorf("mode=%s: nested parent 'Find in' lost path highlight while child submenu is open", mode)
			}

			// Escape closes child submenu back to Find in, then back to Find; closing clears parent highlight when focus moves away.
			tt.Key(0, ui.KeyEscape)
			tt.Key(0, ui.KeyEscape)
			tt.Key(0, ui.KeyHome) // move focus to Plain item; Other item stays idle
			other := menuAccess(t, tt, ui.RoleMenuItem, "Other item").Bounds
			img = tt.Image()
			if isHighlighted(find, other) {
				t.Errorf("mode=%s: 'Find' retained path highlight after its submenu closed and focus moved away", mode)
			}
		})
	}
}
