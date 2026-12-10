//go:build mila_enhanced

package treetable

import (
	"github.com/egoist/mygo/ui"
)

const reportsTreeExpansion = true

func configureTreeExpansion(s *ui.OutlineState[treeTableKey], fn func(treeTableKey, bool), reduced bool) {
	s.OnOpenChange = fn
	s.ReduceMotion = reduced
	s.List.RevealRows = !reduced
}
func clearTreeExpansionHook(s *ui.OutlineState[treeTableKey]) {
	s.OnOpenChange = nil
	s.List.OnRowClick = nil
	s.ReduceMotion = true
	s.List.RevealRows = false
}

func configureTreeClick(s *State, o Options) bool {
	outline := s.outline
	if s.tree.Closed() || o.ExpandMode == ExpandOnChevronOrDoubleClick {
		outline.List.OnRowClick = nil
	} else {
		outline.List.OnRowClick = func(row int) {
			if row >= 0 && row < outline.Rows() {
				treeTableSubmit(s, outline.Item(row), o)
			}
		}
	}
	return true
}
