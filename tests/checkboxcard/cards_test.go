package checkboxcard_test

import (
	"fmt"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkboxcard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func access(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleCheckBox, name)
	if !ok {
		t.Fatalf("missing checkbox %q", name)
	}
	return a
}
func click(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	a := access(t, tt, name)
	// Use the far edge of the full card, outside its mark and label.
	tt.ClickAt(a.Bounds.X+a.Bounds.W-10, a.Bounds.Y+15)
}
func TestIndependentNativeInputCallbacksAndKeyboard(t *testing.T) {
	a, b, locked := false, false, true
	disabled := false
	var changes []string
	items := []checkboxcard.Option{{ID: "a", Label: "Alpha", Checked: &a}, {ID: "b", Label: "Beta", Checked: &b}, {ID: "locked", Label: "Locked", Checked: &locked, DisabledReason: "Connect a device"}, {ID: "nil", Label: "No value"}}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			c.Key("choices")
			checkboxcard.CheckboxCards(c, items, checkboxcard.Options{Label: "Channels", Disabled: disabled, OnChange: func(id string, v bool) {
				changes = append(changes, id)
				if (id == "a" && v != a) || (id == "b" && v != b) {
					t.Fatal("callback before binding")
				}
			}})
			ui.Button(c, "After")
		})
	}, 720, 400)
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Channels"); !ok {
		t.Fatal("missing named group")
	}
	if a || b || len(changes) != 0 {
		t.Fatal("render initialized values")
	}
	click(t, tt, "Alpha")
	click(t, tt, "Beta")
	if !a || !b || !access(t, tt, "Alpha").Checked || !access(t, tt, "Beta").Checked {
		t.Fatal("second selection replaced first")
	}
	click(t, tt, "Alpha")
	if a || !b || len(changes) != 3 {
		t.Fatal("clear was not independent or callback repeated")
	}
	tt.Key(0, ui.KeySpace)
	if !a || len(changes) != 4 {
		t.Fatal("Space did not toggle once")
	}
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Alpha") || len(changes) != 4 {
		t.Fatal("checkbox used radio arrow behavior")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Beta") {
		t.Fatal("each checkbox must be a Tab stop")
	}
	tt.Key(0, ui.KeySpace)
	if b || len(changes) != 5 {
		t.Fatal("second keyboard toggle failed")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatal("disabled and nil values kept tab stops")
	}
	for _, name := range []string{"Locked", "No value"} {
		click(t, tt, name)
		if !access(t, tt, name).Disabled {
			t.Fatal("not disabled")
		}
	}
	if !locked || len(changes) != 5 || access(t, tt, "Locked").Description != "Connect a device" {
		t.Fatal("disabled value or description lost")
	}
	disabled = true
	tt.Frame()
	click(t, tt, "Alpha")
	if !a || len(changes) != 5 {
		t.Fatal("disabled group accepted input")
	}
	disabled = false
	tt.Frame()
	click(t, tt, "Alpha")
	if a || b {
		t.Fatal("cannot clear all")
	}
	for range 8 {
		click(t, tt, "Beta")
	}
	tt.Frame()
	tt.Frame()
	if b || len(changes) != 14 {
		t.Fatalf("rapid/rebuild callbacks: %v %v", b, changes)
	}
}

func TestHostRefillReorderRemovalDuplicateNamesAndInstances(t *testing.T) {
	a, b, other := false, true, false
	items := []checkboxcard.Option{{ID: "a", Label: "Same", Checked: &a}, {ID: "b", Label: "Same", Checked: &b}}
	calls := 0
	build := func(c *ui.Context) {
		ui.Column(c).Fill().Gap(12).Children(func() {
			c.Key("first")
			checkboxcard.CheckboxCards(c, items, checkboxcard.Options{OnChange: func(string, bool) { calls++ }})
			c.Key("other")
			checkboxcard.CheckboxCards(c, []checkboxcard.Option{{ID: "a", Label: "Other instance", Checked: &other}}, checkboxcard.Options{})
		})
	}
	tt := ui.NewTester(build, 600, 400)
	// Same-name controls remain distinct by their original IDs and bounds.
	first := access(t, tt, "Same")
	tt.ClickAt(first.Bounds.X+20, first.Bounds.Y+16)
	if !a || !b || calls != 1 || other {
		t.Fatal("same-name identity collided")
	}
	items[0], items[1] = items[1], items[0]
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	if a || !b || calls != 2 {
		t.Fatal("reordering changed focused identity")
	}
	a = true
	items = items[:1]
	tt.Frame()
	if !a || !b || calls != 2 {
		t.Fatal("removal cleared host data")
	}
	items = append(items, checkboxcard.Option{ID: "a", Label: "Renamed", Checked: &a, Disabled: true})
	tt.Frame()
	if !access(t, tt, "Renamed").Checked {
		t.Fatal("removed/refilled value not retained")
	}
	b = false
	tt.Frame()
	if access(t, tt, "Same").Checked || calls != 2 {
		t.Fatal("external refill notified or stayed stale")
	}
	windowValue := false
	second := ui.NewTester(func(c *ui.Context) {
		c.Key("first")
		checkboxcard.CheckboxCards(c, []checkboxcard.Option{{ID: "a", Label: "Window", Checked: &windowValue}}, checkboxcard.Options{})
	}, 400, 200)
	click(t, second, "Window")
	tt.Frame()
	if !windowValue || !a || other {
		t.Fatal("window values crossed")
	}
}

func TestHostCanDeclineNativeEditWithoutStartingFeedback(t *testing.T) {
	checked, allow := false, false
	var changes []bool
	tt := ui.NewTester(func(c *ui.Context) {
		checkboxcard.CheckboxCards(c, []checkboxcard.Option{{ID: "a", Label: "Alpha", Checked: &checked}},
			checkboxcard.Options{OnChange: func(id string, next bool) {
				if id != "a" || checked != next {
					t.Fatalf("callback got (%q, %t) with host value %t", id, next, checked)
				}
				changes = append(changes, next)
				if !allow {
					checked = false
				}
			}})
	}, 400, 200)

	click(t, tt, "Alpha")
	if checked || access(t, tt, "Alpha").Checked || len(changes) != 1 || !changes[0] {
		t.Fatalf("declined edit left host=%t, changes=%v", checked, changes)
	}
	if tt.FramePending() {
		t.Error("declined edit scheduled feedback frames")
	}

	allow = true
	tt.Key(0, ui.KeySpace)
	if !checked || !access(t, tt, "Alpha").Checked || len(changes) != 2 || !changes[1] {
		t.Fatalf("accepted edit left host=%t, changes=%v", checked, changes)
	}
	if !tt.FramePending() {
		t.Error("accepted edit did not start feedback")
	}
}

func TestAvailabilityChangeBeforeKeyboardInput(t *testing.T) {
	for _, group := range []bool{false, true} {
		name := "item"
		if group {
			name = "group"
		}
		t.Run(name, func(t *testing.T) {
			checked, disabled := false, false
			var changes int
			tt := ui.NewTester(func(c *ui.Context) {
				checkboxcard.CheckboxCards(c, []checkboxcard.Option{
					{ID: "a", Label: "Alpha", Checked: &checked, Disabled: disabled && !group},
				}, checkboxcard.Options{Disabled: disabled && group, OnChange: func(string, bool) { changes++ }})
			}, 400, 200)
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Alpha") {
				t.Fatal("card never took keyboard focus")
			}
			// The host can publish new availability just before the input
			// frame builds, while the card in the previous frame had focus.
			disabled = true
			tt.Key(0, ui.KeySpace)
			card := access(t, tt, "Alpha")
			if checked || card.Checked || !card.Disabled || card.Focused || changes != 0 {
				t.Fatalf("disabled card left host=%t, changes=%d, access=%+v", checked, changes, card)
			}
		})
	}
}

func TestActualParentWidthAndLongContent(t *testing.T) {
	for _, layout := range []checkboxcard.Layout{checkboxcard.Grid, checkboxcard.List} {
		a, b := true, false
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Width(230).Padding(12).Children(func() {
				checkboxcard.CheckboxCards(c, []checkboxcard.Option{
					{ID: "a", Label: "较长的渠道名称自然换行", Description: "在实际父容器很窄时，这段详细说明也应完整可读。", Meta: "每天一次的汇总", Icon: icons.Mail(), Checked: &a},
					{ID: "b", Label: "Other", Checked: &b},
				}, checkboxcard.Options{Layout: layout})
			})
		}, 900, 800)
		first, second := access(t, tt, "较长的渠道名称自然换行"), access(t, tt, "Other")
		for _, item := range []ui.AccessInfo{first, second} {
			if item.Bounds.X < 12 || item.Bounds.X+item.Bounds.W > 218.1 || item.Bounds.W <= 0 {
				t.Fatalf("outside parent: %+v", item.Bounds)
			}
		}
		if first.Bounds.H < 100 || second.Bounds.Y <= first.Bounds.Y {
			t.Fatal("narrow layout did not wrap")
		}
	}
}

func TestInPlaceTransitionInterruptionReductionAndRest(t *testing.T) {
	a, b := true, false
	reduced, hidden, removed := false, false, false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(16).Hidden(hidden).Children(func() {
			if removed {
				return
			}
			c.Key("cards")
			checkboxcard.CheckboxCards(c, []checkboxcard.Option{{ID: "a", Label: "Alpha", Checked: &a}, {ID: "b", Label: "Beta", Checked: &b}}, checkboxcard.Options{ReduceMotion: reduced})
		})
	}, 600, 250)
	first, second := access(t, tt, "Alpha").Bounds, access(t, tt, "Beta").Bounds
	edge := func(rect ui.Rect) ui.Color {
		// Center of the top border, away from mark and focus ring.
		p := tt.Image().RGBAAt(int(rect.X+rect.W/2), int(rect.Y))
		return ui.RGBA(p.R, p.G, p.B, float32(p.A)/255)
	}
	initialA, initialB := edge(first), edge(second)
	if tt.FramePending() {
		t.Fatal("initial values animate on mount")
	}
	click(t, tt, "Beta")
	tt.Advance(60 * time.Millisecond)
	tt.Frame()
	middle := edge(second)
	if edge(first) != initialA || middle == initialB {
		t.Fatal("first edge moved or second did not interpolate")
	}
	click(t, tt, "Beta")
	if edge(second) != middle {
		t.Fatal("interruption jumped instead of continuing")
	}
	tt.Advance(time.Second)
	if edge(second) != initialB || tt.FramePending() {
		t.Fatal("clear transition did not settle")
	}
	click(t, tt, "Beta")
	tt.Advance(time.Second)
	if edge(first) != initialA || edge(second) != initialA {
		t.Fatal("both selected edges did not remain on their own cards")
	}
	if access(t, tt, "Alpha").Bounds != first || access(t, tt, "Beta").Bounds != second {
		t.Fatal("selection moved cards")
	}
	reduced = true
	tt.Frame()
	click(t, tt, "Alpha")
	if edge(first) != initialB || tt.FramePending() {
		t.Fatal("explicit reduced motion did not snap")
	}
	reduced = false
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	click(t, tt, "Beta")
	if tt.FramePending() {
		t.Fatal("system reduction did not snap")
	}
	tt.SetPreferences(ui.Preferences{})
	click(t, tt, "Alpha")
	hidden = true
	tt.Frame()
	tt.Advance(20 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("hidden cards kept refreshing")
	}
	hidden = false
	tt.Frame()
	click(t, tt, "Beta")
	if !tt.FramePending() {
		t.Fatal("no active feedback before unmount")
	}
	removed = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("removed cards kept refreshing")
	}
}

func TestCheckboxCardSelectionColors(t *testing.T) {
	for _, o := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight}, {Mode: theme.AppearanceDark}, {Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		name := string(o.Mode)
		if o.HighContrast {
			name += "-high-contrast"
		}
		t.Run(name, func(t *testing.T) {
			a := theme.NewAppearance(o)
			tok := a.Tokens()
			checked, other := true, false
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(a.Theme)
				ui.Column(c).Fill().Padding(20).Children(func() {
					checkboxcard.CheckboxCards(c, []checkboxcard.Option{
						{ID: "alpha", Label: "Alpha", Checked: &checked},
						{ID: "beta", Label: "Beta", Checked: &other},
					}, checkboxcard.Options{ReduceMotion: true})
				})
			}, 440, 160)
			r := access(t, tt, "Alpha").Bounds
			b := access(t, tt, "Beta").Bounds
			assertPixel := func(name string, x, y float32, c ui.Color) {
				t.Helper()
				want := color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
				got := tt.Image().RGBAAt(int(x), int(y))
				// The software rasterizer can round source-over blending by one byte.
				dr, dg, db := int(got.R)-int(want.R), int(got.G)-int(want.G), int(got.B)-int(want.B)
				if got.A != want.A || max(dr, dg, db) > 1 || min(dr, dg, db) < -1 {
					t.Errorf("%s = %v, want %v", name, got, want)
				}
			}
			assertPixel("unchecked edge", b.X+b.W/2, b.Y, tok.Border.Control)
			assertPixel("checked edge", r.X+r.W/2, r.Y, tok.Selection.Border)
			assertPixel("checked face", r.X+r.W/2, r.Y+8, theme.Composite(tok.Selection.Surface, tok.Surface.Canvas))
			tt.Move(r.X+r.W/2, r.Y+8)
			assertPixel("checked hover", r.X+r.W/2, r.Y+8, theme.Composite(tok.Selection.SurfaceHover, tok.Surface.Canvas))
			tt.Press(r.X+r.W/2, r.Y+8)
			assertPixel("checked press", r.X+r.W/2, r.Y+8, theme.Composite(tok.Selection.SurfacePressed, tok.Surface.Canvas))
			tt.Release(r.X+r.W/2, r.Y+8)
			if checked || other {
				t.Fatal("activation did not toggle only the pressed card")
			}
		})
	}
}

func TestCheckboxCardsRejectsNonFiniteMinCardWidth(t *testing.T) {
	measure := func(minWidth float32) (ui.Rect, ui.Rect) {
		a, b := true, false
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Width(420).Padding(16).Children(func() {
				checkboxcard.CheckboxCards(c, []checkboxcard.Option{
					{ID: "a", Label: "Alpha", Description: "First option", Checked: &a},
					{ID: "b", Label: "Beta", Description: "Second option", Checked: &b},
				}, checkboxcard.Options{Label: "Channels", MinCardWidth: minWidth, ReduceMotion: true})
			})
		}, 460, 260)
		return access(t, tt, "Alpha").Bounds, access(t, tt, "Beta").Bounds
	}
	wantA, wantB := measure(0)
	if wantA.W <= 0 || wantA.H <= 0 || wantB.W <= 0 || wantB.H <= 0 {
		t.Fatalf("degenerate default bounds: %+v %+v", wantA, wantB)
	}
	for _, bad := range []float32{
		float32(math.NaN()),
		float32(math.Inf(1)),
		float32(math.Inf(-1)),
		0,
		-10,
	} {
		t.Run(fmt.Sprintf("%v", bad), func(t *testing.T) {
			gotA, gotB := measure(bad)
			if gotA != wantA || gotB != wantB {
				t.Fatalf("MinCardWidth=%v produced (%+v, %+v), want default (%+v, %+v)", bad, gotA, gotB, wantA, wantB)
			}
		})
	}
}

func TestCheckboxCardDisabledTitleOutranksSupportAndMeta(t *testing.T) {
	for _, o := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%s/hc=%t", o.Mode, o.HighContrast), func(t *testing.T) {
			app := theme.NewAppearance(o)
			tok := app.Tokens()
			enabledChecked, disabledChecked := true, false
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Padding(16).Children(func() {
					checkboxcard.CheckboxCards(c, []checkboxcard.Option{
						{ID: "enabled", Label: "Desktop alerts", Description: "Immediate notifications", Meta: "Instant", Checked: &enabledChecked},
						{ID: "disabled", Label: "Mobile push", Description: "Deliver reminders away", Meta: "When away", Checked: &disabledChecked, DisabledReason: "Bind mobile device"},
					}, checkboxcard.Options{Layout: checkboxcard.List, ReduceMotion: true})
				})
			}, 560, 260)
			enabledCard := access(t, tt, "Desktop alerts").Bounds
			disabledCard := access(t, tt, "Mobile push").Bounds
			img := tt.Image()
			peakContrast := func(box ui.Rect, bg ui.Color) float64 {
				best := 1.0
				for y := int(box.Y); y < int(box.Y+box.H); y++ {
					for x := int(box.X); x < int(box.X+box.W); x++ {
						px := img.RGBAAt(x, y)
						best = max(best, theme.ContrastRatio(ui.RGB(px.R, px.G, px.B), bg))
					}
				}
				return best
			}
			// Sample the title line, description line, and trailing meta inside the disabled card.
			bgDisabled := tok.Disabled.Surface
			bgEnabled := theme.Composite(tok.Selection.Surface, tok.Surface.Canvas)
			enabledTitle := peakContrast(ui.Rect{X: enabledCard.X + 46, Y: enabledCard.Y + 14, W: 160, H: 22}, bgEnabled)
			disabledTitle := peakContrast(ui.Rect{X: disabledCard.X + 46, Y: disabledCard.Y + 14, W: 160, H: 22}, bgDisabled)
			disabledDesc := peakContrast(ui.Rect{X: disabledCard.X + 46, Y: disabledCard.Y + 38, W: 220, H: 22}, bgDisabled)
			disabledMeta := peakContrast(ui.Rect{X: disabledCard.X + disabledCard.W - 120, Y: disabledCard.Y + 14, W: 100, H: 24}, bgDisabled)
			if disabledTitle <= disabledDesc || disabledTitle <= disabledMeta {
				t.Fatalf("disabled title contrast %.2f must exceed description %.2f and meta %.2f", disabledTitle, disabledDesc, disabledMeta)
			}
			if disabledTitle >= enabledTitle {
				t.Fatalf("disabled title contrast %.2f must stay quieter than enabled title %.2f", disabledTitle, enabledTitle)
			}
		})
	}
}
