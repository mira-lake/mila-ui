package input_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/input"
)

func TestInputGroupReorderRetainsFocusAndIndependentUndo(t *testing.T) {
	area, phone := "", ""
	var areaHandle, phoneHandle ui.Handle
	segments := []input.InputSegment{
		{ID: "area", Value: &area, Handle: &areaHandle, Width: 88, Options: input.InputOptions{Label: "Area"}},
		{ID: "phone", Value: &phone, Handle: &phoneHandle, Options: input.InputOptions{Label: "Phone"}},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.Key("contact")
		input.InputGroup(c, "Contact", segments)
	}, 340, 100)
	if err := tt.Click("Area"); err != nil {
		t.Fatal(err)
	}
	tt.Type("021")
	if err := tt.Click("Phone"); err != nil {
		t.Fatal(err)
	}
	tt.Type("123")
	slices.Reverse(segments)
	tt.Frame()
	if !tt.Focused("Phone") || area != "021" || phone != "123" {
		t.Fatal("reorder changed the native focus or independent drafts")
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if phone != "" || area != "021" {
		t.Fatalf("phone undo crossed editors or was remounted: area=%q phone=%q", area, phone)
	}
	if err := tt.Click("Area"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if area != "" || phone != "" {
		t.Fatalf("area undo was not retained independently: area=%q phone=%q", area, phone)
	}
}

func TestActionInputObserversRunOnceWithCurrentDraft(t *testing.T) {
	value := ""
	var changes, submissions, actions []string
	var handle ui.Handle
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(300).Children(func() {
			c.Key("query")
			input.ActionInput(c, &value, input.ActionInputOptions{
				Input: input.InputOptions{Label: "Query"}, Action: "Find",
				Submit: func(v string) { actions = append(actions, v) },
			}).Bind(&handle).
				OnChange(func() { changes = append(changes, value) }).
				OnSubmit(func() { submissions = append(submissions, value) })
		})
	}, 340, 100)
	if err := tt.Click("Query"); err != nil {
		t.Fatal(err)
	}
	tt.Type("current")
	tt.Key(0, ui.KeyEnter)
	for range 3 {
		tt.Frame()
	}
	if !slices.Equal(changes, []string{"current"}) ||
		!slices.Equal(submissions, []string{"current"}) ||
		!slices.Equal(actions, []string{"current"}) {
		t.Fatalf("notices repeated or observed an old draft: changes=%q submissions=%q actions=%q", changes, submissions, actions)
	}
	if err := tt.Click("Find"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(actions, []string{"current", "current"}) || len(submissions) != 1 || len(changes) != 1 {
		t.Fatal("button activation repeated an editor notice")
	}
}

func TestActionInputReadOnlyKeyboardSubmission(t *testing.T) {
	value := "unchanged"
	disabled, busy, hasAction := false, false, true
	var sent []string
	tt := ui.NewTester(func(c *ui.Context) {
		o := input.ActionInputOptions{
			Input:  input.InputOptions{Label: "Query", ReadOnly: true, Disabled: disabled},
			Action: "Find", Busy: busy,
		}
		if hasAction {
			o.Submit = func(v string) { sent = append(sent, v) }
		}
		input.ActionInput(c, &value, o)
	}, 340, 100)
	if err := tt.Click("Query"); err != nil {
		t.Fatal(err)
	}
	tt.Type("discard")
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Key(0, ui.KeyEnter)
	busy = true
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	busy, hasAction = false, false
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	disabled, hasAction = true, true
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if value != "unchanged" || !slices.Equal(sent, []string{"unchanged"}) {
		t.Fatalf("read-only keyboard action changed the draft or ignored its availability: value=%q sent=%q", value, sent)
	}
}
