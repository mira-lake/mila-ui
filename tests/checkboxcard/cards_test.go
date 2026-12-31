package checkboxcard_test

import (
	"context"
	"fmt"
	"image/color"
	"math"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/checkboxcard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func access(t *testing.T, h *testkit.Harness, name string) ui.AccessInfo {
	t.Helper()
	return h.MustAccessByRole(ui.RoleCheckBox, name)
}

func click(t *testing.T, h *testkit.Harness, name string) {
	t.Helper()
	a := access(t, h, name)
	// Use the far edge of the full card, outside its mark and label.
	h.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W - 10, Y: a.Bounds.Y + 15})
}

func TestIndependentNativeInputCallbacksAndKeyboard(t *testing.T) {
	a := ui.NewSignal(false)
	b := ui.NewSignal(false)
	locked := ui.NewSignal(true)
	disabled := ui.NewSignal(false)
	var changes []string
	items := []checkboxcard.Option{
		{ID: "a", Label: "Alpha", Checked: a},
		{ID: "b", Label: "Beta", Checked: b},
		{ID: "locked", Label: "Locked", Checked: locked, DisabledReason: "Connect a device"},
		{ID: "nil", Label: "No value"},
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			checkboxcard.CheckboxCards(items, checkboxcard.Options{
				Label: prop.Str("Channels"),
				OnChange: func(id string, v bool) {
					changes = append(changes, id)
					if (id == "a" && v != a.Peek()) || (id == "b" && v != b.Peek()) {
						t.Fatal("callback before binding")
					}
				},
			}).Disabled(disabled)
			ui.Button("After")
		})
	}, testkit.WithSize(720, 400))

	h.MustAccessByRole(ui.RoleGroup, "Channels")
	if a.Peek() || b.Peek() || len(changes) != 0 {
		t.Fatal("render initialized values")
	}
	click(t, h, "Alpha")
	click(t, h, "Beta")
	if !a.Peek() || !b.Peek() || !access(t, h, "Alpha").Checked || !access(t, h, "Beta").Checked {
		t.Fatal("second selection replaced first")
	}
	click(t, h, "Alpha")
	if a.Peek() || !b.Peek() || len(changes) != 3 {
		t.Fatal("clear was not independent or callback repeated")
	}
	h.Key(0, ui.KeySpace)
	if !a.Peek() || len(changes) != 4 {
		t.Fatal("Space did not toggle once")
	}
	h.Key(0, ui.KeyRight)
	if !h.Focused("Alpha") || len(changes) != 4 {
		t.Fatal("checkbox used radio arrow behavior")
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("Beta") {
		t.Fatal("each checkbox must be a Tab stop")
	}
	h.Key(0, ui.KeySpace)
	if b.Peek() || len(changes) != 5 {
		t.Fatal("second keyboard toggle failed")
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("After") {
		t.Fatal("disabled and nil values kept tab stops")
	}
	for _, name := range []string{"Locked", "No value"} {
		click(t, h, name)
		if !access(t, h, name).Disabled {
			t.Fatal("not disabled")
		}
	}
	if !locked.Peek() || len(changes) != 5 || access(t, h, "Locked").Description != "Connect a device" {
		t.Fatal("disabled value or description lost")
	}
	disabled.Set(true)
	h.Frame()
	click(t, h, "Alpha")
	if !a.Peek() || len(changes) != 5 {
		t.Fatal("disabled group accepted input")
	}
	disabled.Set(false)
	h.Frame()
	click(t, h, "Alpha")
	if a.Peek() || b.Peek() {
		t.Fatal("cannot clear all")
	}
	for range 8 {
		click(t, h, "Beta")
	}
	h.Frame()
	h.Frame()
	if b.Peek() || len(changes) != 14 {
		t.Fatalf("rapid/rebuild callbacks: %v %v", b.Peek(), changes)
	}
}

func TestCheckboxCardAncestorDisableBetweenPressAndReleaseBlocksEdit(t *testing.T) {
	checked := ui.NewSignal(false)
	parentDisabled := ui.NewSignal(false)
	changes := 0
	h := testkit.New(t, func() {
		ui.Column().Disabled(parentDisabled.Get).Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			checkboxcard.CheckboxCards([]checkboxcard.Option{
				{ID: "a", Label: "Alpha", Checked: checked},
			}, checkboxcard.Options{
				Label:    prop.Str("Channels"),
				OnChange: func(string, bool) { changes++ },
			})
		})
	}, testkit.WithSize(400, 160))

	card := access(t, h, "Alpha")
	pt := ui.Point{X: card.Bounds.X + card.Bounds.W - 10, Y: card.Bounds.Y + 15}
	h.Press(pt, 0)
	parentDisabled.Set(true)
	h.Release(pt)
	h.Frame()
	if checked.Peek() || changes != 0 {
		t.Fatalf("ancestor disable during press toggled card: checked=%v changes=%d", checked.Peek(), changes)
	}
}

func TestHostRefillReorderRemovalDuplicateNamesAndInstances(t *testing.T) {
	a := ui.NewSignal(false)
	b := ui.NewSignal(true)
	other := ui.NewSignal(false)
	items := ui.NewSignalFunc([]checkboxcard.Option{
		{ID: "a", Label: "Same", Checked: a},
		{ID: "b", Label: "Same", Checked: b},
	}, func(_, _ []checkboxcard.Option) bool { return false })
	calls := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(12)).Children(func() {
			checkboxcard.CheckboxCards(items, checkboxcard.Options{OnChange: func(string, bool) { calls++ }})
			checkboxcard.CheckboxCards([]checkboxcard.Option{
				{ID: "a", Label: "Other instance", Checked: other},
			}, checkboxcard.Options{})
		})
	}, testkit.WithSize(600, 400))

	// Same-name controls remain distinct by their original IDs and bounds.
	first := access(t, h, "Same")
	h.ClickAt(ui.Point{X: first.Bounds.X + 20, Y: first.Bounds.Y + 16})
	if !a.Peek() || !b.Peek() || calls != 1 || other.Peek() {
		t.Fatal("same-name identity collided")
	}
	swapped := slices.Clone(items.Peek())
	swapped[0], swapped[1] = swapped[1], swapped[0]
	items.Set(swapped)
	h.Frame()
	h.Key(0, ui.KeySpace)
	if a.Peek() || !b.Peek() || calls != 2 {
		t.Fatal("reordering changed focused identity")
	}
	a.Set(true)
	items.Set(swapped[:1])
	h.Frame()
	if !a.Peek() || !b.Peek() || calls != 2 {
		t.Fatal("removal cleared host data")
	}
	items.Set(append(slices.Clone(items.Peek()), checkboxcard.Option{ID: "a", Label: "Renamed", Checked: a, Disabled: true}))
	h.Frame()
	if !access(t, h, "Renamed").Checked {
		t.Fatal("removed/refilled value not retained")
	}
	b.Set(false)
	h.Frame()
	if access(t, h, "Same").Checked || calls != 2 {
		t.Fatal("external refill notified or stayed stale")
	}
	windowValue := ui.NewSignal(false)
	second := testkit.New(t, func() {
		checkboxcard.CheckboxCards([]checkboxcard.Option{
			{ID: "a", Label: "Window", Checked: windowValue},
		}, checkboxcard.Options{})
	}, testkit.WithSize(400, 200))
	click(t, second, "Window")
	h.Frame()
	if !windowValue.Peek() || !a.Peek() || other.Peek() {
		t.Fatal("window values crossed")
	}
}

func TestHostCanDeclineNativeEditWithoutStartingFeedback(t *testing.T) {
	checked := ui.NewSignal(false)
	allow := false
	var changes []bool
	h := testkit.New(t, func() {
		checkboxcard.CheckboxCards([]checkboxcard.Option{
			{ID: "a", Label: "Alpha", Checked: checked},
		}, checkboxcard.Options{
			OnChange: func(id string, next bool) {
				if id != "a" || checked.Peek() != next {
					t.Fatalf("callback got (%q, %t) with host value %t", id, next, checked.Peek())
				}
				changes = append(changes, next)
				if !allow {
					checked.Set(false)
				}
			},
		})
	}, testkit.WithSize(400, 200))

	click(t, h, "Alpha")
	if checked.Peek() || access(t, h, "Alpha").Checked || len(changes) != 1 || !changes[0] {
		t.Fatalf("declined edit left host=%t, changes=%v", checked.Peek(), changes)
	}
	if h.FrameRequested() {
		t.Error("declined edit scheduled feedback frames")
	}

	allow = true
	h.Key(0, ui.KeySpace)
	if !checked.Peek() || !access(t, h, "Alpha").Checked || len(changes) != 2 || !changes[1] {
		t.Fatalf("accepted edit left host=%t, changes=%v", checked.Peek(), changes)
	}
	if !h.FrameRequested() {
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
			checked := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			var changes int
			h := testkit.New(t, func() {
				if group {
					checkboxcard.CheckboxCards([]checkboxcard.Option{
						{ID: "a", Label: "Alpha", Checked: checked},
					}, checkboxcard.Options{
						OnChange: func(string, bool) { changes++ },
					}).Disabled(disabled)
				} else {
					checkboxcard.CheckboxCards(func() []checkboxcard.Option {
						return []checkboxcard.Option{
							{ID: "a", Label: "Alpha", Checked: checked, Disabled: disabled.Get()},
						}
					}, checkboxcard.Options{
						OnChange: func(string, bool) { changes++ },
					})
				}
			}, testkit.WithSize(400, 200))

			h.Key(0, ui.KeyTab)
			if !h.Focused("Alpha") {
				t.Fatal("card never took keyboard focus")
			}
			disabled.Set(true)
			h.Key(0, ui.KeySpace)
			h.Frame()
			card := access(t, h, "Alpha")
			if checked.Peek() || card.Checked || !card.Disabled || card.Focused || changes != 0 {
				t.Fatalf("disabled card left host=%t, changes=%d, access=%+v", checked.Peek(), changes, card)
			}
		})
	}
}

func TestActualParentWidthAndLongContent(t *testing.T) {
	for _, layout := range []checkboxcard.Layout{checkboxcard.Grid, checkboxcard.List} {
		a := ui.NewSignal(true)
		b := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(230), s.Padding(12)).Children(func() {
				checkboxcard.CheckboxCards([]checkboxcard.Option{
					{ID: "a", Label: "较长的渠道名称自然换行", Description: "在实际父容器很窄时，这段详细说明也应完整可读。", Meta: "每天一次的汇总", Icon: icons.Mail(), Checked: a},
					{ID: "b", Label: "Other", Checked: b},
				}, checkboxcard.Options{Layout: layout})
			})
		}, testkit.WithSize(900, 800))

		first, second := access(t, h, "较长的渠道名称自然换行"), access(t, h, "Other")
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
	a := ui.NewSignal(true)
	b := ui.NewSignal(false)
	reduced := ui.NewSignal(false)
	hidden := ui.NewSignal(false)
	mounted := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Hidden(hidden.Get).Children(func() {
			ui.Show(mounted, func() {
				theme.WithReducedMotion(reduced, func() {
					checkboxcard.CheckboxCards([]checkboxcard.Option{
						{ID: "a", Label: "Alpha", Checked: a},
						{ID: "b", Label: "Beta", Checked: b},
					}, checkboxcard.Options{})
				})
			})
		})
	}, testkit.WithSize(600, 250), testkit.WithMode(theme.AppearanceLight))

	first, second := access(t, h, "Alpha").Bounds, access(t, h, "Beta").Bounds
	edge := func(rect ui.Rect) s.Color {
		// Center of the top border, away from mark and focus ring.
		p := h.Image().RGBAAt(int(rect.X+rect.W/2), int(rect.Y))
		return s.RGBA(p.R, p.G, p.B, float32(p.A)/255)
	}
	initialA, initialB := edge(first), edge(second)
	// The availability probe publishes its first paint after the frame.
	if h.FrameRequested() && !h.Animating() {
		h.Frame()
	}
	if h.FrameRequested() {
		t.Fatal("initial values animate on mount")
	}
	click(t, h, "Beta")
	h.AssertBudget("card-transition-pure-paint", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		h.Advance(60 * time.Millisecond)
		h.Frame()
	})
	tok := h.Tokens().Peek()
	middle := edge(second)
	if edge(first) != initialA || middle == initialA || middle == tok.Border.Strong || middle == initialB {
		t.Fatalf("expected only the second edge to interpolate: first=%v second=%v checked=%v hovered=%v rest=%v", edge(first), middle, initialA, tok.Border.Strong, initialB)
	}
	click(t, h, "Beta")
	interrupted := edge(second)
	if interrupted == initialA || interrupted == tok.Border.Strong || interrupted == initialB {
		t.Fatalf("interruption jumped to an endpoint: got=%v checked=%v hovered=%v rest=%v", interrupted, initialA, tok.Border.Strong, initialB)
	}
	h.Advance(time.Second)
	if edge(second) != tok.Border.Strong || h.FrameRequested() {
		t.Fatalf("clear transition did not settle to hovered unchecked edge: got=%v want=%v pending=%v", edge(second), tok.Border.Strong, h.FrameRequested())
	}
	h.MoveTo(ui.Point{X: 2, Y: 2})
	if edge(second) != initialB {
		t.Fatal("clear transition did not return to resting edge after pointer left")
	}
	click(t, h, "Beta")
	h.Advance(time.Second)
	if edge(first) != initialA || edge(second) != initialA {
		t.Fatal("both selected edges did not remain on their own cards")
	}
	if access(t, h, "Alpha").Bounds != first || access(t, h, "Beta").Bounds != second {
		t.Fatal("selection moved cards")
	}
	reduced.Set(true)
	h.Frame()
	click(t, h, "Alpha")
	if edge(first) != tok.Border.Strong || h.FrameRequested() {
		t.Fatal("explicit reduced motion did not snap")
	}
	h.MoveTo(ui.Point{X: 2, Y: 2})
	if edge(first) != initialB {
		t.Fatal("explicit reduced motion did not return to resting edge")
	}
	reduced.Set(false)
	h.SetPreferences(ui.Preferences{ReduceMotion: true})
	h.Frame()
	click(t, h, "Beta")
	if h.FrameRequested() {
		t.Fatal("system reduction did not snap")
	}
	h.SetPreferences(ui.Preferences{})
	h.Frame()
	click(t, h, "Alpha")
	hidden.Set(true)
	h.Frame()
	h.Advance(20 * time.Millisecond)
	if h.FrameRequested() {
		t.Fatal("hidden cards kept refreshing")
	}
	hidden.Set(false)
	h.Frame()
	click(t, h, "Beta")
	if !h.FrameRequested() {
		t.Fatal("no active feedback before unmount")
	}
	mounted.Set(false)
	h.Frame()
	if h.FrameRequested() {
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
			checked := ui.NewSignal(true)
			other := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
					checkboxcard.CheckboxCards([]checkboxcard.Option{
						{ID: "alpha", Label: "Alpha", Checked: checked},
						{ID: "beta", Label: "Beta", Checked: other},
					}, checkboxcard.Options{})
				})
			}, testkit.WithSize(440, 160), testkit.WithAppearanceOptions(o), testkit.WithReduceMotion(true))

			tok := h.Tokens().Peek()
			r := access(t, h, "Alpha").Bounds
			b := access(t, h, "Beta").Bounds
			assertPixel := func(name string, x, y float32, c s.Color) {
				t.Helper()
				want := color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
				got := h.Image().RGBAAt(int(x), int(y))
				// The software rasterizer can round source-over blending by one byte.
				dr, dg, db := int(got.R)-int(want.R), int(got.G)-int(want.G), int(got.B)-int(want.B)
				if got.A != want.A || max(dr, dg, db) > 1 || min(dr, dg, db) < -1 {
					t.Errorf("%s = %v, want %v", name, got, want)
				}
			}
			assertPixel("unchecked edge", b.X+b.W/2, b.Y, tok.Border.Control)
			assertPixel("checked edge", r.X+r.W/2, r.Y, tok.Selection.Border)
			assertPixel("checked face", r.X+r.W/2, r.Y+8, theme.Composite(tok.Selection.Surface, tok.Surface.Canvas))
			pt := ui.Point{X: r.X + r.W/2, Y: r.Y + 8}
			h.MoveTo(pt)
			assertPixel("checked hover", pt.X, pt.Y, theme.Composite(tok.Selection.SurfaceHover, tok.Surface.Canvas))
			h.Press(pt, 0)
			assertPixel("checked press", pt.X, pt.Y, theme.Composite(tok.Selection.SurfacePressed, tok.Surface.Canvas))
			h.Release(pt)
			if checked.Peek() || other.Peek() {
				t.Fatal("activation did not toggle only the pressed card")
			}
		})
	}
}

func TestCheckboxCardsRejectsNonFiniteMinCardWidth(t *testing.T) {
	measure := func(minWidth float32) (ui.Rect, ui.Rect) {
		a := ui.NewSignal(true)
		b := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Padding(16)).Children(func() {
				checkboxcard.CheckboxCards([]checkboxcard.Option{
					{ID: "a", Label: "Alpha", Description: "First option", Checked: a},
					{ID: "b", Label: "Beta", Description: "Second option", Checked: b},
				}, checkboxcard.Options{Label: prop.Str("Channels"), MinCardWidth: minWidth})
			})
		}, testkit.WithSize(460, 260), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		return access(t, h, "Alpha").Bounds, access(t, h, "Beta").Bounds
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
			enabledChecked := ui.NewSignal(true)
			disabledChecked := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
					checkboxcard.CheckboxCards([]checkboxcard.Option{
						{ID: "enabled", Label: "Desktop alerts", Description: "Immediate notifications", Meta: "Instant", Checked: enabledChecked},
						{ID: "disabled", Label: "Mobile push", Description: "Deliver reminders away", Meta: "When away", Checked: disabledChecked, DisabledReason: "Bind mobile device"},
					}, checkboxcard.Options{Layout: checkboxcard.List})
				})
			}, testkit.WithSize(560, 260), testkit.WithAppearanceOptions(o), testkit.WithReduceMotion(true))

			tok := h.Tokens().Peek()
			enabledCard := access(t, h, "Desktop alerts").Bounds
			disabledCard := access(t, h, "Mobile push").Bounds
			img := h.Image()
			peakContrast := func(box ui.Rect, bg s.Color) float64 {
				best := 1.0
				for y := int(box.Y); y < int(box.Y+box.H); y++ {
					for x := int(box.X); x < int(box.X+box.W); x++ {
						px := img.RGBAAt(x, y)
						best = max(best, theme.ContrastRatio(s.RGB(px.R, px.G, px.B), bg))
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
			reasonRect := h.MustFind("Bind mobile device")
			disabledReason := peakContrast(reasonRect, bgDisabled)
			if disabledTitle <= disabledDesc || disabledTitle <= disabledMeta {
				t.Fatalf("disabled title contrast %.2f must exceed description %.2f and meta %.2f", disabledTitle, disabledDesc, disabledMeta)
			}
			if disabledTitle >= enabledTitle {
				t.Fatalf("disabled title contrast %.2f must stay quieter than enabled title %.2f", disabledTitle, enabledTitle)
			}
			if disabledReason < theme.ContrastNormalText {
				t.Fatalf("disabled reason contrast %.2f < %.1f AA minimum", disabledReason, theme.ContrastNormalText)
			}
		})
	}
}

func TestCheckboxCardUnselectedHoverStaysQuieterThanSelected(t *testing.T) {
	colorDist := func(a color.RGBA, b s.Color) int {
		dr := int(a.R) - int(b.R)
		dg := int(a.G) - int(b.G)
		db := int(a.B) - int(b.B)
		return dr*dr + dg*dg + db*db
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			tok := theme.Resolve(mode, false)
			sel := ui.NewSignal(true)
			unsel := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Padding(16),
					s.Background(tok.Surface.Canvas),
				).Children(func() {
					checkboxcard.CheckboxCards([]checkboxcard.Option{
						{ID: "a", Label: "Desktop", Checked: sel},
						{ID: "b", Label: "Email", Checked: unsel},
					}, checkboxcard.Options{Label: prop.Str("Channels"), Layout: checkboxcard.List})
				})
			}, testkit.WithSize(460, 220), testkit.WithMode(mode), testkit.WithReduceMotion(true))

			selBox := access(t, h, "Desktop").Bounds
			hovBox := access(t, h, "Email").Bounds
			h.MoveTo(ui.Point{X: hovBox.X + hovBox.W/2, Y: hovBox.Y + hovBox.H/2})
			h.Frame()

			img := h.Image()
			selFace := img.RGBAAt(int(selBox.X+selBox.W/2), int(selBox.Y+8))
			hovFace := img.RGBAAt(int(hovBox.X+hovBox.W/2), int(hovBox.Y+8))
			if colorDist(hovFace, tok.Surface.Canvas) >= colorDist(selFace, tok.Surface.Canvas) {
				t.Fatalf("hovered unselected face %v must stay quieter from canvas %v than selected face %v",
					hovFace, tok.Surface.Canvas, selFace)
			}
			if mode == theme.AppearanceBlack && colorDist(hovFace, tok.Surface.Canvas) == 0 {
				t.Fatalf("hovered unselected face %v must differ from the resting canvas", hovFace)
			}
			selEdge := img.RGBAAt(int(selBox.X+selBox.W/2), int(selBox.Y))
			hovEdge := img.RGBAAt(int(hovBox.X+hovBox.W/2), int(hovBox.Y))
			wantEdge := color.RGBA{R: tok.Border.Strong.R, G: tok.Border.Strong.G, B: tok.Border.Strong.B, A: 255}
			if hovEdge != wantEdge {
				t.Fatalf("hovered unselected border = %v, want %v", hovEdge, wantEdge)
			}
			if colorDist(hovEdge, tok.Surface.Canvas) >= colorDist(selEdge, tok.Surface.Canvas) {
				t.Fatalf("hovered unselected border %v must stay quieter than selected border %v", hovEdge, selEdge)
			}
			if mode == theme.AppearanceBlack {
				h.Press(hovBox.Center(), 0)
				h.Frame()
				pressFace := h.Image().RGBAAt(int(hovBox.X+hovBox.W/2), int(hovBox.Y+8))
				h.Release(hovBox.Center())
				if d := colorDist(pressFace, tok.Surface.Canvas); d == 0 || d >= colorDist(selFace, tok.Surface.Canvas) {
					t.Fatalf("pressed face %v must differ from canvas %v and stay quieter than selected face %v", pressFace, tok.Surface.Canvas, selFace)
				}
			}
		})
	}
}

func TestCheckboxCardsDisabledContractAndScopedMotion(t *testing.T) {
	checked := ui.NewSignal(false)
	fires := 0
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			return checkboxcard.CheckboxCards([]checkboxcard.Option{
				{ID: "alpha", Label: "Alpha", Checked: checked},
			}, checkboxcard.Options{
				Label:    prop.Str("Modes"),
				OnChange: func(string, bool) { fires++ },
			})
		},
		Trigger: func(h *testkit.Harness) { click(t, h, "Alpha") },
		Fires:   func() int { return fires },
	})

	redFn := ui.NewSignal(false)
	checked2 := ui.NewSignal(false)
	changes := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360), s.Padding(16)).Children(func() {
			theme.WithReducedMotion(redFn, func() {
				checkboxcard.CheckboxCards([]checkboxcard.Option{
					{ID: "alpha", Label: "Alpha", Checked: checked2},
				}, checkboxcard.Options{
					Label:    prop.Str("Modes"),
					OnChange: func(string, bool) { changes++ },
				})
			})
		})
	}, testkit.WithSize(400, 180))

	click(t, h, "Alpha")
	if !checked2.Peek() || changes != 1 || !h.FrameRequested() {
		t.Fatalf("Alpha did not animate with scoped reduced motion off: checked=%v changes=%d pending=%v", checked2.Peek(), changes, h.FrameRequested())
	}
	h.Advance(300 * time.Millisecond)

	redFn.Set(true)
	h.Frame()
	click(t, h, "Alpha")
	if checked2.Peek() || changes != 2 || h.FrameRequested() {
		t.Fatalf("Alpha with scoped reduced motion on: checked=%v changes=%d pending=%v", checked2.Peek(), changes, h.FrameRequested())
	}
}

func TestCheckboxCardsReadOnlyBoolReadersAreDisabledAndNonTabbable(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := ui.NewSignal(true)
		memo := ui.NewMemo(func() bool { return source.Get() })
		asyncKey := ui.NewSignal(1)
		var asyncVal *ui.Async[bool]
		var typedNil *ui.Signal[bool]
		writable := ui.NewSignal(false)
		changes := 0

		h := testkit.New(t, func() {
			asyncVal = ui.NewAsync(asyncKey.Get, func(_ context.Context, k int) (bool, error) {
				return k%2 == 1, nil
			})
			ui.Column().Style(s.Width(420), s.Padding(16)).Children(func() {
				checkboxcard.CheckboxCards([]checkboxcard.Option{
					{ID: "memo", Label: "Memo Card", Checked: memo},
					{ID: "async", Label: "Async Card", Checked: asyncVal},
					{ID: "nil", Label: "Nil Card", Checked: typedNil},
					{ID: "rw", Label: "Writable Card", Checked: writable},
				}, checkboxcard.Options{
					Label:    prop.Str("Cards"),
					Layout:   checkboxcard.List,
					OnChange: func(string, bool) { changes++ },
				})
			})
		}, testkit.WithSize(460, 380))

		synctest.Wait()
		h.Frame()

		for _, name := range []string{"Memo Card", "Async Card", "Nil Card"} {
			a := access(t, h, name)
			if a.Role != ui.RoleCheckBox || !a.Disabled || a.Focusable {
				t.Fatalf("%s read-only access = %+v, want disabled non-focusable card", name, a)
			}
			click(t, h, name)
			h.Key(0, ui.KeySpace)
		}
		if !access(t, h, "Memo Card").Checked || !access(t, h, "Async Card").Checked || access(t, h, "Nil Card").Checked {
			t.Fatalf("read-only card checked states wrong: memo=%v async=%v nil=%v",
				access(t, h, "Memo Card").Checked, access(t, h, "Async Card").Checked, access(t, h, "Nil Card").Checked)
		}

		source.Set(false)
		h.Frame()
		if access(t, h, "Memo Card").Checked || !access(t, h, "Memo Card").Disabled {
			t.Fatal("Memo Card did not stay live-synced and disabled after source update")
		}

		h.Key(0, ui.KeyTab)
		w := access(t, h, "Writable Card")
		if !w.Focused || w.Disabled {
			t.Fatalf("Tab did not skip read-only cards to Writable Card: %+v", w)
		}
		h.Key(0, ui.KeySpace)
		if !writable.Peek() || changes != 1 {
			t.Fatalf("Writable Card did not toggle once: checked=%v changes=%d", writable.Peek(), changes)
		}
	})
}

func TestCheckboxCardsOffElementAbortedReleaseDoesNotBlockNextSpace(t *testing.T) {
	parentDis := ui.NewSignal(false)
	checked := ui.NewSignal(false)
	changes := 0

	h := testkit.New(t, func() {
		ui.Column().Disabled(parentDis.Get).Style(s.Width(320), s.Height(200), s.Padding(16)).Children(func() {
			checkboxcard.CheckboxCards([]checkboxcard.Option{
				{ID: "card", Label: "Sync", Checked: checked},
			}, checkboxcard.Options{
				Label:    prop.Str("Prefs"),
				Layout:   checkboxcard.List,
				OnChange: func(string, bool) { changes++ },
			})
		})
	}, testkit.WithSize(360, 220))

	a := access(t, h, "Sync")
	inside := ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2}
	outside := ui.Point{X: 350, Y: 210}

	h.Press(inside, 0)
	parentDis.Set(true)
	h.Release(outside)
	if checked.Peek() || changes != 0 {
		t.Fatalf("aborted off-element release mutated card: checked=%v changes=%d", checked.Peek(), changes)
	}

	parentDis.Set(false)
	h.Key(0, ui.KeyTab)
	if !access(t, h, "Sync").Focused {
		t.Fatal("Tab did not focus re-enabled card")
	}
	h.Key(0, ui.KeySpace)
	if !checked.Peek() || changes != 1 {
		t.Fatalf("first Space after off-element aborted release failed: checked=%v changes=%d", checked.Peek(), changes)
	}
}

func TestCheckboxCardsMemoFollowsEqualListSourceSwitch(t *testing.T) {
	a, b := ui.NewSignal(false), ui.NewSignal(false)
	items := []checkboxcard.Option{
		{ID: "a", Label: "Alpha", Checked: a},
		{ID: "b", Label: "Beta", Checked: b},
	}
	first := ui.NewSignalFunc(items, slices.Equal)
	second := ui.NewSignalFunc(slices.Clone(items), slices.Equal)
	source := ui.NewSignal(first)
	var changes []string
	h := testkit.New(t, func() {
		options := ui.NewMemoFunc(func() []checkboxcard.Option { return source.Get().Get() }, slices.Equal)
		checkboxcard.CheckboxCards(options, checkboxcard.Options{
			OnChange: func(id string, checked bool) { changes = append(changes, id) },
		})
	})

	click(t, h, "Alpha")
	source.Set(second)
	h.Frame()
	first.Set(nil)
	next := slices.Clone(items)
	next[0].Label = "Renamed"
	next[0].Icon = icons.Bell()
	next[0].Description = "Live alerts"
	next[0].Meta = "Included"
	second.Set(next)
	h.Frame()
	card := access(t, h, "Renamed")
	if !card.Checked || !card.Focused || card.Description != "Live alerts; Included" || !h.HasText("Included") {
		t.Fatalf("renamed card did not follow source switch: %+v", card)
	}

	next = slices.Clone(next)
	next[0].Icon, next[0].Description, next[0].Meta = nil, "", ""
	next[0].DisabledReason = "Offline"
	second.Set(next)
	h.Frame()
	click(t, h, "Renamed")
	card = access(t, h, "Renamed")
	if !card.Disabled || !card.Checked || card.Description != "Offline" || !h.HasText("Offline") || h.HasText("Included") {
		t.Fatalf("renamed card kept stale content or accepted a disabled edit: %+v", card)
	}
	click(t, h, "Beta")
	if !a.Peek() || !b.Peek() || !slices.Equal(changes, []string{"a", "b"}) {
		t.Fatalf("selection after source switch = %t, %t, changes %v", a.Peek(), b.Peek(), changes)
	}

	c := ui.NewSignal(false)
	second.Set(append(next, checkboxcard.Option{ID: "c", Label: "Gamma", Checked: c}))
	h.Frame()
	click(t, h, "Gamma")
	if !c.Peek() || !slices.Equal(changes, []string{"a", "b", "c"}) {
		t.Fatalf("added card checked=%t, changes %v", c.Peek(), changes)
	}
	second.Set(nil)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleCheckBox, ""); ok || !a.Peek() || !b.Peek() || !c.Peek() || len(changes) != 3 {
		t.Fatalf("clearing the new list left cards or changed the host: %t, %t, %t, changes %v", a.Peek(), b.Peek(), c.Peek(), changes)
	}
}

func TestCheckboxCardsAsyncOptions(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		reply := make(chan []checkboxcard.Option, 1)
		checked := ui.NewSignal(true)
		var changes []string
		h := testkit.New(t, func() {
			items := ui.NewAsync(nil, func(context.Context, int) ([]checkboxcard.Option, error) {
				return <-reply, nil
			})
			checkboxcard.CheckboxCards(items, checkboxcard.Options{
				OnChange: func(id string, checked bool) { changes = append(changes, id) },
			})
		})

		reply <- []checkboxcard.Option{{ID: "a", Label: "Alpha", Checked: checked}}
		synctest.Wait()
		h.Frame()
		if !access(t, h, "Alpha").Checked || len(changes) != 0 {
			t.Fatalf("loading changed the initial selection: %v", changes)
		}
		click(t, h, "Alpha")
		if checked.Peek() || !slices.Equal(changes, []string{"a"}) {
			t.Fatalf("first edit checked=%t, changes %v", checked.Peek(), changes)
		}
	})
}

func TestCheckboxCardsReplaceOwnerDuringPress(t *testing.T) {
	a, b := ui.NewSignal(false), ui.NewSignal(true)
	row := func(v ui.Reader[bool]) []checkboxcard.Option {
		return []checkboxcard.Option{{ID: "a", Label: "Alpha", Checked: v}}
	}
	options := ui.NewSignalFunc(row(a), nil)
	var changes []bool
	h := testkit.New(t, func() {
		checkboxcard.CheckboxCards(options, checkboxcard.Options{
			OnChange: func(_ string, v bool) { changes = append(changes, v) },
		})
	})
	pt := access(t, h, "Alpha").Bounds.Center()
	h.Press(pt, 0)
	options.Set(row(b))
	h.Release(pt)
	card := access(t, h, "Alpha")
	if a.Peek() || !b.Peek() || !card.Checked || len(changes) != 0 {
		t.Fatalf("release after switch: old %t, new %t, checked %t, changes %v", a.Peek(), b.Peek(), card.Checked, changes)
	}
	click(t, h, "Alpha")
	if a.Peek() || b.Peek() || !slices.Equal(changes, []bool{false}) {
		t.Fatalf("new edit: old %t, new %t, changes %v", a.Peek(), b.Peek(), changes)
	}
}

func TestCheckboxCardsChangeWritability(t *testing.T) {
	v := ui.NewSignal(true)
	var on, off *ui.Memo[bool]
	options := ui.NewSignalFunc([]checkboxcard.Option{{ID: "a", Label: "Alpha"}}, nil)
	changes := 0
	h := testkit.New(t, func() {
		on = ui.NewMemo(v.Get)
		off = ui.NewMemo(func() bool { return !v.Get() })
		checkboxcard.CheckboxCards(options, checkboxcard.Options{
			OnChange: func(string, bool) { changes++ },
		})
	})
	for _, value := range []ui.Reader[bool]{on, off, v} {
		options.Set([]checkboxcard.Option{{ID: "a", Label: "Alpha", Checked: value}})
		h.Frame()
		card := access(t, h, "Alpha")
		if card.Checked != value.Peek() || card.Disabled != (value != v) || changes != 0 {
			t.Errorf("binding %T: checked %t, disabled %t, changes %d", value, card.Checked, card.Disabled, changes)
		}
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("Alpha") {
		t.Fatal("writable card did not enter Tab order")
	}
	h.Key(0, ui.KeySpace)
	if v.Peek() || changes != 1 {
		t.Fatalf("Space set %t, changes %d", v.Peek(), changes)
	}
}

func TestCheckboxCardsFirstClickAfterParentEnables(t *testing.T) {
	checked, disabled := ui.NewSignal(false), ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Disabled(disabled).Children(func() {
			checkboxcard.CheckboxCards([]checkboxcard.Option{
				{ID: "a", Label: "Alpha", Checked: checked},
			}, checkboxcard.Options{})
		})
	})
	pt := access(t, h, "Alpha").Bounds.Center()
	disabled.Set(false)
	h.ClickAt(pt)
	if !checked.Peek() {
		t.Fatal("re-enabled card rejected its first click")
	}
}

func TestCardReleaseAfterCaptureSteal(t *testing.T) {
	a, b := ui.NewSignal(false), ui.NewSignal(false)
	calls := 0
	h := testkit.New(t, func() {
		checkboxcard.CheckboxCards([]checkboxcard.Option{{ID: "a", Label: "Alpha", Checked: a}, {ID: "b", Label: "Beta", Checked: b}}, checkboxcard.Options{OnChange: func(string, bool) { calls++ }})
	}, testkit.WithSize(440, 220))
	pa, pb := access(t, h, "Alpha").Bounds.Center(), access(t, h, "Beta").Bounds.Center()
	h.Press(pa, 0)
	h.PressButton(pb, 1, 1)
	h.Release(pb)
	h.ReleaseButton(pb, 1)
	if a.Peek() || b.Peek() || calls != 0 {
		t.Fatalf("stolen press changed selection %v %v, calls %d", a.Peek(), b.Peek(), calls)
	}
	h.MustFocus("Beta")
	h.Key(0, ui.KeySpace)
	if !b.Peek() || calls != 1 {
		t.Fatal("fresh Space did not toggle Beta")
	}
}

func TestVerticalPanAcrossTallCard(t *testing.T) {
	checked := ui.NewSignal(false)
	scroll := ui.NewScrollState()
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Size(180, 220)).TrackScroll(scroll).Children(func() {
			ui.Column().Style(s.Width(180), s.Height(640)).Children(func() {
				checkboxcard.CheckboxCards([]checkboxcard.Option{{ID: "a", Label: "First", Description: "One\nTwo\nThree\nFour\nFive\nSix\nSeven\nEight\nNine\nTen", Checked: checked}}, checkboxcard.Options{})
			})
		})
	}, testkit.WithSize(240, 300))
	r := access(t, h, "First").Bounds
	if r.H < r.W {
		t.Fatalf("short card %v", r)
	}
	p := ui.Point{X: r.Center().X, Y: r.Y + 150}
	h.FingerDown(p)
	h.FingerUp(p)
	if !checked.Peek() {
		t.Fatal("tap did not toggle the card")
	}
	checked.Set(false)
	h.Frame()
	h.FingerDown(p)
	p.Y -= 25
	h.FingerMove(p)
	p.Y -= 41
	h.FingerMove(p)
	h.FingerUp(p)
	if checked.Peek() || scroll.Y() <= 0 {
		t.Fatalf("checked=%v scroll=%v", checked.Peek(), scroll.Y())
	}
}

func TestCardSuppressedRelease(t *testing.T) {
	for _, mode := range []string{"overlay", "ignore", "disable", "outside"} {
		t.Run(mode, func(t *testing.T) {
			checked, suppress := ui.NewSignal(false), ui.NewSignal(false)
			h := testkit.New(t, func() {
				host := ui.Column().Style(s.Width(220))
				host.Disabled(func() bool { return mode == "disable" && suppress.Get() })
				host.IgnoreInput(func() bool { return mode == "ignore" && suppress.Get() })
				host.Children(func() {
					checkboxcard.CheckboxCards([]checkboxcard.Option{{ID: "a", Label: "Alpha", Checked: checked}}, checkboxcard.Options{})
				})
				ui.Box().Style(s.Position(s.Absolute), s.Insets(0)).OnClick(func() {}).Hidden(func() bool { return mode != "overlay" || !suppress.Get() })
			}, testkit.WithSize(440, 220))
			p := access(t, h, "Alpha").Bounds.Center()
			h.Press(p, 0)
			suppress.Set(true)
			h.Frame()
			if mode == "outside" {
				outside := ui.Point{X: 400, Y: 180}
				h.MoveTo(outside)
				h.Release(outside)
			} else {
				h.Release(p)
			}
			if checked.Peek() {
				t.Fatal("suppressed release toggled the card")
			}
			suppress.Set(false)
			h.Frame()
			h.ClickAt(p)
			if !checked.Peek() {
				t.Fatal("new click was blocked")
			}
		})
	}
}

func TestDisabledCardsKeepTabPosition(t *testing.T) {
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.Button("Before")
			checkboxcard.CheckboxCards([]checkboxcard.Option{
				{ID: "mail", Label: "Mail", Checked: ui.NewSignal(false)},
			}, checkboxcard.Options{Label: prop.Str("Channels")}).Disabled(true)
			ui.Button("Settings")
			ui.Button("After")
		})
	}, testkit.WithSize(360, 280))
	h.MustFocus("Settings")
	click(t, h, "Mail")
	if !h.Focused("Settings") {
		t.Fatal("disabled card cleared focus")
	}
	r := access(t, h, "Mail").Bounds
	h.ClickAt(ui.Point{X: r.X + 0.5, Y: r.Y + r.H/2})
	h.Key(0, ui.KeyTab)
	if !h.Focused("After") {
		t.Fatal("clicking a disabled card broke Tab traversal")
	}
}

func TestUnavailableCardKeepsFocus(t *testing.T) {
	active := ui.NewSignal(false)
	locked := ui.NewSignal(false)
	readOnly := ui.NewMemo(locked.Get)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			checkboxcard.CheckboxCards([]checkboxcard.Option{
				{ID: "active", Label: "Active", Checked: active},
				{ID: "disabled", Label: "Disabled", Checked: locked, Disabled: true},
				{ID: "reason", Label: "Restricted", Checked: locked, DisabledReason: "Requires access"},
				{ID: "readonly", Label: "Read only", Checked: readOnly},
				{ID: "missing", Label: "Missing"},
			}, checkboxcard.Options{Label: prop.Str("Channels"), Layout: checkboxcard.List})
			ui.Button("After")
		})
	}, testkit.WithSize(360, 450), testkit.WithReduceMotion(true))
	h.MustFind("Requires access")
	for _, label := range []string{"Disabled", "Restricted", "Read only", "Missing"} {
		h.MustFocus("Active")
		card := access(t, h, label)
		p := card.Bounds.Center()
		before := testkit.CropRGBA(h.Image(), card.Bounds)
		h.MoveTo(p)
		hover := testkit.CropRGBA(h.Image(), card.Bounds)
		h.Press(p, 0)
		pressed := testkit.CropRGBA(h.Image(), card.Bounds)
		if !testkit.ImagesEqual(before, hover) || !testkit.ImagesEqual(before, pressed) {
			t.Errorf("%s showed hover or press feedback", label)
		}
		h.Release(p)
		if !h.Focused("Active") || active.Peek() || locked.Peek() || !card.Disabled || card.Focusable {
			t.Errorf("%s disturbed the active card or accepted input", label)
		}
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("After") {
		t.Fatal("Tab did not skip all unavailable cards")
	}
}
