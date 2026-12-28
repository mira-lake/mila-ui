package list_test

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestListFocusSurvivesDisabledReload(t *testing.T) {
	var st list.State
	disabled := ui.NewSignal(false)
	rows := ui.NewSignalFunc([]list.Item(nil), nil)
	activated := 0
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Button("Other")
			list.List(&st, rows, list.Options{
				Label: prop.Str("Records"), SelectedID: prop.Str("0"), OnActivate: func(string) { activated++ },
			}).Style(s.Height(84)).Disabled(disabled)
		})
	})
	h.MustFocus("Other")
	st.Focus()
	disabled.Set(true)
	rows.Set(numberedItems(2))
	h.Frame()
	if !h.Focused("Other") {
		t.Fatal("disabled reload stole focus")
	}
	disabled.Set(false)
	h.Frame()
	if !h.Focused("Records") {
		t.Fatal("pending focus lost on disabled reload")
	}
	h.Key(0, ui.KeyEnter)
	if activated != 1 {
		t.Fatal("first enabled Enter was lost")
	}
	h.MustFocus("Other")
	h.SettleMotion(0)
	h.Frame()
	if !h.Focused("Other") || h.FrameRequested() {
		t.Fatal("delivered request kept running")
	}
}

func TestListFocusOnVisibleReplacement(t *testing.T) {
	var st list.State
	show, hidden := ui.NewSignal(true), ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Button("Other")
			ui.Show(show, func() {
				list.List(&st, numberedItems(2), list.Options{Label: prop.Str("Records")}).Style(s.Height(84), s.Invisible(hidden))
			})
		})
	})
	h.MustFocus("Other")
	st.Focus()
	h.Frame()
	show.Set(false)
	h.Frame()
	st.Focus()
	show.Set(true)
	h.Frame()
	if !h.Focused("Other") {
		t.Fatal("invisible replacement took focus")
	}
	hidden.Set(false)
	h.Frame()
	if !h.Focused("Records") {
		t.Fatal("visible replacement missed latest request")
	}
}

func TestListFocusOnlyAfterPaint(t *testing.T) {
	var st list.State
	var owner ui.Element
	var sampling, sampled, focusedDuringPaint bool
	h := testkit.New(t, func() {
		owner = list.List(&st, numberedItems(2), list.Options{Label: prop.Str("Records")}).Style(s.Height(84))
		owner.DrawOver(func(*ui.Painter, ui.Rect) {
			if sampling && owner.Valid() {
				sampled = true
				focusedDuringPaint = ui.Untrack(owner.FocusWithin)
			}
		})
	})
	sampling = true
	st.Focus()
	owner.Repaint()
	h.Frame()
	if !sampled || focusedDuringPaint || !h.Focused("Records") {
		t.Fatalf("focus delivery: sampled=%t during paint=%t after frame=%t", sampled, focusedDuringPaint, h.Focused("Records"))
	}
}

func TestListTitleCaptureAfterFocus(t *testing.T) {
	var st list.State
	var activated []string
	h := testkit.New(t, func() {
		list.List(&st, numberedItems(2), list.Options{
			Label: prop.Str("Records"), OnActivate: func(id string) { activated = append(activated, id) },
		}).Style(s.Width(260), s.Height(84))
	})
	st.Focus()
	h.Frame()
	a := h.MustAccessByRole(ui.RoleButton, "Record 0").Bounds.Center()
	b := h.MustAccessByRole(ui.RoleButton, "Record 1").Bounds.Center()
	for _, button := range []int{1, 2} {
		h.Press(a, 0)
		h.PressButton(b, button, 1)
		h.ReleaseButton(b, 0)
		h.ReleaseButton(b, button)
		if len(activated) > 0 {
			t.Fatalf("button %d transferred the title press to %v", button, activated)
		}
	}
	h.ClickAt(b)
	if len(activated) != 1 || activated[0] != "1" {
		t.Fatalf("primary activation after capture = %v", activated)
	}
}

func TestAsyncTimeline(t *testing.T) {
	var src *ui.AsyncSource[bool]
	h := testkit.New(t, func() {
		input, supply := ui.NewAsyncSource[bool]()
		src = supply
		list.Row(list.Item{ID: "row", Title: "Item"}, list.RowOptions{Timeline: true, First: input.Get})
	}, testkit.WithReduceMotion(true))
	h.Frame()
	before := bytes.Clone(h.Image().Pix)
	src.Resolve(true)
	h.Frame()
	if bytes.Equal(before, h.Image().Pix) {
		t.Fatal("first resolved input did not repaint")
	}
}

func TestAsyncRowSelected(t *testing.T) {
	var src *ui.AsyncSource[bool]
	h := testkit.New(t, func() {
		input, supply := ui.NewAsyncSource[bool]()
		src = supply
		list.Row(list.Item{ID: "row", Title: "Item"}, list.RowOptions{Selected: input.Get})
	}, testkit.WithReduceMotion(true))
	h.Frame()
	src.Resolve(true)
	h.Frame()
	first := bytes.Clone(h.Image().Pix)
	src.Resolve(false)
	h.Frame()
	src.Resolve(true)
	h.Frame()
	if !bytes.Equal(first, h.Image().Pix) {
		t.Fatal("first selection is missing its accent")
	}
}
