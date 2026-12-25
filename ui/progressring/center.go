package progressring

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// centerTheme bridges the painter's scoped ink to the numeric text binding.
// An unset override lets the binding follow the mounted token reader.
type centerTheme struct {
	override    s.Color
	overrideRev *ui.Signal[uint64]
	post        func(func())
	latest      s.Color
	queued      bool
}

func (ct *centerTheme) get() s.Color {
	_ = ct.overrideRev.Get()
	return ct.override
}

func (ct *centerTheme) sample(ink s.Color) {
	// A return to the committed color also supersedes any pending sample.
	ct.latest = ink
	if ct.queued || ct.post == nil || ct.override == ink {
		return
	}
	ct.queued = true
	ct.post(func() {
		ct.queued = false
		if ct.post != nil && ct.override != ct.latest {
			ct.override = ct.latest
			ct.overrideRev.Set(ct.overrideRev.Peek() + 1)
		}
	})
}
