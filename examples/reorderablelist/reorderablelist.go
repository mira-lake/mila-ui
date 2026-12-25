// Package reorderablelistexamples contains canonical, compilable Mila UI reorderable list usage examples.
package reorderablelistexamples

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

// PriorityModel holds host-owned state for flat priority reorderable list examples.
type PriorityModel struct {
	List  reorderlist.State
	Items *ui.Signal[[]reorderlist.Item]
}

// CommandEntry describes one reorderable command row with an inline toggle and lock flag.
type CommandEntry struct {
	ID, Title, Detail, Shortcut string
	Enabled                     *ui.Signal[bool]
	Locked                      bool
}

// CommandModel holds host-owned state for actionable command reorderable list examples.
type CommandModel struct {
	List    reorderlist.State
	Entries *ui.Signal[[]CommandEntry]
}

// GroupsModel holds host-owned state for grouped collapsible reorderable list examples.
type GroupsModel struct {
	List   reorderlist.State
	Groups *ui.Signal[[]reorderlist.Group]
}

// VisibilityModel holds host-owned state for two-group visible/hidden preference lists.
type VisibilityModel struct {
	List     reorderlist.State
	Groups   *ui.Signal[[]reorderlist.Group]
	Visible  map[string]*ui.Signal[bool]
	FastMode map[string]bool
}

// ReorderableList01 demonstrates a numbered priority reorderable list backed by host-owned items.
//
//mila:example ReorderableList-01
func ReorderableList01(model *PriorityModel) {
	// Retain model.List (reorderlist.State) and initialize model.Items with
	// ui.NewSignalFunc([]reorderlist.Item{...}, nil) on the owning model.
	reorderlist.List(&model.List, model.Items, reorderlist.Options{
		Label: prop.Str("Model routing priority"),
		OnReorder: func(mv reorderlist.Move) {
			model.Items.Set(reorderlist.MoveSlice(model.Items.Peek(), mv.From, mv.To))
		},
	}).Style(style.MaxWidth(560))
}

// ReorderableList02 demonstrates an actionable reorderable list with inline switches, badges, and row removal.
//
//mila:example ReorderableList-02
func ReorderableList02(model *CommandModel) {
	// Retain model.List (reorderlist.State) and model.Entries (*ui.Signal[[]CommandEntry])
	// on the owning model with stable command IDs.
	items := func() []reorderlist.Item {
		entries := model.Entries.Get()
		out := make([]reorderlist.Item, len(entries))
		for i, cmd := range entries {
			out[i] = reorderlist.Item{
				ID:       cmd.ID,
				Title:    cmd.Title,
				Detail:   cmd.Detail,
				Disabled: cmd.Locked,
				Trailing: func() {
					tag.Tag(cmd.Shortcut, tag.Options{
						Tone:    func() tag.Tone { return tag.Neutral },
						Variant: tag.Subtle,
					})
				},
				Actions: func() {
					toggle.Switch(cmd.Enabled, toggle.SwitchOptions{
						Label: prop.Str(cmd.Title),
					}).Style(style.AlignSelf(style.Center))
					button.IconButton("Remove "+cmd.Title, icons.X(), button.Style{
						Variant: button.Quiet,
						Size:    button.Small,
					}).Disabled(cmd.Locked).OnClick(func() {
						next := slices.Clone(model.Entries.Peek())
						model.Entries.Set(slices.DeleteFunc(next, func(e CommandEntry) bool {
							return e.ID == cmd.ID
						}))
					})
				},
			}
		}
		return out
	}
	reorderlist.List(&model.List, items, reorderlist.Options{
		Label:     prop.Str("Quick command order"),
		MaxHeight: 324,
		OnReorder: func(mv reorderlist.Move) {
			model.Entries.Set(reorderlist.MoveSlice(model.Entries.Peek(), mv.From, mv.To))
		},
	}).Style(style.MaxWidth(600))
}

// ReorderableList03 demonstrates a compact single-line reorderable list without ordinal badges.
//
//mila:example ReorderableList-03
func ReorderableList03(model *PriorityModel) {
	// Retain model.List (reorderlist.State) and model.Items (*ui.Signal[[]reorderlist.Item]) on the owning model.
	reorderlist.List(&model.List, model.Items, reorderlist.Options{
		Label:       prop.Str("Compact command order"),
		Compact:     true,
		HideNumbers: true,
		MaxHeight:   420,
		OnReorder: func(mv reorderlist.Move) {
			model.Items.Set(reorderlist.MoveSlice(model.Items.Peek(), mv.From, mv.To))
		},
	}).Style(style.MaxWidth(440))
}

// ReorderableList04 demonstrates collapsible vertical groups with cross-group drag and keyboard moves.
//
//mila:example ReorderableList-04
func ReorderableList04(model *GroupsModel) {
	// Retain model.List (reorderlist.State) and model.Groups (*ui.Signal[[]reorderlist.Group])
	// on the owning model. Item IDs must be unique across all groups.
	reorderlist.Groups(&model.List, model.Groups, reorderlist.GroupOptions{
		List: reorderlist.Options{
			Label:     prop.Str("Grouped command order"),
			Compact:   true,
			MaxHeight: 444,
		},
		OnToggleCollapse: func(id string, collapsed bool) {
			next := slices.Clone(model.Groups.Peek())
			for i := range next {
				if next[i].ID == id {
					next[i].Collapsed = collapsed
				}
			}
			model.Groups.Set(next)
		},
		OnMove: func(mv reorderlist.GroupMove) {
			model.Groups.Set(reorderlist.ApplyGroupMove(model.Groups.Peek(), mv))
		},
	}).Style(style.MaxWidth(440))
}

// ReorderableList05 demonstrates visible/hidden groups synchronized with per-row visibility switches.
//
//mila:example ReorderableList-05
func ReorderableList05(model *VisibilityModel) {
	// Retain model.List (reorderlist.State), model.Groups (*ui.Signal[[]reorderlist.Group])
	// with group IDs "visible" and "hidden", model.Visible (map[string]*ui.Signal[bool]),
	// and model.FastMode (map[string]bool) for models that support Fast mode.
	syncVisible := func() {
		for _, group := range model.Groups.Peek() {
			for _, item := range group.Items {
				if sig := model.Visible[item.ID]; sig != nil {
					sig.Set(group.ID == "visible")
				}
			}
		}
	}
	groups := func() []reorderlist.Group {
		src := model.Groups.Get()
		out := make([]reorderlist.Group, len(src))
		for gi, group := range src {
			out[gi] = group
			out[gi].Items = slices.Clone(group.Items)
			for i, item := range out[gi].Items {
				visible := model.Visible[item.ID]
				if model.FastMode[item.ID] {
					out[gi].Items[i].Trailing = func() {
						tag.Tag("Fast mode", tag.Options{
							Tone:    func() tag.Tone { return tag.Neutral },
							Variant: tag.Subtle,
						})
					}
				}
				out[gi].Items[i].Actions = func() {
					toggle.Switch(visible, toggle.SwitchOptions{
						Label: prop.Str("Show " + item.Title),
					}).Style(style.AlignSelf(style.Center)).OnChange(func() {
						target := "hidden"
						if visible.Peek() {
							target = "visible"
						}
						model.Groups.Set(reorderlist.MoveToGroup(model.Groups.Peek(), item.ID, target, -1))
						syncVisible()
						model.List.Reveal(item.ID)
					})
				}
			}
		}
		return out
	}
	reorderlist.Groups(&model.List, groups, reorderlist.GroupOptions{
		List: reorderlist.Options{
			Label:     prop.Str("Model visibility"),
			MaxHeight: 420,
		},
		OnMove: func(mv reorderlist.GroupMove) {
			model.Groups.Set(reorderlist.ApplyGroupMove(model.Groups.Peek(), mv))
			syncVisible()
		},
	}).Style(style.MaxWidth(600))
}

// ReorderableList06 limits dragging to the grip and title. The body and
// trailing actions remain independent.
//
//mila:example ReorderableList-06
func ReorderableList06(model *PriorityModel) {
	reorderlist.List(&model.List, model.Items, reorderlist.Options{
		DragHandle: reorderlist.HandleHeader,
		Label:      prop.Str("Service order"),
		OnReorder: func(m reorderlist.Move) {
			model.Items.Set(reorderlist.MoveSlice(model.Items.Peek(), m.From, m.To))
		},
	})
}

// ReorderableGrid01 retains selection while the host changes tile order.
//
//mila:example ReorderableGrid-01
func ReorderableGrid01(tiles *ui.Signal[[]reorderlist.GridItem], selected *ui.Signal[string], open func(string)) {
	reorderlist.Grid(tiles, reorderlist.GridOptions{
		Label: prop.Str("Balances"), SelectedID: selected, OnActivate: open,
		MinWidth: 164, Height: 72,
		OnReorder: func(m reorderlist.Move) {
			tiles.Set(reorderlist.MoveSlice(tiles.Peek(), m.From, m.To))
		},
	}).Style(style.Width(style.Fill), style.Height(228))
}
