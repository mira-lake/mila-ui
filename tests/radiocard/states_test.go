package radiocard_test

import (
	"fmt"
	"image/color"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/radiocard"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRadioCardsOptionDisabledBeforeRelease(t *testing.T) {
	selected := ui.NewSignal("a")
	var changes []string
	accept := false
	options := ui.NewSignalFunc([]radiocard.Option{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
	}, slices.Equal)

	h := testkit.New(t, func() {
		radiocard.RadioCards(selected, options, radiocard.Options{
			Label: prop.Str("Plan"),
			OnChange: func(id string) {
				if selected.Peek() != id {
					t.Fatalf("callback ran before the binding updated: selected %q, callback %q", selected.Peek(), id)
				}
				changes = append(changes, id)
				if !accept {
					selected.Set("a")
				}
			},
		})
	}, testkit.WithSize(460, 150))

	b := radioMotionBounds(t, h, "Beta")
	pt := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	h.Press(pt, 0)

	// Availability can change before the release.
	next := slices.Clone(options.Peek())
	next[1].DisabledReason = "No longer available"
	options.Set(next)
	h.Release(pt)

	info := h.MustAccessByRole(ui.RoleRadio, "Beta")
	if selected.Peek() != "a" || len(changes) != 0 || !info.Disabled || info.Checked {
		t.Fatalf("disabled option accepted release: selected %q, callbacks %v, radio %+v", selected.Peek(), changes, info)
	}

	next = slices.Clone(options.Peek())
	next[1].DisabledReason = ""
	options.Set(next)
	h.Frame()

	h.MustClick("Beta")
	h.Frame()
	info = h.MustAccessByRole(ui.RoleRadio, "Beta")
	if selected.Peek() != "a" || !slices.Equal(changes, []string{"b"}) || info.Checked || !h.Focused("Beta") {
		t.Fatalf("host rejection did not preserve the model and focus: selected %q, callbacks %v, radio %+v", selected.Peek(), changes, info)
	}

	accept = true
	h.Key(0, ui.KeySpace)
	if selected.Peek() != "b" || !slices.Equal(changes, []string{"b", "b"}) {
		t.Fatalf("re-enabled option failed to accept Space: selected %q, callbacks %v", selected.Peek(), changes)
	}
}

func TestDisabledSelectionKeepsItsMarkWithoutAnActiveAccent(t *testing.T) {
	for _, o := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		name := string(o.Mode)
		if o.HighContrast {
			name += "-high-contrast"
		}
		t.Run(name, func(t *testing.T) {
			tok := theme.Resolve(o.Mode, o.HighContrast)
			selected := ui.NewSignal("a")
			disabled := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
					radiocard.RadioCards(selected, []radiocard.Option{
						{ID: "a", Label: "Alpha"},
						{ID: "b", Label: "Beta"},
					}, radiocard.Options{Label: prop.Str("Plan")}).Disabled(disabled)
				})
			}, testkit.WithSize(460, 150), testkit.WithAppearanceOptions(o), testkit.WithReduceMotion(true))

			r := radioMotionBounds(t, h, "Alpha")
			b := radioMotionBounds(t, h, "Beta")
			check := func(label string, x, y float32, c s.Color) {
				t.Helper()
				want := color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
				got := h.Image().RGBAAt(int(x), int(y))
				dr, dg, db := int(got.R)-int(want.R), int(got.G)-int(want.G), int(got.B)-int(want.B)
				if got.A != want.A || max(dr, dg, db) > 1 || min(dr, dg, db) < -1 {
					t.Errorf("%s = %v, want %v", label, got, want)
				}
			}
			check("unselected edge", b.X+b.W/2, b.Y, tok.Border.Control)
			check("selected edge", r.X+r.W/2, r.Y, tok.Selection.Border)
			check("selected face", r.X+r.W/2, r.Y+8, theme.Composite(tok.Selection.Surface, tok.Surface.Canvas))

			disabled.Set(true)
			h.Frame()
			check("disabled edge", r.X+r.W/2, r.Y, theme.Composite(tok.Disabled.Border, tok.Disabled.Surface))
			check("disabled mark", r.X+25, r.Y+27, tok.Disabled.Icon)
			info := h.MustAccessByRole(ui.RoleRadio, "Alpha")
			if !info.Disabled || !info.Checked {
				t.Fatal("disabled presentation erased checked semantics")
			}
			h.MustClick("Beta")
			if selected.Peek() != "a" {
				t.Fatal("disabled card group accepted a new choice")
			}
		})
	}
}

func TestRadioCardDisabledTitleOutranksSupportAndMeta(t *testing.T) {
	for _, o := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%s/hc=%t", o.Mode, o.HighContrast), func(t *testing.T) {
			tok := theme.Resolve(o.Mode, o.HighContrast)
			selected := ui.NewSignal("a")
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
					radiocard.RadioCards(selected, []radiocard.Option{
						{ID: "a", Label: "Desktop plan", Description: "Immediate notifications", Meta: "Included"},
						{ID: "b", Label: "Mobile push", Description: "Deliver reminders away", Meta: "Locked", DisabledReason: "Bind mobile device"},
					}, radiocard.Options{Layout: radiocard.List})
				})
			}, testkit.WithSize(560, 260), testkit.WithAppearanceOptions(o), testkit.WithReduceMotion(true))

			enabledCard := radioMotionBounds(t, h, "Desktop plan")
			disabledCard := radioMotionBounds(t, h, "Mobile push")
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
			bgDisabled := tok.Disabled.Surface
			bgEnabled := theme.Composite(tok.Selection.Surface, tok.Surface.Canvas)
			enabledTitle := peakContrast(ui.Rect{X: enabledCard.X + 44, Y: enabledCard.Y + 14, W: 160, H: 22}, bgEnabled)
			disabledTitle := peakContrast(ui.Rect{X: disabledCard.X + 44, Y: disabledCard.Y + 14, W: 160, H: 22}, bgDisabled)
			disabledDesc := peakContrast(ui.Rect{X: disabledCard.X + 44, Y: disabledCard.Y + 38, W: 220, H: 22}, bgDisabled)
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

func TestRadioCardHoverStaysQuieterThanSelected(t *testing.T) {
	colorDist := func(a color.RGBA, b s.Color) int {
		dr := int(a.R) - int(b.R)
		dg := int(a.G) - int(b.G)
		db := int(a.B) - int(b.B)
		return dr*dr + dg*dg + db*db
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			tok := theme.Resolve(mode, false)
			selected := ui.NewSignal("a")
			h := testkit.New(t, func() {
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Padding(16),
					s.Background(tok.Surface.Canvas),
				).Children(func() {
					radiocard.RadioCards(selected, []radiocard.Option{
						{ID: "a", Label: "Alpha"},
						{ID: "b", Label: "Beta"},
					}, radiocard.Options{Label: prop.Str("Plan")})
				})
			}, testkit.WithSize(460, 150), testkit.WithMode(mode), testkit.WithReduceMotion(true))

			selBox := radioMotionBounds(t, h, "Alpha")
			hovBox := radioMotionBounds(t, h, "Beta")
			h.MoveTo(ui.Point{X: hovBox.X + hovBox.W/2, Y: hovBox.Y + hovBox.H/2})
			h.Frame()

			img := h.Image()
			selFace := img.RGBAAt(int(selBox.X+selBox.W/2), int(selBox.Y+8))
			hovFace := img.RGBAAt(int(hovBox.X+hovBox.W/2), int(hovBox.Y+8))
			if colorDist(hovFace, tok.Surface.Canvas) >= colorDist(selFace, tok.Surface.Canvas) {
				t.Fatalf("hovered unselected face %v must stay quieter from canvas %v than selected face %v",
					hovFace, tok.Surface.Canvas, selFace)
			}
			if mode == theme.AppearanceBlack && (hovFace.R != 0 || hovFace.G != 0 || hovFace.B != 0) {
				t.Fatalf("OLED hovered unselected face must stay pure black, got %v", hovFace)
			}
			selEdge := img.RGBAAt(int(selBox.X+selBox.W/2), int(selBox.Y))
			hovEdge := img.RGBAAt(int(hovBox.X+hovBox.W/2), int(hovBox.Y))
			if colorDist(hovEdge, tok.Surface.Canvas) >= colorDist(selEdge, tok.Surface.Canvas) {
				t.Fatalf("hovered unselected border %v must stay quieter than selected border %v", hovEdge, selEdge)
			}
		})
	}
}

func TestRadioCardsLiveThemeSwitchAndScopedTokens(t *testing.T) {
	darkTok := theme.Resolve(theme.AppearanceDark, false)
	selA := ui.NewSignal("a")
	selB := ui.NewSignal("a")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(12)).Children(func() {
			radiocard.RadioCards(selA, []radiocard.Option{
				{ID: "a", Label: "RootAlpha"},
				{ID: "b", Label: "RootBeta"},
			}, radiocard.Options{Label: prop.Str("RootGroup")})
			theme.WithTokens(ui.NewSignal(darkTok), func() {
				radiocard.RadioCards(selB, []radiocard.Option{
					{ID: "a", Label: "ScopedAlpha"},
					{ID: "b", Label: "ScopedBeta"},
				}, radiocard.Options{Label: prop.Str("ScopedGroup")})
			})
		})
	}, testkit.WithSize(460, 280), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	rootBox := radioMotionBounds(t, h, "RootAlpha")
	scopedBox := radioMotionBounds(t, h, "ScopedAlpha")
	rx, ry := int(rootBox.X+rootBox.W/2), int(rootBox.Y+8)
	sx, sy := int(scopedBox.X+scopedBox.W/2), int(scopedBox.Y+8)
	rootLight := h.Image().RGBAAt(rx, ry)
	scopedInitial := h.Image().RGBAAt(sx, sy)
	if rootLight == scopedInitial {
		t.Fatalf("scoped dark card matched root light card: %v", rootLight)
	}
	h.SetMode(theme.AppearanceBlack)
	rootBlack := h.Image().RGBAAt(rx, ry)
	scopedAfter := h.Image().RGBAAt(sx, sy)
	if rootBlack == rootLight {
		t.Fatalf("root card ignored live theme switch: %v", rootBlack)
	}
	if scopedAfter != scopedInitial {
		t.Fatalf("scoped card mutated on root theme switch: %v -> %v", scopedInitial, scopedAfter)
	}

	// Dynamic native ui.Themed(signal) Light -> Dark updates card surfaces live.
	subTheme := ui.NewSignal(ui.LightTheme())
	selT := ui.NewSignal("a")
	hThemed := testkit.New(t, func() {
		ui.Themed(subTheme).Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
			radiocard.RadioCards(selT, []radiocard.Option{
				{ID: "a", Label: "ThemedAlpha"},
				{ID: "b", Label: "ThemedBeta"},
			}, radiocard.Options{Label: prop.Str("ThemedGroup")})
		})
	}, testkit.WithSize(460, 160), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	box := radioMotionBounds(t, hThemed, "ThemedAlpha")
	tx, ty := int(box.X+box.W/2), int(box.Y+8)
	lightFace := hThemed.Image().RGBAAt(tx, ty)
	subTheme.Set(ui.DarkTheme())
	hThemed.Frame()
	hThemed.Frame()
	darkFace := hThemed.Image().RGBAAt(tx, ty)
	if darkFace == lightFace {
		t.Fatalf("dynamic ui.Themed Light -> Dark did not update radiocard face: %v", darkFace)
	}
}
