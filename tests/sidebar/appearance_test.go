package sidebar_test

import (
	"fmt"
	"image/color"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestNeutralSelectionRetainsSurfaceAndSemanticIcon(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			neutral := false
			themeValue := theme.Theme(dark)
			tint := ui.Hex("#79bc92")
			nodes := []sidebar.SidebarNode{{ID: "root", Label: "Project", Expanded: true, Children: []sidebar.SidebarNode{
				{ID: "current", Label: "Current conversation", Icon: icons.Circle(), IconColor: tint},
			}}}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(themeValue)
				sidebar.Sidebar(c, nodes, sidebar.SidebarOptions{TreeGuides: true, SelectedID: "current", NeutralSelection: neutral}).Width(320).Height(200)
			}, 340, 220)
			row, ok := tt.AccessByRole(ui.RoleTreeItem, "Current conversation")
			if !ok || !row.Selected {
				t.Fatal("selected destination missing")
			}
			label, ok := tt.Find("Current conversation")
			if !ok {
				t.Fatal("title missing")
			}
			inkCount := func(r ui.Rect, color ui.Color) int {
				count := 0
				for y := int(r.Y); y < int(r.Y+r.H); y++ {
					for x := int(r.X); x < int(r.X+r.W); x++ {
						p := tt.Image().RGBAAt(x, y)
						if p.R == color.R && p.G == color.G && p.B == color.B {
							count++
						}
					}
				}
				return count
			}
			if inkCount(label, themeValue.Text) != 0 {
				t.Fatal("default selection unexpectedly uses neutral title ink")
			}
			x, y := int(row.Bounds.X+row.Bounds.W-8), int(row.Bounds.Y+5)
			background := tt.Image().RGBAAt(x, y)
			icon := ui.Rect{X: label.X - 24, Y: label.Y + (label.H-16)/2, W: 16, H: 16}
			beforeIcon := inkCount(icon, tint)
			neutral = true
			tt.Frame()
			after, ok := tt.AccessByRole(ui.RoleTreeItem, "Current conversation")
			if !ok || !after.Selected || after.Bounds != row.Bounds || tt.Image().RGBAAt(x, y) != background {
				t.Fatal("neutral ink changed selected surface, geometry or semantics")
			}
			if inkCount(label, themeValue.Text) == 0 || beforeIcon == 0 || inkCount(icon, tint) != beforeIcon {
				t.Fatal("neutral title ink is missing or replaced the supplied status tint")
			}
		})
	}
}

func TestPlainSelectedTitleContrastAndIndependentFocus(t *testing.T) {
	for _, options := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight}, {Mode: theme.AppearanceDark}, {Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceLight, HighContrast: true}, {Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		mode := options.Mode
		for _, kind := range []string{"leaf", "branch", "section"} {
			t.Run(fmt.Sprintf("%s/hc=%t/%s", mode, options.HighContrast, kind), func(t *testing.T) {
				appearance := theme.NewAppearance(options).Theme
				tok := theme.TokensFor(appearance)
				// Wide, repeated glyph strokes include opaque foreground pixels.
				nodes := []sidebar.SidebarNode{
					{ID: "current", Label: "Current WWWMMM"},
					{ID: "other", Label: "Other destination"},
				}
				if kind != "leaf" {
					nodes[0].Selectable = true
					nodes[0].Section = kind == "section"
					nodes[0].Children = []sidebar.SidebarNode{{ID: "child", Label: "Child destination"}}
				}
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(appearance)
					sidebar.Sidebar(c, nodes, sidebar.SidebarOptions{SelectedID: "current", SeparateBranchDisclosure: true}).
						Width(320).Height(160).Background(appearance.Background)
				}, 340, 180)
				row, ok := tt.AccessByRole(ui.RoleTreeItem, nodes[0].Label)
				title, found := tt.Find(nodes[0].Label)
				if !ok || !found || !row.Selected {
					t.Fatal("selected destination or its title is missing")
				}
				img := tt.Image()
				x, y := int(row.Bounds.X+row.Bounds.W-60), int(row.Bounds.Y+12)
				background := img.RGBAAt(x, y)
				base := color.RGBA{R: appearance.Background.R, G: appearance.Background.G, B: appearance.Background.B, A: 255}
				black := mode == theme.AppearanceBlack
				if (background == base) != black {
					t.Fatalf("selected surface = %v, page surface = %v, resolved mode = %s", background, base, mode)
				}
				markerX, markerY := int(row.Bounds.X+4), int(row.Bounds.Y+row.Bounds.H/2)
				marker := color.RGBA{appearance.Text.R, appearance.Text.G, appearance.Text.B, 255}
				if black && kind == "section" {
					// The chapter bar itself indicates selection; at its left there is only canvas.
					if img.RGBAAt(markerX, markerY) != base {
						t.Error("chapter and selection markers occupy separate columns")
					}
					markerX = int(title.X - 8 - 2)
				}
				if black && img.RGBAAt(markerX, markerY) != marker {
					t.Fatal("missing selected destination marker")
				}
				ratio := 1.0
				for y := int(title.Y); y < int(title.Y+title.H); y++ {
					for x := int(title.X); x < int(title.X+min(title.W, 120)); x++ {
						ratio = max(ratio, sidebarContrast(img.RGBAAt(x, y), background))
					}
				}
				t.Logf("selected title contrast: %.3f:1 (background %v)", ratio, background)
				if ratio < 4.5 {
					t.Fatalf("selected title contrast %.3f:1 is below 4.5:1", ratio)
				}

				tt.Key(0, ui.KeyTab)
				if current, _ := tt.AccessByRole(ui.RoleTreeItem, nodes[0].Label); !current.Focused || !current.Selected {
					t.Fatal("the selected row did not receive keyboard focus")
				}
				border := tt.Image().RGBAAt(int(row.Bounds.X+row.Bounds.W/2), int(row.Bounds.Y))
				tt.Key(0, ui.KeyDown)
				other, _ := tt.AccessByRole(ui.RoleTreeItem, nodes[1].Label)
				if !other.Focused || other.Selected {
					t.Fatal("keyboard focus did not move independently of selection")
				}
				if current, _ := tt.AccessByRole(ui.RoleTreeItem, nodes[0].Label); current.Focused || !current.Selected {
					t.Fatal("moving focus changed the selected destination")
				}
				img = tt.Image()
				if img.RGBAAt(x, y) != background || img.RGBAAt(int(row.Bounds.X+row.Bounds.W/2), int(row.Bounds.Y)) == border {
					t.Fatal("the focus outline did not leave independently of selection")
				}
				if black {
					x, y := int(other.Bounds.X+other.Bounds.W/2), int(other.Bounds.Y)
					focus := color.RGBA{tok.Focus.Ring.R, tok.Focus.Ring.G, tok.Focus.Ring.B, 255}
					if img.RGBAAt(x, y) != focus || img.RGBAAt(markerX, markerY) != marker {
						t.Fatal("keyboard focus and selection must remain visible on different rows")
					}
					tt.Move(row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2)
					hover := color.RGBA{tok.Border.Strong.R, tok.Border.Strong.G, tok.Border.Strong.B, 255}
					img = tt.Image()
					if img.RGBAAt(int(row.Bounds.X+row.Bounds.W/2), int(row.Bounds.Y)) != hover || img.RGBAAt(markerX, markerY) != marker {
						t.Fatal("pointer stroke and selected marker must coexist on the same row")
					}
				}
			})
		}
	}
}

func sidebarContrast(a, b color.RGBA) float64 {
	linear := func(u uint8) float64 {
		v := float64(u) / 255
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	luminance := func(c color.RGBA) float64 {
		return 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
	}
	la, lb := luminance(a), luminance(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}

func TestBlackNestedSelectionMarkerAndOutlinedStatusChip(t *testing.T) {
	appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme
	nodes := []sidebar.SidebarNode{
		{ID: "group", Label: "Components", Icon: icons.Boxes(), Expanded: true, Children: []sidebar.SidebarNode{
			{ID: "actions", Label: "Actions", Icon: icons.MousePointer(), Expanded: true, Children: []sidebar.SidebarNode{
				{ID: "buttons", Label: "Buttons"},
				{ID: "menus", Label: "Menus", Status: "New"},
			}},
		}},
		{ID: "archive", Label: "Archive", Disabled: true},
		{ID: "files", Label: "Files"},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(appearance)
		sidebar.Sidebar(c, nodes, sidebar.SidebarOptions{SelectedID: "buttons"}).
			Width(320).Height(280).Background(appearance.Background)
	}, 340, 300)

	selectedRow, ok := tt.AccessByRole(ui.RoleTreeItem, "Buttons")
	title, found := tt.Find("Buttons")
	if !ok || !found || !selectedRow.Selected {
		t.Fatal("missing nested selected destination")
	}
	img := tt.Image()
	black := color.RGBA{0, 0, 0, 255}
	marker := color.RGBA{appearance.Text.R, appearance.Text.G, appearance.Text.B, 255}
	// Outer left wall stays black while the nested marker sits beside its own label.
	if got := img.RGBAAt(int(selectedRow.Bounds.X+4), int(selectedRow.Bounds.Y+selectedRow.Bounds.H/2)); got != black {
		t.Fatalf("nested OLED selection left a stray outer-wall bar: %v", got)
	}
	nearTitleX := int(title.X - 8)
	if got := img.RGBAAt(nearTitleX, int(selectedRow.Bounds.Y+selectedRow.Bounds.H/2)); got != marker {
		t.Fatalf("nested OLED selection marker missing beside title at x=%d: got %v, want %v", nearTitleX, got, marker)
	}

	statusBox, ok := tt.Find("New")
	if !ok {
		t.Fatal("missing status label")
	}
	if got := img.RGBAAt(int(statusBox.X-2), int(statusBox.Y+statusBox.H/2)); got != black {
		t.Fatalf("OLED status chip interior is not pure black: %v", got)
	}
}
