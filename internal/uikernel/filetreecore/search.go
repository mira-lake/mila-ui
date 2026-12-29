package filetreecore

// SearchTarget connects an external search field to the tree's own
// projection and cursor without exposing native row keys to callers.
type SearchTarget struct {
	navigate func(owner uint64, submit, repeat bool) bool
}

func (t *SearchTarget) searchTarget() *SearchTarget { return t }

func BindSearch(t *SearchTarget, navigate func(uint64, bool, bool) bool) { t.navigate = navigate }

func EnterResults(tree interface{ searchTarget() *SearchTarget }, owner uint64, submit, repeat bool) bool {
	navigate := tree.searchTarget().navigate
	return navigate != nil && navigate(owner, submit, repeat)
}
