package segmented_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
	"testing"
	"time"
)

func TestSegmentedNativeIdentityKeyboardAndAvailability(t *testing.T) {
	selected := "b"
	changes := 0
	disabled, vertical := false, false
	options := []segmented.SegmentOption{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}, {ID: "c", Label: "Blocked", Disabled: true}, {ID: "d", Label: "Last"}}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(16).Gap(16).Children(func() {
			ui.Button(c, "Before")
			c.Key("segments")
			segmented.Segmented(c, &selected, options, segmented.Options{Label: "Mode", Disabled: disabled, Vertical: vertical, OnChange: func(id string) {
				if id != selected {
					t.Error("callback before binding")
				}
				changes++
			}})
			ui.Button(c, "After")
		})
	}, 600, 400)
	if _, ok := tt.AccessByRole(ui.RoleRadioGroup, "Mode"); !ok {
		t.Fatal("missing named group")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Second") {
		t.Fatal("Tab failed to enter selection")
	}
	tt.Key(0, ui.KeyRight)
	if selected != "d" || !tt.Focused("Last") {
		t.Fatal("arrow failed to skip disabled")
	}
	tt.Key(0, ui.KeyHome)
	if selected != "a" {
		t.Fatal("Home failed")
	}
	tt.Key(0, ui.KeyEnd)
	if selected != "d" {
		t.Fatal("End failed")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatal("multiple group Tab stops")
	}
	before := changes
	if err := tt.Click("Last"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if changes != before {
		t.Fatal("same choice or rebuild emitted a change")
	}
	if err := tt.Click("Blocked"); err != nil {
		t.Fatal(err)
	}
	if selected != "d" {
		t.Fatal("disabled selected")
	}
	if err := tt.Click("Second"); err != nil {
		t.Fatal(err)
	}
	options[0], options[1] = options[1], options[0]
	tt.Frame()
	if selected != "b" || !tt.Focused("Second") {
		t.Fatal("reorder lost identity or focus")
	}
	for _, id := range []string{"missing", "c", ""} {
		selected = id
		tt.Frame()
		if selected != id {
			t.Fatal("render replaced host selection")
		}
	}
	selected = "b"
	disabled = true
	tt.Frame()
	before = changes
	if err := tt.Click("First"); err != nil {
		t.Fatal(err)
	}
	if selected != "b" || changes != before {
		t.Fatal("disabled group accepted input")
	}
	disabled = false
	vertical = true
	tt.Frame()
	if err := tt.Click("Second"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	if selected != "a" {
		t.Fatal("vertical arrow failed")
	}
	tt.Advance(2 * time.Second)
	if tt.FramePending() {
		t.Fatal("settled control continues animating")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	if err := tt.Click("Last"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if selected != "d" || tt.FramePending() {
		t.Fatal("system reduced motion failed")
	}
	options = nil
	tt.Frame()
	if selected != "d" {
		t.Fatal("empty options changed host value")
	}
}

func TestSegmentedActualParentGeometry(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, width := range []int{160, 230, 520} {
			for _, block := range []bool{false, true} {
				for _, vertical := range []bool{false, true} {
					t.Run(fmt.Sprint(dark, width, block, vertical), func(t *testing.T) {
						selected := "a"
						tt := ui.NewTester(func(c *ui.Context) {
							c.SetTheme(theme.Theme(dark))
							ui.Column(c).Width(float32(width)).Padding(12).Children(func() {
								segmented.Segmented(c, &selected, []segmented.SegmentOption{{ID: "a", Label: "较长的中文显示方式需要完整阅读", Icon: icons.List()}, {ID: "b", Label: "Grid", Icon: icons.LayoutGrid()}}, segmented.Options{Label: "Geometry", Block: block, Vertical: vertical, ReduceMotion: true})
							})
						}, 900, 700)
						first, _ := tt.AccessByRole(ui.RoleRadio, "较长的中文显示方式需要完整阅读")
						second, _ := tt.AccessByRole(ui.RoleRadio, "Grid")
						for _, b := range []ui.Rect{first.Bounds, second.Bounds} {
							if b.X < 12 || b.X+b.W > float32(width)-11 || b.W <= 0 {
								t.Fatalf("outside parent %d: %+v", width, b)
							}
						}
						if block && !vertical && absSegmented(first.Bounds.W-second.Bounds.W) > 1 {
							t.Fatalf("block items unequal: %+v %+v", first.Bounds, second.Bounds)
						}
						if vertical && second.Bounds.Y <= first.Bounds.Y {
							t.Fatal("not vertical")
						}
					})
				}
			}
		}
	}
}
func absSegmented(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func TestSegmentedIconNamesAndIndependentGroups(t *testing.T) {
	a, b := "list", "list"
	options := []segmented.SegmentOption{{ID: "list", Label: "List", Icon: icons.List()}, {ID: "grid", Label: "Grid", Icon: icons.LayoutGrid()}}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Gap(16).Children(func() {
			c.Key("a")
			segmented.Segmented(c, &a, options, segmented.Options{Label: "A", IconOnly: true})
			c.Key("b")
			segmented.Segmented(c, &b, options, segmented.Options{Label: "B", Round: true})
		})
	}, 600, 400)
	_, named := tt.AccessByRole(ui.RoleRadio, "List")
	if !named {
		t.Fatal("icon names missing")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if a != "grid" || b != "list" {
		t.Fatal("first group changed wrong value")
	}
	tt.Advance(2 * time.Second)
	if tt.FramePending() {
		t.Fatal("motion failed to settle")
	}
}

func TestSegmentedWideEnglishLabelsStaySingleLine(t *testing.T) {
	options := []segmented.SegmentOption{
		{ID: "standard", Label: "Standard"},
		{ID: "soft", Label: "Soft"},
		{ID: "monochrome", Label: "Monochrome"},
	}
	for _, tc := range []struct {
		name  string
		size  button.Size
		width float32
		block bool
	}{
		{"small-block-220", button.Small, 220, true},
		{"small-block-264", button.Small, 264, true},
		{"medium-block-320", button.Medium, 320, true},
		{"small-natural-600", button.Small, 600, false},
		{"medium-natural-600", button.Medium, 600, false},
		{"large-natural-600", button.Large, 600, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected := "standard"
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Width(tc.width).AlignItems(ui.Center).Children(func() {
					c.Key("mode")
					segmented.Segmented(c, &selected, options, segmented.Options{
						Label:        "Appearance",
						Size:         tc.size,
						Block:        tc.block,
						ReduceMotion: true,
					})
				})
			}, 1280, 320)
			var rowY float32
			for i, opt := range options {
				item, ok := tt.AccessByRole(ui.RoleRadio, opt.Label)
				if !ok {
					t.Fatalf("missing radio %q", opt.Label)
				}
				if item.Bounds.H > tc.size.Height()+1 {
					t.Fatalf("label %q wrapped mid-word: bounds=%+v, want height <= %v", opt.Label, item.Bounds, tc.size.Height())
				}
				if i == 0 {
					rowY = item.Bounds.Y
				} else if absSegmented(item.Bounds.Y-rowY) > 1 {
					t.Fatalf("label %q dropped onto second row: bounds=%+v (rowY=%v)", opt.Label, item.Bounds, rowY)
				}
				if item.Bounds.X < 0 || item.Bounds.X+item.Bounds.W > tc.width+1 {
					t.Fatalf("label %q overflowed parent width %v: bounds=%+v", opt.Label, tc.width, item.Bounds)
				}
			}
		})
	}
}

func BenchmarkSegmentedRebuild(b *testing.B) {
	selected := "b"
	options := []segmented.SegmentOption{{ID: "a", Label: "Day"}, {ID: "b", Label: "Week"}, {ID: "c", Label: "Month"}}
	tt := ui.NewTester(func(c *ui.Context) {
		segmented.Segmented(c, &selected, options, segmented.Options{Label: "Range", ReduceMotion: true})
	}, 520, 120)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Frame()
	}
}
