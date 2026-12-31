package markdowneditor

import (
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/internal/uikernel/mdroundtrip"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
)

func (s *State) revisionSignal() *ui.Signal[uint64] {
	if s.revision == nil {
		s.revision = ui.NewSignal(uint64(0))
	}
	return s.revision
}

func (s *State) publish() {
	if s.revision != nil {
		s.revision.Set(s.revision.Peek() + 1)
	}
}

// A host toolbar may bind to a zero-value State before mounting the
// editor. Give it the same document so it observes the very first edit.
func (s *State) observe() Mode {
	mode := s.Mode()
	if mode == ModeSource {
		s.flushPendingDocInSource()
		if !s.sourceLoaded || s.sourceState.Buffer == nil {
			s.loadSource(s.raw)
		}
	} else {
		s.ensureRichLoaded()
	}
	return mode
}

func (s *State) ensureRichLoaded() bool {
	if s.richLoaded && s.doc != nil {
		return true
	}
	fm, body := mdroundtrip.SplitFrontmatter(s.raw)
	s.frontmatter = fm
	s.hadTrailingNewline = strings.HasSuffix(s.raw, "\n")
	return s.loadRichBody(body, s.raw)
}

func (s *State) syncRich(cur string) bool {
	if !s.richLoaded || s.exportRichMarkdown() != cur {
		s.raw = cur
		s.richLoaded = false
		if !s.ensureRichLoaded() {
			return false
		}
	} else if cur == s.richSnapshotRaw {
		// A source edit followed by Undo keeps the parsed bytes but
		// advances the version of their history.
		s.richSource = sourceIdentity(s.sourceState.Buffer)
	}
	s.recordSync()
	return true
}

type paragraphIDs uint64

func (ids *paragraphIDs) next() string {
	(*ids)++
	return "p" + strconv.FormatUint(uint64(*ids), 10)
}

func (s *State) loadRichBody(body, snapshotRaw string) bool {
	if s.doc == nil {
		s.doc = richtext.NewDocument(richtext.Text{})
	}
	// The parser attaches CodeInfo to each code paragraph. Let the
	// serializer group adjacent lines by that info, even when a new
	// untagged block is inserted next to a tagged one.
	s.richLoaded = false
	if s.paragraphs == nil {
		s.paragraphs = new(paragraphIDs)
	}
	ids := s.paragraphs
	// Each document mutation can synchronously load another draft.
	doc, buf, generation := s.doc, s.sourceState.Buffer, s.generation
	mode := normalizeMode(s.mode)
	key := sourceIdentity(buf)
	current := func() bool {
		return s.generation == generation && s.doc == doc && normalizeMode(s.mode) == mode && sourceIdentity(s.sourceState.Buffer) == key
	}
	doc.IdentifyParagraphs(func() string { return ids.next() })
	if !current() {
		return false
	}
	// Give the undo baseline the exact identity SetText will store, even
	// when a synchronous listener edits the document before SetText returns.
	initial := richtext.NewDocument(richtext.ParseMarkdown(body))
	initial.IdentifyParagraphs(func() string { return ids.next() })
	parsed := ui.Untrack(initial.Text)
	var anchor, caret int
	if doc.Version() == s.syncedRichVer {
		anchor, caret = doc.Selection()
	}
	if anchor != 0 || caret != 0 {
		anchor, caret = remapSelection(doc.Text(), parsed, anchor, caret)
	}
	wantVer := doc.Version() + 1
	doc.SetText(parsed)
	if !current() {
		return false
	}
	if doc.Version() == wantVer {
		doc.SetSelection(anchor, caret)
		if !current() {
			return false
		}
	}
	s.richSnapshotRaw = snapshotRaw
	s.richSource = key
	s.richHasBareCR = strings.Count(snapshotRaw, "\r") != strings.Count(snapshotRaw, "\r\n")
	s.richEnding = ""
	s.original = nil
	s.serialized = nil
	s.cachedRichVer = 0
	s.cachedRichMD = ""
	s.richLoaded = true
	if doc.Version() != wantVer {
		// A synchronous observer edited the new body. Treat that edit as
		// a host write, never as the parsed snapshot of the original bytes.
		s.richSnapshotText = parsed
		s.syncedRichVer = wantVer
		s.syncedSource = key
		s.flushPendingDocInSource()
		return false
	}
	s.richSnapshotText = doc.Text()
	return true
}

func (s *State) ensureSourcePrefs() {
	if s.sourcePrefsInited {
		return
	}
	s.sourceState.SoftWrap = true
	s.sourceState.KeepScrollbars = true
	s.sourceState.NoScrollPastEnd = true
	s.sourcePrefsInited = true
}

func (s *State) loadSource(raw string) {
	s.loadSourceWithBaseline(raw, codechrome.SavedMarkdown(s).Text)
}

func (s *State) loadSourceWithBaseline(raw, saved string) {
	s.ensureSourcePrefs()
	// Previewing a rich edit needs a different buffer, but the original
	// source still owns the history of the parsed snapshot. A retained
	// host buffer may have changed independently since that parse.
	var buf *editor.Buffer
	if key := s.richSource; key.buf != nil && raw == s.richSnapshotRaw && sourceIdentity(key.buf) == key {
		buf = key.buf
	} else {
		buf = editor.NewBuffer(raw)
	}
	if saved == raw {
		buf.MarkSaved()
	} else {
		buf.MarkSavedAt(editor.NewBuffer(saved).Snapshot())
	}
	buf.SetLanguage(editor.LanguageNamed("markdown"))
	s.sourceState.Buffer = buf
	s.sourceSnapshot = sourceIdentity(buf)
	s.sourceSnapshotRaw = raw
	s.lastSourceVersion = s.sourceSnapshot.version
	s.cachedSource = sourceKey{}
	s.cachedSourceMD = ""
	s.sourceLoaded = true
}

// Converting line endings changes serialized bytes without a version bump.
type sourceKey struct {
	buf     *editor.Buffer
	version uint64
	ending  string
	mixed   bool
}

func sourceIdentity(buf *editor.Buffer) sourceKey {
	if buf == nil {
		return sourceKey{}
	}
	return sourceKey{buf, buf.Version(), buf.LineEnding(), buf.MixedLineEndings()}
}

func (s *State) sourceMarkdown() string {
	if !s.sourceLoaded || s.sourceState.Buffer == nil {
		return s.raw
	}
	buf := s.sourceState.Buffer
	key := sourceIdentity(buf)
	if key == s.sourceSnapshot {
		return s.sourceSnapshotRaw
	}
	if s.cachedSource == key {
		return s.cachedSourceMD
	}
	// String normalizes newlines. WriteTo preserves each line ending,
	// including after undoing to a mixed-ending snapshot.
	var b strings.Builder
	b.Grow(buf.Len())
	_, _ = buf.WriteTo(&b)
	md := b.String()
	s.cachedSource = key
	s.cachedSourceMD = md
	return md
}

func (s *State) exportRichMarkdown() string {
	if !s.richLoaded || s.doc == nil {
		return s.raw
	}
	ver := s.doc.Version()
	if s.cachedRichVer == ver && ver != 0 {
		return s.cachedRichMD
	}
	t := s.doc.Text()
	out := s.richSnapshotRaw
	if !t.Same(s.richSnapshotText) {
		out = mdroundtrip.JoinFrontmatter(s.frontmatter, s.exportBlocks(t))
		if s.hadTrailingNewline && out != "" && !strings.HasSuffix(out, "\n") {
			out += "\n"
		}
		if s.richEnding == "" {
			out = richLineEndings(s.richSnapshotRaw, out)
		}
	}
	if s.richEnding != "" {
		out = convertLineEndings(out, s.richEnding)
	}
	s.cachedRichVer = ver
	s.cachedRichMD = out
	return out
}

var lineConverters = map[string]*strings.Replacer{
	"\n":   strings.NewReplacer("\r\n", "\n", "\r", "\n"),
	"\r":   strings.NewReplacer("\r\n", "\r", "\n", "\r"),
	"\r\n": strings.NewReplacer("\r\n", "\r\n", "\r", "\r\n", "\n", "\r\n"),
}

func convertLineEndings(raw, ending string) string {
	if ending == "\n" && !strings.Contains(raw, "\r") {
		return raw
	}
	return lineConverters[ending].Replace(raw)
}

// Rich text serializes breaks as LF. Retain the snapshot's line endings,
// including when edits shift unchanged paragraphs up or down.
func richLineEndings(raw, out string) string {
	crlf := strings.Count(raw, "\r\n")
	if crlf == 0 {
		return out
	}
	// Joined frontmatter can already contain CRLF.
	out = strings.ReplaceAll(out, "\r\n", "\n")
	total := strings.Count(raw, "\n")
	if total == crlf {
		return strings.ReplaceAll(out, "\n", "\r\n")
	}
	original := strings.Split(raw, "\n")
	updated := strings.Split(out, "\n")
	// The final segment has no terminator.
	old, next := original[:len(original)-1], updated[:len(updated)-1]
	for len(old) > 0 && len(next) > 0 && strings.TrimSuffix(old[0], "\r") == next[0] {
		next[0] = old[0]
		old, next = old[1:], next[1:]
	}
	for len(old) > 0 && len(next) > 0 && strings.TrimSuffix(old[len(old)-1], "\r") == next[len(next)-1] {
		next[len(next)-1] = old[len(old)-1]
		old, next = old[:len(old)-1], next[:len(next)-1]
	}
	// Inserting and deleting the same number of lines can move an
	// untouched paragraph without changing the line count.
	var matches []int
	if len(old) > 0 && len(next) > 0 {
		diff := editor.DiffState{
			Old: editor.NewBuffer(strings.Join(old, "\n") + "\n"),
			New: editor.NewBuffer(strings.Join(next, "\n") + "\n"),
		}
		// One-based indices distinguish an unmatched row from a blank one.
		matches = make([]int, len(next))
		i, j := 0, 0
		for _, h := range ui.Untrack(diff.Hunks) {
			// After deletions, two copies of a run can match equally well.
			// Prefer the copy still at its original distance from the end.
			at := i + len(next) - len(old)
			n := h.NewStart - j
			if len(old) >= len(next) && at > j && at+n <= h.NewEnd && slices.Equal(next[j:h.NewStart], next[at:at+n]) {
				j = at
			}
			for k := range n {
				matches[j+k] = i + k + 1
			}
			i, j = h.OldEnd, h.NewEnd
		}
	}
	for i, line := range next {
		pos := i
		if matches != nil {
			pos = matches[i] - 1
		}
		if pos >= 0 && pos < len(old) && strings.TrimSuffix(old[pos], "\r") == line {
			next[i] = old[pos]
		} else if crlf > total-crlf {
			next[i] += "\r"
		}
	}
	return strings.Join(updated, "\n")
}

func (s *State) flushPendingDocInSource() {
	if normalizeMode(s.mode) != ModeSource {
		return
	}
	// Track the document before the first lazy parse as well. A host can
	// obtain and edit it without changing either the mode or buffer version.
	if s.doc == nil {
		return
	}
	version := s.doc.Version()
	if !s.richLoaded {
		return
	}
	key := sourceIdentity(s.sourceState.Buffer)
	if key.buf == nil || key.buf != s.syncedSource.buf || key.version != s.syncedSource.version {
		return
	}
	// Line-ending conversion applies to every undo step, including the
	// original snapshot. It does not supersede pending document edits.
	if key != s.syncedSource {
		// Bare CR can become a Markdown boundary, including the end of
		// frontmatter. Let Document reparse unless a rich edit owns the text.
		if version == s.syncedRichVer && s.richEnding == "" && s.richHasBareCR {
			return
		}
		s.richEnding = key.ending
		s.cachedRichVer = 0
		s.syncedSource = key
	}
	if version == s.syncedRichVer {
		return
	}
	cur := s.exportRichMarkdown()
	if cur == s.sourceMarkdown() {
		s.recordSync()
		return
	}
	s.raw = cur
	s.loadSource(cur)
	s.recordSync()
	s.reportValid = false
	s.countsValid = false
}

func (s *State) isSourceModified() bool {
	return s.sourceLoaded && s.sourceState.Buffer != nil && sourceIdentity(s.sourceState.Buffer) != s.sourceSnapshot
}

func (s *State) activeVersion(mode Mode) uint64 {
	if mode == ModeSource {
		if s.sourceLoaded && s.sourceState.Buffer != nil {
			return s.sourceState.Buffer.Version()
		}
		return 0
	}
	if s.richLoaded && s.doc != nil {
		return s.doc.Version()
	}
	return 0
}

func (s *State) ensureReport() {
	mode := normalizeMode(s.mode)
	ver := s.activeVersion(mode)
	if s.reportValid && s.reportMode == mode && s.reportVersion == ver && s.reportBuf == s.sourceState.Buffer {
		return
	}
	s.report = mdroundtrip.Inspect(s.Markdown())
	s.reportValid = true
	s.reportMode = mode
	s.reportVersion = ver
	s.reportBuf = s.sourceState.Buffer
}

func (s *State) ensureCounts() {
	mode := normalizeMode(s.mode)
	ver := s.activeVersion(mode)
	if s.countsValid && s.countsMode == mode && s.countsVersion == ver && s.countsBuf == s.sourceState.Buffer {
		return
	}
	var text string
	if mode == ModeSource {
		text = s.Markdown()
	} else if s.richLoaded && s.doc != nil {
		text = s.doc.Text().PlainText()
	} else {
		_, body := mdroundtrip.SplitFrontmatter(s.raw)
		text = body
	}
	s.wordCount, s.charCount = mdroundtrip.CountWordsAndRunes(text)
	s.countsValid = true
	s.countsMode = mode
	s.countsVersion = ver
	s.countsBuf = s.sourceState.Buffer
}

// Keep selection endpoints in unchanged text when a source edit shifts
// the rich document. Inside the replaced span, keep the relative offset.
func remapSelection(old, next richtext.Text, anchor, caret int) (int, int) {
	before, after := old.String(), next.String()
	original, full := before, after
	prefix := 0
	for len(before) > 0 && len(after) > 0 {
		a, n := utf8.DecodeRuneInString(before)
		b, m := utf8.DecodeRuneInString(after)
		if a != b {
			break
		}
		prefix++
		before, after = before[n:], after[m:]
	}
	oldEnd := prefix + utf8.RuneCountInString(before)
	newEnd := prefix + utf8.RuneCountInString(after)
	delta := newEnd - oldEnd
	for len(before) > 0 && len(after) > 0 {
		a, n := utf8.DecodeLastRuneInString(before)
		b, m := utf8.DecodeLastRuneInString(after)
		if a != b {
			break
		}
		oldEnd--
		newEnd--
		before, after = before[:len(before)-n], after[:len(after)-m]
	}
	move := func(pos int) int {
		if pos <= prefix {
			return pos
		}
		if pos >= oldEnd {
			return pos + delta
		}
		return min(pos, newEnd)
	}
	a, b := move(anchor), move(caret)
	if anchor == caret {
		return a, b
	}
	// Separate source edits can leave an unrelated range between the
	// common ends. Only replace text we can still identify.
	selected := old.Slice(min(anchor, caret), max(anchor, caret)).String()
	if next.Slice(min(a, b), max(a, b)).String() == selected {
		return a, b
	}
	i := strings.Index(full, selected)
	if i < 0 || i != strings.LastIndex(full, selected) ||
		strings.Index(original, selected) != strings.LastIndex(original, selected) {
		return b, b
	}
	start := utf8.RuneCountInString(full[:i])
	return start + anchor - min(anchor, caret), start + caret - min(anchor, caret)
}
