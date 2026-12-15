package input

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

type groupLabel struct {
	read    func() string
	dynamic bool
}

func groupLabelFor[S ui.StringValue](text S) groupLabel {
	read, dynamic, _ := readers.MemoString(text)
	return groupLabel{read: read, dynamic: dynamic}
}

func (t groupLabel) bindLabel(el ui.Element) {
	if t.dynamic {
		el.Label(t.read)
	} else if label := t.read(); label != "" {
		el.Label(label)
	}
}

func (t groupLabel) element() ui.Element {
	if t.dynamic {
		return ui.Text(t.read)
	}
	return ui.Text(t.read())
}

func (t groupLabel) optional() ui.Element {
	el := t.element()
	if t.dynamic {
		el.Hidden(func() bool { return t.read() == "" })
	}
	return el
}
