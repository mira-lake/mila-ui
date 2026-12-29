package filetreecore

// SearchTarget connects an external search field to the tree's own
// projection and cursor without exposing native row keys to callers.
type SearchTarget struct {
	navigate func(submit bool) bool
}

func (t *SearchTarget) searchTarget() *SearchTarget { return t }

func BindSearch(t *SearchTarget, navigate func(bool) bool) { t.navigate = navigate }

func EnterResults(tree interface{ searchTarget() *SearchTarget }, submit bool) bool {
	navigate := tree.searchTarget().navigate
	return navigate != nil && navigate(submit)
}
