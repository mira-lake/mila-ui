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
		name      string
		size      button.Size
		width     float32
		block     bool
		singleRow bool
	}{
		{"small-block-220", button.Small, 220, true, false},
		{"small-block-264", button.Small, 264, true, false},
		{"small-block-300", button.Small, 300, true, true},
		{"medium-block-320", button.Medium, 320, true, false},
		{"medium-block-380", button.Medium, 380, true, true},
		{"small-natural-600", button.Small, 600, false, true},
		{"medium-natural-600", button.Medium, 600, false, true},
		{"large-natural-600", button.Large, 600, false, true},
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
			tt.Frame()
			var bounds []ui.Rect
			for _, opt := range options {
				item, ok := tt.AccessByRole(ui.RoleRadio, opt.Label)
				if !ok {
					t.Fatalf("missing radio %q", opt.Label)
				}
				if item.Bounds.H > tc.size.Height()+1 {
					t.Fatalf("label %q wrapped mid-word: bounds=%+v, want height <= %v", opt.Label, item.Bounds, tc.size.Height())
				}
				if item.Bounds.X < 0 || item.Bounds.X+item.Bounds.W > tc.width+1 {
					t.Fatalf("label %q overflowed parent width %v: bounds=%+v", opt.Label, tc.width, item.Bounds)
				}
				bounds = append(bounds, item.Bounds)
			}
			if tc.singleRow {
				for i := 1; i < len(bounds); i++ {
					if absSegmented(bounds[i].Y-bounds[0].Y) > 1 {
						t.Fatalf("label %q dropped onto second row: bounds=%+v (rowY=%v)", options[i].Label, bounds[i], bounds[0].Y)
					}
				}
			}
			if tc.block {
				for i := range bounds {
					for j := i + 1; j < len(bounds); j++ {
						if absSegmented(bounds[i].Y-bounds[j].Y) <= 1 && absSegmented(bounds[i].W-bounds[j].W) > 1 {
							t.Fatalf("same-row block items unequal: %q=%+v vs %q=%+v", options[i].Label, bounds[i], options[j].Label, bounds[j])
						}
					}
				}
			}
		})
	}
}

func TestSegmentedNarrowContainerNoOverflowAndBlockEquality(t *testing.T) {
	options := []segmented.SegmentOption{
		{ID: "standard", Label: "Standard", Icon: icons.List()},
		{ID: "soft", Label: "Soft", Icon: icons.LayoutGrid()},
		{ID: "monochrome", Label: "Monochrome", Icon: icons.Columns3()},
	}
	for _, tc := range []struct {
		name     string
		block    bool
		round    bool
		iconOnly bool
	}{
		{"natural-48", false, false, false},
		{"block-48", true, false, false},
		{"round-48", false, true, false},
		{"block-round-48", true, true, false},
		{"icon-only-48", false, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected := "monochrome"
			const narrowW = float32(48)
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Width(narrowW).Children(func() {
					c.Key("narrow")
					segmented.Segmented(c, &selected, options, segmented.Options{
						Label:        "Narrow",
						Block:        tc.block,
						Round:        tc.round,
						IconOnly:     tc.iconOnly,
						ReduceMotion: true,
					})
				})
			}, 400, 400)
			tt.Frame()
			var bounds []ui.Rect
			for _, opt := range options {
				item, ok := tt.AccessByRole(ui.RoleRadio, opt.Label)
				if !ok {
					t.Fatalf("missing radio %q", opt.Label)
				}
				if item.Bounds.X < 0 || item.Bounds.X+item.Bounds.W > narrowW+0.5 || item.Bounds.W <= 0 {
					t.Fatalf("%q overflowed %v DIP container: bounds=%+v", opt.Label, narrowW, item.Bounds)
				}
				bounds = append(bounds, item.Bounds)
			}
			if tc.block {
				for i := range bounds {
					for j := i + 1; j < len(bounds); j++ {
						if absSegmented(bounds[i].Y-bounds[j].Y) <= 1 && absSegmented(bounds[i].W-bounds[j].W) > 1 {
							t.Fatalf("narrow block items on same row unequal: %+v vs %+v", bounds[i], bounds[j])
						}
					}
				}
			}
		})
	}
}

func TestSegmentedLocaleMutationInheritedFontAndRTL(t *testing.T) {
	t.Run("same-mount-locale-and-option-mutation", func(t *testing.T) {
		selected := "standard"
		options := []segmented.SegmentOption{
			{ID: "standard", Label: "Standard"},
			{ID: "soft", Label: "Soft"},
			{ID: "monochrome", Label: "Monochrome"},
			{ID: "extra", Label: "Contrast"},
		}
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Width(360).Children(func() {
				c.Key("mode")
				segmented.Segmented(c, &selected, options, segmented.Options{
					Label:        "Appearance",
					Size:         button.Small,
					Block:        true,
					ReduceMotion: true,
				})
			})
		}, 600, 240)
		tt.SetLocale("en")
		tt.Frame()
		mono, ok := tt.AccessByRole(ui.RoleRadio, "Monochrome")
		if !ok || mono.Bounds.H > button.Small.Height()+1 {
			t.Fatalf("initial English Monochrome wrapped: ok=%v bounds=%+v", ok, mono.Bounds)
		}

		// Switch locale and mutate a single label on the same mount.
		options = []segmented.SegmentOption{
			{ID: "standard", Label: "标准"},
			{ID: "soft", Label: "柔和"},
			{ID: "monochrome", Label: "单色高对比"},
			{ID: "extra", Label: "额外"},
		}
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		for _, opt := range options {
			item, ok := tt.AccessByRole(ui.RoleRadio, opt.Label)
			if !ok {
				t.Fatalf("missing localized radio %q", opt.Label)
			}
			if item.Bounds.X < 0 || item.Bounds.X+item.Bounds.W > 361 {
				t.Fatalf("localized radio %q overflowed: %+v", opt.Label, item.Bounds)
			}
		}

		// Shorten options slice on the same mount.
		options = []segmented.SegmentOption{
			{ID: "standard", Label: "标准"},
			{ID: "monochrome", Label: "Monochrome"},
		}
		tt.Frame()
		tt.Frame()
		first, ok1 := tt.AccessByRole(ui.RoleRadio, "标准")
		second, ok2 := tt.AccessByRole(ui.RoleRadio, "Monochrome")
		if !ok1 || !ok2 {
			t.Fatalf("missing shortened radios: %v %v", ok1, ok2)
		}
		if absSegmented(first.Bounds.W-second.Bounds.W) > 1 {
			t.Fatalf("shortened block items unequal: %+v vs %+v", first.Bounds, second.Bounds)
		}
		if second.Bounds.H > button.Small.Height()+1 {
			t.Fatalf("shortened Monochrome wrapped: %+v", second.Bounds)
		}
	})

	t.Run("inherited-monospace-font", func(t *testing.T) {
		selected := "monochrome"
		options := []segmented.SegmentOption{
			{ID: "standard", Label: "Standard"},
			{ID: "soft", Label: "Soft"},
			{ID: "monochrome", Label: "Monochrome"},
		}
		custom := theme.Theme(false)
		custom.Font = "monospace"
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(custom)
			ui.Column(c).Width(240).Children(func() {
				c.Key("mono-font")
				segmented.Segmented(c, &selected, options, segmented.Options{
					Label:        "Mono",
					Size:         button.Small,
					Block:        true,
					ReduceMotion: true,
				})
			})
		}, 600, 240)
		tt.Frame()
		for _, opt := range options {
			item, ok := tt.AccessByRole(ui.RoleRadio, opt.Label)
			if !ok {
				t.Fatalf("missing monospace radio %q", opt.Label)
			}
			if item.Bounds.H > button.Small.Height()+1 {
				t.Fatalf("monospace %q wrapped mid-word: %+v", opt.Label, item.Bounds)
			}
			if item.Bounds.X < 0 || item.Bounds.X+item.Bounds.W > 241 {
				t.Fatalf("monospace %q overflowed: %+v", opt.Label, item.Bounds)
			}
		}
	})

	t.Run("rtl-order-and-single-line", func(t *testing.T) {
		selected := "standard"
		options := []segmented.SegmentOption{
			{ID: "standard", Label: "Standard"},
			{ID: "monochrome", Label: "Monochrome"},
		}
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Width(320).Children(func() {
				c.Key("rtl")
				segmented.Segmented(c, &selected, options, segmented.Options{
					Label:        "RTL",
					Block:        true,
					ReduceMotion: true,
				})
			})
		}, 600, 240)
		tt.SetDirection(ui.RightToLeft)
		tt.Frame()
		first, ok1 := tt.AccessByRole(ui.RoleRadio, "Standard")
		second, ok2 := tt.AccessByRole(ui.RoleRadio, "Monochrome")
		if !ok1 || !ok2 {
			t.Fatalf("missing RTL radios: %v %v", ok1, ok2)
		}
		if first.Bounds.X <= second.Bounds.X {
			t.Fatalf("expected RTL ordering (Standard right of Monochrome): first=%+v second=%+v", first.Bounds, second.Bounds)
		}
		if second.Bounds.H > button.Medium.Height()+1 {
			t.Fatalf("RTL Monochrome wrapped: %+v", second.Bounds)
		}
	})
}

func TestSegmentedAutoWidthNoSpuriousWrapAndResizeRecovery(t *testing.T) {
	pairs := [][2]string{
		{"7D", "14D"},
		{"1D", "14D"},
		{"7D", "30D"},
		{"Q1", "Q2"},
		{"A1", "B12"},
	}
	for _, pair := range pairs {
		selected := "a"
		options := []segmented.SegmentOption{
			{ID: "a", Label: pair[0]},
			{ID: "b", Label: pair[1]},
		}
		width := float32(468)
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Width(width).Padding(20).Children(func() {
				ui.Row(c).FillWidth().MinWidth(0).Wrap().Justify(ui.SpaceBetween).AlignItems(ui.Start).Gap(12).Children(func() {
					ui.Column(c).MinWidth(0).Shrink(1).Children(func() {
						ui.Text(c, "Title")
					})
					ui.Row(c).Shrink(0).AlignItems(ui.Center).Children(func() {
						c.Key("seg")
						segmented.Segmented(c, &selected, options, segmented.Options{
							Label:        "Range",
							Size:         button.Small,
							ReduceMotion: true,
						})
					})
				})
			})
		}, 600, 240)
		tt.Frame()
		first, ok1 := tt.AccessByRole(ui.RoleRadio, pair[0])
		second, ok2 := tt.AccessByRole(ui.RoleRadio, pair[1])
		if !ok1 || !ok2 {
			t.Fatalf("missing radios for %v: %v %v", pair, ok1, ok2)
		}
		if absSegmented(first.Bounds.Y-second.Bounds.Y) > 1 {
			t.Fatalf("auto-width %v wrapped onto two rows: first=%+v second=%+v", pair, first.Bounds, second.Bounds)
		}
		if second.Bounds.X <= first.Bounds.X {
			t.Fatalf("auto-width %v second item not right of first: first=%+v second=%+v", pair, first.Bounds, second.Bounds)
		}
	}

	// Verify narrow wrap and clean recovery back to a single row when widened.
	selected := "a"
	options := []segmented.SegmentOption{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
		{ID: "c", Label: "Gamma"},
	}
	width := float32(60)
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Width(width).Children(func() {
			c.Key("resize-seg")
			segmented.Segmented(c, &selected, options, segmented.Options{
				Label:        "Resize",
				Size:         button.Small,
				ReduceMotion: true,
			})
		})
	}, 400, 320)
	tt.Frame()
	tt.Frame()
	aNarrow, okA := tt.AccessByRole(ui.RoleRadio, "Alpha")
	cNarrow, okC := tt.AccessByRole(ui.RoleRadio, "Gamma")
	if !okA || !okC {
		t.Fatalf("missing narrow radios: %v %v", okA, okC)
	}
	if cNarrow.Bounds.Y <= aNarrow.Bounds.Y+1 {
		t.Fatalf("expected narrow segmented track to wrap: alpha=%+v gamma=%+v", aNarrow.Bounds, cNarrow.Bounds)
	}
	width = 360
	tt.Frame()
	tt.Frame()
	aWide, _ := tt.AccessByRole(ui.RoleRadio, "Alpha")
	cWide, _ := tt.AccessByRole(ui.RoleRadio, "Gamma")
	if absSegmented(cWide.Bounds.Y-aWide.Bounds.Y) > 1 || cWide.Bounds.X <= aWide.Bounds.X {
		t.Fatalf("widened segmented track did not recover single row: alpha=%+v gamma=%+v", aWide.Bounds, cWide.Bounds)
	}
	if tt.FramePending() {
		t.Fatal("widened segmented track kept invalidating after settling")
	}

	// Empty-label iconless Small options still consume 12 DIP padding each (26 DIP total with gap).
	// A 30 DIP container (22 DIP inner track) must wrap instead of overflowing, then settle cleanly.
	t.Run("empty-labels-and-round-narrow-wrap-and-settle", func(t *testing.T) {
		sel := "a"
		opts := []segmented.SegmentOption{
			{ID: "a", Label: "", Description: "first"},
			{ID: "b", Label: "", Description: "second"},
		}
		boxW := float32(30)
		ttEmpty := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Width(boxW).Children(func() {
				c.Key("empty-seg")
				segmented.Segmented(c, &sel, opts, segmented.Options{
					Label:        "Empty",
					Size:         button.Small,
					ReduceMotion: true,
				})
			})
		}, 240, 200)
		ttEmpty.Frame()
		ttEmpty.Frame()
		var radios []ui.AccessInfo
		for _, node := range ttEmpty.AccessAll() {
			if node.Role == ui.RoleRadio {
				radios = append(radios, node)
			}
		}
		if len(radios) != 2 {
			t.Fatalf("expected 2 empty-label radios, got %d", len(radios))
		}
		for _, r := range radios {
			if r.Bounds.X+r.Bounds.W > boxW+0.5 {
				t.Fatalf("empty-label radio overflowed %v DIP container: %+v", boxW, r.Bounds)
			}
		}
		if absSegmented(radios[0].Bounds.Y-radios[1].Bounds.Y) <= 1 {
			t.Fatalf("expected empty-label radios to wrap in 30 DIP container: %+v vs %+v", radios[0].Bounds, radios[1].Bounds)
		}
		if ttEmpty.FramePending() {
			t.Fatal("narrow empty-label segmented track failed to settle")
		}

		boxW = 80
		ttEmpty.Frame()
		ttEmpty.Frame()
		radios = radios[:0]
		for _, node := range ttEmpty.AccessAll() {
			if node.Role == ui.RoleRadio {
				radios = append(radios, node)
			}
		}
		if len(radios) != 2 || absSegmented(radios[0].Bounds.Y-radios[1].Bounds.Y) > 1 {
			t.Fatalf("widened empty-label radios did not recover single row: %+v", radios)
		}
		if ttEmpty.FramePending() {
			t.Fatal("widened empty-label segmented track failed to settle")
		}
	})

	// Non-IconOnly options with an icon and empty Label still render an icon-to-text gap
	// (SpaceInline), so naturalTrackWidth must include SpaceInline and wrap before overflowing.
	t.Run("empty-label-with-icon-wrap-alignment", func(t *testing.T) {
		sel := "a"
		opts := []segmented.SegmentOption{
			{ID: "a", Label: "", Icon: icons.Check()},
			{ID: "b", Label: "", Icon: icons.Check()},
		}
		// Small: pad=6, icon=14, SpaceInline=6 -> 32 DIP each; 2 items + 2 gap = 66 inner (74 outer).
		// At boxW=68 (60 inner), items must wrap instead of overflowing 68 DIP.
		boxW := float32(68)
		ttIconEmpty := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Width(boxW).Children(func() {
				c.Key("icon-empty-seg")
				segmented.Segmented(c, &sel, opts, segmented.Options{
					Label:        "IconEmpty",
					Size:         button.Small,
					ReduceMotion: true,
				})
			})
		}, 240, 200)
		ttIconEmpty.Frame()
		ttIconEmpty.Frame()
		var radios []ui.AccessInfo
		for _, node := range ttIconEmpty.AccessAll() {
			if node.Role == ui.RoleRadio {
				radios = append(radios, node)
			}
		}
		if len(radios) != 2 {
			t.Fatalf("expected 2 icon empty-label radios, got %d", len(radios))
		}
		for _, r := range radios {
			if r.Bounds.X+r.Bounds.W > boxW+0.5 {
				t.Fatalf("icon empty-label radio overflowed %v DIP container: %+v", boxW, r.Bounds)
			}
		}
		if absSegmented(radios[0].Bounds.Y-radios[1].Bounds.Y) <= 1 {
			t.Fatalf("expected icon empty-label radios to wrap in %v DIP container: %+v vs %+v", boxW, radios[0].Bounds, radios[1].Bounds)
		}
		if ttIconEmpty.FramePending() {
			t.Fatal("icon empty-label segmented track failed to settle")
		}
	})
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
