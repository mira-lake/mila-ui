package speechbubble_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestInlineChipUpdatesWidthWhenFontSizeChanges(t *testing.T) {
	small := theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: 12}})
	large := theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: 16}})
	app := small
	const text = "example-attachment.pdf"
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		speechbubble.Bubble(c, speechbubble.Options{
			Text: text, FullWidth: true, PreviewLines: -1,
			InlineTags:       []speechbubble.InlineTag{{End: len(text), Label: text}},
			OnInlineTagClick: func(speechbubble.InlineTag) {},
		})
	}, 440, 160)
	width := func() float32 {
		t.Helper()
		tag, ok := tt.AccessByRole(ui.RoleButton, text)
		if !ok {
			t.Fatalf("inline chip %q is missing", text)
		}
		return tag.Bounds.W
	}
	tt.Frame()
	before := width()
	app = large
	tt.Frame()
	if after := width(); after <= before {
		t.Fatalf("inline chip width after changing font size = %v, want more than %v", after, before)
	}
}
