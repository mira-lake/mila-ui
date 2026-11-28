package composer_test

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestExecutionPanelEffectiveDisabled(t *testing.T) {
	for _, source := range []string{"option", "ancestor"} {
		t.Run(source, func(t *testing.T) {
			state := composer.ExecutionState{Query: "Al"}
			disabled := true
			var cardDisabled, levelDisabled bool
			var outside string
			var clicks int
			tt := newComposerTester(740, 480, false, func(c *ui.Context) {
				ui.TextInputBase(c, &outside).Label("Outside").AutoFocus()
				ui.Column(c).Disabled(disabled && source == "ancestor").Children(func() {
					card := composer.ExecutionPanel(c, &state, composer.ExecutionOptions{
						Disabled: disabled && source == "option",
						Models:   []composer.ExecutionModel{{ID: "alpha", Label: "Alpha"}}, ModelID: "alpha",
						SearchPlaceholder: "Filter models",
						RenderLevel: func(c *ui.Context, ctx composer.ExecutionLevelContext) {
							levelDisabled = ctx.Disabled
							ui.ButtonBase(c).Size(80, 24).Label("Custom level").OnClick(func() { clicks++ })
						},
					}, 600)
					cardDisabled = card.IsDisabled()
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
			click(t, tt, "Custom level")
			if outside != "x" || state.Query != "Al" || clicks != 0 {
				t.Fatalf("disabled panel: outside=%q query=%q clicks=%d", outside, state.Query, clicks)
			}
			disabled = false
			tt.Frame()
			click(t, tt, "Custom level")
			click(t, tt, "Clear selection")
			if cardDisabled || levelDisabled || clicks != 1 || state.Query != "" {
				t.Fatalf("re-enabled panel: card disabled=%t level disabled=%t clicks=%d query=%q",
					cardDisabled, levelDisabled, clicks, state.Query)
			}
		})
	}
}

func TestExecutionPickerDisabledAppearance(t *testing.T) {
	var state composer.ExecutionState
	opts := composer.ExecutionOptions{
		Models: []composer.ExecutionModel{{ID: "alpha", Label: "Alpha", SupportsFast: true}}, ModelID: "alpha",
		Fast: true, FastLabel: "Boost", ReduceMotion: true, Disabled: true,
	}
	ancestorDisabled := false
	th := theme.Theme(false)
	// Compare the picker's own styling independently of native subtree dimming.
	th.DisableAutoDimming = true
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(th)
		ui.Column(c).Fill().AlignItems(ui.Start).Disabled(ancestorDisabled).Children(func() {
			composer.ExecutionPicker(c, &state, opts)
		})
	}, 240, 80)
	b := executionBounds(t, tt, ui.RoleButton, "Alpha · Boost")
	tt.Move(b.X+b.W/2, b.Y+b.H/2)
	want := bytes.Clone(tt.Image().Pix)
	opts.Disabled, ancestorDisabled = false, true
	tt.Frame()
	if !bytes.Equal(want, tt.Image().Pix) || tt.Cursor() == ui.CursorPointer {
		t.Errorf("inherited disabled picker differs from option-disabled picker, cursor=%v", tt.Cursor())
	}
	click(t, tt, "Alpha · Boost")
	if state.Open {
		t.Fatal("disabled ancestor allowed picker to open")
	}
	ancestorDisabled = false
	tt.Frame()
	if bytes.Equal(want, tt.Image().Pix) {
		t.Error("re-enabled picker kept its disabled styling")
	}
	click(t, tt, "Alpha · Boost")
	if !state.Open {
		t.Fatal("re-enabled picker did not open")
	}
}
