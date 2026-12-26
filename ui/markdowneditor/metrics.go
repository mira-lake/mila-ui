package markdowneditor

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
)

// watchMetrics coalesces display-only work. Explicit state reads, saves and
// OnChange still see the current version, even between frames.
func (v *view) watchMetrics() {
	v.metrics = ui.NewSignal(uint64(0))
	v.displayDirty = ui.NewMemo(func() bool {
		v.metrics.Get()
		return ui.Untrack(func() string { return v.Markdown() }) != codechrome.SavedMarkdown(v.State).Get()
	}).Get
	var pending, posted, paused bool
	refresh := func() {
		if pending && v.State.view == v && !v.pausedPeek() {
			pending = false
			v.metrics.Set(v.metrics.Peek() + 1)
		}
	}
	wake := mount.NewFrameWake(v.ctx(), refresh)
	v.flushMetrics = func() {
		wake.Cancel()
		refresh()
	}
	var generation, version, revision uint64
	var mode Mode
	var buffer *editor.Buffer
	readers.Watch(func() bool {
		if v.paused() {
			return paused
		}
		m := v.observe()
		ver := v.activeVersion(m)
		rev := v.revisionSignal().Get()
		return !paused && m == mode && ver == version && rev == revision && buffer == v.sourceState.Buffer
	}, func() {
		wake.Cancel()
		if v.pausedPeek() {
			paused = true
			return
		}
		m := v.Mode()
		ver := v.activeVersion(m)
		edited := !paused && generation == v.generation && m == mode && buffer == v.sourceState.Buffer && ver != version
		paused = false
		buffer = v.sourceState.Buffer
		generation, mode, version, revision = v.generation, m, ver, v.revisionSignal().Peek()
		pending = true
		if !edited {
			refresh()
			return
		}
		// Batch expensive exports until typing pauses. Small documents
		// only need one update after the current event batch.
		const large = 64 << 10
		if mode == ModeSource && buffer.Len() >= large || mode == ModeRich && v.doc.Text().Len() >= large {
			wake.Schedule(motion.FramePace{FPS: 6}, false, 0)
		} else if !posted {
			posted = true
			v.ctx().Post(func() {
				posted = false
				if !wake.Pending() {
					refresh()
				}
			})
		}
	})
}
