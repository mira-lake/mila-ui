//go:build !mila_enhanced

package treetable

import (
	"github.com/egoist/mygo/ui"
)

func configureTreeExpansion(_ *ui.OutlineState[treeTableKey], _ func(treeTableKey, bool), _ bool) {}
func clearTreeExpansionHook(_ *ui.OutlineState[treeTableKey])                                     {}

func configureTreeClick(_ *TreeTableState, _ TreeTableOptions) bool { return false }
