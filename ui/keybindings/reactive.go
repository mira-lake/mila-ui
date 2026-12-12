package keybindings

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

// DataSource supplies caller-owned keybinding groups, scopes, and items.
type DataSource interface {
	Data | func() Data | *ui.Signal[Data] | *ui.Memo[Data] | *ui.Async[Data]
}

func cloneData(d Data) Data {
	out := Data{}
	if len(d.Groups) > 0 {
		out.Groups = make([]Group, len(d.Groups))
		for i, g := range d.Groups {
			g.SearchTerms = slices.Clone(g.SearchTerms)
			out.Groups[i] = g
		}
	}
	if len(d.Scopes) > 0 {
		out.Scopes = slices.Clone(d.Scopes)
	}
	if len(d.Items) > 0 {
		out.Items = make([]Item, len(d.Items))
		for i, it := range d.Items {
			it.SearchTerms = slices.Clone(it.SearchTerms)
			out.Items[i] = it
		}
	}
	return out
}
