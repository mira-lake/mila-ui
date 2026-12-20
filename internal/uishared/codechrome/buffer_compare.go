package codechrome

import (
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

// BufferTextEquals reports whether buf's normalized LF text equals want
// byte-for-byte without materializing the full buffer as a string.
// A nil buf is treated as empty text, matching (*editor.Buffer).String.
func BufferTextEquals(buf *editor.Buffer, want string) bool {
	if buf == nil {
		return want == ""
	}
	return SnapshotTextEquals(buf.Snapshot(), want)
}

// SnapshotTextEquals compares normalized LF text without joining the chunks.
func SnapshotTextEquals(snap editor.Snapshot, want string) bool {
	if snap.Len() != len(want) {
		return false
	}
	if len(want) == 0 {
		return true
	}
	rest := want
	matched := true
	snap.Chunks(0, snap.Len(), func(chunk string) bool {
		if !strings.HasPrefix(rest, chunk) {
			matched = false
			return false
		}
		rest = rest[len(chunk):]
		return true
	})
	return matched && len(rest) == 0
}
