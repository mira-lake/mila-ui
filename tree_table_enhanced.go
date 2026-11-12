//go:build mila_enhanced

package mila

import "github.com/egoist/mygo/ui"

func configureTreeExpansion(s *ui.OutlineState[treeTableKey], fn func(treeTableKey, bool), reduced bool) {
	s.OnOpenChange = fn
	s.ReduceMotion = reduced
	s.List.RevealRows = !reduced
}
func clearTreeExpansionHook(s *ui.OutlineState[treeTableKey]) {
	s.OnOpenChange = nil
	s.ReduceMotion = true
	s.List.RevealRows = false
}
