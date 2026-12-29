package tabs_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/scrollprogress"
	"github.com/mira-lake/mila-ui/ui/tabs"
)

func TestInterruptedPress(t *testing.T) {
	for _, mode := range []string{
		"outer", "hidden", "window", "disabled", "blur", "plain",
	} {
		for _, label := range []string{
			"Close Overview", "Add tab", "Ring",
		} {
			t.Run(mode+"/"+label, func(t *testing.T) {
				outer, inner := ui.NewSignal("work"), ui.NewSignal("overview")
				hidden, disabled := ui.NewSignal(false), ui.NewSignal(false)
				var calls []string

				panel := func() {
					ui.Column().Hidden(hidden).Disabled(disabled).
						Children(func() {
							tabs.Tabs(inner, []tabs.Item{
								{
									ID:       "overview",
									Label:    "Overview",
									Closable: true,
								},
								{ID: "notes", Label: "Notes"},
							}, tabs.Options{
								OnClose: func(id string) {
									calls = append(calls, "close/"+id)
								},
								OnAdd: func() {
									calls = append(calls, "add")
								},
							})

							scrollprogress.Ring(scrollprogress.RingOptions{
								Label:    prop.Str("Ring"),
								Progress: prop.Float32Val(.5),
								OnClick: func() {
									calls = append(calls, "ring")
								},
							})
						})
				}

				h := testkit.New(t, func() {
					tabs.Tabs(outer, []tabs.Item{
						{ID: "work", Label: "Work", Content: panel},
						{
							ID:      "away",
							Label:   "Away",
							Content: func() { ui.Text("Other") },
						},
					}, tabs.Options{})
				}, testkit.WithSize(800, 420),
					testkit.WithReduceMotion(true))

				h.SetLocale("en")
				h.SettleFrames(3)

				p := testkit.AccessCenter(
					h.MustAccessByRole(ui.RoleButton, label),
				)
				h.Press(p, 0)

				for _, off := range []bool{true, false} {
					switch mode {
					case "outer":
						if off {
							outer.Set("away")
						} else {
							outer.Set("work")
						}
					case "hidden":
						hidden.Set(off)
					case "window":
						h.SetWindowHidden(off)
					case "disabled":
						disabled.Set(off)
					case "blur":
						h.SetFocused(!off)
					}

					h.SettleFrames(3)

					if off && (mode == "outer" || mode == "hidden") {
						if _, ok := h.AccessByRole(
							ui.RoleButton, label,
						); ok {
							t.Fatal("still exposed")
						}
					}
				}

				if len(calls) > 0 ||
					testkit.AccessCenter(
						h.MustAccessByRole(ui.RoleButton, label),
					) != p {
					t.Fatalf("precondition failed: calls=%v", calls)
				}

				h.Release(p)
				h.Frame()

				want := 0
				if mode == "plain" {
					want = 1
				}
				if len(calls) != want {
					t.Fatalf("release=%v want %d", calls, want)
				}
			})
		}
	}
}
