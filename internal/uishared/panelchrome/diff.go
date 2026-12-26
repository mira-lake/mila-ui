package panelchrome

import (
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

// NewDiffBuffers creates a pair of editor buffers from oldText and newText.
func NewDiffBuffers(oldText, newText string) (*editor.Buffer, *editor.Buffer) {
	return editor.NewBuffer(oldText), editor.NewBuffer(newText)
}

// SyncReadOnlyDiffBuffers populates ds with syntax-highlighted read-only
// buffers for filePath and schedules resetting scroll and line selection.
func SyncReadOnlyDiffBuffers(ds *editor.DiffState, filePath, language, oldText, newText string) {
	oldBuf, newBuf := NewDiffBuffers(oldText, newText)
	if lang := ResolveCodeLanguage(filePath, language); lang != nil {
		oldBuf.SetLanguage(lang)
		newBuf.SetLanguage(lang)
	}
	ds.Old = oldBuf
	ds.New = newBuf
	mount.ScheduleAction(func() {
		if ds.Old == oldBuf && ds.New == newBuf {
			ds.SetScrollY(0)
			ds.SetSelectedLines(editor.DiffLineRange{}, false)
		}
	})
}
