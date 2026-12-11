package tabs_test

import (
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Read the opaque span across the entire strip to catch a second underline,
// a stale endpoint, or a neighboring card painting over a moving bar.
func indicatorSpan(t *testing.T, h *testkit.Harness, tab ui.Rect, mark s.Color) image.Rectangle {
	t.Helper()
	img := h.Image()
	y := int(tab.Y+tab.H) - 1
	left, right := -1, -1
	for x := 0; x < img.Bounds().Dx(); x++ {
		if img.RGBAAt(x, y) != tabPixel(mark) {
			continue
		}
		if left == -1 {
			left = x
		} else if x != right {
			t.Fatalf("split underline at y=%d: [%d,%d) and %d", y, left, right, x)
		}
		right = x + 1
	}
	if left < 0 {
		t.Fatalf("no underline at y=%d in %v", y, mark)
	}
	return image.Rect(left, y, right, y+1)
}

func TestIndicatorSlideAndReverse(t *testing.T) {
	for _, tc := range []struct {
		name     string
		variant  tabs.Variant
		mode     theme.AppearanceMode
		dir      ui.Direction
		contrast bool
	}{
		{"line", tabs.Line, theme.AppearanceLight, ui.LeftToRight, false},
		{"card", tabs.Card, theme.AppearanceDark, ui.LeftToRight, false},
		{"rtl", tabs.Card, theme.AppearanceBlack, ui.RightToLeft, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected := ui.NewSignal("a")
			h := testkit.New(t, func() {
				tabs.Tabs(selected, []tabs.Item{
					{ID: "a", Label: "Log", Content: func() { ui.Text("First panel") }},
					{ID: "b", Label: "Archived", Disabled: true},
					{ID: "c", Label: "Architecture notes", Content: func() { ui.Text("Last panel") }},
				}, tabs.Options{Variant: tc.variant, Accent: s.Palette.Accent, OnReorder: func(string, int) { t.Fatal("click reordered tabs") }})
			}, testkit.WithMode(tc.mode), testkit.WithHighContrast(tc.contrast), testkit.WithSize(520, 140))
			h.SetDirection(tc.dir)
			h.Frame()
			mark := h.Tokens().Peek().Native.Resolve(s.Palette.Accent)
			first := h.MustAccessByRole(ui.RoleTab, "Log")
			start := indicatorSpan(t, h, first.Bounds, mark)
			assertZeroComponentTimersAndIdle(t, h, 0)

			clickAccess(h, h.MustAccessByRole(ui.RoleTab, "Architecture notes"))
			last := h.MustAccessByRole(ui.RoleTab, "Architecture notes")
			if !last.Selected || selected.Peek() != "c" || !h.HasText("Last panel") || h.HasText("First panel") || !h.Focused(last.Name) {
				t.Fatalf("selection, panel or focus lagged behind the click: %+v", last)
			}
			spent := h.AssertBudget("sliding underline", testkit.Budget{
				Made: testkit.Zero, Measured: testkit.Zero, Arranged: testkit.Zero, Shaped: testkit.Zero, Restyled: testkit.Zero,
			}, func() { h.SettleFrames(2) })
			mid := indicatorSpan(t, h, last.Bounds, mark)
			if spent.Frames < 2 || !h.Animating() || mid.Dx() <= start.Dx() || mid.Dx() >= int(last.Bounds.W-2*theme.SpaceControl) {
				t.Fatalf("width did not animate: start=%v mid=%v tab=%v stats=%+v", start, mid, last.Bounds, spent)
			}
			fraction := func(span image.Rectangle) float32 {
				return float32(span.Min.X-start.Min.X) / (last.Bounds.X - first.Bounds.X)
			}
			if f := fraction(mid); f < .15 || f > .85 {
				t.Fatalf("missing intermediate position: start=%v mid=%v tab=%v", start, mid, last.Bounds)
			}

			h.Key(0, ui.KeyHome)
			back := indicatorSpan(t, h, first.Bounds, mark)
			t.Logf("start %v, mid %v, reverse %v, mid-frame work %+v", start, mid, back, spent)
			if !h.Focused(first.Name) || selected.Peek() != "a" || !h.HasText("First panel") || !h.MustAccessByRole(ui.RoleTab, first.Name).Selected {
				t.Fatal("keyboard selection or focus did not change immediately")
			}
			if fraction(back) > fraction(mid) || fraction(back) < .65*fraction(mid) || back.Dx() > mid.Dx() || back.Dx() <= start.Dx() {
				t.Fatalf("reversal jumped: start=%v mid=%v reverse=%v", start, mid, back)
			}
			h.SettleFrames(2)
			if next := indicatorSpan(t, h, first.Bounds, mark); fraction(next) >= fraction(back) || fraction(next) <= 0 {
				t.Fatalf("reversal did not travel back: %v to %v", back, next)
			}
			h.SettleMotion(time.Second)
			if end := indicatorSpan(t, h, first.Bounds, mark); end != start {
				t.Fatalf("underline missed original pixels: %v to %v", start, end)
			}
			assertZeroComponentTimersAndIdle(t, h, 0)
		})
	}
}

func assertIndicatorAt(t *testing.T, h *testkit.Harness, label string) {
	t.Helper()
	entry := h.MustAccessByRole(ui.RoleTab, label)
	box := h.MustFind(label) // Accessibility bounds may be clipped by the viewport.
	bar := indicatorSpan(t, h, box, h.Tokens().Peek().Selection.Mark)
	center := float32(bar.Min.X+bar.Max.X) / 2
	if !entry.Selected || center < box.X+box.W/2-1 || center > box.X+box.W/2+1 || bar.Dx() >= int(box.W) {
		t.Fatalf("misplaced underline %v for %q in %v (selected=%t)", bar, label, box, entry.Selected)
	}
}

func TestIndicatorCutoffs(t *testing.T) {
	for _, reason := range []string{"reduced", "system", "disabled", "ancestor", "chained", "inactive", "hidden", "covered", "offscreen", "unmount"} {
		t.Run(reason, func(t *testing.T) {
			selected := ui.NewSignal("a")
			cut := ui.NewSignal("")
			outer := ui.NewScrollState()
			h := testkit.New(t, func() {
				ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(outer).
					Disabled(func() bool { return cut.Get() == "ancestor" }).Children(func() {
					ui.Show(func() bool { return cut.Get() != "unmount" }, func() {
						tabs.Tabs(selected, []tabs.Item{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}, tabs.Options{
							Overflow:         tabs.TabOverflowCompress,
							ReduceMotionFunc: func() bool { return cut.Get() == "reduced" },
							DisabledFunc:     func() bool { return cut.Get() == "disabled" },
						}).Disabled(func() bool { return cut.Get() == "chained" }).Hidden(func() bool { return cut.Get() == "hidden" })
					})
					ui.Box().Style(s.Height(900))
				})
			}, testkit.WithSize(460, 180))
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyEnd)
			h.Frame()
			if !h.Animating() || selected.Peek() != "b" {
				t.Fatal("expected a moving indicator before cutoff")
			}
			switch reason {
			case "system":
				h.SetReduceMotion(true)
			case "inactive":
				h.SetWindowActive(false)
			case "covered":
				h.SetWindowHidden(true)
			case "offscreen":
				outer.ScrollTo(0, 600)
			default:
				cut.Set(reason)
			}
			h.SettleFrames(2)
			assertZeroComponentTimersAndIdle(t, h, 0)
			if reason == "reduced" || reason == "system" {
				h.Key(0, ui.KeyHome)
				assertIndicatorAt(t, h, "Alpha")
				assertZeroComponentTimersAndIdle(t, h, 0)
				return
			}
			cut.Set("")
			h.SetWindowActive(true)
			h.SetWindowHidden(false)
			outer.ScrollTo(0, 0)
			h.SettleFrames(2)
			assertIndicatorAt(t, h, "Beta")
			assertZeroComponentTimersAndIdle(t, h, 0)
		})
	}
}

func TestIndicatorChangesWhileSliding(t *testing.T) {
	for _, change := range []string{"rename", "insert", "close", "select", "owner", "card", "deck", "compress", "resize"} {
		t.Run(change, func(t *testing.T) {
			selected := ui.NewSignal("a")
			owner := ui.NewSignal(selected)
			items := ui.NewSignalFunc([]tabs.Item{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta", Closable: true}}, nil)
			variant := ui.NewSignal(tabs.Line)
			overflow := ui.NewSignal(tabs.TabOverflowScroll)
			h := testkit.New(t, func() {
				tabs.Tabs(selected, items, tabs.Options{
					SelectedIDFunc: owner.Get, VariantFunc: variant.Get, OverflowFunc: overflow.Get,
					OnClose: func(id string) { items.Set(items.Peek()[:1]) },
				})
			}, testkit.WithSize(520, 140))
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyRight)
			h.Frame()
			if !h.Animating() {
				t.Fatal("no movement before update")
			}
			want := "Beta"
			switch change {
			case "rename":
				items.Set([]tabs.Item{{ID: "a", Label: "Different width"}, {ID: "b", Label: "Beta", Closable: true}})
			case "insert":
				items.Set(append([]tabs.Item{{ID: "c", Label: "Added"}}, items.Peek()...))
			case "close":
				h.Key(0, ui.KeyDelete)
				want = "Alpha"
			case "select":
				selected.Set("a")
				want = "Alpha"
			case "owner":
				owner.Set(ui.NewSignal("b"))
				selected.Set("a")
			case "card":
				variant.Set(tabs.Card)
			case "deck":
				variant.Set(tabs.Deck)
				h.Frame()
				variant.Set(tabs.Line)
			case "compress":
				overflow.Set(tabs.TabOverflowCompress)
			case "resize":
				h.Resize(350, 140)
			}
			h.SettleFrames(3)
			assertIndicatorAt(t, h, want)
			assertZeroComponentTimersAndIdle(t, h, 0)
		})
	}
}

func TestIndicatorReducedNaturalWidths(t *testing.T) {
	selected := ui.NewSignal("b")
	h := testkit.New(t, func() {
		tabs.Tabs(selected, []tabs.Item{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}, tabs.Options{ReduceMotion: true})
	}, testkit.WithSize(460, 180))
	h.Key(0, ui.KeyTab)
	before := h.MustAccessByRole(ui.RoleTabList, "").Bounds.W
	h.Key(0, ui.KeyHome)
	assertIndicatorAt(t, h, "Alpha")
	if h.Animating() || h.Timers() != 0 {
		t.Fatalf("reduced selection scheduled motion: %s", framePendingDesc(h))
	}
	t.Logf("list width %g -> %g, %s", before, h.MustAccessByRole(ui.RoleTabList, "").Bounds.W, framePendingDesc(h))
	// A change in text weight can post updated overflow measurements.
	h.Frame()
	assertZeroComponentTimersAndIdle(t, h, 0)
}

func TestIndicatorClipAndReveal(t *testing.T) {
	selected := ui.NewSignal("a")
	clip := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Overflow(s.Clip), s.Dynamic(func() s.Attr {
			if clip.Get() {
				return s.Height(20)
			}
			return s.Height(110)
		})).Children(func() {
			tabs.Tabs(selected, []tabs.Item{
				{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}, {ID: "c", Label: "Architecture notes"}, {ID: "d", Label: "History"},
			}, tabs.Options{})
		})
	}, testkit.WithSize(300, 160))
	h.SetLocale("en")
	h.SettleFrames(3)
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyRight)
	if !h.Animating() {
		t.Fatal("visible neighbors did not animate")
	}
	clip.Set(true)
	h.SettleFrames(2)
	assertZeroComponentTimersAndIdle(t, h, 0)
	clip.Set(false)
	h.Frame()
	assertIndicatorAt(t, h, "Beta")

	h.Key(0, ui.KeyHome)
	if !h.Animating() {
		t.Fatal("moving back to first tab did not animate")
	}
	h.MustClick("Scroll to later tabs")
	h.SettleFrames(2)
	if selected.Peek() != "a" || h.MustAccessByRole(ui.RoleTab, "Alpha").Bounds.X >= 0 {
		t.Fatal("expected the scroll to move the selection out of view")
	}
	assertZeroComponentTimersAndIdle(t, h, 0)
	h.MustClick("History")
	if h.Animating() {
		t.Fatal("clipped source started a slide")
	}
	h.SettleFrames(2)
	assertIndicatorAt(t, h, "History")
	h.Key(0, ui.KeyHome)
	h.SettleFrames(3)
	assertIndicatorAt(t, h, "Alpha")
	assertZeroComponentTimersAndIdle(t, h, 0)
}

func TestIndicatorYieldsToDrag(t *testing.T) {
	selected := ui.NewSignal("a")
	items := ui.NewSignalFunc([]tabs.Item{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}, {ID: "c", Label: "Gamma"}}, nil)
	h := testkit.New(t, func() {
		tabs.Tabs(selected, items, tabs.Options{Variant: tabs.Card, OnReorder: func(id string, to int) {
			if id != "a" || to != 1 {
				t.Fatalf("unexpected reorder %q to %d", id, to)
			}
			items.Set(moveSliceItem(items.Peek(), 0, to))
		}})
	}, testkit.WithSize(500, 140))
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnd)
	if !h.Animating() {
		t.Fatal("missing initial slide")
	}
	x, y, first := tabCenter(t, h, "Alpha")
	_, _, second := tabCenter(t, h, "Beta")
	cx, _, last := tabCenter(t, h, "Gamma")
	drop := pt(second.X+second.W-first.W/2, y)
	h.Press(pt(x, y), 0)
	h.MoveTo(drop)
	if got := h.Image().RGBAAt(int(cx), int(last.Y+last.H)-1); got != tabPixel(h.Tokens().Peek().Selection.Mark) {
		t.Fatalf("selected tab did not reclaim the underline on lift: %v", got)
	}
	h.Release(drop)
	h.SettleMotion(time.Second)
	if items.Peek()[1].ID != "a" || selected.Peek() != "c" {
		t.Fatal("drag changed selection or failed to reorder")
	}
	assertIndicatorAt(t, h, "Gamma")
	assertZeroComponentTimersAndIdle(t, h, 0)
}

func assertIndicatorBetween(t *testing.T, from, mid, to image.Rectangle) {
	t.Helper()
	if mid.Min.X <= min(from.Min.X, to.Min.X) || mid.Min.X >= max(from.Min.X, to.Min.X) ||
		mid.Dx() <= min(from.Dx(), to.Dx()) || mid.Dx() >= max(from.Dx(), to.Dx()) {
		t.Fatalf("expected intermediate position and width: %v -> %v -> %v", from, mid, to)
	}
}

func TestIndicatorOnSelectOverride(t *testing.T) {
	for _, tc := range []struct{ name, final string }{
		{"reject", "Log"},
		{"redirect", "Files"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const clicked = "Architecture notes"
			labels := []string{"Log", clicked, "Files"}
			selected := ui.NewSignal("Log")
			calls := 0
			h := testkit.New(t, func() {
				var items []tabs.Item
				for _, label := range labels {
					items = append(items, tabs.Item{ID: label, Label: label, Content: func() { ui.Text(label + " panel") }})
				}
				tabs.Tabs(selected, items, tabs.Options{OnSelect: func(id string) {
					calls++
					if id != clicked || selected.Peek() != clicked {
						t.Fatalf("unexpected activation %q with selection %q", id, selected.Peek())
					}
					if calls == 1 {
						selected.Set(tc.final)
					}
				}})
			}, testkit.WithSize(480, 140))
			h.SettleFrames(2)

			check := func(want string, count int) {
				t.Helper()
				if selected.Peek() != want || calls != count || !h.Focused(clicked) {
					t.Fatalf("selection=%q calls=%d clicked tab focused=%t", selected.Peek(), calls, h.Focused(clicked))
				}
				for _, label := range labels {
					on := label == want
					if h.MustAccessByRole(ui.RoleTab, label).Selected != on || h.HasText(label+" panel") != on {
						t.Fatalf("tab or panel %q disagrees with selection %q", label, want)
					}
				}
			}

			clickAccess(h, h.MustAccessByRole(ui.RoleTab, clicked))
			for frame := range 3 {
				if frame > 0 {
					h.Frame()
				}
				check(tc.final, 1)
				assertIndicatorAt(t, h, tc.final)
				if h.Animating() || h.Timers() != 0 {
					t.Fatalf("overridden target still moving at frame %d: %s", frame, framePendingDesc(h))
				}
			}
			assertZeroComponentTimersAndIdle(t, h, 0)
			check(tc.final, 1)
			assertIndicatorAt(t, h, tc.final)

			// The host accepts the next click on the same, still focused tab.
			span := func() image.Rectangle {
				return indicatorSpan(t, h, h.MustFind(clicked), h.Tokens().Peek().Selection.Mark)
			}
			start := span()
			clickAccess(h, h.MustAccessByRole(ui.RoleTab, clicked))
			check(clicked, 2)
			h.SettleFrames(2)
			mid := span()
			h.SettleMotion(time.Second)
			check(clicked, 2)
			assertIndicatorAt(t, h, clicked)
			end := span()
			assertIndicatorBetween(t, start, mid, end)
			t.Logf("accepted after %s: %v -> %v -> %v", tc.name, start, mid, end)
			assertZeroComponentTimersAndIdle(t, h, 0)
		})
	}
}

func TestIndicatorTransformedParent(t *testing.T) {
	for _, tc := range []struct {
		name string
		dir  ui.Direction
	}{
		{"ltr", ui.LeftToRight},
		{"rtl", ui.RightToLeft},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const scale, dx, dy = 1.5, 44, 28
			posed := ui.NewSignal(false)
			selected := ui.NewSignal("a")
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(16, 0)).Children(func() {
					ui.Column().Style(s.Width(400), s.Origin(0, 0), s.Dynamic(func() s.Attr {
						if posed.Get() {
							return s.Of(s.Scale(scale), s.Translate(dx, dy))
						}
						return s.Attr{}
					})).Children(func() {
						tabs.Tabs(selected, []tabs.Item{
							{ID: "a", Label: "Log"}, {ID: "b", Label: "Files"}, {ID: "c", Label: "Architecture notes"},
						}, tabs.Options{Variant: tabs.Card})
					})
				})
			}, testkit.WithSize(960, 180))
			h.SetDirection(tc.dir)
			h.SettleFrames(2)
			origin := h.MustAccessByRole(ui.RoleScroll, "").Bounds
			sample := func() [4]image.Rectangle {
				t.Helper()
				mark := h.Tokens().Peek().Selection.Mark
				start := indicatorSpan(t, h, h.MustFind("Log"), mark)
				clickAccess(h, h.MustAccessByRole(ui.RoleTab, "Architecture notes"))
				tab := h.MustFind("Architecture notes")
				h.SettleFrames(2)
				mid := indicatorSpan(t, h, tab, mark)
				h.SettleFrames(2)
				late := indicatorSpan(t, h, tab, mark)
				h.SettleMotion(time.Second)
				end := indicatorSpan(t, h, tab, mark)
				assertIndicatorAt(t, h, "Architecture notes")
				assertZeroComponentTimersAndIdle(t, h, 0)
				if (start.Min.X < end.Min.X) != (tc.dir == ui.LeftToRight) || start.Dx() >= end.Dx() {
					t.Fatalf("unexpected direction or width: %v -> %v", start, end)
				}
				assertIndicatorBetween(t, start, mid, late)
				assertIndicatorBetween(t, mid, late, end)
				return [4]image.Rectangle{start, mid, late, end}
			}
			plain := sample()
			selected.Set("a")
			posed.Set(true)
			h.SettleFrames(2)
			transformed := sample()
			t.Logf("plain %v, transformed %v", plain, transformed)
			// Compare both painted edges at identical frame times. The parent
			// applies its transform exactly once, including between the tabs.
			projectX := func(x int) float32 { return origin.X + dx + (float32(x)-origin.X)*scale }
			for i, bar := range plain {
				got := transformed[i]
				left, right := projectX(bar.Min.X), projectX(bar.Max.X)
				bottom := origin.Y + dy + (float32(bar.Max.Y)-origin.Y)*scale
				// Each capture rounds the opaque edges of the corner arcs to pixels.
				if float32(got.Min.X) < left-2 || float32(got.Min.X) > left+2 ||
					float32(got.Max.X) < right-2 || float32(got.Max.X) > right+2 || float32(got.Max.Y) != bottom {
					t.Fatalf("sample %d: got %v, want [%.1f, %.1f) at bottom %.1f", i, got, left, right, bottom)
				}
			}
		})
	}
}
