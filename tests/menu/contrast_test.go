package menu_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMenuThumbContrastDuringTravel(t *testing.T) {
	presets := slices.Concat(theme.PresetsFor(theme.AppearanceLight), theme.PresetsFor(theme.AppearanceDark), []theme.PresetInfo{{Mode: theme.AppearanceBlack, Name: "OLED"}})
	for _, preset := range presets {
		for _, highContrast := range []bool{false, true} {
			for _, accent := range []s.Color{s.Transparent, s.Hex("#d928bc")} {
				o := theme.AppearanceOptions{Mode: preset.Mode, LightPreset: preset.ID, DarkPreset: preset.ID, HighContrast: highContrast, Accent: accent}
				a := theme.NewAppearance(o)
				t.Run(fmt.Sprintf("%s/hc=%t/accent=%v", preset.Name, highContrast, accent), func(t *testing.T) {
					tok := a.Tokens()
					on := ui.NewSignal(false)
					const label = "Setting"
					const thumbDiameter = 13
					open := ui.NewSignal(false)
					var ctx *ui.Context
					h := testkit.New(t, func() {
						ctx = ui.Current()
						ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(15)).Children(func() {
							menu.DropdownMenu(open, []menu.MenuGroup{{Items: []menu.Entry{{ID: "setting", Label: label, Checked: on, Control: menu.ControlSwitch}}}}, menu.Options{Label: prop.Str("Options")})
						})
					}, testkit.WithSize(360, 190), testkit.WithAppearanceOptions(o))
					tt := h.Tester
					menuClick(t, tt, "Options")
					tt.Advance(time.Second)
					row := menuAccess(t, tt, ui.RoleMenuItemCheckBox, label).Bounds
					const trackWidth, trackHeight = 30, 17
					r := ui.Rect{X: row.X + row.W - 10 - trackWidth, Y: row.Y + (row.H-trackHeight)/2, W: trackWidth, H: trackHeight}
					y := int(r.Y + r.H/2)
					check := func(pos, colorPos float32) {
						t.Helper()
						img := tt.Image()
						colorPos = max(float32(0), min(float32(1), colorPos))
						visualPos := max(float32(-0.14), min(float32(1.14), pos))
						x := r.X + 2 + thumbDiameter/2 + visualPos*(r.W-thumbDiameter-4)
						trackX := r.X + r.W - 3
						if visualPos >= .5 {
							trackX = r.X + 2
						}
						under, thumb := img.RGBAAt(int(trackX), y), img.RGBAAt(int(x), y)
						offTrack, onTrack := tok.Surface.Inset, tok.Action.Primary
						if tok.Mode == theme.AppearanceBlack {
							offTrack, onTrack = tok.Surface.Hover, tok.Text.Primary
						}
						want := theme.Composite(offTrack.Mix(onTrack, colorPos), tok.Surface.Canvas)
						delta := func(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
						if delta(under.R, want.R)+delta(under.G, want.G)+delta(under.B, want.B) > 5 {
							t.Errorf("travel %.2f (color %.2f): sampled track %v, want %v", pos, colorPos, under, want)
						}
						ratio := theme.ContrastRatio(s.RGB(thumb.R, thumb.G, thumb.B), s.RGB(under.R, under.G, under.B))
						if ratio < theme.ContrastNonText-.04 {
							t.Errorf("travel %.2f (color %.2f): thumb contrast %.2f (thumb %v, track %v)", pos, colorPos, ratio, thumb, under)
						}
					}
					check(0, 0)
					start := ctx.Now()
					on.Set(true)
					tt.Frame()
					thumbSpring := ui.SpringOptions{Duration: theme.DurationSpring, Bounce: 0.44, Precision: 0.003}
					colorSpring := ui.SpringOptions{Duration: theme.DurationSlow, Bounce: 0, Precision: 0.003}
					var seenBelowMid, seenAboveMid bool
					for _, step := range []time.Duration{
						0,
						16 * time.Millisecond,
						16 * time.Millisecond,
						16 * time.Millisecond,
						16 * time.Millisecond,
						16 * time.Millisecond,
						16 * time.Millisecond,
						32 * time.Millisecond,
						48 * time.Millisecond,
						80 * time.Millisecond,
						180 * time.Millisecond,
					} {
						if step > 0 {
							tt.Advance(step - 16*time.Millisecond)
						}
						elapsed := ctx.Now().Sub(start)
						pos := float32(thumbSpring.Progress(elapsed))
						colorPos := float32(colorSpring.Progress(elapsed))
						if colorPos >= 0.35 && colorPos < 0.5 {
							seenBelowMid = true
						}
						if colorPos >= 0.5 && colorPos <= 0.65 {
							seenAboveMid = true
						}
						check(pos, colorPos)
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
				checkSelectedMenuRowSupportingInk(t, o, a, a.Tokens().Surface.Canvas)
			})
		}
	}
}

func TestTranslucentSelectedMenuRowSupportingInk(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		t.Run(string(mode), func(t *testing.T) {
			o := theme.AppearanceOptions{Mode: mode, PanelMaterial: theme.PanelTranslucent}
			a := theme.NewAppearance(o)
			host := s.RGB(255, 255, 255)
			if mode == theme.AppearanceLight {
				host = s.RGB(0, 0, 0)
			}
			checkSelectedMenuRowSupportingInk(t, o, a, host)
		})
	}
}

func checkSelectedMenuRowSupportingInk(t *testing.T, o theme.AppearanceOptions, a *theme.Appearance, host s.Color) {
	t.Helper()
	tok := a.Tokens()
	ov := theme.Composite(tok.Surface.Overlay, host)
	open := ui.NewSignal(false)
	selected := ui.NewSignal(true)
	const description, value, shortcut = "MMMWWW", "0088WW", "Ctrl+M"
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(host), s.Padding(20)).Children(func() {
			menu.DropdownMenu(open, []menu.MenuGroup{{Items: []menu.Entry{
				{ID: "other", Label: "Other"},
				{ID: "selected", Label: "Selected", Selected: selected, Description: description, Value: value,
					Shortcut: &menu.MenuShortcut{Hint: shortcut}, KeepOpen: true},
			}}}, menu.Options{Label: prop.Str("Options"), Width: 300, OnAction: func(string) {}})
		})
	}, testkit.WithSize(800, 340), testkit.WithAppearanceOptions(o), testkit.WithReduceMotion(true))
	tt := h.Tester
	menuClick(t, tt, "Options")
	tt.Advance(time.Second)
	row := menuAccess(t, tt, ui.RoleMenuItemRadio, "Selected")
	if row.Disabled || !row.Checked {
		t.Fatalf("expected an enabled selected row, got %+v", row)
	}
	check := func(state string, wash s.Color) {
		t.Helper()
		bg := theme.Composite(wash, ov)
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
					highest = max(highest, theme.ContrastRatio(s.RGB(p.R, p.G, p.B), bg))
				}
			}
			if highest < theme.ContrastNormalText {
				t.Errorf("%s %q at %v: highest painted ink contrast %.2f", state, text, b, highest)
			}
		}
	}
	check("selected", tok.Selection.Surface)
	pt := ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2}
	tt.MoveTo(pt)
	check("highlighted", tok.Selection.SurfaceHover)
	tt.Press(pt, 0)
	check("pressed", tok.Selection.SurfacePressed)
	tt.Release(pt)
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
			open := ui.NewSignal(false)
			const enabledLabel = "MMMEnabled"
			const enabledDesc = "MMMEnabledDesc"
			const disabledLabel = "MMMDisabled"
			const disabledReason = "MMMRequiredAlways"
			const disabledShortcut = "Alt+X"
			h := testkit.New(t, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(20)).Children(func() {
					menu.DropdownMenu(open, []menu.MenuGroup{{Items: []menu.Entry{
						{ID: "enabled", Label: enabledLabel, Description: enabledDesc},
						{ID: "disabled", Label: disabledLabel, Description: disabledReason, Shortcut: &menu.MenuShortcut{Hint: disabledShortcut}, Icon: icons.Lock(), Disabled: true},
					}}}, menu.Options{Label: prop.Str("Columns"), Width: 280, OnAction: func(string) {}})
				})
			}, testkit.WithSize(760, 320), testkit.WithAppearanceOptions(o), testkit.WithReduceMotion(true))
			tt := h.Tester
			menuClick(t, tt, "Columns")
			tt.Advance(time.Second)
			img := tt.Image()
			peakIn := func(b ui.Rect) float64 {
				best := 1.0
				for y := int(b.Y); y < int(b.Y+b.H); y++ {
					for x := int(b.X); x < int(b.X+b.W); x++ {
						px := img.RGBAAt(x, y)
						best = max(best, theme.ContrastRatio(s.RGB(px.R, px.G, px.B), bg))
					}
				}
				return best
			}
			peakContrast := func(text string) (ui.Rect, float64) {
				t.Helper()
				b, ok := tt.Find(text)
				if !ok {
					t.Fatalf("missing menu text %q", text)
				}
				return b, peakIn(b)
			}
			enabledRow, enabledPeak := peakContrast(enabledLabel)
			enabledDescBox, enabledDescPeak := peakContrast(enabledDesc)
			enabledTitlePeak := peakIn(ui.Rect{X: enabledRow.X, Y: enabledRow.Y, W: enabledRow.W, H: max(float32(0), enabledDescBox.Y-enabledRow.Y)})
			disabledRow, _ := peakContrast(disabledLabel)
			disabledReasonBox, disabledReasonPeak := peakContrast(disabledReason)
			disabledTitlePeak := peakIn(ui.Rect{X: disabledRow.X, Y: disabledRow.Y, W: disabledRow.W, H: max(float32(0), disabledReasonBox.Y-disabledRow.Y)})
			_, disabledShortcutPeak := peakContrast(disabledShortcut)
			if disabledTitlePeak < theme.ContrastNonText-.1 {
				t.Errorf("disabled label contrast %.2f < %.2f on %s", disabledTitlePeak, theme.ContrastNonText, o.Mode)
			}
			if disabledReasonPeak < theme.ContrastNormalText-.1 {
				t.Errorf("disabled reason contrast %.2f < %.2f on %s", disabledReasonPeak, theme.ContrastNormalText, o.Mode)
			}
			if enabledDescPeak < theme.ContrastNormalText-.1 {
				t.Errorf("enabled description contrast %.2f < %.2f on %s", enabledDescPeak, theme.ContrastNormalText, o.Mode)
			}
			if disabledTitlePeak >= enabledPeak || disabledTitlePeak >= enabledTitlePeak {
				t.Errorf("disabled label contrast %.2f must stay quieter than enabled %.2f", disabledTitlePeak, enabledTitlePeak)
			}
			if disabledTitlePeak >= disabledReasonPeak {
				t.Errorf("disabled label contrast %.2f must stay quieter than reason %.2f on %s", disabledTitlePeak, disabledReasonPeak, o.Mode)
			}
			if disabledShortcutPeak >= disabledReasonPeak {
				t.Errorf("disabled shortcut contrast %.2f must stay at disabled ink below reason %.2f on %s", disabledShortcutPeak, disabledReasonPeak, o.Mode)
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
			open := ui.NewSignal(false)
			const footerTextLabel = "MMMLocked"
			const footerIconLabel = " "
			h := testkit.New(t, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(20)).Children(func() {
					menu.DropdownMenu(open, []menu.MenuGroup{{Items: []menu.Entry{
						{ID: "open", Label: "Open"},
					}}}, menu.Options{
						Label:    prop.Str("Actions"),
						Width:    260,
						OnAction: func(string) {},
						Footer: func() []menu.MenuFooterAction {
							return []menu.MenuFooterAction{
								{ID: "locked-text", Label: footerTextLabel, Disabled: true},
								{ID: "locked-icon", Label: footerIconLabel, Icon: icons.Lock(), Disabled: true},
							}
						},
					})
				})
			}, testkit.WithSize(720, 320), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			tt := h.Tester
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
						best = max(best, theme.ContrastRatio(s.RGB(px.R, px.G, px.B), bg))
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
			openDirect := ui.NewSignal(false)
			const directLabel = "MMMDirectDisabled"
			hDirect := testkit.New(t, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(20)).Children(func() {
					m := ui.MenuBase(openDirect)
					m.Trigger.Label("DirectTrigger").Children(func() { ui.Text("DirectTrigger") })
					m.Popup(func(panel ui.Element) {
						menu.StyleMenuPanel(panel)
						item := m.Item().Label(directLabel).Disabled(true)
						menu.StyleMenuItem(item).Children(func() {
							ui.Text(directLabel)
						})
					})
				})
			}, testkit.WithSize(720, 320), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			ttDirect := hDirect.Tester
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
					directPeak = max(directPeak, theme.ContrastRatio(s.RGB(px.R, px.G, px.B), bg))
				}
			}
			if directPeak < theme.ContrastNonText-.1 {
				t.Errorf("%s direct StyleMenuItem disabled text contrast %.2f < %.2f", mode, directPeak, theme.ContrastNonText)
			}
		})
	}
}

func TestMenuCheckboxRowContrast(t *testing.T) {
	for _, tc := range testkit.DarkMenuAppearances() {
		t.Run(tc.Name, func(t *testing.T) {
			h := testkit.New(t, func() {
				items := []menu.Entry{{ID: "alpha", Label: "Alpha", Description: "MMMWWW", Shortcut: &menu.MenuShortcut{Hint: "Ctrl+M"}, Control: menu.ControlCheckbox, Checked: ui.NewSignal(false)}}
				menu.DropdownMenu(ui.NewSignal(true), []menu.MenuGroup{{Items: items}}, menu.Options{Label: prop.Str("Actions"), Width: 280, OnAction: func(string) {}})
			}, testkit.WithAppearanceOptions(tc.Opts), testkit.WithSize(420, 300), testkit.WithReduceMotion(true))
			row := menuAccess(t, h.Tester, ui.RoleMenuItemCheckBox, "Alpha").Bounds
			h.MoveTo(row.Center())
			for _, pressed := range []bool{false, true} {
				if pressed {
					h.Press(row.Center(), 0)
				}
				img := h.Image()
				x, y := int(row.X+10), int(row.Center().Y)
				bg := img.RGBAAt(x-5, y)
				if want := h.Tokens().Peek().MenuRowSurface(false, true, pressed); !testkit.ColorNear(bg, want) {
					t.Errorf("pressed=%t: got %v, want %v", pressed, bg, want)
				}
				edge := img.RGBAAt(x, y)
				if ratio := theme.ContrastRatio(s.RGB(edge.R, edge.G, edge.B), s.RGB(bg.R, bg.G, bg.B)); ratio < theme.ContrastNonText {
					t.Errorf("press=%t outline %v on %v contrast %.3f", pressed, edge, bg, ratio)
				}
				for _, label := range []string{"Alpha", "MMMWWW", "Ctrl+M"} {
					h.AssertTextContrast(label, bg, theme.ContrastNormalText)
				}
			}
			h.CancelPress()
		})
	}
}
