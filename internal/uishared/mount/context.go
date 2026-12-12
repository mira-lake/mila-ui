package mount

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

// CurrentOrNil lets detached state objects defer their window work until
// mounted. Only the documented failure of ui.Current is optional.
func CurrentOrNil() (c *ui.Context) {
	defer func() {
		if r := recover(); r != nil {
			if msg, ok := r.(string); ok && strings.HasPrefix(msg, "ui.Current called outside a window") {
				return
			}
			panic(r)
		}
	}()
	return ui.Current()
}
