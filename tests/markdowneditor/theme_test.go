package markdowneditor_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestThemeWithoutNativePalette(t *testing.T) {
	var state markdowneditor.State
	tokens := ui.NewSignal(theme.Resolve(theme.AppearanceLight, false))
	tt := testkit.New(t, func() {
		theme.WithTokens(tokens, func() { markdowneditor.MarkdownEditor(&state, markdowneditor.Options{}) })
	}).Tester
	tt.Frame()
	custom := *tokens.Peek()
	custom.Native = nil
	tokens.Set(&custom)
	tt.Frame()
}
