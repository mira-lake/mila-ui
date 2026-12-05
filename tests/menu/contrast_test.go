package menu_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMenuThumbContrastDuringTravel(t *testing.T) {
	presets := slices.Concat(theme.PresetsFor(theme.AppearanceLight), theme.PresetsFor(theme.AppearanceDark), []theme.PresetInfo{{Mode: theme.AppearanceBlack, Name: "OLED"}})
	for _, preset := range presets {
		for _, highContrast := range []bool{false, true} {
			for _, accent := range []ui.Color{ui.Transparent, ui.Hex("#d928bc")} {
				o := theme.AppearanceOptions{Mode: preset.Mode, LightPreset: preset.ID, DarkPreset: preset.ID, HighContrast: highContrast, Accent: accent}
				a := theme.NewAppearance(o)
				t.Run(fmt.Sprintf("%s/hc=%t/accent=%v", preset.Name, highContrast, accent), func(t *testing.T) {
					tok := a.Tokens()
					on := false
					const label = "Setting"
					const thumbDiameter = 13
					open := false
					tt := ui.NewTester(func(c *ui.Context) {
						theme.Adopt(c, a)
						ui.Box(c).Fill().Background(tok.Surface.Canvas).Padding(15).Children(func() {
							menu.DropdownMenu(c, &open, []menu.MenuGroup{{Items: []menu.Entry{{ID: "setting", Label: label, Checked: &on, Control: menu.MenuControlSwitch}}}}, menu.Options{Label: "Options"})
						})
					}, 360, 190)
					menuClick(t, tt, "Options")
					tt.Advance(time.Second)
					row := menuAccess(t, tt, ui.RoleMenuItemCheckBox, label).Bounds
					const trackWidth, trackHeight = 30, 17
					r := ui.Rect{X: row.X + row.W - 10 - trackWidth, Y: row.Y + (row.H-trackHeight)/2, W: trackWidth, H: trackHeight}
					y := int(r.Y + r.H/2)
					check := func(pos float32) {
						t.Helper()
						img := tt.Image()
						colorPos := max(float32(0), min(float32(1), pos))
						visualPos := max(float32(-0.14), min(float32(1.14), pos))
						x := r.X + 2 + thumbDiameter/2 + visualPos*(r.W-thumbDiameter-4)
						trackX := r.X + r.W - 3
						if colorPos >= .5 {
							trackX = r.X + 2
						}
						under, thumb := img.RGBAAt(int(trackX), y), img.RGBAAt(int(x), y)
						offTrack, onTrack := tok.Surface.Inset, tok.Action.Primary
						if tok.Mode == theme.AppearanceBlack {
							offTrack, onTrack = tok.Surface.Canvas, tok.Text.Primary
						}
						want := theme.Composite(offTrack.Mix(onTrack, colorPos), tok.Surface.Canvas)
						delta := func(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
						if delta(under.R, want.R)+delta(under.G, want.G)+delta(under.B, want.B) > 5 {
							t.Errorf("travel %.2f: sampled track %v, want %v", pos, under, want)
						}
						ratio := theme.ContrastRatio(ui.RGB(thumb.R, thumb.G, thumb.B), ui.RGB(under.R, under.G, under.B))
						if ratio < theme.ContrastNonText-.04 {
							t.Errorf("travel %.2f: thumb contrast %.2f (thumb %v, track %v)", pos, ratio, thumb, under)
						}
					}
					check(0)
					on = true
					tt.Frame()
					spring := ui.SpringOptions{Duration: theme.DurationSpring, Bounce: 0.44, Precision: 0.003}
					var elapsed time.Duration
					var seenBelowMid, seenAboveMid bool
					for _, at := range []time.Duration{
						20 * time.Millisecond,
						40 * time.Millisecond,
						60 * time.Millisecond,
						75 * time.Millisecond,
						85 * time.Millisecond,
						95 * time.Millisecond,
						110 * time.Millisecond,
						140 * time.Millisecond,
						180 * time.Millisecond,
						260 * time.Millisecond,
						450 * time.Millisecond,
					} {
						tt.Advance(at - elapsed)
						tt.Frame()
						pos := float32(spring.Progress(at))
						if pos >= 0.35 && pos < 0.5 {
							seenBelowMid = true
						}
						if pos >= 0.5 && pos <= 0.65 {
							seenAboveMid = true
						}
						check(pos)
						elapsed = at
					}
					if !seenBelowMid || !seenAboveMid {
						t.Fatalf("midpoint coverage incomplete: below=%v above=%v", seenBelowMid, seenAboveMid)
					}
				})
			}
		}
	}
}

func TestSelectedMenuRowSupportingInkReadsOnItsWash(t *testing.T) {
	presets := slices.Concat(theme.PresetsFor(theme.AppearanceLight), theme.PresetsFor(theme.AppearanceDark), []theme.PresetInfo{{Mode: theme.AppearanceBlack, Name: "OLED"}})
	for _, preset := range presets {
		for _, highContrast := range []bool{false, true} {
			o := theme.AppearanceOptions{Mode: preset.Mode, LightPreset: preset.ID, DarkPreset: preset.ID, HighContrast: highContrast}
			a := theme.NewAppearance(o)
			t.Run(fmt.Sprintf("%s/hc=%t", preset.Name, highContrast), func(t *testing.T) {
				checkSelectedMenuRowSupportingInk(t, a, a.Tokens().Surface.Canvas)
			})
		}
	}
}

func TestTranslucentSelectedMenuRowSupportingInk(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		t.Run(string(mode), func(t *testing.T) {
			a := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, PanelMaterial: theme.PanelTranslucent})
			host := ui.RGB(255, 255, 255)
			if mode == theme.AppearanceLight {
				host = ui.RGB(0, 0, 0)
			}
			checkSelectedMenuRowSupportingInk(t, a, host)
		})
	}
}

func checkSelectedMenuRowSupportingInk(t *testing.T, a *theme.Appearance, host ui.Color) {
	t.Helper()
	tok := a.Tokens()
	overlay := theme.Composite(tok.Surface.Overlay, host)
	open, selected := false, true
	const description, value, shortcut = "MMMWWW", "0088WW", "Ctrl+M"
	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, a)
		ui.Box(c).Fill().Background(host).Padding(20).Children(func() {
			menu.DropdownMenu(c, &open, []menu.MenuGroup{{Items: []menu.Entry{
				{ID: "other", Label: "Other"},
				{ID: "selected", Label: "Selected", Selected: &selected, Description: description, Value: value,
					Shortcut: &menu.MenuShortcut{Hint: shortcut}, KeepOpen: true},
			}}}, menu.Options{Label: "Options", Width: 300, OnAction: func(string) {}})
		})
	}, 800, 340, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	menuClick(t, tt, "Options")
	tt.Advance(time.Second)
	row := menuAccess(t, tt, ui.RoleMenuItemRadio, "Selected")
	if row.Disabled || !row.Checked {
		t.Fatalf("expected an enabled selected row, got %+v", row)
	}
	check := func(state string, wash ui.Color) {
		t.Helper()
		bg := theme.Composite(wash, overlay)
		if tok.Mode == theme.AppearanceBlack {
			bg = tok.Surface.Canvas
		}
		img := tt.Image()
		for _, text := range []string{description, value, shortcut} {
			b, ok := tt.Find(text)
			if !ok {
				t.Fatalf("missing supporting copy %q", text)
			}
			highest := 1.0
			for y := int(b.Y); y < int(b.Y+b.H); y++ {
				for x := int(b.X); x < int(b.X+b.W); x++ {
					p := img.RGBAAt(x, y)
					highest = max(highest, theme.ContrastRatio(ui.RGB(p.R, p.G, p.B), bg))
				}
			}
			if highest < theme.ContrastNormalText {
				t.Errorf("%s %q at %v: highest painted ink contrast %.2f", state, text, b, highest)
			}
		}
	}
	check("selected", tok.Selection.Surface)
	x, y := row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2
	tt.Move(x, y)
	check("highlighted", tok.Selection.SurfaceHover)
	tt.Press(x, y)
	check("pressed", tok.Selection.SurfacePressed)
}

func TestDisabledMenuItemReasonContrastOnDarkAndOLED(t *testing.T) {
	for _, o := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceDark, HighContrast: true},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%s/hc=%t", o.Mode, o.HighContrast), func(t *testing.T) {
			app := theme.NewAppearance(o)
			tok := app.Tokens()
			bg := theme.Composite(tok.Surface.Overlay, tok.Surface.Canvas)
			open := false
			const enabledLabel = "MMMEnabled"
			const disabledLabel = "MMMDisabled"
			const disabledReason = "MMMRequiredAlways"
			tt := ui.NewTesterWith(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Box(c).Fill().Background(tok.Surface.Canvas).Padding(20).Children(func() {
					menu.DropdownMenu(c, &open, []menu.MenuGroup{{Items: []menu.Entry{
						{ID: "enabled", Label: enabledLabel},
						{ID: "disabled", Label: disabledLabel, Description: disabledReason, Disabled: true},
					}}}, menu.Options{Label: "Columns", Width: 280, OnAction: func(string) {}})
				})
			}, 760, 320, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			menuClick(t, tt, "Columns")
			tt.Advance(time.Second)
			img := tt.Image()
			peakContrast := func(text string) float64 {
				t.Helper()
				b, ok := tt.Find(text)
				if !ok {
					t.Fatalf("missing menu text %q", text)
				}
				best := 1.0
				for y := int(b.Y); y < int(b.Y+b.H); y++ {
					for x := int(b.X); x < int(b.X+b.W); x++ {
						px := img.RGBAAt(x, y)
						best = max(best, theme.ContrastRatio(ui.RGB(px.R, px.G, px.B), bg))
					}
				}
				return best
			}
			enabledPeak := peakContrast(enabledLabel)
			disabledTitlePeak := peakContrast(disabledLabel)
			disabledReasonPeak := peakContrast(disabledReason)
			if disabledTitlePeak < theme.ContrastNonText-.1 {
				t.Errorf("disabled label contrast %.2f < %.2f on %s", disabledTitlePeak, theme.ContrastNonText, o.Mode)
			}
			if disabledReasonPeak < theme.ContrastNonText-.1 {
				t.Errorf("disabled reason contrast %.2f < %.2f on %s", disabledReasonPeak, theme.ContrastNonText, o.Mode)
			}
			if disabledTitlePeak >= enabledPeak {
				t.Errorf("disabled label contrast %.2f must stay quieter than enabled %.2f", disabledTitlePeak, enabledPeak)
			}
		})
	}
}

func TestStyleMenuItemAndDisabledFooterContrastOnDarkAndOLED(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			bg := theme.Composite(tok.Surface.Overlay, tok.Surface.Canvas)
			open := false
			const footerTextLabel = "MMMLocked"
			const footerIconLabel = " "
			tt := ui.NewTesterWith(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Box(c).Fill().Background(tok.Surface.Canvas).Padding(20).Children(func() {
					menu.DropdownMenu(c, &open, []menu.MenuGroup{{Items: []menu.Entry{
						{ID: "open", Label: "Open"},
					}}}, menu.Options{
						Label:    "Actions",
						Width:    260,
						OnAction: func(string) {},
						Footer: []menu.MenuFooterAction{
							{ID: "locked-text", Label: footerTextLabel, Disabled: true},
							{ID: "locked-icon", Label: footerIconLabel, Icon: icons.Lock(), Disabled: true},
						},
					})
				})
			}, 720, 320, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			menuClick(t, tt, "Actions")
			tt.Advance(time.Second)

			footerTextItem := menuAccess(t, tt, ui.RoleMenuItem, footerTextLabel)
			footerIconItem := menuAccess(t, tt, ui.RoleMenuItem, footerIconLabel)
			if !footerTextItem.Disabled || !footerIconItem.Disabled {
				t.Fatal("expected disabled footer menu items")
			}
			img := tt.Image()
			peakIn := func(b ui.Rect) float64 {
				// Inset by 4 DIP to avoid the 1 DIP control border and sample only interior text/icon ink.
				best := 1.0
				for y := int(b.Y + 4); y < int(b.Y+b.H-4); y++ {
					for x := int(b.X + 4); x < int(b.X+b.W-4); x++ {
						px := img.RGBAAt(x, y)
						best = max(best, theme.ContrastRatio(ui.RGB(px.R, px.G, px.B), bg))
					}
				}
				return best
			}
			if got := peakIn(footerTextItem.Bounds); got < theme.ContrastNonText-.1 {
				t.Errorf("%s disabled footer text contrast %.2f < %.2f", mode, got, theme.ContrastNonText)
			}
			if got := peakIn(footerIconItem.Bounds); got < theme.ContrastNonText-.1 {
				t.Errorf("%s disabled footer icon contrast %.2f < %.2f", mode, got, theme.ContrastNonText)
			}

			// Exercise the public menu.StyleMenuItem entrypoint directly on a disabled native menu item.
			openDirect := false
			const directLabel = "MMMDirectDisabled"
			ttDirect := ui.NewTesterWith(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Box(c).Fill().Background(tok.Surface.Canvas).Padding(20).Children(func() {
					m := ui.MenuBase(c, &openDirect)
					m.Trigger.Label("DirectTrigger").Children(func() { ui.Text(c, "DirectTrigger") })
					m.Popup(func(panel ui.Element) {
						menu.StyleMenuPanel(c, panel).AttachTo(m.Trigger, ui.AnchorBottomStart, ui.AnchorTopStart)
						item := m.Item().Label(directLabel).Disabled(true)
						menu.StyleMenuItem(c, item).Children(func() {
							ui.Text(c, directLabel)
						})
					})
				})
			}, 720, 320, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			menuClick(t, ttDirect, "DirectTrigger")
			ttDirect.Advance(time.Second)
			directBox, ok := ttDirect.Find(directLabel)
			if !ok {
				t.Fatalf("missing direct StyleMenuItem text %q", directLabel)
			}
			imgDirect := ttDirect.Image()
			directPeak := 1.0
			for y := int(directBox.Y); y < int(directBox.Y+directBox.H); y++ {
				for x := int(directBox.X); x < int(directBox.X+directBox.W); x++ {
					px := imgDirect.RGBAAt(x, y)
					directPeak = max(directPeak, theme.ContrastRatio(ui.RGB(px.R, px.G, px.B), bg))
				}
			}
			if directPeak < theme.ContrastNonText-.1 {
				t.Errorf("%s direct StyleMenuItem disabled text contrast %.2f < %.2f", mode, directPeak, theme.ContrastNonText)
			}
		})
	}
}
