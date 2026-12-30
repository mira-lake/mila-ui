package segmented_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func newOptionSignal(opts []segmented.SegmentOption) *ui.Signal[[]segmented.SegmentOption] {
	return ui.NewSignalFunc(slices.Clone(opts), nil)
}

func TestSegmentedNativeIdentityKeyboardAndAvailability(t *testing.T) {
	selected := ui.NewSignal("b")
	changes := 0
	disabled := ui.NewSignal(false)
	vertical := ui.NewSignal(false)
	options := newOptionSignal([]segmented.SegmentOption{
		{ID: "a", Label: "First"},
		{ID: "b", Label: "Second"},
		{ID: "c", Label: "Blocked", Disabled: true},
		{ID: "d", Label: "Last"},
	})

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(16)).Children(func() {
			ui.Button("Before")
			ui.DynamicOn(vertical.Get, func(vert bool) {
				segmented.Segmented(selected, options, segmented.Options{
					Label:    prop.Str("Mode"),
					Vertical: vert,
					OnChange: func(id string) {
						if id != selected.Peek() {
							t.Error("callback before binding")
						}
						changes++
					},
				}).Disabled(disabled)
			})
			ui.Button("After")
		})
	}, testkit.WithSize(600, 400))

	if _, ok := tt.AccessByRole(ui.RoleRadioGroup, "Mode"); !ok {
		t.Fatal("missing named group")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Second") {
		t.Fatal("Tab failed to enter selection")
	}
	tt.Key(0, ui.KeyRight)
	if selected.Peek() != "d" || !tt.Focused("Last") {
		t.Fatalf("arrow failed to skip disabled: selected=%q", selected.Peek())
	}
	tt.Key(0, ui.KeyHome)
	if selected.Peek() != "a" {
		t.Fatalf("Home failed: selected=%q", selected.Peek())
	}
	tt.Key(0, ui.KeyEnd)
	if selected.Peek() != "d" {
		t.Fatalf("End failed: selected=%q", selected.Peek())
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatal("multiple group Tab stops")
	}
	before := changes
	tt.MustClick("Last")
	tt.Frame()
	tt.Frame()
	if changes != before {
		t.Fatal("same choice or rebuild emitted a change")
	}
	tt.Click("Blocked")
	if selected.Peek() != "d" {
		t.Fatal("disabled selected")
	}
	tt.MustClick("Second")
	reordered := slices.Clone(options.Peek())
	reordered[0], reordered[1] = reordered[1], reordered[0]
	options.Set(reordered)
	tt.Frame()
	if selected.Peek() != "b" || !tt.Focused("Second") {
		t.Fatal("reorder lost identity or focus")
	}
	for _, id := range []string{"missing", "c", ""} {
		selected.Set(id)
		tt.Frame()
		if selected.Peek() != id {
			t.Fatal("render replaced host selection")
		}
	}
	selected.Set("b")
	disabled.Set(true)
	tt.Frame()
	before = changes
	tt.Click("First")
	if selected.Peek() != "b" || changes != before {
		t.Fatal("disabled group accepted input")
	}
	disabled.Set(false)
	vertical.Set(true)
	tt.Frame()
	tt.MustClick("Second")
	tt.Key(0, ui.KeyDown)
	if selected.Peek() != "a" {
		t.Fatalf("vertical arrow failed: selected=%q", selected.Peek())
	}
	tt.Advance(2 * time.Second)
	if tt.FrameRequested() {
		t.Fatal("settled control continues animating")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.MustClick("Last")
	tt.Advance(time.Second)
	if selected.Peek() != "d" || tt.FrameRequested() {
		t.Fatal("system reduced motion failed")
	}
	options.Set(nil)
	tt.Frame()
	if selected.Peek() != "d" {
		t.Fatal("empty options changed host value")
	}
}

func TestSegmentedActualParentGeometry(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, width := range []int{160, 230, 520} {
			for _, block := range []bool{false, true} {
				for _, vertical := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s/%d/block=%t/vert=%t", mode, width, block, vertical), func(t *testing.T) {
						selected := ui.NewSignal("a")
						tt := testkit.New(t, func() {
							ui.Column().Style(s.Width(float32(width)), s.Padding(12)).Children(func() {
								segmented.Segmented(selected, []segmented.SegmentOption{
									{ID: "a", Label: "较长的中文显示方式需要完整阅读", Icon: icons.List()},
									{ID: "b", Label: "Grid", Icon: icons.LayoutGrid()},
								}, segmented.Options{
									Label:    prop.Str("Geometry"),
									Block:    block,
									Vertical: vertical,
								})
							})
						}, testkit.WithSize(900, 700), testkit.WithMode(mode), testkit.WithReduceMotion(true))
						tt.Frame()
						first := tt.MustAccessByRole(ui.RoleRadio, "较长的中文显示方式需要完整阅读")
						second := tt.MustAccessByRole(ui.RoleRadio, "Grid")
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
	a, b := ui.NewSignal("list"), ui.NewSignal("list")
	options := []segmented.SegmentOption{
		{ID: "list", Label: "List", Icon: icons.List()},
		{ID: "grid", Label: "Grid", Icon: icons.LayoutGrid()},
	}
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Gap(16)).Children(func() {
			segmented.Segmented(a, options, segmented.Options{Label: prop.Str("A"), IconOnly: true})
			segmented.Segmented(b, options, segmented.Options{Label: prop.Str("B"), Round: true})
		})
	}, testkit.WithSize(600, 400))

	if _, named := tt.AccessByRole(ui.RoleRadio, "List"); !named {
		t.Fatal("icon names missing")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if a.Peek() != "grid" || b.Peek() != "list" {
		t.Fatal("first group changed wrong value")
	}
	tt.Advance(2 * time.Second)
	if tt.FrameRequested() {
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
			selected := ui.NewSignal("standard")
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(tc.width), s.Align(s.Center)).Children(func() {
					segmented.Segmented(selected, options, segmented.Options{
						Label: prop.Str("Appearance"),
						Size:  tc.size,
						Block: tc.block,
					})
				})
			}, testkit.WithSize(1280, 320), testkit.WithReduceMotion(true))
			tt.Frame()
			var bounds []ui.Rect
			for _, opt := range options {
				item := tt.MustAccessByRole(ui.RoleRadio, opt.Label)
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
			selected := ui.NewSignal("monochrome")
			const narrowW = float32(48)
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(narrowW)).Children(func() {
					segmented.Segmented(selected, options, segmented.Options{
						Label:    prop.Str("Narrow"),
						Block:    tc.block,
						Round:    tc.round,
						IconOnly: tc.iconOnly,
					})
				})
			}, testkit.WithSize(400, 400), testkit.WithReduceMotion(true))
			tt.Frame()
			var bounds []ui.Rect
			for _, opt := range options {
				item := tt.MustAccessByRole(ui.RoleRadio, opt.Label)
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
		selected := ui.NewSignal("standard")
		options := newOptionSignal([]segmented.SegmentOption{
			{ID: "standard", Label: "Standard"},
			{ID: "soft", Label: "Soft"},
			{ID: "monochrome", Label: "Monochrome"},
			{ID: "extra", Label: "Contrast"},
		})
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(360)).Children(func() {
				segmented.Segmented(selected, options, segmented.Options{
					Label: prop.Str("Appearance"),
					Size:  button.Small,
					Block: true,
				})
			})
		}, testkit.WithSize(600, 240), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()
		mono := tt.MustAccessByRole(ui.RoleRadio, "Monochrome")
		if mono.Bounds.H > button.Small.Height()+1 {
			t.Fatalf("initial English Monochrome wrapped: bounds=%+v", mono.Bounds)
		}

		// Switch locale and mutate labels on the same mount.
		zhOpts := []segmented.SegmentOption{
			{ID: "standard", Label: "标准"},
			{ID: "soft", Label: "柔和"},
			{ID: "monochrome", Label: "单色高对比"},
			{ID: "extra", Label: "额外"},
		}
		options.Set(zhOpts)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		for _, opt := range zhOpts {
			item := tt.MustAccessByRole(ui.RoleRadio, opt.Label)
			if item.Bounds.X < 0 || item.Bounds.X+item.Bounds.W > 361 {
				t.Fatalf("localized radio %q overflowed: %+v", opt.Label, item.Bounds)
			}
		}

		// Shorten options slice on the same mount.
		options.Set([]segmented.SegmentOption{
			{ID: "standard", Label: "标准"},
			{ID: "monochrome", Label: "Monochrome"},
		})
		tt.Frame()
		tt.Frame()
		first := tt.MustAccessByRole(ui.RoleRadio, "标准")
		second := tt.MustAccessByRole(ui.RoleRadio, "Monochrome")
		if absSegmented(first.Bounds.W-second.Bounds.W) > 1 {
			t.Fatalf("shortened block items unequal: %+v vs %+v", first.Bounds, second.Bounds)
		}
		if second.Bounds.H > button.Small.Height()+1 {
			t.Fatalf("shortened Monochrome wrapped: %+v", second.Bounds)
		}
	})

	t.Run("inherited-monospace-font", func(t *testing.T) {
		selected := ui.NewSignal("monochrome")
		options := []segmented.SegmentOption{
			{ID: "standard", Label: "Standard"},
			{ID: "soft", Label: "Soft"},
			{ID: "monochrome", Label: "Monochrome"},
		}
		custom := theme.Theme(false)
		custom.Font = "monospace"
		tt := testkit.New(t, func() {
			ui.Current().SetTheme(custom)
			ui.Column().Style(s.Width(240)).Children(func() {
				segmented.Segmented(selected, options, segmented.Options{
					Label: prop.Str("Mono"),
					Size:  button.Small,
					Block: true,
				})
			})
		}, testkit.WithSize(600, 240), testkit.WithReduceMotion(true))
		tt.Frame()
		for _, opt := range options {
			item := tt.MustAccessByRole(ui.RoleRadio, opt.Label)
			if item.Bounds.H > button.Small.Height()+1 {
				t.Fatalf("monospace %q wrapped mid-word: %+v", opt.Label, item.Bounds)
			}
			if item.Bounds.X < 0 || item.Bounds.X+item.Bounds.W > 241 {
				t.Fatalf("monospace %q overflowed: %+v", opt.Label, item.Bounds)
			}
		}
	})

	t.Run("rtl-order-and-single-line", func(t *testing.T) {
		selected := ui.NewSignal("standard")
		options := []segmented.SegmentOption{
			{ID: "standard", Label: "Standard"},
			{ID: "monochrome", Label: "Monochrome"},
		}
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(320)).Children(func() {
				segmented.Segmented(selected, options, segmented.Options{
					Label: prop.Str("RTL"),
					Block: true,
				})
			})
		}, testkit.WithSize(600, 240), testkit.WithReduceMotion(true))
		tt.SetDirection(ui.RightToLeft)
		tt.Frame()
		first := tt.MustAccessByRole(ui.RoleRadio, "Standard")
		second := tt.MustAccessByRole(ui.RoleRadio, "Monochrome")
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
		selected := ui.NewSignal("a")
		options := []segmented.SegmentOption{
			{ID: "a", Label: pair[0]},
			{ID: "b", Label: pair[1]},
		}
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(468), s.Padding(20)).Children(func() {
				ui.Row().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Wrap(true),
					s.Justify(s.SpaceBetween),
					s.Align(s.Start),
					s.Gap(12),
				).Children(func() {
					ui.Column().Style(s.MinWidth(0), s.Shrink(1)).Children(func() {
						ui.Text("Title")
					})
					ui.Row().Style(s.NoShrink(true), s.Align(s.Center)).Children(func() {
						segmented.Segmented(selected, options, segmented.Options{
							Label: prop.Str("Range"),
							Size:  button.Small,
						})
					})
				})
			})
		}, testkit.WithSize(600, 240), testkit.WithReduceMotion(true))
		tt.Frame()
		first := tt.MustAccessByRole(ui.RoleRadio, pair[0])
		second := tt.MustAccessByRole(ui.RoleRadio, pair[1])
		if absSegmented(first.Bounds.Y-second.Bounds.Y) > 1 {
			t.Fatalf("auto-width %v wrapped onto two rows: first=%+v second=%+v", pair, first.Bounds, second.Bounds)
		}
		if second.Bounds.X <= first.Bounds.X {
			t.Fatalf("auto-width %v second item not right of first: first=%+v second=%+v", pair, first.Bounds, second.Bounds)
		}
	}

	// Verify narrow wrap and clean recovery back to a single row when widened.
	selected := ui.NewSignal("a")
	options := []segmented.SegmentOption{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
		{ID: "c", Label: "Gamma"},
	}
	width := ui.NewSignal[float32](60)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Dynamic(func() s.Attr { return s.Width(width.Get()) })).Children(func() {
			segmented.Segmented(selected, options, segmented.Options{
				Label: prop.Str("Resize"),
				Size:  button.Small,
			})
		})
	}, testkit.WithSize(400, 320), testkit.WithReduceMotion(true))
	tt.Frame()
	tt.Frame()
	aNarrow := tt.MustAccessByRole(ui.RoleRadio, "Alpha")
	cNarrow := tt.MustAccessByRole(ui.RoleRadio, "Gamma")
	if cNarrow.Bounds.Y <= aNarrow.Bounds.Y+1 {
		t.Fatalf("expected narrow segmented track to wrap: alpha=%+v gamma=%+v", aNarrow.Bounds, cNarrow.Bounds)
	}
	width.Set(360)
	tt.Frame()
	tt.Frame()
	aWide := tt.MustAccessByRole(ui.RoleRadio, "Alpha")
	cWide := tt.MustAccessByRole(ui.RoleRadio, "Gamma")
	if absSegmented(cWide.Bounds.Y-aWide.Bounds.Y) > 1 || cWide.Bounds.X <= aWide.Bounds.X {
		t.Fatalf("widened segmented track did not recover single row: alpha=%+v gamma=%+v", aWide.Bounds, cWide.Bounds)
	}
	if tt.FrameRequested() {
		t.Fatal("widened segmented track kept invalidating after settling")
	}

	// Empty-label iconless Small options still consume 12 DIP padding each (26 DIP total with gap).
	// A 30 DIP container (22 DIP inner track) must wrap instead of overflowing, then settle cleanly.
	t.Run("empty-labels-and-round-narrow-wrap-and-settle", func(t *testing.T) {
		sel := ui.NewSignal("a")
		opts := []segmented.SegmentOption{
			{ID: "a", Label: "", Description: "first"},
			{ID: "b", Label: "", Description: "second"},
		}
		boxW := ui.NewSignal[float32](30)
		ttEmpty := testkit.New(t, func() {
			ui.Column().Style(s.Dynamic(func() s.Attr { return s.Width(boxW.Get()) })).Children(func() {
				segmented.Segmented(sel, opts, segmented.Options{
					Label: prop.Str("Empty"),
					Size:  button.Small,
				})
			})
		}, testkit.WithSize(240, 200), testkit.WithReduceMotion(true))
		ttEmpty.Frame()
		ttEmpty.Frame()
		radios := collectRoleNodes(ttEmpty.AccessAll(), ui.RoleRadio)
		if len(radios) != 2 {
			t.Fatalf("expected 2 empty-label radios, got %d", len(radios))
		}
		for _, r := range radios {
			if r.Bounds.X+r.Bounds.W > 30.5 {
				t.Fatalf("empty-label radio overflowed 30 DIP container: %+v", r.Bounds)
			}
		}
		if absSegmented(radios[0].Bounds.Y-radios[1].Bounds.Y) <= 1 {
			t.Fatalf("expected empty-label radios to wrap in 30 DIP container: %+v vs %+v", radios[0].Bounds, radios[1].Bounds)
		}
		if ttEmpty.FrameRequested() {
			t.Fatal("narrow empty-label segmented track failed to settle")
		}

		boxW.Set(80)
		ttEmpty.Frame()
		ttEmpty.Frame()
		radios = collectRoleNodes(ttEmpty.AccessAll(), ui.RoleRadio)
		if len(radios) != 2 || absSegmented(radios[0].Bounds.Y-radios[1].Bounds.Y) > 1 {
			t.Fatalf("widened empty-label radios did not recover single row: %+v", radios)
		}
		if ttEmpty.FrameRequested() {
			t.Fatal("widened empty-label segmented track failed to settle")
		}
	})

	// Non-IconOnly options with an icon and empty Label still render an icon-to-text gap
	// (SpaceInline), so naturalTrackWidth must include SpaceInline and wrap before overflowing.
	t.Run("empty-label-with-icon-wrap-alignment", func(t *testing.T) {
		sel := ui.NewSignal("a")
		opts := []segmented.SegmentOption{
			{ID: "a", Label: "", Icon: icons.Check()},
			{ID: "b", Label: "", Icon: icons.Check()},
		}
		const boxW = float32(68)
		ttIconEmpty := testkit.New(t, func() {
			ui.Column().Style(s.Width(boxW)).Children(func() {
				segmented.Segmented(sel, opts, segmented.Options{
					Label: prop.Str("IconEmpty"),
					Size:  button.Small,
				})
			})
		}, testkit.WithSize(240, 200), testkit.WithReduceMotion(true))
		ttIconEmpty.Frame()
		ttIconEmpty.Frame()
		radios := collectRoleNodes(ttIconEmpty.AccessAll(), ui.RoleRadio)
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
		if ttIconEmpty.FrameRequested() {
			t.Fatal("icon empty-label segmented track failed to settle")
		}
	})
}

func collectRoleNodes(nodes []ui.AccessInfo, role ui.AccessRole) []ui.AccessInfo {
	var out []ui.AccessInfo
	for _, n := range nodes {
		if n.Role == role {
			out = append(out, n)
		}
	}
	return out
}

// BenchmarkSegmentedWarmFrame measures steady-state warm frames for Segmented
// without changing the active selection.
func BenchmarkSegmentedWarmFrame(b *testing.B) {
	selected := ui.NewSignal("b")
	options := []segmented.SegmentOption{
		{ID: "a", Label: "Day"},
		{ID: "b", Label: "Week"},
		{ID: "c", Label: "Month"},
	}
	h := testkit.New(b, func() {
		segmented.Segmented(selected, options, segmented.Options{Label: prop.Str("Range")})
	}, testkit.WithSize(520, 120), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	h.Advance(time.Second)
	h.Frame()
	b.ReportAllocs()
	for b.Loop() {
		h.Frame()
	}
}

func TestDisabledChoiceHandsOffFocus(t *testing.T) {
	sel := ui.NewSignal("A")
	lock := ui.NewSignal(false)
	changes := 0

	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Button("Before")
			segmented.Segmented(sel, func() []segmented.SegmentOption {
				return []segmented.SegmentOption{
					{ID: "A", Label: "A"},
					{ID: "B", Label: "B", Disabled: lock.Get()},
					{ID: "C", Label: "C"},
				}
			}, segmented.Options{
				OnChange: func(id string) { changes++; lock.Set(id == "B") },
			})
			ui.Button("After")
		})
	}, testkit.WithSize(640, 360), testkit.WithReduceMotion(true))

	h.Key(0, ui.KeyTab)
	if !h.Focused("Before") {
		t.Fatal("expected focus on Before")
	}
	h.Key(0, ui.KeyTab)

	h.Key(0, ui.KeyRight)
	if changes != 1 || !h.MustAccessByRole(ui.RoleRadio, "B").Checked || sel.Peek() != "B" || !h.Focused("C") {
		t.Fatalf("choice=%q, want B with focus on C", sel.Peek())
	}
	h.Key(0, ui.KeyRight)
	if changes != 2 || sel.Peek() != "A" || !h.Focused("A") {
		t.Fatalf("arrow did not resume: %q", sel.Peek())
	}
	h.Key(0, ui.KeyTab)

	if !h.Focused("After") {
		t.Fatal("Tab did not leave group")
	}
	lock.Set(true)
	h.Frame()
	if !h.Focused("After") {
		t.Fatal("disable stole external focus")
	}
	lock.Set(false)
	h.Frame()
	h.MustClick("B")
	if changes != 3 || sel.Peek() != "B" || !h.Focused("C") {
		t.Fatalf("pointer selection=%q, changes=%d", sel.Peek(), changes)
	}
	h.Key(ui.Shift, ui.KeyTab)
	if !h.Focused("Before") {
		t.Fatal("Shift+Tab did not leave group")
	}
}

func TestDisabledChoiceSkipsPeerStillEnabling(t *testing.T) {
	sel, lock := ui.NewSignal("A"), ui.NewSignal(false)
	h := testkit.New(t, func() {
		segmented.Segmented(sel, func() []segmented.SegmentOption {
			return []segmented.SegmentOption{
				{ID: "A", Label: "A"},
				{ID: "B", Label: "B", Disabled: lock.Get()},
				{ID: "C", Label: "C", Disabled: !lock.Get()},
			}
		}, segmented.Options{OnChange: func(string) { lock.Set(true) }})
	}, testkit.WithSize(640, 260))
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyRight)
	if sel.Peek() != "B" || !h.Focused("A") && !h.Focused("C") {
		t.Fatalf("lost focus during availability change, selection=%q", sel.Peek())
	}
}
