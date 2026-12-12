package timer

import (
	"time"

	"github.com/egoist/mygo/ui"
)

func timeOpt(static time.Time, fn func() time.Time) (read func() time.Time, dynamic bool, initial time.Time) {
	if fn != nil {
		m := ui.NewMemoFunc(fn, func(a, b time.Time) bool {
			return a.Equal(b) && a.Location() == b.Location() && a.IsZero() == b.IsZero()
		})
		return m.Get, true, m.Peek()
	}
	return func() time.Time { return static }, false, static
}
