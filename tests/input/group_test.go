package input_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
)

func TestInputGroupReorderRetainsFocusAndIndependentUndo(t *testing.T) {
	area := ui.NewSignal("")
	phone := ui.NewSignal("")
	var areaEl, phoneEl ui.Element
	segList := ui.NewSignalFunc([]input.InputSegment{
		{ID: "area", Value: area, Ref: &areaEl, Width: 88, Options: input.Options{Label: "Area"}},
		{ID: "phone", Value: phone, Ref: &phoneEl, Options: input.Options{Label: "Phone"}},
	}, func(_, _ []input.InputSegment) bool { return false })

	h := testkit.New(t, func() {
		input.InputGroup("Contact", segList)
	}, testkit.WithSize(340, 100))

	if err := h.Click("Area"); err != nil {
		t.Fatal(err)
	}
	h.Type("021")
	if err := h.Click("Phone"); err != nil {
		t.Fatal(err)
	}
	h.Type("123")
	rev := slices.Clone(segList.Peek())
	slices.Reverse(rev)
	segList.Set(rev)
	h.Frame()
	if !h.Focused("Phone") || area.Peek() != "021" || phone.Peek() != "123" {
		t.Fatal("reorder changed the native focus or independent drafts")
	}
	h.Key(ui.Ctrl, ui.KeyZ)
	if phone.Peek() != "" || area.Peek() != "021" {
		t.Fatalf("phone undo crossed editors or was remounted: area=%q phone=%q", area.Peek(), phone.Peek())
	}
	if err := h.Click("Area"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Ctrl, ui.KeyZ)
	if area.Peek() != "" || phone.Peek() != "" {
		t.Fatalf("area undo was not retained independently: area=%q phone=%q", area.Peek(), phone.Peek())
	}
}

func TestActionInputObserversRunOnceWithCurrentDraft(t *testing.T) {
	value := ui.NewSignal("")
	var changes, actions []string
	var ed *ui.TextInputElement

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300)).Children(func() {
			ed = input.ActionInput(value, input.ActionInputOptions{
				Input:    input.Options{Label: "Query"},
				Action:   "Find",
				OnSubmit: func(v string) { actions = append(actions, v) },
			}).OnChange(func() { changes = append(changes, value.Peek()) })
		})
	}, testkit.WithSize(340, 100))

	if ed == nil || !ed.Valid() {
		t.Fatal("ActionInput returned invalid editor")
	}
	if err := h.Click("Query"); err != nil {
		t.Fatal(err)
	}
	h.Type("current")
	h.Key(0, ui.KeyEnter)
	for range 3 {
		h.Frame()
	}
	if !slices.Equal(changes, []string{"current"}) ||
		!slices.Equal(actions, []string{"current"}) {
		t.Fatalf("notices repeated or observed an old draft: changes=%q actions=%q", changes, actions)
	}
	if err := h.Click("Find"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(actions, []string{"current", "current"}) || len(changes) != 1 {
		t.Fatal("button activation repeated an editor notice")
	}
}

func TestActionInputReadOnlyKeyboardSubmission(t *testing.T) {
	value := ui.NewSignal("unchanged")
	disabled := ui.NewSignal(false)
	busy := ui.NewSignal(false)
	hasAction := ui.NewSignal(true)
	var sent []string

	h := testkit.New(t, func() {
		input.ActionInput(value, input.ActionInputOptions{
			Input:    input.Options{Label: "Query", ReadOnly: true, DisabledFunc: disabled.Get},
			Action:   "Find",
			BusyFunc: busy.Get,
			OnSubmitFunc: func() func(string) {
				if !hasAction.Get() {
					return nil
				}
				return func(v string) { sent = append(sent, v) }
			},
		})
	}, testkit.WithSize(340, 100))

	if err := h.Click("Query"); err != nil {
		t.Fatal(err)
	}
	h.Type("discard")
	h.Key(ui.Shift, ui.KeyEnter)
	h.Key(0, ui.KeyEnter)
	busy.Set(true)
	h.Frame()
	h.Key(0, ui.KeyEnter)
	busy.Set(false)
	hasAction.Set(false)
	h.Frame()
	h.Key(0, ui.KeyEnter)
	disabled.Set(true)
	hasAction.Set(true)
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if value.Peek() != "unchanged" || !slices.Equal(sent, []string{"unchanged"}) {
		t.Fatalf("read-only keyboard action changed the draft or ignored its availability: value=%q sent=%q", value.Peek(), sent)
	}
}
