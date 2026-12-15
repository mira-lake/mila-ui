package threadpanel

import (
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

func TestDiscardCompositionOnlyUndoesThePendingEdit(t *testing.T) {
	for _, step := range []string{"first", "updated", "undone"} {
		undone := step == "undone"
		buffer := editor.NewBuffer("")
		buffer.Set("kept")
		before := buffer.Snapshot()
		version := buffer.Version()
		buffer.Edit(editor.Edit{Start: 4, End: 4, Text: "文"})
		if step != "first" {
			version = buffer.Version()
		}
		state := fileEdits{lastCodeBuf: buffer, marked: &fileComposition{
			buffer: buffer, before: before, version: version,
		}}
		if undone && (!buffer.Undo() || !buffer.CanRedo()) {
			t.Fatal("missing composition redo step")
		}
		state.discardComposition()
		if state.marked != nil || state.lastCodeVer != buffer.Version() || buffer.String() != "kept" {
			t.Fatalf("step=%s, text=%q, version=%d, marked=%v", step, buffer.String(), state.lastCodeVer, state.marked != nil)
		}
		if !buffer.Redo() || buffer.String() != "kept文" {
			t.Fatalf("step=%s, redo restored %q", step, buffer.String())
		}
	}
}
