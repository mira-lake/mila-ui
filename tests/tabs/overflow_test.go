package tabs_test

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTabsOverflowPagingPreservesSelectionAndSettles(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(direction), func(t *testing.T) {
			selected := ui.NewSignal("0")
			hostWidth := ui.NewSignal[float32](300)
			items := make([]tabs.Item, 8)
			for i := range items {
				items[i] = tabs.Item{ID: fmt.Sprint(i), Label: fmt.Sprintf("Document %d", i)}
			}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Dynamic(func() s.Attr {
					return s.Width(hostWidth.Get())
				})).Children(func() {
					tabs.Tabs(selected, items, tabs.Options{})
				})
			}, testkit.WithSize(1200, 300))
			h.SetLocale("en")
			h.SetDirection(direction)
			h.Advance(time.Second)
			back, ok := h.AccessByRole(ui.RoleButton, "Scroll to earlier tabs")
			if !ok || !back.Disabled {
				t.Fatal("start arrow must be present but disabled at start")
			}
			first, _ := h.AccessByRole(ui.RoleTab, "Document 0")
			if err := h.Click("Scroll to later tabs"); err != nil {
				t.Fatal(err)
			}
			h.Advance(time.Second)
			after, _ := h.AccessByRole(ui.RoleTab, "Document 0")
			if selected.Peek() != "0" || first.Bounds.X == after.Bounds.X {
				t.Fatal("paging must scroll without selecting")
			}
			if err := h.Click("Scroll to earlier tabs"); err != nil {
				t.Fatal(err)
			}
			h.Advance(time.Second)
			restored, _ := h.AccessByRole(ui.RoleTab, "Document 0")
			if restored.Bounds.X != first.Bounds.X {
				t.Fatal("backward page did not return to start")
			}
			selected.Set("7")
			h.Frame()
			h.Advance(time.Second)
			hostWidth.Set(420)
			h.Frame()
			h.Advance(time.Second)
			last, _ := h.AccessByRole(ui.RoleTab, "Document 7")
			origin := float32(0)
			if direction == ui.RightToLeft {
				origin = 1200 - 420
			}
			if last.Bounds.X < origin+28 || last.Bounds.X+last.Bounds.W > origin+420-28 {
				t.Fatalf("resize clipped selected tab behind overflow controls: %+v", last.Bounds)
			}
			hostWidth.Set(1200)
			h.Frame()
			h.Advance(time.Second)
			if _, ok := h.AccessByRole(ui.RoleButton, "Scroll to later tabs"); ok {
				t.Fatal("arrows remain when all tabs fit")
			}
			hostWidth.Set(300)
			h.Frame()
			h.Advance(time.Second)
			if _, ok := h.AccessByRole(ui.RoleButton, "Scroll to later tabs"); !ok {
				t.Fatal("arrows missing after host narrows")
			}
			assertNoIdleFrames(t, h)
		})
	}
}

func TestTabsOverflowLongLabelsDoNotOscillate(t *testing.T) {
	for _, labels := range [][]string{
		{"A very long document label that cannot fit the host"},
		{"A", "A very long document label that cannot fit the host"},
	} {
		selected := ui.NewSignal("0")
		items := make([]tabs.Item, len(labels))
		for i, label := range labels {
			items[i] = tabs.Item{ID: fmt.Sprint(i), Label: label}
		}
		h := testkit.New(t, func() {
			tabs.Tabs(selected, items, tabs.Options{})
		}, testkit.WithSize(180, 200))
		h.Advance(time.Second)
		assertNoIdleFrames(t, h)
		first, _ := h.AccessByRole(ui.RoleTab, labels[0])
		if first.Bounds.X < 0 || first.Bounds.X+first.Bounds.W > 180 {
			t.Fatalf("long selected label is clipped: %+v", first.Bounds)
		}
	}
}

func TestTabsNarrowRTLHostSelectionAndClose(t *testing.T) {
	const width = 180
	selected := ui.NewSignal("overview")
	items := ui.NewSignalFunc([]tabs.Item{
		{ID: "overview", Label: "Overview"},
		{ID: "before", Label: "Before"},
		{ID: "plan", Label: "An intentionally long plan label", Closable: true},
		{ID: "disabled", Label: "Disabled", Disabled: true},
		{ID: "after", Label: "After"},
	}, nil)
	h := testkit.New(t, func() {
		tabs.Tabs(selected, items, tabs.Options{
			Variant: tabs.Card,
			OnClose: func(id string) {
				if id != "plan" {
					t.Errorf("close request targeted %q", id)
				}
				cur := slices.Clone(items.Peek())
				items.Set(append(cur[:2], cur[3:]...))
			},
			OnAdd: func() {},
		})
	}, testkit.WithSize(width, 240))
	h.SetLocale("en")
	h.SetDirection(ui.RightToLeft)
	selected.Set("plan")
	h.Frame()
	h.Advance(time.Second)
	closeLabel := "Close An intentionally long plan label"
	closeRect, found := h.Find(closeLabel)
	earlier, e := h.AccessByRole(ui.RoleButton, "Scroll to earlier tabs")
	later, l := h.AccessByRole(ui.RoleButton, "Scroll to later tabs")
	if !found || !e || !l || closeRect.X < later.Bounds.X+later.Bounds.W || closeRect.X+closeRect.W > earlier.Bounds.X {
		t.Fatalf("close target outside RTL viewport: close=%+v, later=%+v, earlier=%+v", closeRect, later.Bounds, earlier.Bounds)
	}
	if err := h.Click(closeLabel); err != nil {
		t.Fatal(err)
	}
	if selected.Peek() != "after" || !h.Focused("After") {
		t.Fatalf("close did not skip disabled neighbor to restore focus: selected=%q, focused=%t", selected.Peek(), h.Focused("After"))
	}
}

func TestDeckTabsRevealSelectionAfterNarrowing(t *testing.T) {
	items := make([]tabs.Item, 6)
	for i := range items {
		items[i] = tabs.Item{ID: fmt.Sprint(i), Label: fmt.Sprintf("Workspace page %d", i)}
	}
	selected := ui.NewSignal(items[len(items)-1].ID)
	h := testkit.New(t, func() {
		tabs.Tabs(selected, items, tabs.Options{Variant: tabs.Deck})
	}, testkit.WithSize(950, 220), testkit.WithReduceMotion(true))
	h.Advance(time.Second)
	h.Resize(320, 220)
	h.Advance(time.Second)
	tab, ok := h.AccessByRole(ui.RoleTab, items[len(items)-1].Label)
	if !ok || !tab.Selected || tab.Bounds.X < 0 || tab.Bounds.X+tab.Bounds.W > 320.5 || h.MotionPending() {
		t.Fatalf("selected tab not revealed after resize: selected=%q bounds=%+v pending=%v", selected.Peek(), tab.Bounds, h.MotionPending())
	}
}

func TestTabsIndependentStripsSettleAfterMount(t *testing.T) {
	for _, scale := range []float32{1, 1.25} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			a, b := ui.NewSignal(""), ui.NewSignal("")
			second := ui.NewSignal(false)
			hidden := ui.NewSignal(false)
			items := []tabs.Item{{ID: "x", Label: "Document"}}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Scale(scale)).Children(func() {
					tabs.Tabs(a, items, tabs.Options{})
					ui.Show(second, func() {
						tabs.Tabs(b, items, tabs.Options{}).Hidden(hidden)
					})
				})
			}, testkit.WithSize(300, 160))
			h.Advance(100 * time.Millisecond)
			h.Frame()
			for _, mount := range []struct{ second, hidden bool }{{true, false}, {true, true}, {false, false}, {true, false}} {
				second.Set(mount.second)
				hidden.Set(mount.hidden)
				h.Frame()
				h.Advance(80 * time.Millisecond)
				before := h.Stats().Frames
				h.Advance(160 * time.Millisecond)
				if h.Stats().Frames != before || h.MotionPending() {
					t.Fatalf("second=%t hidden=%t: %d idle frames, pending=%t", mount.second, mount.hidden, h.Stats().Frames-before, h.MotionPending())
				}
			}
		})
	}
}

func TestDeckTabsUpdateTooltipAfterLabelGrows(t *testing.T) {
	items := ui.NewSignalFunc([]tabs.Item{{ID: "doc", Label: "A"}}, nil)
	selected := ui.NewSignal("doc")
	h := testkit.New(t, func() {
		tabs.Tabs(selected, items, tabs.Options{Variant: tabs.Deck, MaxTabWidth: 160})
	}, testkit.WithSize(420, 180), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	h.Advance(time.Second)
	for _, tc := range []struct {
		label   string
		clipped bool
	}{
		{"Quarterly report", false},
		{"Quarterly report with the complete supporting figures", true},
	} {
		items.Set([]tabs.Item{{ID: "doc", Label: tc.label}})
		h.Frame()
		h.Advance(time.Second)
		_, tooltip := h.AccessByRole(ui.RoleTooltip, tc.label)
		if !h.Focused(tc.label) || tooltip != tc.clipped {
			t.Fatalf("label %q: focused=%t tooltip=%t, want tooltip=%t", tc.label, h.Focused(tc.label), tooltip, tc.clipped)
		}
	}
}

func TestTabsExitTransitionAndRebuildNoPanic(t *testing.T) {
	items := []tabs.Item{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
		{ID: "c", Label: "Gamma"},
		{ID: "d", Label: "Delta"},
	}
	selected := ui.NewSignal("a")
	mounted := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.Show(mounted, func() {
				ui.Box().Style(
					s.Width(s.Fill),
					s.Exit(s.Opacity(0)),
					ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 120 * time.Millisecond}, Opacity: true}),
				).Children(func() {
					tabs.Tabs(selected, items, tabs.Options{
						Variant: tabs.Deck,
						Search:  &tabs.TabSearchOptions{},
						OnAdd:   func() {},
						Trailing: func() {
							ui.Text("Right")
						},
					})
				})
			})
		})
	}, testkit.WithSize(260, 160))
	h.Frame()
	mounted.Set(false)
	h.Frame()
	h.Advance(60 * time.Millisecond)
	h.Advance(100 * time.Millisecond)
	mounted.Set(true)
	h.Frame()
	h.Frame()
	if !h.HasText("Alpha") || !h.HasText("Right") {
		t.Fatalf("remounted tabs missing expected labels: %v", h.Texts())
	}
}

func TestTabsTooltipUpdatesAcrossLocaleAndRuntimeFontRegistration(t *testing.T) {
	fontBytes, err := os.ReadFile(filepath.Join("..", "..", "internal", "galleryfont", "assets", "geist.ttf"))
	if err != nil {
		t.Fatalf("read bundled font: %v", err)
	}
	const probeFamily = "TabsTooltipProbeGeist"
	if err := ui.RegisterFont(fontBytes, probeFamily); err != nil {
		t.Fatalf("register probe font: %v", err)
	}

	const liveFamily = "TabsTooltipLiveDynamicFont"
	candidates := []string{
		"WWWWWWWWWWWW",
		"iiiiiiiiiiiiiiiiiiii",
		"QuarterlyMetricsOverview",
	}
	var chosen string
	var wBefore, wAfter float32
	baseTok := theme.NewAppearance(theme.AppearanceOptions{}).Tokens()
	probeH := testkit.New(t, func() {
		c := ui.Current()
		size := baseTok.Typography.Body
		bestDelta := float32(-1)
		for _, cand := range candidates {
			lb := c.ShapeText(cand, s.Of(s.Font(liveFamily), s.FontSize(size), s.FontWeight(s.Semibold)), 0)
			la := c.ShapeText(cand, s.Of(s.Font(probeFamily), s.FontSize(size), s.FontWeight(s.Semibold)), 0)
			wb, wa := lb.Width, la.Width
			if d := float32(math.Abs(float64(wa - wb))); d > bestDelta {
				bestDelta = d
				chosen, wBefore, wAfter = cand, wb, wa
			}
		}
	}, testkit.WithSize(320, 120))
	probeH.Frame()
	if math.Abs(float64(wAfter-wBefore)) < 1.5 {
		t.Skipf("fallback and registered font widths too close for %q (before=%.2f after=%.2f)", chosen, wBefore, wAfter)
	}

	// Measure the exact horizontal padding chrome of a Deck tab around its label
	// so MaxTabWidth sits strictly between wBefore and wAfter.
	selected := ui.NewSignal("fixed-tab")
	items := []tabs.Item{{ID: "fixed-tab", Label: chosen}}
	customTheme := theme.NewAppearance(theme.AppearanceOptions{}).Theme
	customTheme.Font = liveFamily
	measureH := testkit.New(t, func() {
		ui.Themed(customTheme).Children(func() {
			tabs.Tabs(selected, items, tabs.Options{Variant: tabs.Deck, MaxTabWidth: 400})
		})
	}, testkit.WithSize(480, 160), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	measureH.Frame()
	tabRect, ok := measureH.AccessByRole(ui.RoleTab, chosen)
	if !ok {
		t.Fatal("missing probe tab")
	}
	chromeW := tabRect.Bounds.W - wBefore
	midW := (wBefore + wAfter) / 2
	maxTabW := float32(math.Round(float64(chromeW + midW)))
	wantBefore := wBefore > midW
	wantAfter := wAfter > midW
	if wantBefore == wantAfter {
		t.Fatalf("expected clipping state to flip across font registration: wBefore=%.2f wAfter=%.2f mid=%.2f", wBefore, wAfter, midW)
	}

	h := testkit.New(t, func() {
		ui.Themed(customTheme).Children(func() {
			tabs.Tabs(selected, items, tabs.Options{Variant: tabs.Deck, MaxTabWidth: maxTabW})
		})
	}, testkit.WithSize(480, 160), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	h.SetLocale("ja")
	h.Key(0, ui.KeyTab)
	h.Advance(time.Second)

	_, tipBefore := h.AccessByRole(ui.RoleTooltip, chosen)
	if tipBefore != wantBefore {
		t.Fatalf("before RegisterFont (wBefore=%.2f maxTabW=%.2f): tooltip=%t, want %t", wBefore, maxTabW, tipBefore, wantBefore)
	}

	// Switch locale on the same fixed tab ID and font family; measurement must remain live.
	h.SetLocale("zh-Hans")
	h.Frame()
	h.Advance(time.Second)
	_, tipLocale := h.AccessByRole(ui.RoleTooltip, chosen)
	if tipLocale != wantBefore {
		t.Fatalf("after locale switch before RegisterFont: tooltip=%t, want %t", tipLocale, wantBefore)
	}

	// Register the real font under the exact same family name; trigger a window repaint
	// (RegisterFont updates font caches lazily on the next layout/paint pass).
	if err := ui.RegisterFont(fontBytes, liveFamily); err != nil {
		t.Fatalf("register live font: %v", err)
	}
	h.SetScale(1)
	h.Frame()
	h.Advance(time.Second)
	_, tipAfter := h.AccessByRole(ui.RoleTooltip, chosen)
	if tipAfter != wantAfter {
		t.Fatalf("after RegisterFont (wBefore=%.2f wAfter=%.2f maxTabW=%.2f): tooltip=%t, want %t", wBefore, wAfter, maxTabW, tipAfter, wantAfter)
	}
}

func TestDeckWheelAndSelectionReveal(t *testing.T) {
	items := make([]tabs.Item, 10)
	for i := range items {
		items[i] = tabs.Item{ID: fmt.Sprint(i), Label: fmt.Sprintf("Document %d", i)}
	}
	selected := ui.NewSignal("0")
	h := testkit.New(t, func() { tabs.Tabs(selected, items, tabs.Options{Variant: tabs.Deck}) }, testkit.WithSize(450, 160), testkit.WithReduceMotion(true))
	h.Advance(time.Second)
	first := h.MustFind("Document 0")
	h.SendScroll(pt(190, first.Y+first.H/2), ui.ScrollEvent{DY: 180})
	h.Advance(time.Second)
	if after := h.MustFind("Document 0"); after.X >= first.X || selected.Peek() != "0" {
		t.Fatalf("wheel did not pan independently: %v to %v", first, after)
	}
	selected.Set("9")
	h.Advance(time.Second)
	if box := h.MustFind("Document 9"); box.X < 0 || box.X+box.W > 450 {
		t.Fatalf("selection outside viewport: %v", box)
	}
}

func TestDeckWheelRouting(t *testing.T) {
	for _, tc := range []struct {
		name  string
		event ui.ScrollEvent
	}{
		{"precise", ui.ScrollEvent{DY: 40, Precise: true}},
		{"momentum", ui.ScrollEvent{DY: 40, Momentum: true}},
		{"gesture", ui.ScrollEvent{DY: 40, Phase: ui.ScrollBegan}},
		{"modified", ui.ScrollEvent{DY: 40, Mods: ui.Ctrl}},
		{"diagonal", ui.ScrollEvent{DX: 8, DY: 40}},
		{"fits", ui.ScrollEvent{DY: 40}},
		{"boundary", ui.ScrollEvent{DY: 4000}},
		{"burst", ui.ScrollEvent{DY: 24}},
		{"rtl", ui.ScrollEvent{DY: 24}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			items := make([]tabs.Item, 10)
			for i := range items {
				items[i] = tabs.Item{ID: fmt.Sprint(i), Label: fmt.Sprintf("Document %d", i)}
			}
			if tc.name == "fits" {
				items = items[:1]
			}
			outer := ui.NewScrollState()
			var c *ui.Context
			h := testkit.New(t, func() {
				c = ui.Current()
				ui.ScrollView().Style(s.Size(s.Fill, s.Fill)).TrackScroll(outer).Children(func() {
					tabs.Tabs(ui.NewSignal("0"), items, tabs.Options{Variant: tabs.Deck})
					ui.Box().Style(s.Height(1100), s.Shrink(0))
				})
			}, testkit.WithSize(450, 160), testkit.WithReduceMotion(true))
			if tc.name == "rtl" {
				h.SetDirection(ui.RightToLeft)
			}
			h.Advance(time.Second)
			first := h.MustFind("Document 0")
			p := pt(190, first.Y+first.H/2)
			switch tc.name {
			case "burst", "rtl", "boundary":
				// Send a second event before the first scroll request reaches layout.
				c.Post(func() { h.SendScroll(p, ui.ScrollEvent{DY: 32}) })
			}
			h.SendScroll(p, tc.event)
			h.Advance(time.Second)
			dx := first.X - h.MustFind("Document 0").X
			y := outer.Y()
			switch tc.name {
			case "burst", "rtl":
				if math.Abs(float64(dx)) != 56 || y != 0 {
					t.Fatalf("two wheel ticks moved by (%v,%v)", dx, y)
				}
			case "boundary":
				if dx <= 0 || y <= 0 {
					t.Fatalf("expected strip and then page to scroll, got (%v,%v)", dx, y)
				}
			case "diagonal":
				if dx != 8 {
					t.Fatalf("horizontal movement %v", dx)
				}
			default:
				if dx != 0 || y <= 0 {
					t.Fatalf("expected vertical scroll only, got (%v,%v)", dx, y)
				}
			}
		})
	}
}
