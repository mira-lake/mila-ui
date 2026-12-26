package picker_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func openSearchList(t testing.TB, n int, selected string, limit float32) (*testkit.Harness, *ui.Signal[string], *ui.Signal[string]) {
	t.Helper()
	choices := itemChoices(n, false, false)
	choices[0].Label = "Apple"
	value, query := ui.NewSignal(selected), ui.NewSignal("")
	h := testkit.New(t, func() {
		picker.Select(value, choices, picker.SelectOptions{Label: prop.Str("Field"), Query: query, PopupSearch: true, PopupMaxHeight: limit})
	}, testkit.WithSize(360, 300), testkit.WithReduceMotion(true))
	h.ClickAt(h.MustAccessByRole(ui.RolePopUpButton, "Field").Bounds.Center())
	h.Frame()
	return h, value, query
}

func TestSearchListStationaryPointer(t *testing.T) {
	for _, want := range []string{"1", "2"} {
		t.Run(want, func(t *testing.T) {
			h, value, _ := openSearchList(t, 30, "", 0)
			p := h.MustAccessByRole(ui.RoleListItem, "Item 001").Bounds.Center()
			h.MoveTo(p)
			p.X++
			h.MoveTo(p)
			h.Type("I")
			h.Frame()
			if want == "2" {
				p.X++
				h.MoveTo(p)
			}
			h.Key(0, ui.KeyEnter)
			if value.Peek() != want {
				t.Errorf("Enter selected %q, want %q", value.Peek(), want)
			}
		})
	}
}

func TestSearchListVisibility(t *testing.T) {
	for _, tc := range []struct {
		n       int
		initial string
		want    string
	}{
		{30, "29", "Item 029"}, {30, "", "Item 001"}, {5000, "4999", "Item 4999"},
	} {
		t.Run(fmt.Sprintf("%d/%s", tc.n, tc.initial), func(t *testing.T) {
			h, _, _ := openSearchList(t, tc.n, tc.initial, 0)
			if tc.initial == "" {
				for range 24 {
					h.Key(0, ui.KeyDown)
				}
				h.Type("I")
			}
			h.Frame()
			list := h.MustAccessByRole(ui.RoleList, "Field")
			row := focusedOption(t, h)
			if list.Multiselectable || row.Name != tc.want || row.Offscreen || row.Bounds.H <= 0 || row.Bounds.Y >= list.Bounds.Y+list.Bounds.H || row.Bounds.Y+row.Bounds.H <= list.Bounds.Y {
				t.Errorf("focused %q at %v, want %q inside %v", row.Name, row.Bounds, tc.want, list.Bounds)
			}
			if tc.n > 128 && (row.PosInSet != tc.n || row.SetSize != tc.n) {
				t.Errorf("last position = %d of %d, want %d of %d", row.PosInSet, row.SetSize, tc.n, tc.n)
			}
			if count := countMountedOptions(h); count > 128 || (tc.n <= 128 && tc.initial != "" && count != tc.n) {
				t.Errorf("mounted %d of %d rows", count, tc.n)
			}
		})
	}
}

func TestSearchListSecondaryRelease(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		h, _, _ := openSearchList(t, 30, "", 0)
		h.Key(0, ui.KeyEscape)
		p := h.MustAccessByRole(ui.RolePopUpButton, "Field").Bounds.Center()
		h.PressButton(p, 2, 1)
		h.ReleaseButton(p, 2)
		h.Frame()
		h.Key(0, key)
		if _, ok := h.AccessByRole(ui.RoleList, "Field"); !ok {
			t.Errorf("%v did not reopen after secondary release", key)
		}
	}
}

func TestSearchListDragOffTrigger(t *testing.T) {
	h, _, query := openSearchList(t, 30, "", 0)
	p := h.MustAccessByRole(ui.RolePopUpButton, "Field").Bounds.Center()
	end := ui.Point{X: 359, Y: 299}
	h.Press(p, 0)
	h.MoveTo(end)
	h.Release(end)
	h.Frame()
	h.Type("I")
	if query.Peek() != "I" {
		t.Error("drag off trigger lost search focus")
	}
}

func TestSearchListHeight(t *testing.T) {
	h, value, _ := openSearchList(t, 30, "", 40)
	if b := h.MustAccessByRole(ui.RoleList, "Field").Bounds; b.H < 36 || b.H > 40 {
		t.Errorf("scroll height = %g, want one row within 40", b.H)
	}
	h.Resize(360, 90)
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if value.Peek() != "" {
		t.Error("confirmed an unreadable choice")
	}
}

func TestSearchListFocusRadius(t *testing.T) {
	tok := theme.NewAppearance(theme.AppearanceOptions{}).Tokens()
	tok.Radius.Control = 2
	tokens := ui.NewSignal(&tok)
	value, query := ui.NewSignal(""), ui.NewSignal("")
	h := testkit.New(t, func() {
		theme.WithTokens(tokens, func() {
			picker.Select(value, itemChoices(5, false, false), picker.SelectOptions{Label: prop.Str("Field"), Query: query, PopupSearch: true})
		})
	}, testkit.WithSize(360, 300), testkit.WithReduceMotion(true))
	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Field")
	h.Frame()
	before := h.Image()
	next := tok
	next.Radius.Control = 15
	tokens.Set(&next)
	h.Frame()
	h.Frame()
	after := h.Image()
	list := h.MustAccessByRole(ui.RoleList, "Field").Bounds
	for y := int(list.Y) - 40; y < int(list.Y)-10; y++ {
		for x := int(list.X); x < int(list.X)+20; x++ {
			if before.RGBAAt(x, y) != after.RGBAAt(x, y) {
				return
			}
		}
	}
	t.Fatal("changing control radius did not repaint the search focus corner")
}

func BenchmarkSearchListOpen(b *testing.B) {
	for _, n := range []int{100, 5000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			h, _, _ := openSearchList(b, n, "", 0)
			p := h.MustAccessByRole(ui.RolePopUpButton, "Field").Bounds.Center()
			for b.Loop() {
				h.Key(0, ui.KeyEscape)
				h.ClickAt(p)
				h.Frame()
			}
		})
	}
}
