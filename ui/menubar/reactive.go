package menubar

import (
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	menupkg "github.com/mira-lake/mila-ui/ui/menu"
)

// menuSubmenuPlaceholder marks an expandable submenu row so nested children
// are projected lazily via overlay.SubmenuSource only when that level opens.
var menuSubmenuPlaceholder = []menupkg.MenuGroup{{ID: "sub"}}

type groupAncestor struct {
	ptr  *menupkg.MenuGroup
	size int
	prev *groupAncestor
}

func pushGroupAncestor(prev *groupAncestor, groups []menupkg.MenuGroup) *groupAncestor {
	if len(groups) == 0 {
		return prev
	}
	return &groupAncestor{ptr: &groups[0], size: len(groups), prev: prev}
}

func hasGroupAncestor(anc *groupAncestor, groups []menupkg.MenuGroup) bool {
	if len(groups) == 0 {
		return false
	}
	target := &groups[0]
	for a := anc; a != nil; a = a.prev {
		if a.ptr == target && a.size == len(groups) {
			return true
		}
	}
	return false
}

// projectMenuLevel clones only the currently visible menu level and returns a
// lazy SubmenuSource carrying the active ancestor chain. Each expandable row
// checks the active path without descending into unopened branches, and
// cyclic back-edges are rendered disabled and non-expandable rather than being
// flattened into dispatchable command leaves.
func projectMenuLevel(
	groups []menupkg.MenuGroup,
	hasAction bool,
	prevAnc *groupAncestor,
) ([]menupkg.MenuGroup, overlay.SubmenuSource[menupkg.MenuGroup]) {
	if len(groups) == 0 {
		return nil, nil
	}
	curAnc := pushGroupAncestor(prevAnc, groups)
	out := make([]menupkg.MenuGroup, len(groups))
	hasExpandable := false
	for i, g := range groups {
		cg := g
		if len(g.Items) > 0 {
			cg.Items = make([]menupkg.Entry, len(g.Items))
			for j, it := range g.Items {
				ci := it
				if len(it.Children) > 0 {
					if hasGroupAncestor(curAnc, it.Children) {
						// Reject cyclic back-edge: keep disabled and non-dispatchable.
						ci.Children = nil
						ci.Disabled = true
					} else {
						ci.Children = menuSubmenuPlaceholder
						hasExpandable = true
					}
				} else if !hasAction && !readers.Writable(it.Checked) {
					ci.Disabled = true
				}
				cg.Items[j] = ci
			}
		}
		out[i] = cg
	}
	if !hasExpandable {
		return out, nil
	}
	return out, func(gIdx, rIdx int) ([]menupkg.MenuGroup, overlay.SubmenuSource[menupkg.MenuGroup]) {
		return projectChild(groups, gIdx, rIdx, hasAction, curAnc)
	}
}

func projectChild(groups []menupkg.MenuGroup, gIdx, rIdx int, hasAction bool, anc *groupAncestor) ([]menupkg.MenuGroup, overlay.SubmenuSource[menupkg.MenuGroup]) {
	if gIdx < 0 || gIdx >= len(groups) || rIdx < 0 || rIdx >= len(groups[gIdx].Items) {
		return nil, nil
	}
	child := groups[gIdx].Items[rIdx].Children
	if len(child) == 0 || hasGroupAncestor(anc, child) {
		return nil, nil
	}
	return projectMenuLevel(child, hasAction, anc)
}

// Compare projected snapshots. A publication can replace a
// reader in place. Reproject submenus, callbacks and mutable decorations
// conservatively because the snapshot does not own their contents.
func sameFlatGroups(a, b []menupkg.MenuGroup) bool {
	if len(a) != len(b) {
		return false
	}
	for i, g := range a {
		h := b[i]
		if g.ID != h.ID || g.Label != h.Label || g.ActionLabel != h.ActionLabel || g.OnAction != nil || h.OnAction != nil || len(g.Items) != len(h.Items) {
			return false
		}
		for j := range g.Items {
			x, y := &g.Items[j], &h.Items[j]
			if !plainCommand(x) || !plainCommand(y) {
				return false
			}
			if x.ID != y.ID || x.Label != y.Label || x.Prefix != y.Prefix || x.Value != y.Value ||
				x.Description != y.Description || x.InlineDescription != y.InlineDescription ||
				x.Icon != y.Icon || x.TrailingIcon != y.TrailingIcon || x.Disabled != y.Disabled || x.Danger != y.Danger ||
				x.KeepOpen != y.KeepOpen || x.Active != y.Active || x.Control != y.Control ||
				x.SearchPlaceholder != y.SearchPlaceholder || !readers.Same(x.Checked, y.Checked) ||
				!readers.Same(x.Selected, y.Selected) {
				return false
			}
		}
	}
	return true
}

func plainCommand(e *menupkg.Entry) bool {
	return len(e.Children) == 0 && e.Badge == nil && e.IconBadge == nil && e.Avatar == nil && e.Highlight == nil && e.Shortcut == nil
}
