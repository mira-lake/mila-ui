package modelpicker_test

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

func TestModelPanelEffectiveDisabled(t *testing.T) {
	for _, source := range []string{"option", "ancestor"} {
		t.Run(source, func(t *testing.T) {
			state := modelpicker.State{Query: "Al"}
			disabled := ui.NewSignal(true)
			var cardDisabled, levelDisabled bool
			outside := ui.NewSignal("")
			var clicks int
			tt := testkit.NewToolbar(t, 740, 480, false, func() {
				ui.TextInputBase(outside).Label("Outside").AutoFocus()
				ui.Column().Disabled(func() bool { return disabled.Get() && source == "ancestor" }).Children(func() {
					card := modelpicker.Panel(&state, modelpicker.Options{
						Models:            testkit.Fixed([]modelpicker.Model{{ID: "alpha", Label: "Alpha"}}),
						ModelID:           prop.Str("alpha"),
						SearchPlaceholder: prop.Str("Filter models"),
						RenderLevel: func(ctx ui.Reader[*modelpicker.LevelContext]) {
							ui.Dynamic(func() {
								levelDisabled = ctx.Get().Disabled
								ui.ButtonBase().Style(s.Width(80), s.Height(24)).Label("Custom level").OnClick(func() { clicks++ })
							})
						},
					}, 600).Disabled(func() bool { return disabled.Get() && source == "option" })
					card.DrawOver(func(p *ui.Painter, _ ui.Rect) { cardDisabled = p.Disabled() })
				})
			})
			field, found := tt.AccessByRole(ui.RoleTextField, "Filter models")
			custom, hasCustom := tt.AccessByRole(ui.RoleButton, "Custom level")
			_, clear := tt.AccessByRole(ui.RoleButton, "Clear selection")
			if !cardDisabled || !levelDisabled || !hasCustom || !custom.Disabled || !found || !field.Disabled || field.Focused || clear {
				t.Errorf("disabled card=%t level=%t custom button=%t/%t search=%t/%t focused=%t clear=%t",
					cardDisabled, levelDisabled, hasCustom, custom.Disabled, found, field.Disabled, field.Focused, clear)
			}
			tt.Type("x")
			tt.MustClick("Custom level")
			if outside.Peek() != "x" || state.Query != "Al" || clicks != 0 {
				t.Fatalf("disabled panel: outside=%q query=%q clicks=%d", outside.Peek(), state.Query, clicks)
			}
			disabled.Set(false)
			tt.SettleFrames(2)
			tt.MustClick("Custom level")
			tt.MustClick("Clear selection")
			if cardDisabled || levelDisabled || clicks != 1 || state.Query != "" {
				t.Fatalf("re-enabled panel: card disabled=%t level disabled=%t clicks=%d query=%q",
					cardDisabled, levelDisabled, clicks, state.Query)
			}
		})
	}
}

func TestModelPickerDisabledAppearance(t *testing.T) {
	var state modelpicker.State
	opts := modelpicker.Options{
		Models:    testkit.Fixed([]modelpicker.Model{{ID: "alpha", Label: "Alpha", SupportsFast: true}}),
		ModelID:   prop.Str("alpha"),
		Fast:      prop.True,
		FastLabel: prop.Str("Boost"),
	}
	directDisabled := ui.NewSignal(true)
	ancestorDisabled := ui.NewSignal(false)
	th := theme.Theme(false)
	// Compare the picker's own styling independently of native subtree dimming.
	th.DisableAutoDimming = true
	tt := testkit.NewDeferred(t, func() {
		c := ui.Current()
		c.SetTheme(th)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Start)).Disabled(ancestorDisabled).Children(func() {
			modelpicker.Picker(&state, opts).Disabled(directDisabled)
		})
	}, 240, 80, testkit.WithReduceMotion(true))
	b := testkit.Bounds(t, tt, ui.RoleButton, "Alpha · Boost")
	tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	want := bytes.Clone(tt.Image().Pix)
	directDisabled.Set(false)
	ancestorDisabled.Set(true)
	tt.Frame()
	if !bytes.Equal(want, tt.Image().Pix) || tt.Cursor() == s.CursorPointer {
		t.Errorf("inherited disabled picker differs from option-disabled picker, cursor=%v", tt.Cursor())
	}
	tt.MustClick("Alpha · Boost")
	if state.Open {
		t.Fatal("disabled ancestor allowed picker to open")
	}
	ancestorDisabled.Set(false)
	tt.SettleFrames(2)
	if bytes.Equal(want, tt.Image().Pix) {
		t.Error("re-enabled picker kept its disabled styling")
	}
	tt.MustClick("Alpha · Boost")
	if !state.Open {
		t.Fatal("re-enabled picker did not open")
	}
}
