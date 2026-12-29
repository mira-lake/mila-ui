package tabs_test

import (
	"fmt"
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

				want := 0
				if mode == "plain" {
					want = 1
				}
				if len(calls) != want {
					t.Fatalf("release=%v want %d", calls, want)
				}
				h.ClickAt(p)
				if len(calls) != want+1 {
					t.Errorf("fresh click=%v", calls)
				}
			})
		}
	}
}

func TestFreshCloseClick(t *testing.T) {
	open := ui.NewSignal(false)
	calls := 0
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			tabs.Tabs(ui.NewSignal("a"), func() []tabs.Item {
				return []tabs.Item{{ID: "a", Label: "Alpha", Closable: !open.Get()}}
			}, tabs.Options{OnClose: func(string) { calls++ }})
			ui.PopoverBase(ui.Button("Show"), open, func(panel ui.Element) { panel.Children(func() { ui.Text("Other") }) })
		})
	}, testkit.WithSize(600, 320), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	p := h.MustAccessByRole(ui.RoleButton, "Close Alpha").Bounds.Center()
	open.Set(true)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleButton, "Close Alpha"); ok {
		t.Fatal("old button still present")
	}
	// Dismissing the popover lays out the new button before this press lands.
	h.ClickAt(p)
	if open.Peek() || calls != 1 {
		t.Fatalf("open=%v calls=%d", open.Peek(), calls)
	}
}

func TestRingIgnoredRelease(t *testing.T) {
	ignore := ui.NewSignal(false)
	progress := ui.NewSignal(float32(.5))
	h := testkit.New(t, func() {
		ui.Column().IgnoreInput(ignore).Children(func() {
			scrollprogress.Ring(scrollprogress.RingOptions{
				Label: prop.Str("Ring"), Progress: progress.Get,
				OnClick: func() { progress.Set(0) },
			})
		})
	})
	p := h.MustAccessByRole(ui.RoleButton, "Ring").Bounds.Center()
	h.Press(p, 0)
	ignore.Set(true)
	h.Release(p)
	if progress.Peek() == 0 {
		t.Error("ignored release scrolled")
	}
	ignore.Set(false)
	h.ClickAt(p)
	if progress.Peek() != 0 {
		t.Error("next click did not return to top")
	}
}

func TestTabIntoSearchResult(t *testing.T) {
	var items []tabs.Item
	for i := range 20 {
		name := fmt.Sprintf("Entry %d", i)
		items = append(items, tabs.Item{ID: name, Label: name})
	}
	selected := ui.NewSignal(items[0].ID)
	h := testkit.New(t, func() {
		tabs.Tabs(selected, items, tabs.Options{Search: &tabs.TabSearchOptions{Label: prop.Str("Find")}})
	}, testkit.WithSize(600, 420), testkit.WithReduceMotion(true))
	h.MustClick("Find")
	target := items[len(items)-1].ID
	row := func() ui.AccessInfo { return h.MustAccessByRole(ui.RoleButton, target) }
	if !row().Offscreen {
		t.Fatal("expected a clipped row")
	}
	for i := 0; i < 50 && !row().Focused; i++ {
		h.Key(0, ui.KeyTab)
	}
	if !row().Focused {
		t.Fatal("Tab missed result")
	}
	h.Key(0, ui.KeyEnter)
	if selected.Peek() != target {
		t.Fatalf("selected %q, want %q", selected.Peek(), target)
	}
}
