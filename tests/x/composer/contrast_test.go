package composer_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

func TestComposerPopupSearchAndSupportingTextContrast(t *testing.T) {
	for _, opts := range composerPresetAppearances() {
		app := theme.NewAppearance(opts)
		tok := app.Tokens()
		t.Run(fmt.Sprintf("%s/%s", opts.Mode, opts.LightPreset), func(t *testing.T) {
			var execution modelpicker.State
			t.Cleanup(execution.Dismiss)
			tt := testkit.NewDeferred(t, func() {
				theme.AdoptAppearance(app)
				modelpicker.Picker(&execution, modelpicker.Options{
					Models:  testkit.Fixed([]modelpicker.Model{{ID: "a", Label: "Alpha", Meta: "128k"}, {ID: "b", Label: "Beta", Meta: "256k"}}),
					ModelID: prop.Str("a"), SearchPlaceholder: prop.Str("Filter models"), OnModelChange: func(string) {},
				})
			}, 720, 440)
			tt.SetLocale("en")
			click(t, tt, "Alpha")
			click(t, tt, "Filter models")
			checkSearchRowFocus(t, tt, "Filter models", tok.Focus.Ring)
			tt.SetScale(3)
			for _, entry := range []struct{ label, meta string }{{"Alpha", "128k"}, {"Beta", "256k"}} {
				row, ok := tt.AccessByRole(ui.RoleListItem, entry.label)
				if !ok {
					t.Fatalf("missing model %q", entry.label)
				}
				r := row.Bounds
				p := tt.Image().RGBAAt(int(3*(r.X+r.W*.55)), int(3*(r.Y+r.H/2)))
				tt.AssertTextContrastWith(entry.meta, p, testkit.TextContrastOptions{InsetPx: 1})
				tt.Key(0, ui.KeyDown)
			}

			state := composer.NewState()
			t.Cleanup(state.Close)
			tt = testkit.NewDeferred(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Padding(16)).Children(func() {
					composer.Composer(state, composer.Options{
						Completion: composer.CompletionOptions{Items: itemsVal([]composer.CompletionItem{
							{ID: "one", Trigger: composer.TriggerMention, Label: "One", ShortToken: "one"},
						})},
						Toolbar: composer.ToolbarOptions{Actions: actionsVal([]composer.ToolbarAction{
							{ID: "references", Label: "References", Completion: composer.TriggerMention},
						})},
					})
				})
			}, 520, 380, testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			click(t, tt, "More actions")
			click(t, tt, "References")
			checkSearchRowFocus(t, tt, "Filter…", tok.Focus.Ring)
		})
	}
}

func TestComposerDraftOrdinalAndScopeCountContrast(t *testing.T) {
	for _, opts := range composerPresetAppearances() {
		app := theme.NewAppearance(opts)
		tok := app.Tokens()
		t.Run(fmt.Sprintf("%s/%s", tok.Mode, tok.Preset), func(t *testing.T) {
			state := composer.NewState()
			t.Cleanup(state.Close)
			tt := testkit.NewDeferred(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Padding(16)).Children(func() {
					composer.Composer(state, composer.Options{
						Label: prop.Str("Prompt"), DraftBox: composer.DraftBoxOptions{Slots: 2},
						Orchestration: composer.OrchestrationOptions{Enabled: true},
					})
				})
			}, 620, 400, testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.SetScale(3)
			click(t, tt, "Prompt")
			tt.Type("draft one")
			tt.Key(ui.Alt, ui.KeyDown)
			badge := tok.Selection.Mark
			if tok.Mode == theme.AppearanceBlack {
				badge = tok.Surface.Canvas
			}
			tt.AssertTextContrastWith("2", testkit.ColorFromStyle(badge), testkit.TextContrastOptions{InsetPx: 1})
			state.AddDraftAttachment(composer.QueuedAttachment{ID: "a", Name: "keep.md", Kind: "file"})
			state.AddDraftAttachment(composer.QueuedAttachment{ID: "b", Name: "defer.md", Kind: "file"})
			state.ToggleDraftAttachmentIncluded("b")
			tt.Frame()
			click(t, tt, "Select attachments and references for next send")
			r, ok := tt.Find("1/2")
			if !ok {
				t.Fatal("missing scope count")
			}
			p := tt.Image().RGBAAt(int(3*(r.X+r.W+2)), int(3*(r.Y+r.H/2)))
			tt.AssertTextContrastWith("1/2", p, testkit.TextContrastOptions{InsetPx: 1})
		})
	}
}

func composerPresetAppearances() []theme.AppearanceOptions {
	options := []theme.AppearanceOptions{{Mode: theme.AppearanceBlack}}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, preset := range theme.PresetsFor(mode) {
			options = append(options, theme.AppearanceOptions{Mode: mode, LightPreset: preset.ID, DarkPreset: preset.ID})
		}
	}
	return options
}

func checkSearchRowFocus(t *testing.T, tt *testkit.Harness, label string, ink s.Color) {
	t.Helper()
	field, ok := tt.AccessByRole(ui.RoleTextField, label)
	if !ok || !tt.Focused(label) {
		t.Fatalf("missing focused search field %q", label)
	}
	r := field.Bounds
	img := tt.Image()
	lines := 0
	for y := int(r.Y) - 10; y < int(r.Y+r.H)+10; y++ {
		if float32(y) > r.Y && float32(y) < r.Y+r.H-1 {
			continue
		}
		pixels := 0
		for x := int(r.X + r.W/4); x < int(r.X+3*r.W/4); x++ {
			p := img.RGBAAt(x, y)
			if p.R == ink.R && p.G == ink.G && p.B == ink.B {
				pixels++
			}
		}
		if pixels >= int(r.W/4) {
			lines++
		}
	}
	if lines == 0 {
		t.Errorf("focus ink %v did not form a stroke outside the editor %v", ink, r)
	}
}
