package composer_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestComposerChooserFilterSurfaceAcrossModes(t *testing.T) {
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			state := composer.NewState()

			tt := testkit.NewDeferred(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(s.Size(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16), s.Justify(s.End)).Children(func() {
					composer.Composer(state, composer.Options{
						Completion: composer.CompletionOptions{
							Items: itemsVal([]composer.CompletionItem{
								{ID: "f1", Trigger: composer.TriggerMention, Label: "notes.md", ShortToken: "notes.md"},
							}),
						},
						Toolbar: composer.ToolbarOptions{
							Actions: actionsVal([]composer.ToolbarAction{
								{ID: "mentions", Label: "References", Completion: composer.TriggerMention},
							}),
						},
					})
				})
			}, 520, 420, testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			click(t, tt, "More actions")
			click(t, tt, "References")
			tt.Frame()
			tt.Frame()

			inpBounds, ok := tt.Find("Filter…")
			if !ok {
				t.Fatal("chooser filter input did not open")
			}
			want := testkit.ColorFromStyle(tok.Surface.Inset)
			if mode == theme.AppearanceLight {
				want = white
			}
			got := tt.Image().RGBAAt(int(inpBounds.X+inpBounds.W-4), int(inpBounds.Y+4))
			if got != want {
				t.Errorf("%s chooser filter input interior = %v, want %v", mode, got, want)
			}
		})
	}
}
