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

// An undo may restore the original bytes under a new version and different chunk boundaries.
func (m *editorComposition) textChanged() bool {
	current := m.buffer.Snapshot()
	return current.Version() != m.before.Version() && !SnapshotsEqual(current, m.before)
}

func (m *editorComposition) endingsChanged() bool {
	current := m.buffer.Snapshot()
	// SetLineEnding can change the bytes without advancing Version.
	// Uniform files only need their first break compared.
	if !m.mixed && !m.buffer.MixedLineEndings() {
		return current.LineEndingAt(0) != m.before.LineEndingAt(0)
	}
	for i := 0; i < current.LineCount()-1; i++ {
		if current.LineEndingAt(i) != m.before.LineEndingAt(i) {
			return true
		}
	}
	return false
}

// SnapshotsEqual compares normalized LF text across different chunk boundaries
// without joining either snapshot into a string.
func SnapshotsEqual(current, before editor.Snapshot) bool {
	if current.Len() != before.Len() {
		return false
	}
	return equalRange(current, 0, current.Len(), before, 0)
}

func equalRange(current editor.Snapshot, start, end int, before editor.Snapshot, offset int) bool {
	stop := offset + end - start
	current.Chunks(start, end, func(chunk string) bool {
		before.Chunks(offset, offset+len(chunk), func(part string) bool {
			if !strings.HasPrefix(chunk, part) {
				return false
			}
			chunk = chunk[len(part):]
			offset += len(part)
			return true
		})
		return len(chunk) == 0
	})
	return offset == stop
}
