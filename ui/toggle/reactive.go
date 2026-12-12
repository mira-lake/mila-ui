package toggle

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func writableBoolSignal(r ui.Reader[bool]) *ui.Signal[bool] {
	sig, ok := r.(*ui.Signal[bool])
	if !ok {
		return nil
	}
	return sig
}

func resolveColorWithTheme(pt *ui.Theme, tok *theme.Tokens, col s.Color) s.Color {
	if col == (s.Color{}) {
		return col
	}
	if pt != nil {
		return pt.Resolve(col)
	}
	if tok != nil && tok.Native != nil {
		return tok.Native.Resolve(col)
	}
	return col
}

// blurElement clears keyboard focus from el or any descendant without leaving
// IgnoreInput enabled or touching native Disabled state.
func blurElement(el ui.Element) {
	if !el.Valid() || !ui.Untrack(el.FocusWithin) {
		return
	}
	el.IgnoreInput(true)
	el.IgnoreInput(false)
}

func measureTextIn(c *ui.Context, text, font string, size float32) float32 {
	if text == "" {
		return 0
	}
	var m textmeasure.Single
	return m.MeasureIn(c, textmeasure.Key{
		Text: text,
		Font: font,
		Size: size,
	})
}
