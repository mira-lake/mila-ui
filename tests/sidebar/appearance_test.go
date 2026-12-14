package sidebar_test

import (
	"fmt"
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestNeutralSelectionRetainsSurfaceAndSemanticIcon(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			neutral := false
			themeValue := theme.Theme(dark)
			tint := s.Hex("#79bc92")
			nodes := []sidebar.SidebarNode{{ID: "root", Label: "Project", Expanded: true, Children: []sidebar.SidebarNode{
				{ID: "current", Label: "Current conversation", Icon: icons.Circle(), IconColor: tint},
			}}}
			var data hostChanges
			tt := testkit.New(t, func() {
				ui.Current().SetTheme(themeValue)
				ui.DynamicOn(func() bool { data.track(); return neutral }, func(neutral bool) {
					sidebar.Sidebar(nil, nodes, sidebar.Options{TreeGuides: true, SelectedID: prop.Str("current"), NeutralSelection: neutral}).Style(s.Width(320)).Style(s.Height(200))
				})
			}, testkit.WithoutTheme(), testkit.WithSize(340, 220)).Tester
			row, ok := tt.AccessByRole(ui.RoleTreeItem, "Current conversation")
			if !ok || !row.Selected {
				t.Fatal("selected destination missing")
			}
			label, ok := tt.Find("Current conversation")
			if !ok {
				t.Fatal("title missing")
			}
			inkCount := func(r ui.Rect, color s.Color) int {
				count := 0
				img := tt.Image()
				for y := int(r.Y); y < int(r.Y+r.H); y++ {
					for x := int(r.X); x < int(r.X+r.W); x++ {
						p := img.RGBAAt(x, y)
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
			data.publish()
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
				tt := testkit.New(t, func() {
					ui.Current().SetTheme(appearance)
					sidebar.Sidebar(nil, nodes, sidebar.Options{SelectedID: prop.Str("current"), SeparateBranchDisclosure: true}).Style(s.Width(320)).Style(s.Height(160)).Style(s.Background(appearance.Background))
				}, testkit.WithoutTheme(), testkit.WithSize(340, 180)).Tester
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
				if background == base {
					t.Fatalf("selected surface = %v matches page surface = %v, resolved mode = %s", background, base, mode)
				}
				if black {
					wantSel := color.RGBA{tok.Selection.Surface.R, tok.Selection.Surface.G, tok.Selection.Surface.B, 255}
					if background != wantSel {
						t.Fatalf("OLED selected surface = %v, want %v", background, wantSel)
					}
					markerX, markerY := int(row.Bounds.X+4), int(row.Bounds.Y+row.Bounds.H/2)
					if got := img.RGBAAt(markerX, markerY); got != wantSel {
						t.Fatalf("OLED selected row has stray leading bar at (%d,%d): got %v, want %v", markerX, markerY, got, wantSel)
					}
					if kind == "section" {
						wantMark := color.RGBA{tok.Selection.Mark.R, tok.Selection.Mark.G, tok.Selection.Mark.B, 255}
						chapterX := int(row.Bounds.X + 13)
						if got := img.RGBAAt(chapterX, markerY); got != wantMark {
							t.Fatalf("OLED selected section lost chapter mark at (%d,%d): got %v, want %v", chapterX, markerY, got, wantMark)
						}
					}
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
					fx, fy := int(other.Bounds.X+other.Bounds.W/2), int(other.Bounds.Y)
					focus := color.RGBA{tok.Focus.Ring.R, tok.Focus.Ring.G, tok.Focus.Ring.B, 255}
					if img.RGBAAt(fx, fy) != focus || img.RGBAAt(x, y) != background {
						t.Fatal("keyboard focus and selection surface must remain visible on different rows")
					}
					tt.MoveTo(ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2})
					wantHover := color.RGBA{tok.Selection.SurfaceHover.R, tok.Selection.SurfaceHover.G, tok.Selection.SurfaceHover.B, 255}
					img = tt.Image()
					if got := img.RGBAAt(x, y); got != wantHover {
						t.Fatalf("OLED hovered selected surface = %v, want %v", got, wantHover)
					}
					tt.MoveTo(ui.Point{X: other.Bounds.X + other.Bounds.W/2, Y: other.Bounds.Y + other.Bounds.H/2})
					img = tt.Image()
					otherHover := img.RGBAAt(int(other.Bounds.X+other.Bounds.W-60), int(other.Bounds.Y+12))
					if otherHover == base || otherHover.R >= background.R {
						t.Fatalf("OLED unselected hover fill = %v must sit strictly between canvas %v and selection %v", otherHover, base, background)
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

func TestBlackNestedSelectionSurfaceAndOutlinedStatusChip(t *testing.T) {
	appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme
	tok := theme.TokensFor(appearance)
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
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(appearance)
		sidebar.Sidebar(nil, nodes, sidebar.Options{SelectedID: prop.Str("buttons")}).Style(s.Width(320)).Style(s.Height(280)).Style(s.Background(appearance.Background))
	}, testkit.WithoutTheme(), testkit.WithSize(340, 300)).Tester

	selectedRow, ok := tt.AccessByRole(ui.RoleTreeItem, "Buttons")
	unselectedRow, okU := tt.AccessByRole(ui.RoleTreeItem, "Files")
	title, found := tt.Find("Buttons")
	if !ok || !okU || !found || !selectedRow.Selected {
		t.Fatal("missing nested selected or unselected destination")
	}
	img := tt.Image()
	black := color.RGBA{0, 0, 0, 255}
	wantSel := color.RGBA{tok.Selection.Surface.R, tok.Selection.Surface.G, tok.Selection.Surface.B, 255}
	// Selected destination paints a clean charcoal row fill without a stray leading bar.
	if got := img.RGBAAt(int(selectedRow.Bounds.X+6), int(selectedRow.Bounds.Y+selectedRow.Bounds.H/2)); got != wantSel {
		t.Fatalf("nested OLED selection fill missing on leading edge: got %v, want %v", got, wantSel)
	}
	nearTitleX := int(title.X - 8)
	if got := img.RGBAAt(nearTitleX, int(selectedRow.Bounds.Y+selectedRow.Bounds.H/2)); got != wantSel {
		t.Fatalf("nested OLED selection left stray bar beside title at x=%d: got %v, want %v", nearTitleX, got, wantSel)
	}
	// Resting unselected destinations stay pure black.
	if got := img.RGBAAt(int(unselectedRow.Bounds.X+unselectedRow.Bounds.W-20), int(unselectedRow.Bounds.Y+unselectedRow.Bounds.H/2)); got != black {
		t.Fatalf("unselected OLED row is not pure black: got %v", got)
	}

	statusBox, ok := tt.Find("New")
	if !ok {
		t.Fatal("missing status label")
	}
	if got := img.RGBAAt(int(statusBox.X-2), int(statusBox.Y+statusBox.H/2)); got != black {
		t.Fatalf("OLED status chip interior is not pure black: %v", got)
	}
}
