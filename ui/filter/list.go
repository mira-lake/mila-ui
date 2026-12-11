package filter

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
)

type facetList struct {
	state ui.ListState
	pool  *handlepool.Pool
}

// The native list retains its row builder. Give its page the list's lifetime
// and return the window binding when the page disappears.
func nativeFacetList(c *ui.Context, owner ui.Element) *ui.ListState {
	list := ui.Local(owner, "facet-list", func() facetList {
		pool := handlepool.For(c)
		return facetList{state: ui.ListState{Handle: pool.Take()}, pool: pool}
	})
	return &list.state
}

// Close returns the list handle when its owning page unmounts.
func (l *facetList) Close() error {
	h := l.state.Handle
	// Clear the native list state too so any retained frame builder or label
	// closures release host filter rows immediately on menu dismissal.
	l.state = ui.ListState{}
	l.pool.Put(h)
	return nil
}
