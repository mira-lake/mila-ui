package menu_test

import (
	"bytes"
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type appearanceHost struct {
	window   *ui.Theme
	supplied *theme.Appearance
}

func (h *appearanceHost) openMenu(t *testing.T, form string) *ui.Tester {
	t.Helper()
	open := false
	var state menu.ActionMenuState
	invoke := func(string) { t.Fatal("unexpected menu action") }
	highlight := &menu.MenuHighlight{Background: ui.RGB(128, 96, 148).Alpha(.6)}
	children := []menu.Entry{
		{ID: "custom", Label: "Custom", Highlight: highlight},
		{ID: "remove", Label: "Remove", Danger: true},
	}
	groups := []menu.MenuGroup{{Items: []menu.Entry{{ID: "more", Label: "More", Children: []menu.MenuGroup{{Items: children}}}}}}
	actions := []menu.ActionItem{{ID: "more", Label: "More", Children: []menu.ActionItem{
		{ID: "custom", Label: "Custom", Highlight: highlight, HoldDuration: time.Second, Invoke: invoke},
		{ID: "archive", Label: "Archive", HoldDuration: time.Second, Invoke: invoke},
		{ID: "remove", Label: "Remove", Danger: true, HoldDuration: time.Second, Invoke: invoke},
	}}}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(h.window)
		ui.Column(c).Fill().Padding(20).Background(ui.RGB(172, 117, 95)).Children(func() {
			switch form {
			case "StyleMenuPanel":
				m := ui.MenuBase(c, &open)
				m.Trigger.Label("Actions").Size(100, 32)
				m.Popup(func(panel ui.Element) {
					menu.StyleMenuPanel(c, panel, h.supplied).Label("Actions")
					m.Item().Label("More").Height(36)
				})
			case "DropdownMenu":
				menu.DropdownMenu(c, &open, groups, menu.Options{Label: "Actions", Appearance: h.supplied, OnAction: invoke})
			case "ContextMenu":
				target := ui.Box(c).Size(100, 32).Focusable()
				menu.ContextMenu(c, target, &open, groups, menu.ContextMenuOptions{Label: "Actions", Appearance: h.supplied, OnAction: invoke})
			case "ActionMenu":
				menu.ActionMenu(c, &state, menu.ActionMenuOptions{TriggerLabel: "Actions", ObjectID: "record", Actions: actions, Appearance: h.supplied}, ui.Element{})
			}
		})
	}, 680, 240)
	if form == "ContextMenu" {
		tt.RightClickAt(40, 32)
	} else {
		menuClick(t, tt, "Actions")
	}
	menuAccess(t, tt, ui.RoleMenu, "Actions")
	return tt
}

// Compare at the same tester time so the text, outlines and any active hold
// are all checked against the same frame rendered with the window theme alone.
func (h *appearanceHost) checkFallback(t *testing.T, tt *ui.Tester, foreign ...*theme.Appearance) {
	t.Helper()
	h.supplied = nil
	tt.Frame()
	want := bytes.Clone(tt.Image().Pix)
	for _, a := range foreign {
		h.supplied = a
		tt.Frame()
		if !bytes.Equal(tt.Image().Pix, want) {
			t.Fatalf("menu pixels changed with a foreign %s appearance on a %s window", a.Options.Mode, theme.ModeOf(h.window))
		}
	}
}

func checkMenuPanels(t *testing.T, tt *ui.Tester, count int, tok theme.Tokens) {
	t.Helper()
	found := 0
	img := tt.Image()
	for _, part := range tt.AccessAll() {
		if part.Role != ui.RoleMenu {
			continue
		}
		found++
		r := part.Bounds
		x, bottom := int(r.X+r.W/2), int(r.Y+r.H)
		check := func(x, y int, what string, want ui.Color) {
			t.Helper()
			if got := img.RGBAAt(x, y); got != (color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}) {
				t.Errorf("menu %q %s at (%d,%d) = %v, want %v", part.Name, what, x, y, got, want)
			}
		}
		face, border := tok.Surface.Overlay, tok.Border.Floating
		if tok.Mode == theme.AppearanceBlack {
			spec := tok.OLEDCornerSpec(true, theme.CornerBracketRest)
			face, border = tok.Surface.Canvas, spec.MidBorder
			check(int(r.X+theme.RadiusPanel+1), bottom-1, "corner bracket", spec.Bracket)
		}
		check(x, bottom-4, "face", face)
		check(x, bottom-1, "border", theme.Composite(border, ui.RGB(face.R, face.G, face.B)))
	}
	if found != count {
		t.Fatalf("found %d open menu panels, want %d", found, count)
	}
}

func TestMenuWindowAppearance(t *testing.T) {
	modes := []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack}
	for _, mode := range modes {
		window := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
		matched := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: true, OverlayOpacity: .5})
		matched.Overlay = ui.RGB(51, 97, 130).Alpha(matched.Options.OverlayOpacity)
		var foreign []*theme.Appearance
		for _, other := range modes {
			if other != mode {
				foreign = append(foreign, theme.NewAppearance(theme.AppearanceOptions{Mode: other, HighContrast: true, OverlayOpacity: .5}))
			}
		}
		// A value-equal copy of the native theme still belongs to a different window.
		twin, otherTheme := *matched, *window.Theme
		twin.Theme = &otherTheme
		foreign = append(foreign, &twin)
		for _, form := range []string{"StyleMenuPanel", "DropdownMenu", "ContextMenu", "ActionMenu"} {
			t.Run(string(mode)+"/"+form, func(t *testing.T) {
				h := appearanceHost{window: window.Theme}
				tt := h.openMenu(t, form)
				tt.Key(0, ui.KeyHome)
				checkAppearance := func(panels int) {
					t.Helper()
					h.window = window.Theme
					h.checkFallback(t, tt, foreign...)
					checkMenuPanels(t, tt, panels, theme.TokensFor(window.Theme))

					h.window, h.supplied = matched.Theme, matched
					tt.Frame()
					r := menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds
					x, y := int(r.X+r.W/2), int(r.Y+r.H)-4
					face := tt.Image().RGBAAt(x, y)
					tt.SetPreferences(ui.Preferences{ReduceTransparency: true})
					checkMenuPanels(t, tt, panels, theme.TokensForAppearance(matched))
					if opaque := tt.Image().RGBAAt(x, y); (face == opaque) != (mode == theme.AppearanceBlack) {
						t.Errorf("face with and without reduced transparency: %v, %v", opaque, face)
					}
					tt.SetPreferences(ui.Preferences{})
				}
				checkAppearance(1)
				if form == "StyleMenuPanel" {
					return
				}
				tt.Key(0, ui.KeyRight)
				menuAccess(t, tt, ui.RoleMenuItem, "Custom")
				tt.Key(0, ui.KeyHome)
				checkAppearance(2)
				tt.Key(0, ui.KeyEnd)
				h.window = window.Theme
				h.checkFallback(t, tt, foreign[0])
				if form == "ActionMenu" {
					tt.Key(0, ui.KeyHome)
					for i, label := range []string{"Custom", "Archive", "Remove"} {
						if i > 0 {
							tt.Key(0, ui.KeyDown)
						}
						h.checkHold(t, tt, label, foreign[0])
					}
				}
			})
		}
	}
}

func (h *appearanceHost) checkHold(t *testing.T, tt *ui.Tester, label string, foreign *theme.Appearance) {
	t.Helper()
	r := menuAccess(t, tt, ui.RoleMenuItem, label).Bounds
	// Sample the fill and its full advancing edge away from the text and rounded ends.
	strip := image.Rect(int(r.X+8), int(r.Y+4), int(r.X+r.W-8), int(r.Y+4)+1)
	tt.KeyDown(ui.KeySpace)
	tt.Advance(300 * time.Millisecond)
	h.checkFallback(t, tt, foreign)
	active := glyphPixels(tt.Image(), strip)

	tt.KeyUp(ui.KeySpace)
	tt.Advance(16 * time.Millisecond)
	h.checkFallback(t, tt, foreign)
	retracting := glyphPixels(tt.Image(), strip)
	tt.Advance(time.Second)
	idle := glyphPixels(tt.Image(), strip)
	if bytes.Equal(active, idle) || bytes.Equal(retracting, idle) {
		t.Fatalf("%s did not paint progress during both hold and retraction", label)
	}
}

func TestHoldRetractionFollowsWindowThemeChange(t *testing.T) {
	light := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	retract := func(initial *ui.Theme) (filled, unfilled color.RGBA) {
		h := appearanceHost{window: initial}
		if initial == light.Theme {
			h.supplied = light
		}
		tt := h.openMenu(t, "ActionMenu")
		tt.Key(0, ui.KeyHome)
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeyEnd)
		tt.KeyDown(ui.KeySpace)
		tt.Advance(500 * time.Millisecond)
		tt.KeyUp(ui.KeySpace)
		h.window = black.Theme
		tt.Frame()
		tt.Advance(16 * time.Millisecond)
		r := menuAccess(t, tt, ui.RoleMenuItem, "Remove").Bounds
		img := tt.Image()
		return img.RGBAAt(int(r.X+12), int(r.Y+4)), img.RGBAAt(int(r.X+r.W-12), int(r.Y+4))
	}
	want, rest := retract(black.Theme)
	if want == rest {
		t.Fatal("no retracting progress fill on the reference row")
	}
	if got, gotRest := retract(light.Theme); got != want || gotRest != rest {
		t.Errorf("retracting fill and unfilled face after switching to black = (%v, %v), want (%v, %v)", got, gotRest, want, rest)
	}
}
