package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func isNilReader(r ui.Reader[bool]) bool {
	if x, ok := r.(readers.Pair[bool]); ok {
		return x.Read == nil || x.Sample == nil
	}
	return readers.IsNil(r)
}

func mixResolved(t *ui.Theme, a, b s.Color, f float32) s.Color {
	return paintutil.Color(t, a).Mix(paintutil.Color(t, b), f)
}

func measureButtonLabelWidth(c *ui.Context, tok *theme.Tokens, label string, fontSize float32) float32 {
	if label == "" || c == nil {
		return 0
	}
	var font string
	if tok != nil && tok.Native != nil {
		font = tok.Native.Font
	}
	if font != "" {
		return c.ShapeText(label, s.Of(s.Font(font), s.FontSize(fontSize), s.FontWeight(s.Medium)), 0).Width
	}
	return c.ShapeText(label, s.Of(s.FontSize(fontSize), s.FontWeight(s.Medium)), 0).Width
}

func bindTextLabel(el ui.Element, read func() string, dynamic bool, initial string) {
	if dynamic {
		el.Label(read)
	} else {
		el.Label(initial)
	}
}

func bindTextTooltip(el ui.Element, read func() string, dynamic bool, initial string) {
	if dynamic {
		el.Tooltip(read)
	} else {
		el.Tooltip(initial)
	}
}

func staticSVG(icon *ui.SVG) func() *ui.SVG {
	if icon == nil {
		return nil
	}
	return func() *ui.SVG { return icon }
}

func propTextLabel(t prop.Text) textLabel {
	if t == nil {
		return textLabel{read: readers.Empty}
	}
	return textLabel{read: t, live: true, initial: ui.Untrack(t)}
}
