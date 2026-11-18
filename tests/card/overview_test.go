package card_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSummaryStripIndependentInspectionAndRetainedDetails(t *testing.T) {
	open := false
	draft := "original"
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(360).Padding(12).Children(func() {
			card.ExpandableCard(c, &open, card.ExpandableCardOptions{
				Title: "Resources", OverviewStyle: card.OverviewStrip,
				Overview: func() {
					meter.UsageMeter(c, meter.UsageMeterOptions{
						Unit: "GB", Used: 6, Limit: 10, Compact: true,
						Segments: []meter.UsageSegment{{ID: "docs", Label: "Documents", Value: 4}, {ID: "cache", Label: "Cache", Value: 2}},
					})
				},
			}, func() { ui.TextInput(c, &draft).Label("Notes") })
		})
	}, 400, 450)
	if err := tt.Click("Documents, 4.0 GB"); err != nil {
		t.Fatal(err)
	}
	tt.Move(390, 440)
	tt.Advance(time.Second)
	if open || tt.HasText("Notes") || !tt.HasText("Documents · 占额度 40.0%") {
		t.Fatal("strip inspection folded the card or failed to pin its reading")
	}
	if err := tt.Click("Resources"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !open || !tt.HasText("Notes") || !tt.HasText("Documents · 占额度 40.0%") {
		t.Fatal("opening details discarded the summary inspection")
	}
	if err := tt.Click("Notes"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("edited")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if open || !tt.Focused("Resources") || tt.HasText("Notes") {
		t.Fatal("detail Escape did not fold and restore header focus")
	}
	if err := tt.Click("Cache, 2.0 GB"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	if open || !tt.Focused("Cache, 2.0 GB") {
		t.Fatal("summary Escape crossed its own scope")
	}
	if err := tt.Click("Resources"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if err := tt.Click("Notes"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if draft != "original" {
		t.Fatal("folding replaced the retained editor's undo history")
	}
}

func TestSummaryStripHoverBoundariesAndReducedMotion(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, width := range []int{240, 420} {
			t.Run(fmt.Sprintf("dark=%t/width=%d", dark, width), func(t *testing.T) {
				open, selected := false, false
				var strip ui.Rect
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(dark))
					ui.Column(c).FillWidth().Padding(16).Children(func() {
						card.ExpandableCard(c, &open, card.ExpandableCardOptions{
							Title: "Panel", Description: "Current resources", OverviewStyle: card.OverviewStrip,
							Overview: func() {
								e := ui.ToggleBase(c, &selected).FillWidth().Height(24).Label("Inspect").Children(func() { ui.Text(c, "Inspect") })
								if e.Hovered() {
									e.Background(c.Theme().SurfaceHover)
								}
								strip = e.Bounds()
							},
						}, func() { ui.Text(c, "Details") })
					})
				}, width, 260)
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
				tt.Advance(time.Second)
				tt.Frame()
				header, ok := tt.Find("Panel")
				if !ok || strip.X < 16 || strip.X+strip.W > float32(width)-16 || strip.Y < header.Y+header.H {
					t.Fatalf("strip overlaps header or escapes host: header=%+v strip=%+v", header, strip)
				}
				pixel := func(x, y float32) [4]uint32 {
					r, g, b, a := tt.Image().At(int(x), int(y)).RGBA()
					return [4]uint32{r, g, b, a}
				}
				hx, hy, sx, sy := header.X+4, header.Y+header.H/2, strip.X+4, strip.Y+strip.H-2
				headerIdle, stripIdle := pixel(hx, hy), pixel(sx, sy)
				tt.Move(header.X+header.W/2, hy)
				tt.Advance(time.Second)
				if pixel(hx, hy) == headerIdle || pixel(sx, sy) != stripIdle {
					t.Fatal("header hover failed or painted the independent strip")
				}
				tt.Move(strip.X+strip.W/2, sy)
				tt.Advance(time.Second)
				if pixel(hx, hy) != headerIdle || pixel(sx, sy) == stripIdle {
					t.Fatal("strip hover painted the header or lost its own feedback")
				}
				if err := tt.Click("Inspect"); err != nil {
					t.Fatal(err)
				}
				if open || !selected {
					t.Fatal("strip click also toggled disclosure")
				}
				tt.Key(0, ui.KeySpace)
				if open || selected {
					t.Fatal("strip lost independent native keyboard input")
				}
				if err := tt.Click("Panel"); err != nil {
					t.Fatal(err)
				}
				tt.Advance(time.Second)
				if !open || !tt.HasText("Details") || tt.FramePending() {
					t.Fatal("reduced-motion disclosure failed to settle")
				}
			})
		}
	}
}

func TestExpandableCardCallerOwnedDisclosureAcrossSessionAndLocation(t *testing.T) {
	type preferences struct{ open bool }
	bySession := map[string]*preferences{"first": {open: true}, "second": {open: true}}
	session, location := "first", "sidebar"
	visible := true
	tt := ui.NewTester(func(c *ui.Context) {
		if !visible {
			ui.Text(c, "Another destination")
			return
		}
		c.Key(session + "/" + location)
		card.ExpandableCard(c, &bySession[session].open, card.ExpandableCardOptions{Title: "Details"}, func() { ui.Text(c, session) })
	}, 400, 300)
	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	session = "second"
	tt.Frame()
	if !bySession[session].open || !tt.HasText("second") {
		t.Fatal("one session's preference leaked into another")
	}
	visible = false
	tt.Frame()
	session, location, visible = "first", "inspector", true
	tt.Frame()
	tt.Advance(time.Second)
	if bySession[session].open || tt.HasText("first") {
		t.Fatal("remounting the same session at another location reset its disclosure")
	}
}

func TestSummaryStripCallerFoldRestoresFocus(t *testing.T) {
	open, selected, mounted := true, false, true
	draft := "original"
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Button(c, "Outside")
		if !mounted {
			return
		}
		c.Key("resources")
		card.ExpandableCard(c, &open, card.ExpandableCardOptions{
			Title: "Resources", OverviewStyle: card.OverviewStrip,
			Overview: func() { ui.Checkbox(c, &selected, "Inspect") },
		}, func() { ui.TextInput(c, &draft).Label("Notes") })
	}, 400, 450)

	if err := tt.Click("Notes"); err != nil {
		t.Fatal(err)
	}
	open = false
	tt.Frame()
	_, detailsAccessible := tt.Access("Notes")
	if !tt.Focused("Resources") || detailsAccessible {
		t.Fatalf("caller fold: header focused=%t, details accessible=%t", tt.Focused("Resources"), detailsAccessible)
	}
	tt.Advance(time.Second)
	tt.Key(0, ui.KeySpace)
	tt.Advance(time.Second)
	if !open || !tt.HasText("Notes") {
		t.Fatal("focused disclosure could not reopen the details")
	}
	if err := tt.Click("Inspect"); err != nil {
		t.Fatal(err)
	}
	open = false
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.Focused("Inspect") {
		t.Fatal("folding stole focus from the always-visible summary")
	}

	mounted = false
	tt.Frame()
	if err := tt.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	mounted = true
	tt.Frame()
	if !tt.Focused("Outside") || tt.HasText("Notes") {
		t.Fatal("a remounted folded card stole focus or showed details")
	}
}

func TestSummaryStripWithoutDetailsDoesNotConsumeEscape(t *testing.T) {
	open, selected, showDetails, escapes := true, false, false, 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.OnWindowShortcut(0, ui.KeyEscape, func() { escapes++ })
		var details func()
		if showDetails {
			details = func() { ui.Text(c, "Details") }
		}
		card.ExpandableCard(c, &open, card.ExpandableCardOptions{
			Title: "Resources", OverviewStyle: card.OverviewStrip,
			Overview: func() { ui.Checkbox(c, &selected, "Inspect") },
		}, details)
	}, 400, 450)

	if err := tt.Click("Inspect"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	if !open || escapes != 1 || !tt.Focused("Inspect") {
		t.Fatalf("static summary took Escape: open=%t escapes=%d focused=%t", open, escapes, tt.Focused("Inspect"))
	}
	showDetails = true
	tt.Frame()
	if !tt.Focused("Inspect") || !tt.HasText("Details") {
		t.Fatal("mounting the disclosure moved focus or lost the caller's open value")
	}
}

func TestSummaryStripDisclosureKeepsVisibleKeyboardFocus(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		palette := theme.Theme(false)
		palette.Focus = ui.Hex("#ff00ff")
		c.SetTheme(palette)
		card.ExpandableCard(c, &open, card.ExpandableCardOptions{
			Title: "Resources", OverviewStyle: card.OverviewStrip,
			Overview: func() { ui.Text(c, "Usage") },
		}, func() { ui.Text(c, "Details") })
	}, 320, 240)

	tt.Key(0, ui.KeyTab)
	disclosure, ok := tt.AccessByRole(ui.RoleDisclosure, "Resources")
	if !ok || !disclosure.Focused {
		t.Fatal("Tab did not focus the disclosure")
	}
	ring := tt.Image()
	x := int(disclosure.Bounds.X + disclosure.Bounds.W/2)
	top := int(disclosure.Bounds.Y)
	for y := top; y < top+8; y++ {
		r, g, b, _ := ring.At(x, y).RGBA()
		if r == 0xffff && g == 0 && b == 0xffff {
			return
		}
	}
	t.Fatal("card clip removed the upper edge of the native focus ring")
}
