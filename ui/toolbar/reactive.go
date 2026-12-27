package toolbar

import "slices"

// cloneGroupsTopLevel clones the top-level Group slice, each group's Items
// slice, and shallow Badge/IconBadge/Shortcut option structs so subsequent host
// buffer reuse never corrupts built toolbar items, while keeping item.Children
// referencing the live menu tree for live ancestor and leaf re-validation.
func cloneGroupsTopLevel(groups []Group) []Group {
	if len(groups) == 0 {
		return nil
	}
	out := make([]Group, len(groups))
	for i, g := range groups {
		cg := Group{ID: g.ID, Label: g.Label}
		if len(g.Items) > 0 {
			cg.Items = make([]Item, len(g.Items))
			for j, it := range g.Items {
				ci := it
				if it.IconBadge != nil {
					cp := *it.IconBadge
					ci.IconBadge = &cp
				}
				if it.Badge != nil {
					cp := *it.Badge
					ci.Badge = &cp
				}
				if it.Shortcut != nil {
					cp := *it.Shortcut
					ci.Shortcut = &cp
				}
				cg.Items[j] = ci
			}
		}
		out[i] = cg
	}
	return out
}

func equalStringSlices(a, b []string) bool {
	return slices.Equal(a, b)
}
