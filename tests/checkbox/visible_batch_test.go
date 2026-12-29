package checkbox_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestSelectAllMountedItems(t *testing.T) {
	for _, input := range []string{"click", "space"} {
		t.Run(input, func(t *testing.T) {
			a, b := ui.NewSignal(true), ui.NewSignal(false)
			var seen [][2]bool

			h := testkit.New(t, func() {
				c := ui.Current()
				start := c.Now().Add(time.Minute)

				checkbox.Group(func() []checkbox.Item {
					items := []checkbox.Item{
						{ID: "a", Label: prop.Str("Alpha"), Checked: a},
					}
					if !c.Now().Before(start) {
						items = append(items, checkbox.Item{
							ID: "b", Label: prop.Str("Beta"), Checked: b,
						})
					}
					return items
				}, checkbox.CheckboxGroupOptions{
					Label: prop.Str("All"),
					OnChange: func() {
						seen = append(seen, [2]bool{a.Peek(), b.Peek()})
					},
				})
			})

			h.Advance(2 * time.Minute)

			if _, ok := h.AccessByRole(ui.RoleCheckBox, "Beta"); ok {
				t.Fatal("Beta already visible")
			}

			all := h.MustAccessByRole(ui.RoleCheckBox, "All")
			if !all.Checked || all.Mixed {
				t.Fatal("expected All checked")
			}

			if input == "click" {
				h.ClickAt(all.Bounds.Center())
			} else {
				h.Key(0, ui.KeyTab)
				h.Key(0, ui.KeySpace)
			}

			h.SettleFrames(2)
			_, shown := h.AccessByRole(ui.RoleCheckBox, "Beta")

			if b.Peek() || a.Peek() ||
				len(seen) != 1 || seen[0] != [2]bool{} {
				t.Fatalf(
					"Alpha=%v Beta=%v visible=%v seen=%v",
					a.Peek(), b.Peek(), shown, seen,
				)
			}
		})
	}
}
