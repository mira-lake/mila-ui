package changespanel

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
)

type indexedReviewNote struct {
	Index int
	Note  ReviewNote
}

type noteKey struct {
	root              string
	note              ReviewNote
	staged, hasStaged bool
}

// IDs distinguish notes within one snapshot. Only an unchanged location
// and host revision can carry an anchor into another snapshot.
func noteIdentity(root string, n ReviewNote) noteKey {
	key := noteKey{root: root}
	if n.Staged != nil {
		key.staged, key.hasStaged = *n.Staged, true
		n.Staged = nil
	}
	if n.Line <= 0 {
		n.Line, n.EndLine = 0, 0
	} else if n.EndLine <= n.Line {
		n.EndLine = 0
	}
	if n.ID != "" {
		n.Body = ""
	}
	n.Snippet = ""
	key.note = n
	return key
}

type noteAnchors map[noteKey][]noteAnchor

// noteAnchor keeps the original send metadata (origin, snippet) alongside the
// latest verified staging side (currentStaged, duplicate) after unique-path moves.
type noteAnchor struct {
	origin        threadcore.ChangeFileIdentity
	currentStaged bool
	duplicate     bool
	snippet       string
	hasSideText   bool
}

func (a noteAnchor) currentIdentity() threadcore.ChangeFileIdentity {
	id := a.origin
	id.Staged = a.origin.AllowStaging && a.currentStaged
	return id
}

func hasExcerptSide(id threadcore.ChangeFileIdentity, oldSide bool) bool {
	if oldSide {
		return id.HasOldText
	}
	return id.HasNewText
}

func anchorMatchesNote(a noteAnchor, n ReviewNote) bool {
	if n.Revision != "" && a.origin.Revision != n.Revision {
		return false
	}
	if n.Line > 0 && n.Snippet != "" {
		return a.hasSideText && a.snippet == n.Snippet
	}
	return true
}

// matchNoteFile is the single candidate rule shared across initial anchoring,
// anchor reuse, inline placement, and jump navigation.
func matchNoteFile(
	data Data,
	file File,
	id threadcore.ChangeFileIdentity,
	dup bool,
	n ReviewNote,
	prev []noteAnchor,
) (int, noteAnchor, bool) {
	if file.Path != n.Path {
		return -1, noteAnchor{}, false
	}
	if len(prev) > 0 {
		for i, a := range prev {
			if !anchorMatchesNote(a, n) {
				continue
			}
			if a.currentIdentity().SameContent(id, !dup && !a.duplicate, false) {
				updated := a
				updated.currentStaged = id.Staged
				updated.duplicate = dup
				return i, updated, true
			}
		}
		return -1, noteAnchor{}, false
	}
	if data.AllowStaging && n.Staged != nil && id.Staged != *n.Staged {
		return -1, noteAnchor{}, false
	}
	if n.Revision != "" && id.Revision != n.Revision {
		return -1, noteAnchor{}, false
	}
	hasSide := hasExcerptSide(id, n.OldSide)
	excerpt := excerptLines(file.OldText, file.NewText, n)
	if n.Line > 0 && n.Snippet != "" && (!hasSide || excerpt != n.Snippet) {
		return -1, noteAnchor{}, false
	}
	return -1, noteAnchor{
		origin:        id,
		currentStaged: id.Staged,
		duplicate:     dup,
		snippet:       excerpt,
		hasSideText:   hasSide,
	}, true
}

func (anchors noteAnchors) complete(root string, n ReviewNote) ReviewNote {
	sources := anchors[noteIdentity(root, n)]
	if len(sources) == 0 {
		return n
	}
	var rev, snip string
	revSet, revSame := false, true
	snipSet, snipSame := false, true
	matched := 0
	for _, a := range sources {
		if !anchorMatchesNote(a, n) {
			continue
		}
		matched++
		if !revSet {
			rev, revSet = a.origin.Revision, true
		} else if rev != a.origin.Revision {
			revSame = false
		}
		if !snipSet {
			snip, snipSet = a.snippet, true
		} else if snip != a.snippet {
			snipSame = false
		}
	}
	if matched == 0 {
		return n
	}
	if n.Revision == "" && revSame {
		n.Revision = rev
	}
	if n.Snippet == "" && snipSame {
		n.Snippet = snip
	}
	return n
}

func excerptLines(oldText, newText string, n ReviewNote) string {
	if n.Line <= 0 {
		return ""
	}
	text := newText
	if n.OldSide {
		text = oldText
	}
	const limit = 4096
	var snippet strings.Builder
	for line := 1; line <= max(n.Line, n.EndLine); line++ {
		end := strings.IndexAny(text, "\r\n")
		if end < 0 {
			end = len(text)
		}
		if line >= n.Line {
			if line > n.Line {
				snippet.WriteByte('\n')
			}
			take := min(end, limit-snippet.Len())
			if take < end {
				for take > 0 && !utf8.RuneStart(text[take]) {
					take--
				}
			}
			snippet.WriteString(text[:take])
			if take < end || snippet.Len() == limit {
				break
			}
		}
		if end == len(text) {
			break
		}
		if strings.HasPrefix(text[end:], "\r\n") {
			end++
		}
		text = text[end+1:]
	}
	if strings.TrimSpace(snippet.String()) == "" {
		return ""
	}
	return snippet.String()
}

// A note supplied in successive snapshots stays anchored to its first
// source until removed. A path-only note can initially cover both sides.
func (s *State) syncNoteSources(
	data Data,
	identities []threadcore.ChangeFileIdentity,
	dupPaths map[string]bool,
) map[threadcore.ChangeEntryKey][]indexedReviewNote {
	if len(data.Notes) == 0 {
		delete(s.noteSources, data.Scope)
		return nil
	}
	if s.noteSources == nil {
		s.noteSources = make(map[Scope]noteAnchors)
	}
	previous := s.noteSources[data.Scope]
	next := make(noteAnchors, len(data.Notes))
	for _, note := range data.Notes {
		key := noteIdentity(data.RootPath, note)
		if sources := previous[key]; sources != nil && next[key] == nil {
			next[key] = slices.Clone(sources)
		}
	}
	byPath := make(map[string][]int, len(data.Files))
	for i, file := range data.Files {
		if file.Path != "" {
			byPath[file.Path] = append(byPath[file.Path], i)
		}
	}
	var indexed map[threadcore.ChangeEntryKey][]indexedReviewNote
	for idx, note := range data.Notes {
		candidates := byPath[note.Path]
		if len(candidates) == 0 {
			continue
		}
		key := noteIdentity(data.RootPath, note)
		prev := previous[key]
		for _, fi := range candidates {
			file := data.Files[fi]
			ai, anchor, matched := matchNoteFile(data, file, identities[fi], dupPaths[file.Path], note, prev)
			if !matched {
				continue
			}
			if prev != nil {
				if ai >= 0 && ai < len(next[key]) {
					next[key][ai] = anchor
				}
			} else if !slices.Contains(next[key], anchor) {
				next[key] = append(next[key], anchor)
			}
			if indexed == nil {
				indexed = make(map[threadcore.ChangeEntryKey][]indexedReviewNote)
			}
			fk := changeFileKey(file, data.AllowStaging, dupPaths)
			indexed[fk] = append(indexed[fk], indexedReviewNote{Index: idx, Note: note})
		}
	}
	s.noteSources[data.Scope] = next
	return indexed
}

func (state *State) pruneNoteScopes(d Data) {
	if len(state.pendingNotes) == 0 && len(state.noteSources) == 0 {
		return
	}
	// Only selectable scopes can still have a suspended review queue.
	scopes, _ := changesScopeList(d)
	for scope := range state.noteSources {
		if !slices.Contains(scopes, scope) {
			delete(state.noteSources, scope)
		}
	}
	for scope := range state.pendingNotes {
		if !slices.Contains(scopes, scope) {
			delete(state.pendingNotes, scope)
		}
	}
}
