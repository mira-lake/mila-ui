package tabs_test

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTabsOverflowPagingPreservesSelectionAndSettles(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(direction), func(t *testing.T) {
			selected := "0"
			hostWidth := float32(300)
			builds := 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				ui.Column(c).Width(hostWidth).Children(func() {
					items := make([]tabs.Item, 8)
					for i := range items {
						items[i] = tabs.Item{ID: fmt.Sprint(i), Label: fmt.Sprintf("Document %d", i)}
					}
					tabs.Tabs(c, &selected, items, tabs.Options{})
				})
			}, 1200, 300)
			tt.SetLocale("en")
			tt.SetDirection(direction)
			tt.Advance(time.Second)
			back, ok := tt.AccessByRole(ui.RoleButton, "Scroll to earlier tabs")
			if !ok || !back.Disabled {
				t.Fatal("start arrow must be present but disabled at start")
			}
			first, _ := tt.AccessByRole(ui.RoleTab, "Document 0")
			if err := tt.Click("Scroll to later tabs"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			after, _ := tt.AccessByRole(ui.RoleTab, "Document 0")
			if selected != "0" || first.Bounds.X == after.Bounds.X {
				t.Fatal("paging must scroll without selecting")
			}
			if err := tt.Click("Scroll to earlier tabs"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			restored, _ := tt.AccessByRole(ui.RoleTab, "Document 0")
			if restored.Bounds.X != first.Bounds.X {
				t.Fatal("backward page did not return to start")
			}
			selected = "7"
			tt.Frame()
			tt.Advance(time.Second)
			hostWidth = 420
			tt.Frame()
			tt.Advance(time.Second)
			last, _ := tt.AccessByRole(ui.RoleTab, "Document 7")
			origin := float32(0)
			if direction == ui.RightToLeft {
				origin = 1200 - hostWidth
			}
			if last.Bounds.X < origin+28 || last.Bounds.X+last.Bounds.W > origin+hostWidth-28 {
				t.Fatalf("resize clipped selected tab behind overflow controls: %+v", last.Bounds)
			}
			hostWidth = 1200
			tt.Frame()
			tt.Advance(time.Second)
			if _, ok := tt.AccessByRole(ui.RoleButton, "Scroll to later tabs"); ok {
				t.Fatal("arrows remain when all tabs fit")
			}
			hostWidth = 300
			tt.Frame()
			tt.Advance(time.Second)
			if _, ok := tt.AccessByRole(ui.RoleButton, "Scroll to later tabs"); !ok {
				t.Fatal("arrows missing after host narrows")
			}
			tt.Advance(time.Second)
			before := builds
			tt.Advance(time.Second)
			if builds != before || tt.FramePending() {
				t.Fatal("stationary overflow keeps rebuilding")
			}
		})
	}
}

func TestTabsOverflowLongLabelsDoNotOscillate(t *testing.T) {
	for _, labels := range [][]string{{"A very long document label that cannot fit the host"}, {"A", "A very long document label that cannot fit the host"}} {
		selected := "0"
		builds := 0
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			items := make([]tabs.Item, len(labels))
			for i, label := range labels {
				items[i] = tabs.Item{ID: fmt.Sprint(i), Label: label}
			}
			tabs.Tabs(c, &selected, items, tabs.Options{})
		}, 180, 200)
		tt.Advance(time.Second)
		before := builds
		tt.Advance(time.Second)
		if builds != before || tt.FramePending() {
			t.Fatal("long labels cause fit/overflow relayout loop")
		}
		first, _ := tt.AccessByRole(ui.RoleTab, labels[0])
		if first.Bounds.X < 0 || first.Bounds.X+first.Bounds.W > 180 {
			t.Fatalf("long selected label is clipped: %+v", first.Bounds)
		}
	}
}

func TestTabsNarrowRTLHostSelectionAndClose(t *testing.T) {
	const width = 180
	selected := "overview"
	items := []tabs.Item{
		{ID: "overview", Label: "Overview"},
		{ID: "before", Label: "Before"},
		{ID: "plan", Label: "An intentionally long plan label", Closable: true},
		{ID: "disabled", Label: "Disabled", Disabled: true},
		{ID: "after", Label: "After"},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		tabs.Tabs(c, &selected, items, tabs.Options{
			Variant: tabs.Card,
			OnClose: func(id string) {
				if id != "plan" {
					t.Errorf("close request targeted %q", id)
				}
				items = append(items[:2], items[3:]...)
			},
			OnAdd: func() {},
		})
	}, width, 240)
	tt.SetLocale("en")
	tt.SetDirection(ui.RightToLeft)
	selected = "plan"
	tt.Frame()
	tt.Advance(time.Second)
	closeLabel := "Close An intentionally long plan label"
	close, found := tt.Find(closeLabel)
	earlier, e := tt.AccessByRole(ui.RoleButton, "Scroll to earlier tabs")
	later, l := tt.AccessByRole(ui.RoleButton, "Scroll to later tabs")
	if !found || !e || !l || close.X < later.Bounds.X+later.Bounds.W || close.X+close.W > earlier.Bounds.X {
		t.Fatalf("close target outside RTL viewport: close=%+v, later=%+v, earlier=%+v", close, later.Bounds, earlier.Bounds)
	}
	if err := tt.Click(closeLabel); err != nil {
		t.Fatal(err)
	}
	if selected != "after" || !tt.Focused("After") {
		t.Fatalf("close did not skip disabled neighbor to restore focus: selected=%q, focused=%t", selected, tt.Focused("After"))
	}
}

func TestDeckTabsRevealSelectionAfterNarrowing(t *testing.T) {
	items := make([]tabs.Item, 6)
	for i := range items {
		items[i] = tabs.Item{ID: fmt.Sprint(i), Label: fmt.Sprintf("Workspace page %d", i)}
	}
	selected := items[len(items)-1].ID
	tt := ui.NewTester(func(c *ui.Context) {
		tabs.Tabs(c, &selected, items, tabs.Options{Variant: tabs.Deck, ReduceMotion: true})
	}, 950, 220)
	tt.Advance(time.Second)
	tt.SetSize(320, 220)
	tt.Advance(time.Second)
	tab, ok := tt.AccessByRole(ui.RoleTab, items[len(items)-1].Label)
	if !ok || !tab.Selected || tab.Bounds.X < 0 || tab.Bounds.X+tab.Bounds.W > 320.5 || tt.FramePending() {
		t.Fatalf("selected tab not revealed after resize: selected=%q bounds=%+v pending=%v", selected, tab.Bounds, tt.FramePending())
	}
}

func TestTabsIndependentStripsSettleAfterMount(t *testing.T) {
	for _, scale := range []float32{1, 1.25} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			var a, b string
			second, hidden := false, false
			builds := 0
			items := []tabs.Item{{ID: "x", Label: "Document"}}
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				ui.Column(c).Fill().Scale(scale, scale).Children(func() {
					tabs.Tabs(c.Key("a"), &a, items, tabs.Options{})
					if second {
						tabs.Tabs(c.Key("b"), &b, items, tabs.Options{}).Hidden(hidden)
					}
				})
			}, 300, 160)
			tt.Advance(100 * time.Millisecond)
			tt.Frame()
			for _, mount := range []struct{ second, hidden bool }{{true, false}, {true, true}, {false, false}, {true, false}} {
				second, hidden = mount.second, mount.hidden
				tt.Frame()
				tt.Advance(80 * time.Millisecond)
				before := builds
				tt.Advance(160 * time.Millisecond)
				if builds != before || tt.FramePending() {
					t.Fatalf("second=%t hidden=%t: %d idle builds, pending=%t", second, hidden, builds-before, tt.FramePending())
				}
			}
		})
	}
}

func TestDeckTabsUpdateTooltipAfterLabelGrows(t *testing.T) {
	items := []tabs.Item{{ID: "doc", Label: "A"}}
	selected := "doc"
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		tabs.Tabs(c, &selected, items, tabs.Options{Variant: tabs.Deck, MaxTabWidth: 160, ReduceMotion: true})
	}, 420, 180)
	tt.Key(0, ui.KeyTab)
	tt.Advance(time.Second)
	for _, tc := range []struct {
		label   string
		clipped bool
	}{
		{"Quarterly report", false},
		{"Quarterly report with the complete supporting figures", true},
	} {
		items[0].Label = tc.label
		before := builds
		tt.Frame()
		tt.Advance(time.Second)
		if builds-before != 2 {
			t.Fatalf("label %q: got %d builds, want the host edit and one layout measurement", tc.label, builds-before)
		}
		_, tooltip := tt.AccessByRole(ui.RoleTooltip, tc.label)
		if !tt.Focused(tc.label) || tooltip != tc.clipped {
			t.Fatalf("label %q: focused=%t tooltip=%t, want tooltip=%t", tc.label, tt.Focused(tc.label), tooltip, tc.clipped)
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
	selected := "a"
	mounted := true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Children(func() {
			if mounted {
				c.Key("tabs-host")
				ui.Box(c).FillWidth().Transition(ui.ElementTransition{
					ExitDuration: 120 * time.Millisecond,
					Exit:         &ui.Motion{Opacity: 0},
				}).Children(func() {
					tabs.Tabs(c.Key("tabs"), &selected, items, tabs.Options{
						Variant: tabs.Deck,
						Search:  &tabs.TabSearchOptions{},
						OnAdd:   func() {},
						Trailing: func() {
							ui.Text(c, "Right")
						},
					})
				})
			}
		})
	}, 260, 160)
	tt.Frame()
	mounted = false
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	tt.Advance(100 * time.Millisecond)
	mounted = true
	tt.Frame()
	tt.Frame()
	if !tt.HasText("Alpha") || !tt.HasText("Right") {
		t.Fatalf("remounted tabs missing expected labels: %v", tt.Texts())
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
	baseTheme := theme.Theme(false)
	probeTT := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(baseTheme)
		tok := theme.TokensOf(c)
		size := tok.Typography.Caption
		bestDelta := float32(-1)
		for _, cand := range candidates {
			wb, _ := c.MeasureText(0, ui.Span{Text: cand, Font: liveFamily, Size: size, Weight: 600})
			wa, _ := c.MeasureText(0, ui.Span{Text: cand, Font: probeFamily, Size: size, Weight: 600})
			if d := float32(math.Abs(float64(wa - wb))); d > bestDelta {
				bestDelta = d
				chosen, wBefore, wAfter = cand, wb, wa
			}
		}
	}, 320, 120)
	probeTT.Frame()
	if math.Abs(float64(wAfter-wBefore)) < 1.5 {
		t.Skipf("fallback and registered font widths too close for %q (before=%.2f after=%.2f)", chosen, wBefore, wAfter)
	}

	// Measure the exact horizontal padding chrome of a Deck tab around its label
	// so MaxTabWidth sits strictly between wBefore and wAfter.
	selected := "fixed-tab"
	items := []tabs.Item{{ID: "fixed-tab", Label: chosen}}
	customTheme := theme.Theme(false)
	customTheme.Font = liveFamily
	var maxTabW float32 = 400
	var measuredLabelW float32
	measureTT := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(customTheme)
		tabs.Tabs(c, &selected, items, tabs.Options{Variant: tabs.Deck, MaxTabWidth: maxTabW, ReduceMotion: true})
	}, 480, 160)
	measureTT.Frame()
	tabRect, ok := measureTT.AccessByRole(ui.RoleTab, chosen)
	if !ok {
		t.Fatal("missing probe tab")
	}
	chromeW := tabRect.Bounds.W - wBefore
	midW := (wBefore + wAfter) / 2
	maxTabW = float32(math.Round(float64(chromeW + midW)))
	wantBefore := wBefore > midW
	wantAfter := wAfter > midW
	if wantBefore == wantAfter {
		t.Fatalf("expected clipping state to flip across font registration: wBefore=%.2f wAfter=%.2f mid=%.2f", wBefore, wAfter, midW)
	}

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(customTheme)
		tok := theme.TokensOf(c)
		measuredLabelW, _ = c.MeasureText(0, ui.Span{Text: chosen, Font: tok.Typography.UIFont, Size: tok.Typography.Caption, Weight: 600})
		tabs.Tabs(c, &selected, items, tabs.Options{Variant: tabs.Deck, MaxTabWidth: maxTabW, ReduceMotion: true})
	}, 480, 160)
	tt.SetLocale("ja")
	tt.Key(0, ui.KeyTab)
	tt.Advance(time.Second)

	_, tipBefore := tt.AccessByRole(ui.RoleTooltip, chosen)
	if tipBefore != wantBefore {
		t.Fatalf("before RegisterFont (measured=%.2f maxTabW=%.2f): tooltip=%t, want %t", measuredLabelW, maxTabW, tipBefore, wantBefore)
	}

	// Switch locale on the same fixed tab ID and font family; measurement must remain live.
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Advance(time.Second)
	_, tipLocale := tt.AccessByRole(ui.RoleTooltip, chosen)
	if tipLocale != wantBefore {
		t.Fatalf("after locale switch before RegisterFont: tooltip=%t, want %t", tipLocale, wantBefore)
	}

	// Register the real font under the exact same family name; tooltip state must flip.
	if err := ui.RegisterFont(fontBytes, liveFamily); err != nil {
		t.Fatalf("register live font: %v", err)
	}
	tt.Frame()
	tt.Frame()
	tt.Advance(time.Second)
	_, tipAfter := tt.AccessByRole(ui.RoleTooltip, chosen)
	if tipAfter != wantAfter {
		t.Fatalf("after RegisterFont (measured=%.2f wBefore=%.2f wAfter=%.2f maxTabW=%.2f): tooltip=%t, want %t", measuredLabelW, wBefore, wAfter, maxTabW, tipAfter, wantAfter)
	}
}
