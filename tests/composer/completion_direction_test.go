package composer_test

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCompletionMarkMovesWithRTLKeyboardSelection(t *testing.T) {
	items := []composer.CompletionItem{
		{ID: "first", Trigger: composer.TriggerMention, Category: "file", Label: "first.go", ShortToken: "first.go"},
		{ID: "second", Trigger: composer.TriggerMention, Category: "file", Label: "second.go", ShortToken: "second.go"},
	}
	_, tt := setupCompletion(t, func(f *completionFixture) { f.items = items })
	tt.SetDirection(ui.RightToLeft)
	click(t, tt, "Message composer")
	tt.Type("@")
	panel, ok := tt.Find("Completion suggestions")
	if !ok {
		t.Fatal("completion popup did not open")
	}
	ink := theme.TokensFor(theme.Theme(false)).Selection.Mark
	mark := color.RGBA{R: ink.R, G: ink.G, B: ink.B, A: ink.A}
	for i, item := range items {
		if i > 0 {
			tt.Key(0, ui.KeyDown)
		}
		row, ok := tt.AccessByRole(ui.RoleButton, item.Label)
		if !ok || !row.Selected {
			t.Fatalf("expected active completion %q, got %+v", item.Label, row)
		}
		image := tt.Image()
		y := int(row.Bounds.Y + row.Bounds.H/2)
		left, right := 0, 0
		for x := int(panel.X) + 1; x < int(panel.X+panel.W)-1; x++ {
			// The one-pixel border shares the mark's color. Count the center
			// of the three-pixel inset mark on the active row.
			if image.RGBAAt(x-1, y) == mark && image.RGBAAt(x, y) == mark && image.RGBAAt(x+1, y) == mark {
				if x < int(panel.X+panel.W/2) {
					left++
				} else {
					right++
				}
			}
		}
		if left != 0 || right != 1 {
			t.Fatalf("%s: left/right mark count = %d/%d, want 0/1", item.Label, left, right)
		}
	}
}
