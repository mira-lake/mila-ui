package status

import (
	"reflect"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func floatSource(value any) (func() float64, bool) {
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Float32, reflect.Float64:
		return readers.Fixed(v.Float()), false
	case reflect.Int:
		return readers.Fixed(float64(v.Int())), false
	}
	read, live, _ := readers.ComparableSource[float64](value)
	return read, live
}

func statusText(read func() string, dynamic bool, initial string) ui.Element {
	if dynamic {
		return ui.Text(read)
	}
	return ui.Text(initial)
}

func optionalText(read func() string, dynamic bool, initial string, style s.Attr, selectable bool) {
	build := func() {
		el := statusText(read, dynamic, initial).Style(style)
		if selectable {
			el.Selectable()
		}
	}
	if dynamic {
		ui.Show(func() bool { return read() != "" }, build)
	} else if initial != "" {
		build()
	}
}

func detailStyle(tokens ui.Reader[*theme.Tokens], muted bool) s.Attr {
	return s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		style := s.Of(s.FontSize(tok.Typography.Caption), s.LineHeight(1.55))
		if muted {
			return s.Of(style, s.TextColor(tok.Text.Muted))
		}
		return style
	})
}
