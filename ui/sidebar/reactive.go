package sidebar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

func guardClick(el ui.Element, fn func()) {
	blocked := mount.GuardSelfRelease(el, nil)
	el.OnClick(func() {
		if !blocked() {
			fn()
		}
	})
}
