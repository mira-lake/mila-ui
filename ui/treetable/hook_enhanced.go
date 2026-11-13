//go:build mila_enhanced

package treetable

import (
	"github.com/egoist/mygo/ui"
)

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

func configureTreeClick(s *TreeTableState, o TreeTableOptions) bool {
	if s.closed {
		s.outline.List.OnRowClick = nil
	} else {
		s.outline.List.OnRowClick = func(row int) {
			if row >= 0 && row < s.outline.Rows() {
				treeTableSubmit(s, s.outline.Item(row), o)
			}
		}
	}
	return true
}
