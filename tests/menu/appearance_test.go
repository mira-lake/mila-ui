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
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type appearanceHost struct {
	app    *ui.Signal[*theme.Appearance]
	window *ui.Signal[*ui.Theme]
}

func (h *appearanceHost) openMenu(t *testing.T, form string, adopt bool) *ui.Tester {
	t.Helper()
	open := ui.NewSignal(false)
	var state menu.ActionMenuState
	invoke := func(string) { t.Fatal("unexpected menu action") }
	highlight := &menu.MenuHighlight{Background: s.RGB(128, 96, 148).Alpha(.6)}
	children := []menu.Entry{
		{ID: "custom", Label: "Custom", Highlight: highlight},
		{ID: "remove", Label: "Remove", Danger: true},
	}
	groups := []menu.MenuGroup{{Items: []menu.Entry{{ID: "more", Label: "More", Children: []menu.MenuGroup{{Items: children}}}}}}
	actions := []menu.ActionItem{{ID: "more", Label: "More", Children: []menu.ActionItem{
		{ID: "custom", Label: "Custom", Highlight: highlight, HoldDuration: time.Second, OnInvoke: invoke},
		{ID: "archive", Label: "Archive", HoldDuration: time.Second, OnInvoke: invoke},
		{ID: "remove", Label: "Remove", Danger: true, HoldDuration: time.Second, OnInvoke: invoke},
	}}}

	kit := testkit.New(t, func() {
		c := ui.Current()
		if adopt {
			theme.AdoptAppearance(h.app)
		} else {
			c.SetTheme(ui.Untrack(h.window.Get))
			ui.Watch(h.window.Get, func(next, _ *ui.Theme) {
				c.SetTheme(next)
			})
		}
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(s.RGB(172, 117, 95))).Children(func() {
			switch form {
			case "StyleMenuPanel":
				m := ui.MenuBase(open)
				m.Trigger.Label("Actions").Style(s.Size(100, 32))
				m.Popup(func(panel ui.Element) {
					menu.StyleMenuPanel(panel).Label("Actions")
					m.Item().FocusRing(false).Label("More").Style(s.Height(36))
				})
			case "DropdownMenu":
				menu.DropdownMenu(open, groups, menu.Options{Label: prop.Str("Actions"), OnAction: invoke})
			case "ContextMenu":
				target := ui.Box().Style(s.Size(100, 32)).TabStop(true)
				menu.ContextMenu(target, open, groups, menu.ContextMenuOptions{Label: prop.Str("Actions"), OnAction: invoke})
			case "ActionMenu":
				menu.ActionMenu(&state, menu.ActionMenuOptions{TriggerLabel: prop.Str("Actions"), ObjectID: prop.Str("record"), Actions: func() []menu.ActionItem { return actions }}, ui.Element{})
			}
		})
	}, testkit.WithSize(680, 240), testkit.WithoutTheme())
	tt := kit.Tester
	if form == "ContextMenu" {
		tt.RightClickAt(ui.Point{X: 40, Y: 32})
	} else {
		menuClick(t, tt, "Actions")
	}
	menuAccess(t, tt, ui.RoleMenu, "Actions")
	return tt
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
		check := func(x, y int, what string, want s.Color) {
			t.Helper()
			if got := img.RGBAAt(x, y); got != (color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}) {
				t.Errorf("menu %q %s at (%d,%d) = %v, want %v", part.Name, what, x, y, got, want)
			}
		}
		face, border := tok.Surface.Overlay, tok.Border.Floating
		if tok.Mode == theme.AppearanceBlack {
			edge := tok.OLEDFrameBorder(theme.OLEDFrameRest)
			face, border = tok.Surface.Canvas, edge
			check(int(r.X+theme.TokensFor(nil).Radius.Panel+1), bottom-1, "near-corner border", edge)
		}
		check(x, bottom-4, "face", face)
		check(x, bottom-1, "border", theme.Composite(border, s.RGB(face.R, face.G, face.B)))
	}
	if found != count {
		t.Fatalf("found %d open menu panels, want %d", found, count)
	}
}

func TestMenuWindowAppearance(t *testing.T) {
	modes := []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack}
	for _, mode := range modes {
		window := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
		matched := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: true, PanelMaterial: theme.PanelTranslucent})
		matched.Overlay = s.RGB(51, 97, 130).Alpha(float32(matched.Overlay.A) / 255)
		solid := *matched
		solid.Overlay = theme.WithAlpha8(matched.Overlay, 255)
		if mode == theme.AppearanceDark {
			if ratio := theme.ContrastRatio(solid.TokensPtr().Border.Floating, solid.Overlay); ratio < theme.ContrastNormalText {
				t.Errorf("dark opaque high-contrast menu border ratio = %.3f", ratio)
			}
		}

		for _, form := range []string{"StyleMenuPanel", "DropdownMenu", "ContextMenu", "ActionMenu"} {
			t.Run(string(mode)+"/"+form, func(t *testing.T) {
				h := appearanceHost{
					app:    ui.NewSignal(window),
					window: ui.NewSignal(window.Theme),
				}
				tt := h.openMenu(t, form, true)
				tt.Key(0, ui.KeyHome)

				checkAppearance := func(panels int) {
					t.Helper()
					h.app.Set(window)
					tt.Frame()
					checkMenuPanels(t, tt, panels, window.Tokens())

					h.app.Set(matched)
					tt.Frame()
					r := menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds
					x, y := int(r.X+r.W/2), int(r.Y+r.H)-4
					face := tt.Image().RGBAAt(x, y)
					if mode != theme.AppearanceBlack {
						edge := matched.TokensPtr().Border.Floating
						if got := tt.Image().RGBAAt(x, y+3); got != (color.RGBA{R: edge.R, G: edge.G, B: edge.B, A: 255}) {
							t.Errorf("translucent menu border = %v, want %v", got, edge)
						}
					}
					tt.SetPreferences(ui.Preferences{ReduceTransparency: true})
					checkMenuPanels(t, tt, panels, solid.Tokens())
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
				h.app.Set(window)
				tt.Frame()
				if form == "ActionMenu" {
					tt.Key(0, ui.KeyHome)
					for i, label := range []string{"Custom", "Archive", "Remove"} {
						if i > 0 {
							tt.Key(0, ui.KeyDown)
						}
						h.checkHold(t, tt, label)
					}
				}
			})

			t.Run(string(mode)+"/"+form+"/unadopted", func(t *testing.T) {
				h := appearanceHost{
					window: ui.NewSignal(window.Theme),
				}
				tt := h.openMenu(t, form, false)
				checkMenuPanels(t, tt, 1, theme.TokensFor(window.Theme))
			})
		}
	}
}

func (h *appearanceHost) checkHold(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	r := menuAccess(t, tt, ui.RoleMenuItem, label).Bounds
	// Sample the fill and its full advancing edge away from the text and rounded ends.
	strip := image.Rect(int(r.X+8), int(r.Y+4), int(r.X+r.W-8), int(r.Y+4)+1)
	tt.KeyPress(0, ui.KeySpace)
	tt.Advance(300 * time.Millisecond)
	active := glyphPixels(tt.Image(), strip)

	tt.KeyRelease(0, ui.KeySpace)
	tt.Advance(16 * time.Millisecond)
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
	retract := func(initial *theme.Appearance) (filled, unfilled color.RGBA) {
		h := appearanceHost{
			app:    ui.NewSignal(initial),
			window: ui.NewSignal(initial.Theme),
		}
		tt := h.openMenu(t, "ActionMenu", true)
		tt.Key(0, ui.KeyHome)
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeyEnd)
		tt.KeyPress(0, ui.KeySpace)
		tt.Advance(500 * time.Millisecond)
		tt.KeyRelease(0, ui.KeySpace)
		h.app.Set(black)
		tt.Frame()
		tt.Advance(16 * time.Millisecond)
		r := menuAccess(t, tt, ui.RoleMenuItem, "Remove").Bounds
		img := tt.Image()
		return img.RGBAAt(int(r.X+12), int(r.Y+4)), img.RGBAAt(int(r.X+r.W-12), int(r.Y+4))
	}
	want, rest := retract(black)
	if want == rest {
		t.Fatal("no retracting progress fill on the reference row")
	}
	if got, gotRest := retract(light); got != want || gotRest != rest {
		t.Errorf("retracting fill and unfilled face after switching to black = (%v, %v), want (%v, %v)", got, gotRest, want, rest)
	}
}
