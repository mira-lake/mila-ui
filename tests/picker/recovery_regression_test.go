package picker_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestSearchSelectStaleHighlightClearedDuringLoading(t *testing.T) {
	q, value := ui.NewSignal(""), ui.NewSignal("a")
	loading := ui.NewSignal(false)
	calls := 0

	h := testkit.New(t, func() {
		in := picker.SearchSelect(q, value, []picker.SearchOption{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
		}, picker.SearchOptions{
			Label:   prop.Str("Find"),
			Loading: loading.Get,
			OnSelect: func(id string) {
				calls++
				value.Set(id)
			},
		})

		in.Element.OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEnter {
				loading.Set(false)
			}
			return false
		})
	}, testkit.WithSize(460, 400), testkit.WithReduceMotion(true))

	h.MustClick("Find")
	h.Key(0, ui.KeyUp)

	if !h.MustAccessByRole(ui.RoleListItem, "Beta").Focused {
		t.Fatal("expected Beta before loading")
	}

	loading.Set(true)
	h.SettleFrames(2)
	h.Type("zzz")
	h.Key(0, ui.KeyEnter)

	if loading.Peek() || q.Peek() != "zzz" ||
		calls != 0 || value.Peek() != "a" {
		t.Fatalf("query=%q calls=%d value=%q",
			q.Peek(), calls, value.Peek())
	}
}

func TestComboRestoredHighlightVisibleAfterLoading(t *testing.T) {
	for _, kind := range []string{
		"SearchSelect", "Select", "MultiSelect",
	} {
		t.Run(kind, func(t *testing.T) {
			q, value := ui.NewSignal(""), ui.NewSignal("")
			loading := ui.NewSignal(false)

			var rows []picker.SelectOption
			var search []picker.SearchOption

			for i := range 30 {
				name := fmt.Sprintf("Item %02d", i)
				rows = append(rows, picker.SelectOption{
					ID: name, Label: name,
				})
				search = append(search, picker.SearchOption{
					ID: name, Label: name,
				})
			}

			choices := ui.NewSignalFunc(rows, nil)
			ids := ui.NewSignalFunc([]string{}, nil)

			h := testkit.New(t, func() {
				o := picker.SelectOptions{
					Label:   prop.Str("Find"),
					Query:   q,
					Loading: loading.Get,
				}

				switch kind {
				case "SearchSelect":
					picker.SearchSelect(q, value, search,
						picker.SearchOptions{
							Label:    o.Label,
							Loading:  loading.Get,
							OnSelect: value.Set,
						})
				case "Select":
					picker.Select(value, choices, o)
				case "MultiSelect":
					picker.MultiSelect(ids, choices,
						picker.MultiSelectOptions{
							SelectOptions: o,
						})
				}
			}, testkit.WithSize(460, 400),
				testkit.WithReduceMotion(true))

			h.MustClick("Find")
			h.Type("Item")

			before := "Item 01"
			if kind == "SearchSelect" {
				h.Key(0, ui.KeyUp)
				before = "Item 29"
			} else {
				h.Key(0, ui.KeyDown)
			}

			h.SettleFrames(3)

			if r := h.MustAccessByRole(
				ui.RoleListItem, before,
			); !r.Focused || r.Offscreen {
				t.Fatal("expected visible highlight before loading")
			}

			loading.Set(true)
			h.SettleFrames(3)

			if kind != "SearchSelect" {
				next := slices.Clone(rows)
				next[1], next[29] = next[29], next[1]
				choices.Set(next)
			}

			loading.Set(false)
			h.SettleFrames(4)

			visible := ""
			for _, r := range h.AccessAll() {
				if r.Role == ui.RoleListItem &&
					r.Focused && !r.Offscreen {
					visible = r.Name
				}
			}

			h.Key(0, ui.KeyEnter)

			got := value.Peek()
			if kind == "MultiSelect" && len(ids.Peek()) == 1 {
				got = ids.Peek()[0]
			}

			if visible == "" || got != visible {
				t.Fatalf("visible highlight=%q confirmed=%q",
					visible, got)
			}
		})
	}
}
