package status

import (
	"reflect"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func floatSource(value any) (func() float64, bool) {
	switch v := value.(type) {
	case float64:
		return readers.Fixed(v), false
	case float32:
		return readers.Fixed(float64(v)), false
	case int:
		return readers.Fixed(float64(v)), false
	case func() float64:
		if v != nil {
			m := ui.NewMemo(v)
			return m.Get, true
		}
		return readers.Fixed(0.0), false
	case ui.Reader[float64]:
		if !readers.IsNil(v) {
			return v.Get, true
		}
		return readers.Fixed(0.0), false
	default:
		rv := reflect.ValueOf(value)
		switch rv.Kind() {
		case reflect.Float32, reflect.Float64:
			return readers.Fixed(rv.Float()), false
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return readers.Fixed(float64(rv.Int())), false
		default:
			return readers.Fixed(0.0), false
		}
	}
}

func intSource(value any) (func() int, bool, int) {
	switch v := value.(type) {
	case int:
		return readers.Fixed(v), false, v
	case func() int:
		if v != nil {
			m := ui.NewMemo(v)
			return m.Get, true, m.Peek()
		}
		return readers.Fixed(0), false, 0
	default:
		return readers.Fixed(0), false, 0
	}
}

func optionalSelectableText(t prop.Text, attrs ...s.Attr) {
	if t == nil {
		return
	}
	has := ui.NewMemo(func() bool { return t() != "" })
	ui.Show(has, func() {
		ui.Text(t).Style(attrs...).Selectable()
	})
}
