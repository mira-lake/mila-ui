package markdowneditor

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCanvasInheritsScopedBackground(t *testing.T) {
	ui.TakeTurn(t)
	for _, highContrast := range []bool{false, true} {
		var state State
		dark := theme.Resolve(theme.AppearanceDark, highContrast)
		tokens := ui.NewSignal(dark)
		var canvas ui.Reader[*theme.Tokens]
		tt := ui.NewTester(func() {
			theme.AdoptTokens(ui.NewSignal(theme.Resolve(theme.AppearanceLight, false)))
			theme.WithTokens(tokens, func() {
				MarkdownEditor(&state, Options{})
				canvas = state.view.canvasTokens()
			})
		}, 800, 500)
		tt.Frame()
		if got := canvas.Peek().Native.Background; got != dark.Native.Background {
			t.Errorf("initial background %v want %v", got, dark.Native.Background)
		}
		custom := *dark
		custom.Native = nil
		tokens.Set(&custom)
		tt.Frame()
		if got := canvas.Peek().Native.Background; got != dark.Native.Background {
			t.Errorf("background %v want %v", got, dark.Native.Background)
		}
		tt.Close()
	}
}
