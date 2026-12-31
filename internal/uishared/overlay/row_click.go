package overlay

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

// RowClick keeps one native click sequence on the target that changed the rows.
type RowClick struct {
	target    string
	displaced bool
}

// Watch observes the popup and, for inline search, its separate input host.
// Typing or navigating can change the rows between two counted presses.
func (click *RowClick) Watch(roots ...ui.Element) {
	click.displaced = false
	for _, root := range roots {
		mount.ObserveInput(root, func(ev ui.InputEvent) {
			if ev.Kind == ui.InputKeyDown || ev.Kind == ui.InputText || ev.Kind == ui.InputPointerDown && ev.Clicks <= 1 {
				click.displaced = false
			}
		})
	}
}

// Displace records an accepted pointer action that changed the rows.
func (click *RowClick) Displace(target string) {
	click.target, click.displaced = target, true
}

// Allows rejects a native repeat that landed on a different target.
func (click *RowClick) Allows(target string) bool {
	return !click.displaced || click.target == target
}
