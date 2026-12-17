package gallery

import (
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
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
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + tc.route)
			tt := newGalleryTester(t, s.View, 390, 844, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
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

func mountInlineReadout(index int, d *inlineReadoutDemo, active bool) {
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(16)).Children(func() {
		renderInlineReadout(index, d, false, active)
		renderInlineReadoutSettings(index, d)
	})
}

func chooseInlineData(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleRadio, label)
	if !ok {
		t.Fatalf("missing data choice %q", label)
	}
	x, y := a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Release(ui.Point{X: x, Y: y})
}

func inlineTestRow(locale string, index int) string {
	if index == 4 {
		return inlineCopy(locale, "AtThresholdItem")
	}
	return inlineCopy(locale, "Item")
}

func inlineRowTrigger(t *testing.T, tt *ui.Tester, index int, name string) ui.AccessInfo {
	t.Helper()
	item, ok := tt.AccessByRole(ui.RoleButton, inlineTestRow("en", index))
	if !ok || item.Bounds.Empty() {
		t.Fatal("missing primary action")
	}
	for _, b := range tt.AccessAll() {
		if b.Role == ui.RoleButton && b.Name == name && b.Bounds.X >= item.Bounds.X+item.Bounds.W && !b.Offscreen && !b.Bounds.Empty() && b.Bounds.Center().Y >= item.Bounds.Y && b.Bounds.Center().Y < item.Bounds.Y+item.Bounds.H {
			return b
		}
	}
	t.Fatalf("missing %q next to primary action at %v", name, item.Bounds)
	return ui.AccessInfo{}
}

func TestInlineReadoutNativeActionsAndSeparateOwners(t *testing.T) {
	for index := range 5 {
		t.Run(inlineReadoutIDs[index], func(t *testing.T) {
			d := inlineReadoutDemo{}
			tt := newGalleryTester(t, func() { mountInlineReadout(index, &d, true) }, 390, 650)
			tt.SetLocale("en")
			if err := tt.Click(inlineTestRow("en", index)); err != nil {
				t.Fatal(err)
			}
			if d.Inspected.Peek() != 1 {
				t.Fatal("primary action failed")
			}
			if index < 3 {
				if index > 0 {
					tt.ClickAt(inlineRowTrigger(t, tt, index, "Change statistics").Bounds.Center())
					if d.Inspected.Peek() != 1 || !tt.HasText("Complete counts: 1,280 additions, 340 deletions") {
						t.Fatal("statistics activated primary or did not open")
					}
					tt.Key(0, ui.KeyEscape)
					if b := inlineRowTrigger(t, tt, index, "Change statistics"); !b.Focused || b.Expanded {
						t.Fatal("statistics did not return focus to the row")
					}
				}
				mustClick(t, tt, "Large")
				if d.Sample.Peek() != "large" {
					t.Fatal("data control failed")
				}
			} else if index == 3 {
				tt.ClickAt(inlineRowTrigger(t, tt, index, "Event time").Bounds.Center())
				if d.Inspected.Peek() != 1 || !tt.HasText("2032-06-18 11:59:10 +00:00 UTC") {
					t.Fatal("time activated primary or did not open")
				}
				tt.Key(0, ui.KeyEscape)
				if b := inlineRowTrigger(t, tt, index, "Event time"); !b.Focused || b.Expanded {
					t.Fatal("time did not return focus to the row")
				}
				mustClick(t, tt, "Advance 1 minute")
				if d.Offset.Peek() != time.Minute {
					t.Fatal("advance failed")
				}
				tt.Click("Run example clock")
				tt.Advance(2 * time.Second)
				tt.Click("Pause example clock")
				if d.Live.Peek() || d.Offset.Peek() < time.Minute+time.Second {
					t.Fatal("pause did not retain elapsed time")
				}
				tt.Click("Reset clock")
				if d.Live.Peek() || d.Offset.Peek() != 0 {
					t.Fatal("reset failed")
				}
			} else {
				if err := tt.Click(inlineCopy("en", "Time2")); err != nil {
					t.Fatal(err)
				}
				if d.TimeSample.Peek() != "hour" {
					t.Fatal("cannot select a boundary")
				}
			}
		})
	}
	s := New()
	t.Cleanup(s.Close)
	s.InlineReadouts.Forms[3].init(3)
	s.InlineReadouts.Modules[3].init(3)
	s.InlineReadouts.Previews[3].init(3)
	s.InlineReadouts.Forms[3].Offset.Set(time.Hour)
	if s.InlineReadouts.Modules[3].Offset.Peek() != 0 || s.InlineReadouts.Previews[3].Offset.Peek() != 0 {
		t.Fatal("clock owners shared")
	}
}

func TestInlineReadoutDataChoiceKeyboardAndIdentity(t *testing.T) {
	for index := range 3 {
		d := inlineReadoutDemo{}
		shown := ui.NewSignal(true)
		tt := newGalleryTester(t, func() {
			ui.Show(shown, func() { mountInlineReadout(index, &d, true) })
		}, 390, 800)
		tt.SetLocale("en")
		if d.Sample.Peek() != "mixed" {
			t.Fatal("initial data is not mixed")
		}
		if err := tt.Click("Zero"); err != nil {
			t.Fatal(err)
		}
		if d.Sample.Peek() != "zero" || d.Inspected.Peek() != 0 {
			t.Fatal("direct selection did not stay independent")
		}
		a, ok := tt.AccessByRole(ui.RoleRadio, "Zero")
		if !ok || !a.Checked {
			t.Fatalf("selection not exposed: %+v", a)
		}
		tt.Key(0, ui.KeyRight)
		if d.Sample.Peek() != "partial" {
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
		tt.Resize(280, 800)
		if d.Sample.Peek() != "partial" {
			t.Fatal("locale/resize replaced data ID")
		}
		shown.Set(false)
		tt.Frame()
		shown.Set(true)
		tt.Frame()
		if d.Sample.Peek() != "partial" {
			t.Fatal("remount replaced selection")
		}
		for i, id := range inlineStatsSampleIDs {
			tt.SetLocale("en")
			choice := inlineStatsChoices("en")[i]
			chooseInlineData(t, tt, choice.Label)
			if d.Sample.Peek() != id {
				t.Fatalf("cannot choose %s", id)
			}
		}
	}
}

func TestInlineReadoutTimeDataAndCopy(t *testing.T) {
	d := inlineReadoutDemo{}
	shown := ui.NewSignal(true)
	tt := newGalleryTester(t, func() {
		ui.Show(shown, func() { mountInlineReadout(3, &d, true) })
	}, 390, 750)
	tt.SetLocale("en")
	wants := []string{"now", "1m", "1h", "1d", "1w", "5/14", "2031/6/18", "in 2h", "—", "—"}
	for i, choice := range inlineTimeChoices("en", 3) {
		chooseInlineData(t, tt, choice.Label)
		a, ok := tt.AccessByRole(ui.RoleButton, "Event time")
		if !ok || a.Value != wants[i] || d.TimeSample.Peek() != choice.ID || d.Inspected.Peek() != 0 {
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
	tt.Resize(280, 750)
	shown.Set(false)
	tt.Frame()
	shown.Set(true)
	tt.Frame()
	if d.TimeSample.Peek() != "future" {
		t.Fatal("time selection replaced on locale/size/remount")
	}
}

func TestInlineReadoutClockVisibilityAndRemount(t *testing.T) {
	d := inlineReadoutDemo{}
	shown, builds := ui.NewSignal(true), 0
	scroll := ui.NewScrollState()
	tt := newGalleryTester(t, func() {
		builds++
		ui.ScrollView().TrackScroll(scroll).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Show(shown, func() { mountInlineReadout(3, &d, true) })
			ui.Box().Style(style.Height(1000))
		})
	}, 390, 500)
	tt.SetLocale("en")
	mustClick(t, tt, "Run example clock")
	tt.Advance(2 * time.Second)
	for _, mode := range []string{"inactive", "window", "offscreen", "unmounted", "unknown", "unknown-now"} {
		switch mode {
		case "inactive":
			tt.SetWindowActive(false)
		case "window":
			tt.SetWindowHidden(true)
		case "offscreen":
			scroll.ScrollTo(0, scroll.MaxY())
		case "unmounted":
			shown.Set(false)
		case "unknown", "unknown-now":
			d.TimeSample.Set(mode)
		}
		tt.Frame()
		tt.Advance(2 * time.Second)
		before := builds
		tt.Advance(4 * time.Second)
		if builds != before || galleryPending(tt) {
			t.Fatalf("%s clock kept refreshing", mode)
		}
		tt.SetWindowActive(true)
		shown.Set(true)
		scroll.ScrollTo(0, 0)
		d.TimeSample.Set("recent")
		tt.SetWindowHidden(false)
		tt.Frame()
		tt.Frame()
		tt.Advance(time.Second)
		if tt.Timers() == 0 {
			t.Fatalf("%s clock failed to resume", mode)
		}
		current, ok := tt.AccessByRole(ui.RoleButton, "Event time")
		tt.Advance(time.Minute)
		next, found := tt.AccessByRole(ui.RoleButton, "Event time")
		if !ok || !found || current.Value == next.Value {
			t.Fatalf("%s clock stopped updating after resume: %q → %q", mode, current.Value, next.Value)
		}
	}
}

func TestInlineReadoutClockRefreshesOnlyOnItsGalleryRoute(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/RelativeTime-01")
	builds := 0
	tt := newGalleryTester(t, func() {
		builds++
		s.View()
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
	for i, code := range inlineReadoutCodes {
		if detail := s.inlineReadoutSections(i); detail.BuildCode != nil || detail.resolveCode() != compiledExample(code) {
			t.Fatalf("%s expected static compiled example", code)
		}
	}

	s.RestoreBrowserLocation("#components/DiffStats-01")
	tt.Frame()
	tt.Advance(2 * time.Second)
	before := builds
	tt.Advance(67 * time.Second)
	if builds != before || galleryPending(tt) {
		t.Fatal("departed RelativeTime route kept scheduling frames")
	}
	s.RestoreBrowserLocation("#components/RelativeTime-01")
	tt.Frame()
	checkReading("2m")
}

func TestInlineReadoutRelativeTimeRoutes(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/RelativeTime-01")
	tt := newGalleryTester(t, s.View, 1280, 1100)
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
	mustClick(t, tt, inlineCopy("en", "AtThresholdItem"))
	tt.ClickAt(inlineRowTrigger(t, tt, 4, "Event time").Bounds.Center())
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if got := tt.Clipboard(); got != "2032-05-14 12:00:00 +00:00 UTC" {
		t.Fatalf("boundary route copied the wrong event: %q", got)
	}
	tt.Key(0, ui.KeyEscape)
	trigger := inlineRowTrigger(t, tt, 4, "Event time")
	if !trigger.Focused || trigger.Expanded || s.InlineReadouts.Forms[4].Inspected.Peek() != 1 || s.InlineReadouts.Forms[3].Inspected.Peek() != 0 {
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
		module := ui.NewSignal(true)
		tt := newGalleryTester(t, func() {
			ui.DynamicOn(module.Get, func(on bool) {
				s.Browser.ModuleStageOnly = on
				s.renderDocumentDetail(s.inlineReadoutSections(tc.index), 720)
			})
		}, 720, 600)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if tt.HasText(inlineCopy("zh-Hans", tc.helpKey)) {
			t.Fatalf("index %d leaked help text into module stage", tc.index)
		}
		module.Set(false)
		tt.Frame()
		if tt.HasText(inlineCopy("zh-Hans", tc.helpKey)) {
			t.Fatalf("index %d leaked outside-stage prose into minimal detail view", tc.index)
		}
		tt.Close()
		s.Close()
	}

	// Verify standalone and sidebar readouts share the same horizontal right edge.
	for _, index := range []int{1, 3} {
		d := inlineReadoutDemo{}
		tt := newGalleryTester(t, func() {
			renderInlineReadout(index, &d, false, true)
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
					tt := newGalleryTester(t, s.View, float32(width), 900)
					tt.SetLocale(language)
					tt.Frame()
					if tt.HasExactText(inlineCopy(language, "BarRule")) != (index == 1) {
						t.Fatalf("unexpected cell explanation on %s", e.Code)
					}
					if !tt.HasExactText(inlineTestRow(language, index)) {
						t.Fatalf("missing real gallery stage for %s", e.Code)
					}
					if os.Getenv("MILA_EVIDENCE") != "" {
						shot(t, tt, fmt.Sprintf("inline-%d-%s-dark-%t-%d", index, language, dark, width))
					}
					tt.Close()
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
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				c.SetTheme(theme.Theme(dark))
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20), style.Gap(18), style.Background(style.Palette.Background)).Children(func() {
					for index := range 4 {
						ui.Column().Key(index).Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
							ui.Text(inlineCopy(c.Locale(), fmt.Sprintf("Title%d", index))).Style(style.FontSize(18), style.FontWeight(600))
							renderInlineReadout(index, &models[index], false, true)
						})
					}
				})
			}, float32(width), 1250)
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
		tt := newGalleryTester(t, func() {
			c := ui.Current()
			c.SetTheme(theme.Theme(dark))
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20), style.Gap(14), style.Background(style.Palette.Background)).Children(func() {
				for i, o := range inlineStatsSamples {
					ui.Column().Key(i).Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(4)).Children(func() {
						diffviewer.DiffStats(o, diffviewer.DiffStatsOptions{})
						ui.Row().Style(style.Gap(8)).Children(func() {
							diffviewer.DiffStats(o, diffviewer.DiffStatsOptions{Variant: diffviewer.StatsBar})
							diffviewer.DiffStats(o, diffviewer.DiffStatsOptions{Variant: diffviewer.StatsCompact})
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
			d := inlineReadoutDemo{}
			d.init(index)
			d.Sample.Set("extreme")
			d.TimeSample.Set("future")
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				c.SetTheme(theme.Theme(dark))
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20), style.Background(style.Palette.Background)).Children(func() { renderInlineReadout(index, &d, false, true) })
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

func TestInlineReadoutDiffStatsReferenceScopeSeparated(t *testing.T) {
	for index, code := range []string{"DiffStats-01", "DiffStats-02", "DiffStats-03"} {
		for _, locale := range []string{"en", "zh-Hans"} {
			t.Run(code+"/"+locale, func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/" + code)
				tt := newGalleryTester(t, s.View, 1280, 900)
				tt.SetLocale(locale)
				tt.Frame()

				itemRect, okItem := tt.Find(inlineCopy(locale, "Item"))
				refHeading, okHeading := tt.AccessByRole(ui.RoleText, inlineCopy(locale, "ReferenceStats"))
				refFile, okFile := tt.Find("notes/preview.go")
				if !okItem || !okHeading || refHeading.Bounds.Empty() || !okFile {
					t.Fatalf("missing expected rows/heading (item=%v heading=%v bounds=%+v file=%v)", okItem, okHeading, refHeading.Bounds, okFile)
				}
				if itemRect.Y+itemRect.H > refHeading.Bounds.Y || refHeading.Bounds.Y+refHeading.Bounds.H > refFile.Y {
					t.Fatalf("reference heading %+v not ordered between primary %+v and reference file %+v", refHeading.Bounds, itemRect, refFile)
				}

				chooseInlineData(t, tt, inlineCopy(locale, "Sample6"))
				if got := s.InlineReadouts.Forms[index].Sample.Peek(); got != "unknown" {
					t.Fatalf("sample did not switch to unknown: %q", got)
				}
				nodes := tt.AccessAll()
				for file, value := range map[string]string{
					"notes/preview.go": "+2480 −1120",
					"README.md":        "+0 −0",
					"assets/cover.png": inlineCopy(locale, "Sample7"),
				} {
					row, ok := tt.Find(file)
					if !ok {
						t.Fatalf("missing reference row %q", file)
					}
					var got string
					for _, el := range nodes {
						if el.Name == inlineCopy(locale, "ReferenceStats") && el.Bounds.Center().Y >= row.Y && el.Bounds.Center().Y < row.Y+row.H {
							got = el.Value
							break
						}
					}
					if got != value {
						t.Fatalf("reference row %s = %q, want %q", file, got, value)
					}
				}
			})
		}
	}
	for _, code := range []string{"RelativeTime-01", "RelativeTime-02"} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/" + code)
		tt := newGalleryTester(t, s.View, 1280, 900)
		tt.SetLocale("en")
		tt.Frame()
		if tt.HasText(inlineCopy("en", "ReferenceStats")) {
			t.Fatalf("%s unexpectedly rendered diff statistics reference heading", code)
		}
		tt.Close()
		s.Close()
	}
}
