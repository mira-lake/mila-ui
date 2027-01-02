package reorderlist_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
)

func TestGroupCollapseToggleFocusHandoff(t *testing.T) {
	t.Run("preserves host destination focus", func(t *testing.T) {
		var state reorderlist.State
		groups := ui.NewSignalFunc([]reorderlist.Group{
			{ID: "fav", Title: "Favorites", Items: []reorderlist.Item{{ID: "a", Title: "Alpha"}}},
		}, nil)
		var dest ui.Element

		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				reorderlist.Groups(&state, groups, reorderlist.GroupOptions{
					OnMove: func(reorderlist.GroupMove) {},
					OnToggleCollapse: func(id string, collapsed bool) {
						next := slices.Clone(groups.Peek())
						for i := range next {
							if next[i].ID == id {
								next[i].Collapsed = collapsed
							}
						}
						groups.Set(next)
						dest.Focus()
					},
				})
				dest = button.Button("Destination", button.Options{})
			})
		}, testkit.WithSize(360, 260), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustClick("Collapse group Favorites")
		h.SettleFrames(3)

		if !h.Focused("Destination") {
			t.Fatalf("collapse toggle clobbered host destination focus: destFocused=%v expandFocused=%v",
				h.Focused("Destination"), h.Focused("Expand group Favorites"))
		}
		if h.Focused("Expand group Favorites") {
			t.Fatal("rebuilt expand toggle stole focus from destination")
		}
	})

	t.Run("preserves host overlay focus", func(t *testing.T) {
		var state reorderlist.State
		groups := ui.NewSignalFunc([]reorderlist.Group{
			{ID: "fav", Title: "Favorites", Items: []reorderlist.Item{{ID: "a", Title: "Alpha"}}},
		}, nil)
		showOverlay := ui.NewSignal(false)
		var anchor ui.Element
		var popBtn ui.Element

		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				reorderlist.Groups(&state, groups, reorderlist.GroupOptions{
					OnMove: func(reorderlist.GroupMove) {},
					OnToggleCollapse: func(id string, collapsed bool) {
						next := slices.Clone(groups.Peek())
						for i := range next {
							if next[i].ID == id {
								next[i].Collapsed = collapsed
							}
						}
						groups.Set(next)
						showOverlay.Set(true)
						ui.Flush()
						if popBtn.Valid() {
							popBtn.Focus()
						}
					},
				})
				anchor = button.Button("Anchor", button.Options{})
				ui.Show(showOverlay, func() {
					ui.AttachTo(anchor, ui.Placement{Side: ui.SideBottom}, func(ui.Element) {
						popBtn = button.Button("Overlay action", button.Options{})
					})
				})
			})
		}, testkit.WithSize(360, 260), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustClick("Collapse group Favorites")
		h.SettleFrames(3)

		if !h.Focused("Overlay action") {
			t.Fatalf("collapse toggle clobbered overlay focus: overlayFocused=%v expandFocused=%v",
				h.Focused("Overlay action"), h.Focused("Expand group Favorites"))
		}
	})

	t.Run("keeps focus on rebuilt toggle without host redirect", func(t *testing.T) {
		var state reorderlist.State
		groups := ui.NewSignalFunc([]reorderlist.Group{
			{ID: "fav", Title: "Favorites", Items: []reorderlist.Item{{ID: "a", Title: "Alpha"}}},
		}, nil)

		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				reorderlist.Groups(&state, groups, reorderlist.GroupOptions{
					OnMove: func(reorderlist.GroupMove) {},
					OnToggleCollapse: func(id string, collapsed bool) {
						next := slices.Clone(groups.Peek())
						for i := range next {
							if next[i].ID == id {
								next[i].Collapsed = collapsed
							}
						}
						groups.Set(next)
					},
				})
				button.Button("Outside", button.Options{})
			})
		}, testkit.WithSize(360, 260), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustClick("Collapse group Favorites")
		h.SettleFrames(3)
		if !h.Focused("Expand group Favorites") {
			t.Fatal("rebuilt expand toggle did not retain focus after collapse click")
		}

		h.MustClick("Expand group Favorites")
		h.SettleFrames(3)
		if !h.Focused("Collapse group Favorites") {
			t.Fatal("rebuilt collapse toggle did not retain focus after expand click")
		}

		// Keyboard activation also keeps focus on the rebuilt toggle button.
		h.Key(0, ui.KeyEnter)
		h.SettleFrames(3)
		if !h.Focused("Expand group Favorites") {
			t.Fatal("rebuilt expand toggle did not retain focus after keyboard Enter")
		}
	})

	t.Run("preserves reactive overlay autofocus without flush in callback", func(t *testing.T) {
		var state reorderlist.State
		groups := ui.NewSignalFunc([]reorderlist.Group{
			{ID: "fav", Title: "Favorites", Items: []reorderlist.Item{{ID: "a", Title: "Alpha"}}},
		}, nil)
		showOverlay := ui.NewSignal(false)
		var anchor ui.Element

		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				reorderlist.Groups(&state, groups, reorderlist.GroupOptions{
					OnMove: func(reorderlist.GroupMove) {},
					OnToggleCollapse: func(id string, collapsed bool) {
						next := slices.Clone(groups.Peek())
						for i := range next {
							if next[i].ID == id {
								next[i].Collapsed = collapsed
							}
						}
						groups.Set(next)
						showOverlay.Set(true)
					},
				})
				anchor = button.Button("Anchor", button.Options{})
				ui.Show(showOverlay, func() {
					ui.AttachTo(anchor, ui.Placement{Side: ui.SideBottom}, func(ui.Element) {
						button.Button("Overlay action", button.Options{}).AutoFocus()
					})
				})
			})
		}, testkit.WithSize(360, 260), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustClick("Collapse group Favorites")
		h.SettleFrames(3)

		if !h.Focused("Overlay action") {
			t.Fatalf("collapse toggle clobbered reactive overlay autofocus: overlayFocused=%v expandFocused=%v",
				h.Focused("Overlay action"), h.Focused("Expand group Favorites"))
		}
	})
}
