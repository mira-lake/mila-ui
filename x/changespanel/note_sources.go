package changespanel

import (
	"crypto/sha256"
	"strings"
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
)

type indexedReviewNote struct {
	Index int
	Note  ReviewNote
}

func indexReviewNotesByFileKey(data Data, dupPaths map[string]bool, previous noteAnchors) map[threadcore.ChangeEntryKey][]indexedReviewNote {
	files, notes := data.Files, data.Notes
	raw := threadcore.IndexReviewNoteIndicesByKey(
		len(files),
		len(notes),
		data.AllowStaging,
		dupPaths,
		func(i int) (string, bool) { return files[i].Path, files[i].Staged },
		func(i int) (string, *bool) {
			n := notes[i]
			// Only an existing anchor can follow a file across staging groups.
			if !dupPaths[n.Path] && previous[noteIdentity(data.RootPath, n)] != nil {
				return n.Path, nil
			}
			return n.Path, n.Staged
		},
	)
	if len(raw) == 0 {
		return nil
	}
	out := make(map[threadcore.ChangeEntryKey][]indexedReviewNote, len(raw))
	for k, idxs := range raw {
		list := make([]indexedReviewNote, len(idxs))
		for i, idx := range idxs {
			list[i] = indexedReviewNote{Index: idx, Note: notes[idx]}
		}
		out[k] = list
	}
	return out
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
	if n.ID != "" {
		n.Body = ""
	}
	n.Snippet = ""
	key.note = n
	return key
}

type noteAnchors map[noteKey][]noteAnchor

type noteOrigin struct {
	reviewTarget
	revision           string
	oldSum, newSum     [sha256.Size]byte
	duplicate, hasText bool
}

type noteAnchor struct {
	noteOrigin
	snippet string
}

// Suspended scopes must not keep entire source buffers alive.
func (source reviewSource) origin(duplicate bool) noteOrigin {
	return noteOrigin{
		reviewTarget: source.reviewTarget, revision: source.revision, duplicate: duplicate,
		oldSum: sha256.Sum256([]byte(source.oldText)), newSum: sha256.Sum256([]byte(source.newText)),
		hasText: source.oldText != "" || source.newText != "",
	}
}

func (anchors noteAnchors) matches(key noteKey, current noteOrigin) bool {
	for _, a := range anchors[key] {
		target := current.reviewTarget
		if !current.duplicate && !a.duplicate && target.hasStaged {
			target.staged = a.staged
		}
		if target == a.reviewTarget && current.oldSum == a.oldSum && current.newSum == a.newSum &&
			(current.revision == a.revision || current.hasText) {
			return true
		}
	}
	return false
}

func (anchors noteAnchors) complete(root string, n ReviewNote) ReviewNote {
	if sources := anchors[noteIdentity(root, n)]; len(sources) > 0 {
		if n.Revision == "" {
			n.Revision = sources[0].revision
		}
		if n.Snippet == "" {
			n.Snippet = sources[0].snippet
		}
	}
	return n
}

func (source reviewSource) excerpt(n ReviewNote) string {
	if n.Line <= 0 {
		return ""
	}
	text := source.newText
	if n.OldSide {
		text = source.oldText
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
func (s *State) syncNoteSources(data Data, dupPaths map[string]bool) map[threadcore.ChangeEntryKey][]indexedReviewNote {
	if len(data.Notes) == 0 {
		delete(s.noteSources, data.Scope)
		return nil
	}
	if s.noteSources == nil {
		s.noteSources = make(map[Scope]noteAnchors)
	}
	previous := s.noteSources[data.Scope]
	indexed := indexReviewNotesByFileKey(data, dupPaths, previous)
	next := make(noteAnchors)
	for _, note := range data.Notes {
		key := noteIdentity(data.RootPath, note)
		if sources := previous[key]; sources != nil {
			next[key] = sources
		}
	}
	for _, file := range data.Files {
		key := changeFileKey(file, data.AllowStaging, dupPaths)
		items := indexed[key]
		if len(items) == 0 {
			continue
		}
		source := sourceOf(data, file)
		origin := source.origin(dupPaths[file.Path])
		keep := items[:0]
		for _, item := range items {
			id := noteIdentity(data.RootPath, item.Note)
			if prev := previous[id]; prev != nil {
				if !previous.matches(id, origin) {
					continue
				}
			} else {
				if item.Note.Revision != "" && item.Note.Revision != source.revision {
					continue
				}
				a := noteAnchor{noteOrigin: origin, snippet: source.excerpt(item.Note)}
				next[id] = append(next[id], a)
			}
			keep = append(keep, item)
		}
		indexed[key] = keep
	}
	s.noteSources[data.Scope] = next
	return indexed
}
