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
	refresh := func() { v.metrics.Set(v.metrics.Peek() + 1) }
	wake := mount.NewFrameWake(v.ctx(), refresh)
	var generation, version, revision uint64
	var mode Mode
	var buffer *editor.Buffer
	readers.Watch(func() bool {
		m := v.observe()
		ver := v.activeVersion(m)
		rev := v.revisionSignal().Get()
		return m == mode && ver == version && rev == revision && buffer == v.sourceState.Buffer
	}, func() {
		m := v.Mode()
		ver := v.activeVersion(m)
		edited := generation == v.generation && m == mode && buffer == v.sourceState.Buffer && ver != version
		buffer = v.sourceState.Buffer
		generation, mode, version, revision = v.generation, m, ver, v.revisionSignal().Peek()
		wake.Cancel()
		if !edited {
			refresh()
			return
		}
		// Batch large exports across a short burst of typing. Avoid a running
		// clock when the editor is idle or detached.
		pace := motion.FramePace{FPS: motion.FPS120}
		const large = 64 << 10
		if mode == ModeSource && v.sourceState.Buffer.Len() >= large || mode == ModeRich && v.doc.Text().Len() >= large {
			pace.FPS = 6
		}
		wake.Schedule(pace, false, 0)
	})
}
