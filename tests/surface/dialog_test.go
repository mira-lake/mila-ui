package surface_test

import (
	"fmt"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDialogInputDismissalAndFocus(t *testing.T) {
	open := ui.NewSignal(false)
	value := ui.NewSignal("")
	scroll := ui.NewScrollState()
	tt := testkit.New(t, func() {
		ui.Button("Open").OnClick(func() { open.Set(true) })
		surface.Dialog(open, surface.DialogOptions{Title: prop.Str("Title"), Description: prop.Str("Description")}, func() {
			ui.TextInput(value).Label("Value").AutoFocus()
		}, func() {
			ui.Button("Cancel").OnClick(func() { open.Set(false) })
		}, scroll)
	}, testkit.WithSize(390, 420), testkit.WithMode(theme.AppearanceLight))

	tt.MustClick("Open")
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
	if open.Peek() || !tt.Focused("Open") || value.Peek() != "中文 content" {
		t.Fatalf("dismissal: open=%t focus=%t value=%q", open.Peek(), tt.Focused("Open"), value.Peek())
	}
	tt.MustClick("Open")
	if !tt.Focused("Value") || value.Peek() != "中文 content" {
		t.Fatal("reopening discarded original input")
	}
	dlg := tt.MustAccessByRole(ui.RoleDialog, "Title")
	tt.ClickOutside(dlg.Bounds)
	if open.Peek() {
		t.Fatal("ordinary backdrop did not dismiss")
	}
}

func TestDialogContentSizingAndScrollBounds(t *testing.T) {
	for _, size := range [][2]float32{{320, 360}, {390, 620}, {1280, 900}} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			open := ui.NewSignal(true)
			long := ui.NewSignal(false)
			scroll := ui.NewScrollState()
			tt := testkit.New(t, func() {
				surface.Dialog(open, surface.DialogOptions{Title: prop.Str("Content"), Width: 640}, func() {
					ui.Dynamic(func() {
						count := 1
						if long.Get() {
							count = 30
						}
						for i := range count {
							ui.Button(fmt.Sprintf("Row %02d", i)).Style(s.Width(s.Fill))
						}
					})
				}, func() {
					button.StyleButton(ui.Button("Done"), button.Style{Variant: button.Primary})
				}, scroll)
			}, testkit.WithSize(size[0], size[1]), testkit.WithMode(theme.AppearanceDark))

			short := tt.MustAccessByRole(ui.RoleDialog, "Content")
			if short.Bounds.H >= size[1]-24 {
				t.Fatalf("short dialog filled viewport: %+v", short.Bounds)
			}
			long.Set(true)
			tt.Frame()
			panel := tt.MustAccessByRole(ui.RoleDialog, "Content")
			done := tt.MustFind("Done")
			if panel.Bounds.X < 11 || panel.Bounds.Y < 11 || panel.Bounds.X+panel.Bounds.W > size[0]-11 || panel.Bounds.Y+panel.Bounds.H > size[1]-11 || done.Y+done.H > size[1]-11 {
				t.Fatalf("unbounded dialog/footer: panel=%+v done=%+v", panel.Bounds, done)
			}
			for range 31 {
				tt.Key(0, ui.KeyTab)
			}
			row := tt.MustFind("Row 29")
			if row.Y < panel.Bounds.Y || row.Y+row.H > done.Y {
				t.Fatalf("last row not scroll reachable: %+v", row)
			}
		})
	}
}

func TestAlertDialogRequiresExplicitAction(t *testing.T) {
	open := ui.NewSignal(false)
	confirmed := false
	dismissals, backgroundClicks := 0, 0
	scroll := ui.NewScrollState()
	tt := testkit.New(t, func() {
		ui.Button("Open").OnClick(func() { open.Set(true) })
		ui.Button("Background").
			Style(s.Position(s.Absolute), s.Left(0), s.Top(100), s.Size(100, 40)).
			OnClick(func() { backgroundClicks++ })
		surface.AlertDialog(open, surface.DialogOptions{
			Title:     prop.Str("Confirm"),
			OnDismiss: func() { dismissals++ },
		}, func() {
			ui.Text("Review the impact")
		}, func() {
			ui.Button("Cancel").AutoFocus().OnClick(func() { open.Set(false) })
			ui.Button("Confirm action").OnClick(func() { confirmed = true; open.Set(false) })
		}, scroll)
	}, testkit.WithSize(390, 420))

	bgRect := tt.MustFind("Background")
	tt.MustClick("Open")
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
	tt.ClickRect(bgRect)
	if !open.Peek() || confirmed || dismissals != 0 || backgroundClicks != 0 || !tt.Focused("Confirm action") {
		t.Fatalf("backdrop: open=%t confirmed=%t dismissals=%d background clicks=%d confirm focused=%t",
			open.Peek(), confirmed, dismissals, backgroundClicks, tt.Focused("Confirm action"))
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || confirmed || dismissals != 1 || !tt.Focused("Open") {
		t.Fatalf("escape: open=%t confirmed=%t dismissals=%d focus=%t", open.Peek(), confirmed, dismissals, tt.Focused("Open"))
	}
	tt.MustClick("Open")
	tt.MustClick("Confirm action")
	if open.Peek() || !confirmed || dismissals != 1 {
		t.Fatal("explicit confirmation failed")
	}
}

func TestDialogShortViewportKeepsActionsReachable(t *testing.T) {
	open := ui.NewSignal(true)
	tallFooter := ui.NewSignal(false)
	submitted := false
	tt := testkit.New(t, func() {
		surface.Dialog(open, surface.DialogOptions{
			Title: prop.Str("Review changes"),
			Description: prop.Str("Review the changes to these settings. They update the way new projects are created and who has access to them. " +
				"Check the details before continuing, or cancel to keep your current settings."),
		}, func() {
			ui.Text("Project settings")
		}, func() {
			button.StyleButton(ui.Button("Keep current settings"), button.Style{})
			ui.Show(tallFooter, func() {
				for i := range 4 {
					ui.Button(fmt.Sprintf("Additional action %d", i)).Style(s.Width(s.Fill))
				}
			})
			button.StyleButton(ui.Button("Apply project changes"), button.Style{Variant: button.Primary}).
				OnClick(func() { submitted = true })
		}, nil)
	}, testkit.WithSize(260, 220))

	panel := tt.MustAccessByRole(ui.RoleDialog, "Review changes")
	apply := tt.MustAccessByRole(ui.RoleButton, "Apply project changes").Bounds
	if apply.H == 0 || apply.Y+apply.H > panel.Bounds.Y+panel.Bounds.H {
		t.Fatalf("apply action outside panel: action=%+v panel=%+v", apply, panel.Bounds)
	}
	tt.MustClick("Apply project changes")
	if !submitted {
		t.Fatal("apply action was not reachable")
	}
	tallFooter.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	for range 7 {
		if tt.Focused("Apply project changes") {
			break
		}
		tt.Key(0, ui.KeyTab)
	}
	apply = tt.MustAccessByRole(ui.RoleButton, "Apply project changes").Bounds
	if !tt.Focused("Apply project changes") || apply.H == 0 || apply.Y+apply.H > panel.Bounds.Y+panel.Bounds.H {
		t.Fatalf("Tab did not reveal the last wrapped action: action=%+v panel=%+v", apply, panel.Bounds)
	}
}

func TestAlertDialogWithoutEnabledActionsBlocksBackgroundTyping(t *testing.T) {
	open := ui.NewSignal(false)
	value := ui.NewSignal("")
	tt := testkit.New(t, func() {
		ui.TextInput(value).Label("Background input").AutoFocus()
		surface.AlertDialog(open, surface.DialogOptions{Title: prop.Str("Waiting")}, nil, func() {
			ui.Button("Pending").Disabled(true)
		}, nil)
	}, testkit.WithSize(390, 420))

	open.Set(true)
	tt.Frame()
	tt.Type("should stay out")
	if value.Peek() != "" || tt.Focused("Background input") {
		t.Fatalf("alert leaked input to the background: value=%q focused=%t", value.Peek(), tt.Focused("Background input"))
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || !tt.Focused("Background input") {
		t.Fatal("alert did not restore the original field")
	}
}

func TestDialogHighContrastGlassOpacityAndPaintOnlyScrollDivider(t *testing.T) {
	// The adopted High Contrast border survives a customized native focus ring.
	hc := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: true})
	hc.Theme.FocusRingWidth = 1
	open := ui.NewSignal(true)
	ttHC := testkit.New(t, func() {
		theme.AdoptAppearance(ui.NewSignal(hc))
		ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(hc.Theme.Background))
		surface.Dialog(open, surface.DialogOptions{Title: prop.Str("HC Dialog")}, func() {
			ui.Text("Body")
		}, nil, nil)
	}, testkit.WithSize(520, 360), testkit.WithoutTheme())

	dlg := ttHC.MustAccessByRole(ui.RoleDialog, "HC Dialog")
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

	// Translucent PanelMaterial values must produce visibly distinct surfaces.
	sampleSurface := func(material theme.PanelMaterial) color.RGBA {
		shown := ui.NewSignal(true)
		tt := testkit.New(t, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(20, 80, 180)))
			surface.Dialog(shown, surface.DialogOptions{Title: prop.Str("Glass")}, func() {
				ui.Box().Style(s.Size(120, 80))
			}, nil, nil)
		}, testkit.WithSize(520, 360), testkit.WithAppearanceOptions(theme.AppearanceOptions{
			Mode:          theme.AppearanceLight,
			PanelMaterial: material,
		}))
		panel := tt.MustAccessByRole(ui.RoleDialog, "Glass")
		return tt.Image().RGBAAt(int(panel.Bounds.X+panel.Bounds.W/2), int(panel.Bounds.Y+panel.Bounds.H-20))
	}
	if low, high := sampleSurface(theme.PanelTranslucent), sampleSurface(theme.PanelSolid); low == high {
		t.Fatalf("translucent dialog ignored PanelMaterial: PanelTranslucent=%v PanelSolid=%v", low, high)
	}

	// Scrolling with nil scroll state keeps body geometry unchanged (paint-only divider).
	scrollOpen := ui.NewSignal(true)
	ttScroll := testkit.New(t, func() {
		surface.Dialog(scrollOpen, surface.DialogOptions{Title: prop.Str("Scroll Nil"), Width: 360}, func() {
			for i := range 20 {
				ui.Text(fmt.Sprintf("Line %02d", i))
			}
		}, func() {
			button.StyleButton(ui.Button("Close"), button.Style{Variant: button.Primary})
		}, nil)
	}, testkit.WithSize(420, 260), testkit.WithMode(theme.AppearanceDark))

	dlgScroll := ttScroll.MustAccessByRole(ui.RoleDialog, "Scroll Nil")
	lineBefore := ttScroll.MustFind("Line 00")
	closeBefore := ttScroll.MustFind("Close")
	ttScroll.Wheel(ui.Point{X: dlgScroll.Bounds.X + dlgScroll.Bounds.W/2, Y: dlgScroll.Bounds.Y + dlgScroll.Bounds.H/2}, 0, 80, true, 0)
	ttScroll.Advance(500 * time.Millisecond)
	lineAfter := ttScroll.MustFind("Line 00")
	closeAfter := ttScroll.MustFind("Close")
	if lineAfter.Y >= lineBefore.Y {
		t.Fatalf("nil-scroll dialog did not scroll: before=%v after=%v", lineBefore.Y, lineAfter.Y)
	}
	if closeAfter.Y != closeBefore.Y {
		t.Fatalf("scroll divider shifted footer layout: before=%v after=%v", closeBefore.Y, closeAfter.Y)
	}
}

func TestDialogHonorsClonedTokensOverlayOverride(t *testing.T) {
	renderCloned := func(t *testing.T, custom *theme.Tokens) (surfacePx, topBorderPx color.RGBA) {
		t.Helper()
		open := ui.NewSignal(true)
		tt := testkit.New(t, func() {
			theme.AdoptTokens(ui.NewSignal(custom))
			ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(custom.Surface.Canvas))
			surface.Dialog(open, surface.DialogOptions{Title: prop.Str("Custom Overlay")}, func() {
				ui.Box().Style(s.Width(160), s.Height(80))
			}, nil, nil)
		}, testkit.WithSize(520, 360), testkit.WithoutTheme())
		dlg := tt.MustAccessByRole(ui.RoleDialog, "Custom Overlay")
		img := tt.Image()
		midX := int(dlg.Bounds.X + dlg.Bounds.W/2)
		return img.RGBAAt(midX, int(dlg.Bounds.Y+dlg.Bounds.H-20)), img.RGBAAt(midX, int(dlg.Bounds.Y))
	}

	t.Run("light-overlay-only-preserves-floating-border", func(t *testing.T) {
		custom := *theme.Resolve(theme.AppearanceLight, false)
		custom.Surface.Overlay = s.RGB(232, 206, 176)
		gotSurface, gotEdge := renderCloned(t, &custom)
		wantSurface := testkit.ColorFromStyle(custom.Surface.Overlay)
		if !testkit.RGBANear(gotSurface, wantSurface, 2) {
			t.Fatalf("dialog surface pixel = %v, want overridden Surface.Overlay %v", gotSurface, wantSurface)
		}
		wantEdge := testkit.ColorFromStyle(theme.Composite(custom.Border.Floating, custom.Surface.Overlay))
		if !testkit.RGBANear(gotEdge, wantEdge, 2) {
			t.Fatalf("dialog top border = %v, want Border.Floating over overlay %v", gotEdge, wantEdge)
		}
	})

	t.Run("light-border-floating-override", func(t *testing.T) {
		custom := *theme.Resolve(theme.AppearanceLight, false)
		custom.Surface.Overlay = s.RGB(232, 206, 176)
		custom.Border.Floating = s.RGB(24, 132, 214)
		_, gotEdge := renderCloned(t, &custom)
		wantEdge := testkit.ColorFromStyle(custom.Border.Floating)
		if !testkit.RGBANear(gotEdge, wantEdge, 2) {
			t.Fatalf("light dialog top border = %v, want overridden Border.Floating %v", gotEdge, wantEdge)
		}
	})

	t.Run("dark-border-base-override", func(t *testing.T) {
		custom := *theme.Resolve(theme.AppearanceDark, false)
		custom.Surface.Overlay = s.RGB(44, 38, 52)
		custom.Border.Base = s.RGB(224, 96, 42)
		gotSurface, gotEdge := renderCloned(t, &custom)
		wantSurface := testkit.ColorFromStyle(custom.Surface.Overlay)
		if !testkit.RGBANear(gotSurface, wantSurface, 2) {
			t.Fatalf("dark dialog surface pixel = %v, want overridden Surface.Overlay %v", gotSurface, wantSurface)
		}
		wantEdge := testkit.ColorFromStyle(custom.Border.Base)
		if !testkit.RGBANear(gotEdge, wantEdge, 2) {
			t.Fatalf("dark dialog top border = %v, want overridden Border.Base %v", gotEdge, wantEdge)
		}
	})
}

func TestDialogKeyboardEscapePreservesFocusVisible(t *testing.T) {
	open := ui.NewSignal(false)
	child := ui.NewSignal(false)
	fvColor := s.Hex("#ff00aa")
	wantFV := color.RGBA{R: 0xff, G: 0x00, B: 0xaa, A: 0xff}

	tt := testkit.New(t, func() {
		button.StyleButton(ui.Button("Open"), button.Style{Variant: button.Neutral}).
			Style(s.FocusVisible(s.Background(fvColor))).
			OnClick(func() { open.Set(true) })

		surface.Dialog(open, surface.DialogOptions{Title: prop.Str("Parent")}, func() {
			button.StyleButton(ui.Button("Open child"), button.Style{}).
				Style(s.FocusVisible(s.Background(fvColor))).
				AutoFocus().
				OnClick(func() { child.Set(true) })

			surface.Dialog(child, surface.DialogOptions{Title: prop.Str("Child")}, func() {
				ui.Text("Nested body")
			}, func() {
				button.StyleButton(ui.Button("Back"), button.Style{Variant: button.Primary}).
					AutoFocus().
					OnClick(func() { child.Set(false) })
			}, nil)
		}, func() {
			button.StyleButton(ui.Button("Cancel"), button.Style{Variant: button.Quiet}).
				OnClick(func() { open.Set(false) })
		}, nil)
	}, testkit.WithSize(720, 520), testkit.WithMode(theme.AppearanceLight))

	isFocusVisible := func(label string) bool {
		r := tt.MustFind(label)
		return tt.Image().RGBAAt(int(r.X+4), int(r.Y+4)) == wantFV
	}

	// Pure keyboard flow: Tab -> Enter -> Enter -> Escape -> Escape must keep
	// native FocusVisible == true on both the nested and outer triggers.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if !open.Peek() || !tt.Focused("Open child") {
		t.Fatalf("keyboard Enter did not open parent and focus nested trigger: open=%v", open.Peek())
	}
	tt.Key(0, ui.KeyEnter)
	if !child.Peek() || !tt.Focused("Back") {
		t.Fatalf("keyboard Enter did not open child dialog: child=%v", child.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	if !open.Peek() || child.Peek() || !tt.Focused("Open child") || !isFocusVisible("Open child") {
		t.Fatalf("child Escape lost keyboard FocusVisible: open=%v child=%v focused=%v visible=%v",
			open.Peek(), child.Peek(), tt.Focused("Open child"), isFocusVisible("Open child"))
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || !tt.Focused("Open") || !isFocusVisible("Open") {
		t.Fatalf("outer Escape lost keyboard FocusVisible: open=%v focused=%v visible=%v",
			open.Peek(), tt.Focused("Open"), isFocusVisible("Open"))
	}

	// Pointer-only open and close (Cancel / backdrop) must not show a keyboard focus ring.
	tt.MustClick("Open")
	tt.MustClick("Cancel")
	if open.Peek() || !tt.Focused("Open") || isFocusVisible("Open") {
		t.Fatalf("pointer Cancel showed focus-visible ring: open=%v focused=%v visible=%v",
			open.Peek(), tt.Focused("Open"), isFocusVisible("Open"))
	}

	// Pointer-only dialog without programmatic AutoFocus preserves non-focus-visible on backdrop dismissal.
	simpleOpen := ui.NewSignal(false)
	ttPtr := testkit.New(t, func() {
		button.StyleButton(ui.Button("Open simple"), button.Style{Variant: button.Neutral}).
			Style(s.FocusVisible(s.Background(fvColor))).
			OnClick(func() { simpleOpen.Set(true) })
		surface.Dialog(simpleOpen, surface.DialogOptions{Title: prop.Str("Simple")}, func() {
			ui.Text("Body")
		}, nil, nil)
	}, testkit.WithSize(720, 520), testkit.WithMode(theme.AppearanceLight))
	ttPtr.MustClick("Open simple")
	simpleDlg := ttPtr.MustAccessByRole(ui.RoleDialog, "Simple")
	ttPtr.ClickOutside(simpleDlg.Bounds)
	simpleR := ttPtr.MustFind("Open simple")
	simpleVis := ttPtr.Image().RGBAAt(int(simpleR.X+4), int(simpleR.Y+4)) == wantFV
	if simpleOpen.Peek() || !ttPtr.Focused("Open simple") || simpleVis {
		t.Fatalf("pointer backdrop dismissal showed focus-visible ring: open=%v focused=%v visible=%v",
			simpleOpen.Peek(), ttPtr.Focused("Open simple"), simpleVis)
	}
}
