package settings_test

import (
	"fmt"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestGroupedDividerReachesBothEdgesOnHover(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			var rowEl ui.Element
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Padding(24),
					s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
				).Children(func() {
					settings.Section(settings.SectionOptions{Title: prop.Str("General")}, func(sc *settings.Scope) {
						sc.Row(settings.RowOptions{Title: prop.Str("Auto save")}, nil)
						rowEl = sc.Row(settings.RowOptions{Title: prop.Str("Notifications")}, nil)
						sc.Row(settings.RowOptions{Title: prop.Str("Updates")}, nil)
					})
				})
			}, testkit.WithSize(460, 300), testkit.WithMode(mode))
			h.SettleFrames(2)

			bounds := rowEl.Bounds()
			if bounds.W == 0 || bounds.H == 0 {
				t.Fatal("missing grouped notifications row")
			}
			center := int(bounds.X + bounds.W/2)
			y := int(bounds.Y)
			before := h.Image().RGBAAt(center, y+4)
			h.MoveTo(ui.Point{X: float32(center), Y: bounds.Y + bounds.H/2})
			h.Frame()
			img := h.Image()
			if mode != theme.AppearanceBlack && img.RGBAAt(center, y+4) == before {
				t.Fatal("notifications row did not enter its hover state")
			}
			rule := img.RGBAAt(center, y)
			if rule == img.RGBAAt(center, y-1) {
				t.Fatalf("missing divider at y=%d: %v", y, rule)
			}
			for _, x := range []int{int(bounds.X), int(bounds.X+bounds.W) - 1} {
				if pixel := img.RGBAAt(x, y); pixel != rule {
					t.Errorf("divider at (%d,%d) = %v, center = %v", x, y, pixel, rule)
				}
			}
		})
	}
}

func TestOLEDModifiedInactiveTabPaintsDotAndPerimeter(t *testing.T) {
	tok := theme.Resolve(theme.AppearanceBlack, false)
	active := ui.NewSignal("general")
	h := testkit.New(t, func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Padding(12),
			s.Background(tok.Surface.Canvas),
		).Children(func() {
			settings.SubNavLayout(active, []settings.SubNavItem{
				{ID: "general", Label: "General"},
				{ID: "account", Label: "Account", Modified: true},
			}, settings.SubNavOptions{Orientation: settings.SubNavHorizontal}, nil)
		})
	}, testkit.WithSize(420, 260), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	tab, ok := h.AccessByRole(ui.RoleTab, "Account")
	if !ok || tab.Selected {
		t.Fatalf("expected an inactive Account tab, got %+v", tab)
	}
	r := tab.Bounds
	x, y := r.X+r.W/2, r.Y+r.H/2
	edgeX, edgeY := int(x), int(r.Y)
	dotX, dotY := int(r.X+r.W-6), int(r.Y+7)
	check := func(state string, wantFill s.Color) {
		t.Helper()
		h.Frame()
		img := h.Image()
		edge := img.RGBAAt(edgeX, edgeY)
		dot := img.RGBAAt(dotX, dotY)
		if want := (color.RGBA{R: wantFill.R, G: wantFill.G, B: wantFill.B, A: wantFill.A}); edge != want {
			t.Errorf("%s fill pixel = %v, want borderless %v", state, edge, want)
		}
		mark := tok.Selection.Mark
		if want := (color.RGBA{R: mark.R, G: mark.G, B: mark.B, A: mark.A}); dot != want {
			t.Errorf("%s modified dot pixel = %v, want %v", state, dot, want)
		}
	}
	h.MoveTo(ui.Point{X: x, Y: y})
	check("hovered", tok.Surface.Hover)
	h.Press(ui.Point{X: x, Y: y}, 0)
	check("pressed", tok.Surface.Pressed)
}

func TestSettingsSemanticAppearance(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/highContrast=%t", mode, highContrast), func(t *testing.T) {
				tok := theme.Resolve(mode, highContrast)
				host := tok.Surface.Canvas
				if mode == theme.AppearanceBlack {
					// A nonblack host exposes transparent OLED cards and shadow bleed.
					host = theme.Resolve(theme.AppearanceDark, false).Surface.Raised
				}
				active := ui.NewSignal("profile")
				pinned := ui.NewSignal(true)
				var stageEl ui.Element
				scroll := ui.NewScrollState()

				h := testkit.New(t, func() {
					ui.Column().Style(
						s.Width(s.Fill),
						s.Height(s.Fill),
						s.Padding(16),
						s.Gap(12),
						s.Background(host),
					).Children(func() {
						settings.PageHeader(settings.PageHeaderOptions{
							Title: prop.Str("Settings"), Context: prop.Str("Workspace"), Divider: true,
						})
						settings.SubNavLayout(active, []settings.SubNavItem{
							{ID: "profile", Label: "Profile"},
							{ID: "account", Label: "Account"},
						}, settings.SubNavOptions{Orientation: settings.SubNavHorizontal}, func(string) {
							settings.PinnedStage(pinned, settings.PinnedStageOptions{
								Title: prop.Str("Preview"), UnpinLabel: prop.Str("Unpin preview"), Scroll: scroll, ViewportHeight: 320,
							}, func() {
								stageEl = ui.Box().Style(s.Width(s.Fill), s.Height(20))
							}, func() {
								settings.Section(settings.SectionOptions{
									Title: prop.Str("Runtime"), Tone: func() settings.Tone { return settings.ToneDanger },
								}, func(sc *settings.Scope) {
									sc.Row(settings.RowOptions{
										Title: prop.Str("Clear"), Badge: prop.Str("Destructive"),
										BadgeTone:  func() settings.Tone { return settings.ToneDanger },
										Notice:     prop.Str("Restart required"),
										NoticeTone: func() settings.Tone { return settings.ToneWarning },
										Modified:   prop.True,
									}, nil)
									sc.Block(settings.BlockOptions{Flush: true}, func() {
										ui.Box().Style(s.Width(s.Fill), s.Height(300))
									})
								})
							})
						})
					})
				}, testkit.WithSize(460, 490), testkit.WithMode(mode), testkit.WithHighContrast(highContrast), testkit.WithReduceMotion(true))
				h.SettleFrames(3)

				bounds := func(role ui.AccessRole, name string) ui.Rect {
					t.Helper()
					node, ok := h.AccessByRole(role, name)
					if !ok {
						t.Fatalf("missing %v %q", role, name)
					}
					return node.Bounds
				}
				assertPixel := func(part string, x, y int, want s.Color) {
					t.Helper()
					got := h.Image().RGBAAt(x, y)
					dr, dg, db := int(got.R)-int(want.R), int(got.G)-int(want.G), int(got.B)-int(want.B)
					if got.A != want.A || max(dr, dg, db) > 1 || min(dr, dg, db) < -1 {
						t.Errorf("%s pixel at (%d,%d) = %v, want %v", part, x, y, got, want)
					}
				}
				previewBounds := stageEl.Bounds()
				tab := bounds(ui.RoleTab, "Profile")
				tabX, tabY := int(tab.X+tab.W/2), int(tab.Y)
				wantSelectedFace := theme.Composite(tok.Selection.Surface, tok.Surface.Raised)
				switch mode {
				case theme.AppearanceLight:
					wantSelectedFace = tok.Surface.Raised
				case theme.AppearanceBlack:
					wantSelectedFace = theme.Composite(tok.Selection.Surface, tok.Surface.Canvas)
				}
				assertPixel("selected tab face", tabX, tabY+5, wantSelectedFace)
				assertPixel("selected tab border", tabX, tabY, tok.Selection.Border)
				assertPixel("selected tab bottom accent bar", tabX, int(tab.Y+tab.H)-3, tok.Selection.Mark)

				pin := bounds(ui.RoleButton, "Unpin preview")
				assertPixel("pinned control face", int(pin.X+pin.W/2), int(pin.Y)+2, theme.Composite(tok.Selection.Surface, tok.Surface.Base))
				assertPixel("pinned control border", int(pin.X+pin.W/2), int(pin.Y), tok.Selection.Border)
				px, py := int(previewBounds.X+previewBounds.W/2), int(previewBounds.Y+previewBounds.H/2)
				assertPixel("preview card", px, py, tok.Surface.Base)

				notice := bounds(ui.RoleText, "Restart required")
				group := bounds(ui.RoleGroup, "Runtime")
				sectionFace := theme.Composite(tok.Status.Danger.Surface, tok.Surface.Base)
				assertPixel("danger section face", int(group.X+group.W-14), int(notice.Y+notice.H/2), sectionFace)
				assertPixel("modified gutter", int(group.X)+3, int(notice.Y+notice.H/2)-10, tok.Selection.Mark)
				badgeBounds := bounds(ui.RoleText, "Destructive")
				assertPixel("danger badge face", int(badgeBounds.X)-3, int(badgeBounds.Y+badgeBounds.H/2), theme.Composite(tok.Status.Danger.Surface, sectionFace))

				h.Key(0, ui.KeyTab)
				h.Frame()
				if !h.Focused("Profile") {
					t.Fatal("keyboard Tab did not focus the selected page")
				}
				img := h.Image()
				ring := color.RGBA{R: tok.Focus.Ring.R, G: tok.Focus.Ring.G, B: tok.Focus.Ring.B, A: tok.Focus.Ring.A}
				ringWidth := 0
				for y := tabY - 4; y < tabY+6; y++ {
					if img.RGBAAt(tabX, y) == ring {
						ringWidth++
					}
				}
				if ringWidth < int(tok.Focus.Width) {
					t.Errorf("keyboard focus painted %d pixels, want at least %v", ringWidth, tok.Focus.Width)
				}
				h.Key(0, ui.KeyRight)
				h.Frame()
				if active.Peek() != "account" || !h.Focused("Account") {
					t.Fatal("arrow navigation lost selection or keyboard focus")
				}

				h.MoveTo(ui.Point{X: tab.X + tab.W/2, Y: tab.Y + tab.H/2})
				h.Frame()
				if mode == theme.AppearanceBlack {
					if highContrast {
						assertPixel("unselected OLED HC hover perimeter", tabX, tabY, tok.Action.GhostBorderHover)
					} else {
						assertPixel("unselected OLED borderless hover top edge", tabX, tabY, tok.Surface.Hover)
					}
					assertPixel("unselected OLED hover face", tabX, tabY+5, tok.Surface.Hover)
				} else {
					wantHover := theme.Composite(tok.Surface.Hover, tok.Surface.Base)
					assertPixel("unselected non-OLED borderless hover top edge", tabX, tabY, wantHover)
					assertPixel("unselected tab hover face", tabX, tabY+5, wantHover)
				}

				scroll.ScrollTo(0, 40)
				h.SettleFrames(2)
				if scroll.Y() <= 2 {
					t.Fatal("preview body did not scroll")
				}
				assertPixel("elevated preview card", px, py, tok.Surface.Raised)
				if mode == theme.AppearanceBlack {
					assertPixel("outside elevated OLED card", int(previewBounds.X)-21, py, host)
				}
			})
		}
	}
}

func TestSubNavNonOLEDHighContrastOmitsHoverPressPerimeter(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, ori := range []struct {
			name string
			dir  settings.SubNavOrientation
		}{
			{"horizontal", settings.SubNavHorizontal},
			{"vertical", settings.SubNavVertical},
		} {
			t.Run(fmt.Sprintf("%s/%s", mode, ori.name), func(t *testing.T) {
				active := ui.NewSignal("general")
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
						settings.SubNavLayout(active, []settings.SubNavItem{
							{ID: "general", Label: "General"},
							{ID: "account", Label: "Account"},
						}, settings.SubNavOptions{Orientation: ori.dir}, nil)
					})
				}, testkit.WithSize(520, 260), testkit.WithMode(mode), testkit.WithHighContrast(true), testkit.WithReduceMotion(true))
				h.SettleFrames(2)

				tok := h.Tokens().Peek()
				tab := h.MustAccessByRole(ui.RoleTab, "Account").Bounds
				midX, topY := int(tab.X+tab.W/2), int(tab.Y)
				center := ui.Point{X: tab.X + tab.W/2, Y: tab.Y + tab.H/2}
				backdrop := tok.Surface.Base
				hoverFill, pressFill := tok.Surface.Hover, tok.Surface.Pressed
				if ori.dir == settings.SubNavVertical {
					backdrop = tok.Surface.Canvas
					hoverFill, pressFill = tok.Action.GhostHover, tok.Action.GhostPressed
				}
				wantHover := theme.Composite(hoverFill, backdrop)
				wantPress := theme.Composite(pressFill, backdrop)
				wantHoverEdge := theme.Composite(tok.Action.GhostBorderHover, backdrop)
				wantPressEdge := theme.Composite(tok.Action.GhostBorderPressed, backdrop)

				assertNear := func(label string, got color.RGBA, want s.Color) {
					t.Helper()
					if !testkit.RGBANear(got, color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}, 1) {
						t.Errorf("%s top edge = %v, want borderless fill %v", label, got, want)
					}
				}

				h.MoveTo(center)
				h.Frame()
				gotHover := h.Image().RGBAAt(midX, topY)
				assertNear("hover", gotHover, wantHover)
				if testkit.RGBANear(gotHover, color.RGBA{R: wantHoverEdge.R, G: wantHoverEdge.G, B: wantHoverEdge.B, A: 255}, 1) {
					t.Errorf("non-OLED HC hover unexpectedly painted GhostBorderHover %v", gotHover)
				}

				h.Press(center, 0)
				h.Frame()
				gotPress := h.Image().RGBAAt(midX, topY)
				assertNear("press", gotPress, wantPress)
				if testkit.RGBANear(gotPress, color.RGBA{R: wantPressEdge.R, G: wantPressEdge.G, B: wantPressEdge.B, A: 255}, 1) {
					t.Errorf("non-OLED HC press unexpectedly painted GhostBorderPressed %v", gotPress)
				}
				h.Release(ui.Point{X: 2, Y: 2})
			})
		}
	}
}
