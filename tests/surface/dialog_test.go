package surface_test

import (
	"fmt"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDialogInputDismissalAndFocus(t *testing.T) {
	open := false
	value := ""
	var scroll ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Button(c, "Open").OnClick(func() { open = true })
		c.Key("dialog")
		surface.Dialog(c, &open, surface.DialogOptions{Title: "Title", Description: "Description"}, func() {
			input.Input(c, &value, input.Options{Label: "Value"}).AutoFocus()
		}, func() { ui.Button(c, "Cancel").OnClick(func() { open = false }) }, &scroll)
	}, 390, 420)
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("Value") {
		t.Fatal("input did not take initial focus")
	}
	tt.Type("中文 content")
	for range 9 {
		tt.Key(0, ui.KeyTab)
		if tt.Focused("Open") {
			t.Fatal("focus escaped modal")
		}
	}
	tt.Key(0, ui.KeyEscape)
	if open || !tt.Focused("Open") || value != "中文 content" {
		t.Fatalf("dismissal: open=%t focus=%t value=%q", open, tt.Focused("Open"), value)
	}
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("Value") || value != "中文 content" {
		t.Fatal("reopening discarded original input")
	}
	tt.ClickAt(2, 2)
	if open {
		t.Fatal("ordinary backdrop did not dismiss")
	}
}

func TestDialogContentSizingAndScrollBounds(t *testing.T) {
	for _, size := range [][2]int{{320, 360}, {390, 620}, {1280, 900}} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			open, long := true, false
			var scroll ui.ScrollState
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				surface.Dialog(c, &open, surface.DialogOptions{Title: "Content", Width: 640}, func() {
					count := 1
					if long {
						count = 30
					}
					for i := range count {
						c.Key(i)
						ui.Button(c, fmt.Sprintf("Row %02d", i)).FillWidth()
					}
				}, func() { button.StyleButton(c, ui.Button(c, "Done"), button.Style{Variant: button.Primary}) }, &scroll)
			}, size[0], size[1])
			short, _ := tt.AccessByRole(ui.RoleDialog, "Content")
			if short.Bounds.H >= float32(size[1])-24 {
				t.Fatalf("short dialog filled viewport: %+v", short.Bounds)
			}
			long = true
			tt.Frame()
			panel, _ := tt.AccessByRole(ui.RoleDialog, "Content")
			done, _ := tt.Find("Done")
			if panel.Bounds.X < 11 || panel.Bounds.Y < 11 || panel.Bounds.X+panel.Bounds.W > float32(size[0])-11 || panel.Bounds.Y+panel.Bounds.H > float32(size[1])-11 || done.Y+done.H > float32(size[1])-11 {
				t.Fatalf("unbounded dialog/footer: panel=%+v done=%+v", panel.Bounds, done)
			}
			for range 31 {
				tt.Key(0, ui.KeyTab)
			}
			row, _ := tt.Find("Row 29")
			if row.Y < panel.Bounds.Y || row.Y+row.H > done.Y {
				t.Fatalf("last row not scroll reachable: %+v", row)
			}
		})
	}
}

func TestAlertDialogRequiresExplicitAction(t *testing.T) {
	open, confirmed := false, false
	dismissals, backgroundClicks := 0, 0
	var scroll ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Button(c, "Open").OnClick(func() { open = true })
		ui.Button(c, "Background").Absolute().Left(0).Top(100).Size(100, 40).
			OnClick(func() { backgroundClicks++ })
		c.Key("alert")
		panel := surface.AlertDialog(c, &open, surface.DialogOptions{Title: "Confirm"}, func() { ui.Text(c, "Review the impact") }, func() {
			ui.Button(c, "Cancel").AutoFocus().OnClick(func() { open = false })
			ui.Button(c, "Confirm action").OnClick(func() { confirmed = true; open = false })
		}, &scroll)
		if panel.Dismissed() {
			dismissals++
		}
	}, 390, 420)
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "Confirm"); !ok {
		t.Fatal("missing alert role")
	}
	if !tt.Focused("Cancel") {
		t.Fatal("cancel not initially focused")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Cancel") {
		t.Fatal("Tab did not wrap to cancel")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	tt.ClickAt(30, 120)
	if !open || confirmed || dismissals != 0 || backgroundClicks != 0 || !tt.Focused("Confirm action") {
		t.Fatalf("backdrop: open=%t confirmed=%t dismissals=%d background clicks=%d confirm focused=%t",
			open, confirmed, dismissals, backgroundClicks, tt.Focused("Confirm action"))
	}
	tt.Key(0, ui.KeyEscape)
	if open || confirmed || dismissals != 1 || !tt.Focused("Open") {
		t.Fatalf("escape: open=%t confirmed=%t dismissals=%d focus=%t", open, confirmed, dismissals, tt.Focused("Open"))
	}
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Confirm action"); err != nil {
		t.Fatal(err)
	}
	if open || !confirmed || dismissals != 1 {
		t.Fatal("explicit confirmation failed")
	}
}

func TestDialogShortViewportKeepsActionsReachable(t *testing.T) {
	open, submitted, tallFooter := true, false, false
	tt := ui.NewTester(func(c *ui.Context) {
		surface.Dialog(c, &open, surface.DialogOptions{
			Title: "Review changes",
			Description: "Review the changes to these settings. They update the way new projects are created and who has access to them. " +
				"Check the details before continuing, or cancel to keep your current settings.",
		}, func() {
			ui.Text(c, "Project settings")
		}, func() {
			button.StyleButton(c, ui.Button(c, "Keep current settings"), button.Style{})
			if tallFooter {
				for i := range 4 {
					c.Key(i)
					ui.Button(c, fmt.Sprintf("Additional action %d", i)).FillWidth()
				}
			}
			button.StyleButton(c, ui.Button(c, "Apply project changes"), button.Style{Variant: button.Primary}).
				OnClick(func() { submitted = true })
		}, nil)
	}, 260, 220)
	panel, ok := tt.AccessByRole(ui.RoleDialog, "Review changes")
	if !ok {
		t.Fatal("missing dialog")
	}
	apply, ok := tt.Find("Apply project changes")
	if !ok || apply.H == 0 || apply.Y+apply.H > panel.Bounds.Y+panel.Bounds.H {
		t.Fatalf("apply action outside panel: action=%+v panel=%+v", apply, panel.Bounds)
	}
	if err := tt.Click("Apply project changes"); err != nil {
		t.Fatal(err)
	}
	if !submitted {
		t.Fatal("apply action was not reachable")
	}
	tallFooter = true
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	for range 7 {
		if tt.Focused("Apply project changes") {
			break
		}
		tt.Key(0, ui.KeyTab)
	}
	apply, ok = tt.Find("Apply project changes")
	if !tt.Focused("Apply project changes") || !ok || apply.H == 0 || apply.Y+apply.H > panel.Bounds.Y+panel.Bounds.H {
		t.Fatalf("Tab did not reveal the last wrapped action: action=%+v panel=%+v", apply, panel.Bounds)
	}
}

func TestAlertDialogWithoutEnabledActionsBlocksBackgroundTyping(t *testing.T) {
	open := false
	value := ""
	tt := ui.NewTester(func(c *ui.Context) {
		ui.TextInput(c, &value).Label("Background input").AutoFocus()
		c.Key("alert")
		surface.AlertDialog(c, &open, surface.DialogOptions{Title: "Waiting"}, nil, func() {
			ui.Button(c, "Pending").Disabled(true)
		}, nil)
	}, 390, 420)
	open = true
	tt.Frame()
	tt.Type("should stay out")
	if value != "" || tt.Focused("Background input") {
		t.Fatalf("alert leaked input to the background: value=%q focused=%t", value, tt.Focused("Background input"))
	}
	tt.Key(0, ui.KeyEscape)
	if open || !tt.Focused("Background input") {
		t.Fatal("alert did not restore the original field")
	}
}

func TestDialogHighContrastGlassOpacityAndPaintOnlyScrollDivider(t *testing.T) {
	// The adopted High Contrast border survives a customized native focus ring.
	hc := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: true})
	hc.Theme.FocusRingWidth = 1
	open := true
	ttHC := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(hc.Theme)
		ui.Box(c).Fill().Background(hc.Theme.Background)
		surface.Dialog(c, &open, surface.DialogOptions{Title: "HC Dialog", Appearance: hc}, func() {
			ui.Text(c, "Body")
		}, nil, nil)
	}, 520, 360)
	dlg, ok := ttHC.AccessByRole(ui.RoleDialog, "HC Dialog")
	if !ok {
		t.Fatal("missing high-contrast dialog")
	}
	wantEdge := color.RGBA{R: hc.Theme.Border.R, G: hc.Theme.Border.G, B: hc.Theme.Border.B, A: hc.Theme.Border.A}
	edgeX := int(dlg.Bounds.X + dlg.Bounds.W/2)
	imgHC := ttHC.Image()
	matchedEdge := false
	for dy := 0; dy <= 1; dy++ {
		if imgHC.RGBAAt(edgeX, int(dlg.Bounds.Y)+dy) == wantEdge {
			matchedEdge = true
			break
		}
	}
	if !matchedEdge {
		t.Fatalf("light high-contrast dialog top border near y=%v = (%v, %v), want full border %v",
			dlg.Bounds.Y, imgHC.RGBAAt(edgeX, int(dlg.Bounds.Y)), imgHC.RGBAAt(edgeX, int(dlg.Bounds.Y)+1), wantEdge)
	}

	// Translucent OverlayOpacity values must produce visibly distinct surfaces.
	sampleSurface := func(opacity float32) color.RGBA {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, OverlayOpacity: opacity})
		shown := true
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(app.Theme)
			ui.Box(c).Fill().Background(ui.RGB(20, 80, 180))
			surface.Dialog(c, &shown, surface.DialogOptions{Title: "Glass", Appearance: app}, func() {
				ui.Box(c).Size(120, 80)
			}, nil, nil)
		}, 520, 360)
		panel, ok := tt.AccessByRole(ui.RoleDialog, "Glass")
		if !ok {
			t.Fatal("missing translucent dialog")
		}
		return tt.Image().RGBAAt(int(panel.Bounds.X+panel.Bounds.W/2), int(panel.Bounds.Y+panel.Bounds.H-20))
	}
	if low, high := sampleSurface(0.5), sampleSurface(0.9); low == high {
		t.Fatalf("translucent dialog ignored OverlayOpacity: 0.5=%v 0.9=%v", low, high)
	}

	// Scrolling with nil scroll state keeps body geometry unchanged (paint-only divider).
	scrollOpen := true
	ttScroll := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		surface.Dialog(c, &scrollOpen, surface.DialogOptions{Title: "Scroll Nil", Width: 360}, func() {
			for i := range 20 {
				c.Key(i)
				ui.Text(c, fmt.Sprintf("Line %02d", i))
			}
		}, func() {
			button.StyleButton(c, ui.Button(c, "Close"), button.Style{Variant: button.Primary})
		}, nil)
	}, 420, 260)
	dlgScroll, ok := ttScroll.AccessByRole(ui.RoleDialog, "Scroll Nil")
	if !ok {
		t.Fatal("missing scrollable dialog")
	}
	lineBefore, ok := ttScroll.Find("Line 00")
	if !ok {
		t.Fatal("missing Line 00 before scroll")
	}
	closeBefore, ok := ttScroll.Find("Close")
	if !ok {
		t.Fatal("missing Close button before scroll")
	}
	ttScroll.Wheel(dlgScroll.Bounds.X+dlgScroll.Bounds.W/2, dlgScroll.Bounds.Y+dlgScroll.Bounds.H/2, 0, 80)
	ttScroll.Advance(500 * time.Millisecond)
	lineAfter, ok := ttScroll.Find("Line 00")
	if !ok {
		t.Fatal("missing Line 00 after scroll")
	}
	closeAfter, ok := ttScroll.Find("Close")
	if !ok {
		t.Fatal("missing Close button after scroll")
	}
	if lineAfter.Y >= lineBefore.Y {
		t.Fatalf("nil-scroll dialog did not scroll: before=%v after=%v", lineBefore.Y, lineAfter.Y)
	}
	if closeAfter.Y != closeBefore.Y {
		t.Fatalf("scroll divider shifted footer layout: before=%v after=%v", closeBefore.Y, closeAfter.Y)
	}
}
