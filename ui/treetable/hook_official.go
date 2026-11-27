//go:build !mila_enhanced

package treetable

import (
	"github.com/egoist/mygo/ui"
)

const reportsTreeExpansion = false

func configureTreeExpansion(_ *ui.OutlineState[treeTableKey], _ func(treeTableKey, bool), _ bool) {}
func clearTreeExpansionHook(_ *ui.OutlineState[treeTableKey])                                     {}

func configureTreeClick(_ *State, _ Options) bool { return false }
