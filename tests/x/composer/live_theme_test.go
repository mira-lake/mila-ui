package composer_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestLiveThemeMenuFocus(t *testing.T) {
	state := composer.NewState()
	t.Cleanup(state.Close)
	app := ui.NewSignal(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
	tt := testkit.NewDeferred(t, func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Padding(24)).Children(func() {
			composer.Composer(state, composer.Options{
				Toolbar: composer.ToolbarOptions{Actions: actionsVal([]composer.ToolbarAction{
					{ID: "first", Label: "First"},
					{ID: "second", Label: "Second", Description: "Another action", Pinnable: true},
				})},
			})
		})
	}, 720, 520, testkit.WithReduceMotion(true))
	click(t, tt, "More actions")
	if err := tt.Focus("Second"); err != nil {
		t.Fatal(err)
	}
	app.Set(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
	tt.SettleFrames(2)
	item, ok := tt.AccessByRole(ui.RoleButton, "Second")
	if !ok || !item.Focused {
		t.Fatalf("menu item after theme change: present=%t focused=%t", ok, item.Focused)
	}
	r := item.Bounds
	got := tt.Image().RGBAAt(int(r.X+r.W-12), int(r.Y+r.H/2))
	if !testkit.ColorNear(got, app.Peek().Tokens().Surface.Canvas) {
		t.Fatalf("menu row retained its old fill: %v", got)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Pin Second to toolbar") {
		t.Fatal("Tab did not move to the pin")
	}
}

func TestLiveThemeCompletionFilter(t *testing.T) {
	state := composer.NewState()
	t.Cleanup(state.Close)
	mode := ui.NewSignal(theme.AppearanceLight)
	tt := testkit.NewDeferred(t, func() {
		theme.Adopt(mode)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Padding(16)).Children(func() {
			composer.Composer(state, composer.Options{
				Completion: composer.CompletionOptions{Items: itemsVal([]composer.CompletionItem{
					{ID: "notes", Trigger: composer.TriggerMention, Label: "notes.md", ShortToken: "notes.md"},
				})},
				Toolbar: composer.ToolbarOptions{Actions: actionsVal([]composer.ToolbarAction{
					{ID: "references", Label: "References", Completion: composer.TriggerMention},
				})},
			})
		})
	}, 640, 480, testkit.WithReduceMotion(true))
	click(t, tt, "More actions")
	click(t, tt, "References")
	tt.Type("nt")
	tt.Key(0, ui.KeyLeft)
	mode.Set(theme.AppearanceBlack)
	tt.SettleFrames(2)
	field, ok := tt.AccessByRole(ui.RoleTextField, "Filter…")
	if !ok || !field.Focused {
		t.Fatal("completion filter lost focus after a palette change")
	}
	r := field.Bounds
	got := tt.Image().RGBAAt(int(r.X+r.W*.7), int(r.Y+r.H/2))
	if !testkit.ColorNear(got, theme.Resolve(theme.AppearanceBlack, false).Surface.Inset) {
		t.Errorf("completion filter kept its previous background: %v", got)
	}
	tt.Type("o")
	field, ok = tt.AccessByRole(ui.RoleTextField, "Filter…")
	if !ok || !field.Focused || field.Value != "not" {
		t.Fatalf("filter after insertion: focused=%t value=%q", field.Focused, field.Value)
	}
	tt.Key(0, ui.KeyEscape)
	tt.SetLocale("zh-Hans")
	click(t, tt, "更多操作")
	click(t, tt, "References")
	tt.Type("not")
	field, ok = tt.AccessByRole(ui.RoleTextField, "筛选…")
	if !ok || !field.Focused || field.Value != "not" {
		t.Fatalf("localized filter after insertion: focused=%t value=%q", field.Focused, field.Value)
	}
}
