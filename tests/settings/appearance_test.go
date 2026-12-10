package settings_test

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestGroupedDividerReachesBothEdgesOnHover(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			var row ui.Handle
			var bounds ui.Rect
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(appearance.Theme)
				bounds = row.Bounds(c)
				ui.Column(c).Fill().Padding(24).Background(appearance.Theme.Background).Children(func() {
					settings.Section(c, settings.SectionOptions{Title: "General"}, func(s *settings.Scope) {
						s.Row(c.Key("autosave"), settings.RowOptions{Title: "Auto save"}, nil)
						s.Row(c.Key("notifications"), settings.RowOptions{Title: "Notifications"}, nil).Bind(&row)
						s.Row(c.Key("updates"), settings.RowOptions{Title: "Updates"}, nil)
					})
				})
			}, 460, 300)
			tt.Frame()
			if bounds.W == 0 || bounds.H == 0 {
				t.Fatal("missing grouped notifications row")
			}
			center := int(bounds.X + bounds.W/2)
			y := int(bounds.Y)
			before := tt.Image().RGBAAt(center, y+4)
			tt.Move(float32(center), bounds.Y+bounds.H/2)
			img := tt.Image()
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
	appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := appearance.Tokens()
	active := "general"
	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(appearance.Theme)
		ui.Column(c).Fill().Padding(12).Background(tok.Surface.Canvas).Children(func() {
			settings.SubNavLayout(c, &active, []settings.SubNavItem{
				{ID: "general", Label: "General"},
				{ID: "account", Label: "Account", Modified: true},
			}, settings.SubNavOptions{Orientation: settings.SubNavHorizontal}, nil)
		})
	}, 420, 260, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tab, ok := tt.AccessByRole(ui.RoleTab, "Account")
	if !ok || tab.Selected {
		t.Fatalf("expected an inactive Account tab, got %+v", tab)
	}
	r := tab.Bounds
	x, y := r.X+r.W/2, r.Y+r.H/2
	edgeX, edgeY := int(x), int(r.Y)
	dotX, dotY := int(r.X+r.W-6), int(r.Y+7)
	check := func(state string, wantEdge ui.Color) {
		t.Helper()
		img := tt.Image()
		edge := img.RGBAAt(edgeX, edgeY)
		dot := img.RGBAAt(dotX, dotY)
		if want := (color.RGBA{R: wantEdge.R, G: wantEdge.G, B: wantEdge.B, A: wantEdge.A}); edge != want {
			t.Errorf("%s perimeter pixel = %v, want %v", state, edge, want)
		}
		mark := tok.Selection.Mark
		if want := (color.RGBA{R: mark.R, G: mark.G, B: mark.B, A: mark.A}); dot != want {
			t.Errorf("%s modified dot pixel = %v, want %v", state, dot, want)
		}
	}
	tt.Move(x, y)
	check("hovered", tok.Action.GhostBorderHover)
	tt.Press(x, y)
	check("pressed", tok.Action.GhostBorderPressed)
}

func TestSettingsSemanticAppearance(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/highContrast=%t", mode, highContrast), func(t *testing.T) {
				appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast})
				tok := appearance.Tokens()
				host := tok.Surface.Canvas
				if mode == theme.AppearanceBlack {
					// A nonblack host exposes transparent OLED cards and shadow bleed.
					host = theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Tokens().Surface.Raised
				}
				active := "profile"
				pinned := true
				var stage ui.Handle
				var previewBounds ui.Rect
				var scroll ui.ScrollState
				tt := ui.NewTesterWith(func(c *ui.Context) {
					c.SetTheme(appearance.Theme)
					previewBounds = stage.Bounds(c)
					ui.Column(c).Fill().Padding(16).Gap(12).Background(host).Children(func() {
						settings.PageHeader(c.Key("header"), settings.PageHeaderOptions{
							Title: "Settings", Context: "Workspace", Divider: true,
						})
						settings.SubNavLayout(c.Key("nav"), &active, []settings.SubNavItem{
							{ID: "profile", Label: "Profile"},
							{ID: "account", Label: "Account"},
						}, settings.SubNavOptions{Orientation: settings.SubNavHorizontal}, func(string) {
							settings.PinnedStage(c.Key("stage"), &pinned, settings.PinnedStageOptions{
								Title: "Preview", UnpinLabel: "Unpin preview", Scroll: &scroll, ViewportHeight: 320,
							}, func() {
								ui.Box(c).FillWidth().Height(20).Bind(&stage)
							}, func() {
								settings.Section(c.Key("group"), settings.SectionOptions{
									Title: "Runtime", Tone: settings.ToneDanger,
								}, func(s *settings.Scope) {
									s.Row(c.Key("row"), settings.RowOptions{
										Title: "Clear", Badge: "Destructive", BadgeTone: settings.ToneDanger,
										Notice: "Restart required", NoticeTone: settings.ToneWarning, Modified: true,
									}, nil)
									s.Block(c.Key("space"), settings.BlockOptions{Flush: true}, func() {
										ui.Box(c).FillWidth().Height(300)
									})
								})
							})
						})
					})
				}, 460, 490, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.Frame()
				bounds := func(role ui.Role, name string) ui.Rect {
					t.Helper()
					node, ok := tt.AccessByRole(role, name)
					if !ok {
						t.Fatalf("missing %v %q", role, name)
					}
					return node.Bounds
				}
				assertPixel := func(part string, x, y int, want ui.Color) {
					t.Helper()
					got := tt.Image().RGBAAt(x, y)
					// Source-over blending in the software renderer can round by one byte.
					dr, dg, db := int(got.R)-int(want.R), int(got.G)-int(want.G), int(got.B)-int(want.B)
					if got.A != want.A || max(dr, dg, db) > 1 || min(dr, dg, db) < -1 {
						t.Errorf("%s pixel at (%d,%d) = %v, want %v", part, x, y, got, want)
					}
				}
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
				badge := bounds(ui.RoleText, "Destructive")
				assertPixel("danger badge face", int(badge.X)-3, int(badge.Y+badge.H/2), theme.Composite(tok.Status.Danger.Surface, sectionFace))

				tt.Key(0, ui.KeyTab)
				if !tt.Focused("Profile") {
					t.Fatal("keyboard Tab did not focus the selected page")
				}
				img := tt.Image()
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
				tt.Key(0, ui.KeyRight)
				if active != "account" || !tt.Focused("Account") {
					t.Fatal("arrow navigation lost selection or keyboard focus")
				}

				tt.Move(tab.X+tab.W/2, tab.Y+tab.H/2)
				if mode == theme.AppearanceBlack {
					assertPixel("unselected OLED hover perimeter", tabX, tabY, tok.Action.GhostBorderHover)
					assertPixel("unselected OLED hover face", tabX, tabY+5, tok.Surface.Canvas)
				} else {
					assertPixel("unselected tab hover face", tabX, tabY+5, theme.Composite(tok.Surface.Hover, tok.Surface.Base))
				}

				scroll.Y = 40
				tt.Frame()
				if scroll.Y <= 2 {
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
