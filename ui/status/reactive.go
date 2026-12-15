package status

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func floatSource(value any) (func() float64, bool) {
	return readers.MemoFloat64(value)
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
