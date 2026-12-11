package toolbar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var menuSubmenuAdapter = toolbarcore.SubmenuAdapter[menu.MenuGroup, menu.Entry]{
	GroupID:          func(g *menu.MenuGroup) string { return g.ID },
	GroupItems:       func(g *menu.MenuGroup) []menu.Entry { return g.Items },
	SetGroupItems:    func(g *menu.MenuGroup, items []menu.Entry) { g.Items = items },
	GroupActionLabel: func(g *menu.MenuGroup) string { return g.ActionLabel },
	GroupOnAction:    func(g *menu.MenuGroup) func() { return g.OnAction },
	SetGroupOnAction: func(g *menu.MenuGroup, fn func()) { g.OnAction = fn },
	EntryID:          func(e *menu.Entry) string { return e.ID },
	SetEntryID:       func(e *menu.Entry, id string) { e.ID = id },
	EntryDisabled:    func(e *menu.Entry) bool { return e.Disabled },
	SetDisabled:      func(e *menu.Entry, d bool) { e.Disabled = d },
	EntryChecked:     func(e *menu.Entry) *bool { return e.Checked },
	SetChecked:       func(e *menu.Entry, b *bool) { e.Checked = b },
	EntryChildren:    func(e *menu.Entry) []menu.MenuGroup { return e.Children },
}

func buildInlinePopup(c *ui.Context, parts ui.MenuParts, core *toolbarcore.State, item Item, o Options, available func() bool) {
	core.SubmenuActions.Reset()
	rootChildren := item.Children
	proj := &core.SubmenuActions
	dispatch := o.OnAction

	var level func(groups []menu.MenuGroup, prefix toolbarcore.MenuPath, ancestors *toolbarcore.AncestorChain[menu.MenuGroup], ancestorCloned bool) ([]menu.MenuGroup, overlay.SubmenuSource[menu.MenuGroup])
	level = func(groups []menu.MenuGroup, prefix toolbarcore.MenuPath, ancestors *toolbarcore.AncestorChain[menu.MenuGroup], ancestorCloned bool) ([]menu.MenuGroup, overlay.SubmenuSource[menu.MenuGroup]) {
		projected, branches, levelCloned := toolbarcore.ProjectSubmenuLevel(
			proj, rootChildren, groups, prefix, ancestorCloned, dispatch != nil, available, &menuSubmenuAdapter,
		)
		if branches.Empty() {
			return projected, nil
		}
		curAnc := toolbarcore.PushAncestor(ancestors, groups)
		childCloned := ancestorCloned || levelCloned
		return projected, func(group, row int) ([]menu.MenuGroup, overlay.SubmenuSource[menu.MenuGroup]) {
			if group < 0 || group >= len(groups) || row < 0 || row >= len(groups[group].Items) {
				return nil, nil
			}
			childGroups := groups[group].Items[row].Children
			if len(childGroups) == 0 || toolbarcore.HasAncestor(curAnc, childGroups) {
				return nil, nil
			}
			step, ok := branches.Lookup(group, row)
			if !ok {
				return nil, nil
			}
			return level(childGroups, toolbarcore.AppendMenuPath(prefix, step), curAnc, childCloned)
		}
	}

	groups, children := level(rootChildren, toolbarcore.MenuPath{}, nil, false)
	if children != nil {
		slot := overlay.SubmenuSourceFor[menu.MenuGroup](parts.Trigger)
		previous := *slot
		*slot = children
		defer func() { *slot = previous }()
	}
	width := toolbarcore.SanitizePositiveWidth(o.MenuWidth)
	if width <= 0 {
		width, _ = childMenuDimensions(c, rootChildren, o, theme.TokensOf(c).Typography.Body)
	}
	menu.BuildPopup(c, parts, groups, menu.Options{
		Label: item.Label, Width: width, MaxHeight: o.MenuMaxHeight,
		OnAction: func(id string) {
			if !available() {
				return
			}
			liveID, toggle, checkedPtr, invoke := toolbarcore.ResolveProjectedAction(proj, rootChildren, id, dispatch != nil, &menuSubmenuAdapter)
			if toggle && checkedPtr != nil {
				*checkedPtr = !*checkedPtr
			}
			if invoke {
				dispatch(liveID)
			}
		},
	}, true)
}
