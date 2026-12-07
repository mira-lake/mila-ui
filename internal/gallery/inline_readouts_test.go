package gallery

import (
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestInlineReadoutCopyEscapeThenGalleryDrawer(t *testing.T) {
	for _, tc := range []struct{ route, trigger, copy, payload string }{
		{"RelativeTime-01", "Event time", "Copy full date", "2032-06-18 11:59:10 +00:00 UTC"},
		{"RelativeTime-02", "Event time", "Copy full date", "2032-06-18 11:59:00 +00:00 UTC"},
		{"DiffStats-02", "Change statistics", "Copy exact counts", "+1280 −340"},
		{"DiffStats-03", "Change statistics", "Copy exact counts", "+1280 −340"},
	} {
		t.Run(tc.route, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + tc.route)
			tt := ui.NewTesterWith(s.View, 390, 844, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			mustClick(t, tt, tc.trigger)
			tt.Key(0, ui.KeyTab)
			tt.SetClipboard("previous clipboard")
			tt.FailClipboard(errors.New("clipboard unavailable"))
			tt.Key(0, ui.KeyEnter)
			if got := tt.Clipboard(); got != "previous clipboard" || !tt.Focused(tc.copy) {
				t.Fatalf("failed copy changed the clipboard or lost focus: %q", got)
			}
			tt.FailClipboard(nil)
			tt.Key(0, ui.KeyEnter)
			if got := tt.Clipboard(); got != tc.payload || !tt.Focused(tc.copy) {
				t.Fatalf("copy = %q, focused on copy = %v", got, tt.Focused(tc.copy))
			}
			tt.Key(0, ui.KeyEscape)
			trigger, _ := tt.AccessByRole(ui.RoleButton, tc.trigger)
			if trigger.Expanded || !trigger.Focused {
				t.Fatalf("closing detail did not restore its trigger: %+v", trigger)
			}
			mustClick(t, tt, "Components")
			if !s.Browser.NavigationOpen {
				t.Fatal("navigation drawer did not open")
			}
			tt.Key(0, ui.KeyEscape)
			if s.Browser.NavigationOpen || !tt.Focused("Components") {
				t.Fatal("Escape did not dismiss the drawer and return to its opener")
			}
		})
	}
}

func mountInlineReadout(c *ui.Context, index int, d *inlineReadoutDemo, active bool) {
	ui.Column(c).FillWidth().MinWidth(0).Gap(16).Children(func() {
		renderInlineReadout(c.Key("preview"), index, d, false, active)
		renderInlineReadoutSettings(c.Key("settings"), index, d)
	})
}

func chooseInlineData(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleRadio, label)
	if !ok {
		t.Fatalf("missing data choice %q", label)
	}
	x, y := a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2
	tt.Press(x, y)
	tt.Release(x, y)
}

func TestInlineReadoutNativeActionsAndSeparateOwners(t *testing.T) {
	for index := range 5 {
		d := inlineReadoutDemo{}
		tt := ui.NewTester(func(c *ui.Context) { mountInlineReadout(c, index, &d, true) }, 390, 650)
		tt.SetLocale("en")
		if err := tt.Click(inlineCopy("en", "Item")); err != nil {
			t.Fatal(err)
		}
		if d.Inspected != 1 {
			t.Fatal("primary action failed")
		}
		if index < 3 {
			if index > 0 {
				tt.Click("Change statistics")
				if d.Inspected != 1 || !tt.HasText("Complete counts: 1,280 additions, 340 deletions") {
					t.Fatal("statistics activated primary or did not open")
				}
				tt.Key(0, ui.KeyEscape)
			}
			tt.Click("Large")
			if d.Sample != "large" {
				t.Fatal("data control failed")
			}
		} else if index == 3 {
			tt.Click("Event time")
			if d.Inspected != 1 || !tt.HasText("2032-06-18 11:59:10 +00:00 UTC") {
				t.Fatal("time activated primary or did not open")
			}
			tt.Key(0, ui.KeyEscape)
			tt.Click("Advance 1 minute")
			if d.Offset != time.Minute {
				t.Fatal("advance failed")
			}
			tt.Click("Run example clock")
			tt.Advance(2 * time.Second)
			tt.Click("Pause example clock")
			if d.Live || d.Offset < time.Minute+time.Second {
				t.Fatal("pause did not retain elapsed time")
			}
			tt.Click("Reset clock")
			if d.Live || d.Offset != 0 {
				t.Fatal("reset failed")
			}
		} else {
			if err := tt.Click(inlineCopy("en", "Time2")); err != nil {
				t.Fatal(err)
			}
			if d.TimeSample != "hour" {
				t.Fatal("cannot select a boundary")
			}
		}
	}
	s := New()
	defer s.Close()
	s.InlineReadouts.Forms[3].Offset = time.Hour
	if s.InlineReadouts.Modules[3].Offset != 0 || s.InlineReadouts.Previews[3].Offset != 0 {
		t.Fatal("clock owners shared")
	}
}

func TestInlineReadoutDataChoiceKeyboardAndIdentity(t *testing.T) {
	for index := range 3 {
		d := inlineReadoutDemo{}
		shown := true
		tt := ui.NewTester(func(c *ui.Context) {
			if shown {
				mountInlineReadout(c, index, &d, true)
			}
		}, 390, 800)
		tt.SetLocale("en")
		if d.Sample != "mixed" {
			t.Fatal("initial data is not mixed")
		}
		if err := tt.Click("Zero"); err != nil {
			t.Fatal(err)
		}
		if d.Sample != "zero" || d.Inspected != 0 {
			t.Fatal("direct selection did not stay independent")
		}
		a, ok := tt.AccessByRole(ui.RoleRadio, "Zero")
		if !ok || !a.Checked {
			t.Fatalf("selection not exposed: %+v", a)
		}
		tt.Key(0, ui.KeyRight)
		if d.Sample != "partial" {
			t.Fatal("arrow selection failed")
		}
		if index > 0 {
			tt.Click("Change statistics")
			if !tt.HasText("Partial counts (at least): 12 additions, 0 deletions") {
				t.Fatal("selection did not update exact disclosure")
			}
			tt.Key(0, ui.KeyEscape)
		} else if !tt.HasText("+12") {
			t.Fatal("selection did not update exact readout")
		}
		tt.SetLocale("zh-Hans")
		tt.SetSize(280, 800)
		if d.Sample != "partial" {
			t.Fatal("locale/resize replaced data ID")
		}
		shown = false
		tt.Frame()
		shown = true
		tt.Frame()
		if d.Sample != "partial" {
			t.Fatal("remount replaced selection")
		}
		for i, id := range inlineStatsSampleIDs {
			tt.SetLocale("en")
			choice := inlineStatsChoices("en")[i]
			chooseInlineData(t, tt, choice.Label)
			if d.Sample != id {
				t.Fatalf("cannot choose %s", id)
			}
		}
	}
}

func TestInlineReadoutTimeDataAndCopy(t *testing.T) {
	d := inlineReadoutDemo{}
	shown := true
	tt := ui.NewTester(func(c *ui.Context) {
		if shown {
			mountInlineReadout(c, 3, &d, true)
		}
	}, 390, 750)
	tt.SetLocale("en")
	wants := []string{"now", "1m", "1h", "1d", "1w", "5/14", "2031/6/18", "in 2h", "—", "—"}
	for i, choice := range inlineTimeChoices("en", 3) {
		chooseInlineData(t, tt, choice.Label)
		a, ok := tt.AccessByRole(ui.RoleButton, "Event time")
		if !ok || a.Value != wants[i] || d.TimeSample != choice.ID || d.Inspected != 0 {
			t.Fatalf("time sample %s: %+v, model=%+v", choice.ID, a, d)
		}
	}
	chooseInlineData(t, tt, "Future")
	tt.Click("Event time")
	tt.Click("Copy full date")
	if tt.Clipboard() != "2032-06-18 14:00:00 +00:00 UTC" {
		t.Fatal("date copy did not use original event")
	}
	tt.Key(0, ui.KeyEscape)
	tt.SetLocale("zh-Hans")
	tt.SetSize(280, 750)
	shown = false
	tt.Frame()
	shown = true
	tt.Frame()
	if d.TimeSample != "future" {
		t.Fatal("time selection replaced on locale/size/remount")
	}
}

func TestInlineReadoutClockVisibilityAndRemount(t *testing.T) {
	d := inlineReadoutDemo{}
	active, shown, builds := true, true, 0
	var scroll ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Scroll(c).TrackScroll(&scroll).Fill().Children(func() {
			if shown {
				mountInlineReadout(c, 3, &d, active)
			}
			ui.Box(c).Height(1000)
		})
	}, 390, 500)
	tt.SetLocale("en")
	tt.Click("Run example clock")
	tt.Advance(2 * time.Second)
	for _, mode := range []string{"inactive", "window", "offscreen", "unmounted", "unknown", "unknown-now"} {
		switch mode {
		case "inactive":
			active = false
		case "window":
			tt.SetWindowHidden(true)
		case "offscreen":
			scroll.Y = scroll.MaxY
		case "unmounted":
			shown = false
		case "unknown", "unknown-now":
			d.TimeSample = mode
		}
		tt.Frame()
		tt.Advance(2 * time.Second)
		before := builds
		tt.Advance(4 * time.Second)
		if builds != before || tt.FramePending() {
			t.Fatalf("%s clock kept refreshing", mode)
		}
		active, shown, scroll.Y = true, true, 0
		d.TimeSample = "recent"
		tt.SetWindowHidden(false)
		tt.Frame()
		tt.Frame()
		tt.Advance(time.Second)
		if builds <= before+1 {
			t.Fatalf("%s clock failed to resume", mode)
		}
	}
}

func TestInlineReadoutClockRefreshesOnlyOnItsGalleryRoute(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/RelativeTime-01")
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		s.View(c)
	}, 1280, 1100)
	tt.SetLocale("en")
	checkReading := func(want string) {
		t.Helper()
		reading, ok := tt.AccessByRole(ui.RoleButton, "Event time")
		if !ok || reading.Value != want {
			t.Fatalf("event time = %q, want %q", reading.Value, want)
		}
	}
	checkReading("now")
	mustClick(t, tt, "Run example clock")
	tt.Advance(12 * time.Second)
	checkReading("1m")

	s.RestoreBrowserLocation("#components/DiffStats-01")
	tt.Frame()
	tt.Advance(2 * time.Second)
	before := builds
	tt.Advance(67 * time.Second)
	if builds != before || tt.FramePending() {
		t.Fatal("departed RelativeTime route kept scheduling frames")
	}
	s.RestoreBrowserLocation("#components/RelativeTime-01")
	tt.Frame()
	checkReading("2m")
}

func TestInlineReadoutRelativeTimeRoutes(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/RelativeTime-01")
	tt := ui.NewTester(s.View, 1280, 1100)
	tt.SetLocale("en")
	chooseInlineData(t, tt, "No observation")
	const recentDate = "2032-06-18 11:59:10 +00:00 UTC"
	mustClick(t, tt, "Event time")
	if !tt.HasText(recentDate) || !tt.HasText("Observation time unknown") {
		t.Fatal("the event-time route lost the known date when the observation was missing")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if got := tt.Clipboard(); got != recentDate {
		t.Fatalf("event-time route copied %q, want %q", got, recentDate)
	}
	tt.Key(0, ui.KeyEscape)
	chooseInlineData(t, tt, "Unknown")
	mustClick(t, tt, "Event time")
	copy, ok := tt.AccessByRole(ui.RoleButton, "Copy full date")
	if !ok || !copy.Disabled || !tt.HasText("Event time unknown") {
		t.Fatalf("the event-time route exposed an unknown date as copyable: %+v", copy)
	}

	s.RestoreBrowserLocation("#components/RelativeTime-02")
	tt.Frame()
	chooseInlineData(t, tt, "35d")
	if !tt.HasText("4w") || !tt.HasText("5/14") {
		t.Fatal("the boundary route did not compare the readouts on either side of 35 days")
	}
	mustClick(t, tt, inlineCopy("en", "Item"))
	mustClick(t, tt, "Event time")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if got := tt.Clipboard(); got != "2032-05-14 12:00:00 +00:00 UTC" {
		t.Fatalf("boundary route copied the wrong event: %q", got)
	}
	tt.Key(0, ui.KeyEscape)
	trigger, _ := tt.AccessByRole(ui.RoleButton, "Event time")
	if !trigger.Focused || trigger.Expanded || s.InlineReadouts.Forms[4].Inspected != 1 || s.InlineReadouts.Forms[3].Inspected != 0 {
		t.Fatalf("boundary route lost focus or mixed date disclosure with the item action: %+v", trigger)
	}
}

func TestInlineReadoutModuleStageHidesHelpAndAlignsReadouts(t *testing.T) {
	for _, tc := range []struct {
		index   int
		helpKey string
	}{
		{0, "Help"},
		{1, "Help"},
		{3, "TimeHelp"},
		{4, "TimeHelp"},
	} {
		s := New()
		s.ComponentsOnly = true
		s.Browser.ModuleStageOnly = true
		tt := ui.NewTester(func(c *ui.Context) {
			s.renderDocumentDetail(c, s.inlineReadoutSections(tc.index), 720)
		}, 720, 600)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if tt.HasText(inlineCopy("zh-Hans", tc.helpKey)) {
			t.Fatalf("index %d leaked help text into module stage", tc.index)
		}
		s.Browser.ModuleStageOnly = false
		tt.Frame()
		if tt.HasText(inlineCopy("zh-Hans", tc.helpKey)) {
			t.Fatalf("index %d leaked outside-stage prose into minimal detail view", tc.index)
		}
		s.Close()
	}

	// Verify standalone and sidebar readouts share the same horizontal right edge.
	for _, index := range []int{1, 3} {
		d := inlineReadoutDemo{}
		tt := ui.NewTester(func(c *ui.Context) {
			renderInlineReadout(c, index, &d, false, true)
		}, 420, 420)
		tt.SetLocale("en")
		tt.Frame()
		label, refLabel := "Change statistics", inlineCopy("en", "ReferenceStats")
		if index == 3 {
			label, refLabel = "Event time", inlineCopy("en", "ReferenceTime")
		}
		standaloneNode, ok1 := tt.AccessByRole(ui.RoleButton, label)
		sidebarNode, ok2 := tt.AccessByRole(ui.RoleButton, refLabel)
		if !ok1 || !ok2 {
			t.Fatalf("index %d missing standalone (%v) or sidebar (%v) readout", index, ok1, ok2)
		}
		standaloneRight := standaloneNode.Bounds.X + standaloneNode.Bounds.W
		sidebarRight := sidebarNode.Bounds.X + sidebarNode.Bounds.W
		diff := standaloneRight - sidebarRight
		if diff < -0.5 || diff > 0.5 {
			t.Fatalf("index %d standalone right edge %.2f misaligned with sidebar readout %.2f", index, standaloneRight, sidebarRight)
		}
	}
}

func TestInlineReadoutGalleryRoutesAndVisuals(t *testing.T) {
	for index, id := range inlineReadoutIDs {
		e, ok := LookupCatalogPage(560 + index)
		if !ok || e.ID != id {
			t.Fatalf("missing numeric route %d", index)
		}
		for _, dark := range []bool{false, true} {
			for _, width := range []int{390, 1280} {
				for _, language := range []string{"en", "zh-Hans"} {
					s := New()
					s.ComponentsOnly = true
					mode := theme.AppearanceLight
					if dark {
						mode = theme.AppearanceDark
					}
					s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
					s.RestoreBrowserLocation("#components/" + e.Code)
					tt := ui.NewTester(s.View, width, 900)
					tt.SetLocale(language)
					tt.Frame()
					if !tt.HasText(inlineCopy(language, "Item")) {
						t.Fatalf("missing real gallery stage for %s", e.Code)
					}
					if os.Getenv("MILA_EVIDENCE") != "" {
						shot(t, tt, fmt.Sprintf("inline-%d-%s-dark-%t-%d", index, language, dark, width))
					}
					s.Close()
				}
			}
		}
	}
}

func TestInlineReadoutVisualSpecimen(t *testing.T) {
	if os.Getenv("MILA_EVIDENCE") == "" {
		t.Skip("visual evidence requested explicitly")
	}
	for _, dark := range []bool{false, true} {
		for _, width := range []int{390, 980} {
			models := [5]inlineReadoutDemo{}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).Fill().Padding(20).Gap(18).Background(c.Theme().Background).Children(func() {
					for index := range 4 {
						ui.Column(c.Key(index)).FillWidth().MinWidth(0).Gap(6).Children(func() {
							ui.Text(c, inlineCopy(c.Locale(), fmt.Sprintf("Title%d", index))).FontSize(18).FontWeight(600)
							renderInlineReadout(c, index, &models[index], false, true)
						})
					}
				})
			}, width, 1250)
			tt.SetLocale("zh-Hans")
			shot(t, tt, fmt.Sprintf("inline-specimen-dark-%t-%d", dark, width))
		}
	}
}

func TestInlineReadoutDataStateVisuals(t *testing.T) {
	if os.Getenv("MILA_EVIDENCE") == "" {
		t.Skip("visual evidence requested explicitly")
	}
	for _, dark := range []bool{false, true} {
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(dark))
			ui.Column(c).Fill().Padding(20).Gap(14).Background(c.Theme().Background).Children(func() {
				for i, o := range inlineStatsSamples {
					ui.Column(c.Key(i)).FillWidth().MinWidth(0).Gap(4).Children(func() {
						diffviewer.DiffStats(c.Key("exact"), o)
						ui.Row(c).Gap(8).Children(func() {
							o.Variant = diffviewer.StatsBar
							diffviewer.DiffStats(c.Key("overview"), o)
							o.Variant = diffviewer.StatsCompact
							diffviewer.DiffStats(c.Key("compact"), o)
						})
					})
				}
			})
		}, 390, 1000)
		tt.SetLocale("en")
		shot(t, tt, fmt.Sprintf("inline-data-states-dark-%t", dark))
	}
}

func TestInlineReadoutDetailVisuals(t *testing.T) {
	if os.Getenv("MILA_EVIDENCE") == "" {
		t.Skip("visual evidence requested explicitly")
	}
	for _, dark := range []bool{false, true} {
		for _, index := range []int{1, 3} {
			d := inlineReadoutDemo{Sample: "extreme", TimeSample: "future"}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).Fill().Padding(20).Background(c.Theme().Background).Children(func() { renderInlineReadout(c, index, &d, false, true) })
			}, 390, 440)
			tt.SetLocale("en")
			label := "Change statistics"
			if index == 3 {
				label = "Event time"
			}
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			shot(t, tt, fmt.Sprintf("inline-detail-%d-dark-%t", index, dark))
		}
	}
}
