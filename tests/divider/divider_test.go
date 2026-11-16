package divider_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPlainAndPopulatedSemantics(t *testing.T) {
	for _, variant := range []divider.Variant{divider.Single, divider.Double, divider.Filled} {
		t.Run(fmt.Sprint(variant), func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).FillWidth().Gap(16).Children(func() {
					divider.Divider(c, divider.Options{Variant: variant, Label: "Section break"})
					divider.Divider(c, divider.Options{Variant: variant, Text: "Today", Label: "Activity"})
				})
			}, 320, 160)
			plain, ok := tt.AccessByRole(ui.RoleSeparator, "Section break")
			if !ok || plain.Focusable || !plain.Horizontal || plain.Vertical || plain.Bounds.W != 320 || plain.Bounds.H <= 0 {
				t.Fatalf("plain separator: %+v, present=%v", plain, ok)
			}
			if _, ok := tt.AccessByRole(ui.RoleGroup, "Activity"); !ok {
				t.Fatal("populated divider must be a group")
			}
			if _, ok := tt.AccessByRole(ui.RoleText, "Today"); !ok {
				t.Fatal("label missing from semantic tree")
			}
		})
	}
}

func TestAlignmentAndLongLabelBounds(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		for _, variant := range []divider.Variant{divider.Single, divider.Double, divider.Filled} {
			for _, align := range []divider.Alignment{divider.Start, divider.Center, divider.End} {
				t.Run(fmt.Sprintf("rtl%v/%d/%d", rtl, variant, align), func(t *testing.T) {
					label := "Today"
					tt := ui.NewTester(func(c *ui.Context) {
						ui.Column(c).Fill().Direction(func() ui.Direction {
							if rtl {
								return ui.RightToLeft
							}
							return ui.LeftToRight
						}()).Children(func() {
							divider.Divider(c, divider.Options{Variant: variant, Align: align, Text: label, Label: "Break"})
						})
					}, 240, 100)
					info, ok := tt.AccessByRole(ui.RoleText, label)
					if !ok {
						t.Fatal("missing text")
					}
					x := info.Bounds.X + info.Bounds.W/2
					if align == divider.Center && (x < 119 || x > 121) {
						t.Fatalf("center=%v", x)
					}
					if align != divider.Center && ((align == divider.Start) != rtl) != (x < 120) {
						t.Fatalf("wrong reading edge: x=%v", x)
					}
					label = strings.Repeat("A long section heading ", 12)
					tt.Frame()
					info, ok = tt.AccessByRole(ui.RoleText, label)
					if !ok || info.Bounds.X < 0 || info.Bounds.X+info.Bounds.W > 240.1 {
						t.Fatalf("long text bounds: %+v", info)
					}
				})
			}
		}
	}
}

func TestContentKeepsKeyboardFocusAcrossPresentationChanges(t *testing.T) {
	variant, align := divider.Single, divider.Center
	count := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).FillWidth().Children(func() {
			divider.Divider(c.Key("break"), divider.Options{Variant: variant, Align: align, Text: "Replaced", Label: "History", Content: func() {
				ui.Button(c.Key("action"), "Load earlier").OnClick(func() { count++ })
			}})
		})
	}, 240, 120)
	if _, ok := tt.AccessByRole(ui.RoleText, "Replaced"); ok {
		t.Fatal("Content must replace Text")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Load earlier") {
		t.Fatal("slot button cannot receive keyboard focus")
	}
	tt.Key(0, ui.KeyEnter)
	if count != 1 {
		t.Fatalf("activation count=%d", count)
	}
	for _, next := range []divider.Variant{divider.Double, divider.Filled, divider.Single} {
		variant, align = next, divider.End
		tt.Frame()
		if !tt.Focused("Load earlier") {
			t.Fatal("presentation change lost content identity")
		}
		tt.Key(0, ui.KeySpace)
	}
	if count != 4 {
		t.Fatalf("activation count=%d", count)
	}
}
