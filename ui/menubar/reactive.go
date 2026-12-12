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
	prev *groupAncestor
}

func pushGroupAncestor(prev *groupAncestor, groups []menupkg.MenuGroup) *groupAncestor {
	if len(groups) == 0 {
		return prev
	}
	return &groupAncestor{ptr: &groups[0], prev: prev}
}

func hasGroupAncestor(anc *groupAncestor, groups []menupkg.MenuGroup) bool {
	if len(groups) == 0 {
		return false
	}
	target := &groups[0]
	for a := anc; a != nil; a = a.prev {
		if a.ptr == target {
			return true
		}
	}
	return false
}

// projectMenuLevel clones only the currently visible menu level and returns a
// lazy SubmenuSource carrying the active ancestor chain. Deep acyclic chains
// and shared DAG subtrees stay O(visible rows) with zero recursion, while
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
		if gIdx < 0 || gIdx >= len(groups) || rIdx < 0 || rIdx >= len(groups[gIdx].Items) {
			return nil, nil
		}
		child := groups[gIdx].Items[rIdx].Children
		if len(child) == 0 || hasGroupAncestor(curAnc, child) {
			return nil, nil
		}
		return projectMenuLevel(child, hasAction, curAnc)
	}
}
