package checkbox_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type checkedMap map[string]*ui.Signal[bool]

func (m checkedMap) Get() bool  { return m["leaf"].Get() }
func (m checkedMap) Peek() bool { return m["leaf"].Peek() }

func TestCheckboxGroupWrappedReader(t *testing.T) {
	checked := ui.NewSignal(true)
	next := ui.NewSignal(false)
	label := ui.NewSignal("Before")
	source := ui.NewSignal(checked)
	h := testkit.New(t, func() {
		checkbox.CheckboxGroup(func() []checkbox.Item {
			binding := struct{ ui.Reader[bool] }{checkedMap{"leaf": source.Get()}}
			return []checkbox.Item{{ID: "a", Label: prop.Str(label.Get()), Checked: binding}}
		}, checkbox.CheckboxGroupOptions{
			Label: prop.Str("Root"),
		})
	})
	if !checkboxAccess(t, h, "Before").Checked {
		t.Fatal("missing initial state")
	}
	label.Set("After")
	h.Frame()
	if !checkboxAccess(t, h, "After").Checked {
		t.Fatal("updating the label lost the checked state")
	}
	checked.Set(false)
	h.Frame()
	if checkboxAccess(t, h, "After").Checked {
		t.Fatal("wrapped reader no longer tracked after a same-key update")
	}
	source.Set(next)
	h.Frame()
	checked.Set(true)
	h.Frame()
	if checkboxAccess(t, h, "After").Checked {
		t.Fatal("same-value replacement retained the old reader")
	}
	next.Set(true)
	h.Frame()
	if !checkboxAccess(t, h, "After").Checked {
		t.Fatal("new reader is not tracked")
	}
}
