package sidebar

import (
	"time"

	"github.com/egoist/mygo/ui"
)

var sidebarChangeTransition = ui.ElementTransition{
	Duration: 200 * time.Millisecond, Colors: true,
	Enter: &ui.Motion{Collapse: true, Opacity: 1},
	Exit:  &ui.Motion{Collapse: true},
}
