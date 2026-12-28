package filepanel

import (
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	fileRevealFadeDuration = 640 * time.Millisecond
)

var fileRevealTiming = struct {
	hold        time.Duration
	fade        time.Duration
	reducedHold time.Duration
}{
	hold:        theme.DurationSlow,
	fade:        fileRevealFadeDuration,
	reducedHold: theme.DurationRelease,
}

// Location identifies a 1-based line or inclusive line range and optional
// 1-based character column within a text file.
//
// Line is 1-based; values less than 1 or past the end of the loaded text are
// ignored without moving the editor or changing modes. Column is a 1-based
// Unicode character column within Line (0 starts at the beginning of the line).
// EndLine, when non-zero, names the inclusive 1-based ending line of the
// highlighted range; zero highlights Line alone.
//
// Hosts should allocate a new immutable *Location for each explicit jump,
// retain the same pointer across ordinary document refreshes, and pass nil for
// ordinary file opens.
type Location struct {
	// Line is the 1-based target line number.
	Line int
	// Column is the optional 1-based character column within Line (0 starts at column 1).
	Column int
	// EndLine is the optional inclusive 1-based ending line for range highlighting (0 highlights Line alone).
	EndLine int
}

type fileRevealHighlight struct {
	editor    *editor.State
	buf       *editor.Buffer
	version   uint64
	start     time.Time
	colorMode codeblock.CodeColorMode
	reduced   bool
	index     int
	applied   editor.LineBackground
}

// The pending request belongs to a document. The running highlight belongs
// to a mounted editor and a specific version of its buffer.
type fileRevealState struct {
	root, path                  string
	handled                     *Location
	forceSource, forcedMarkdown bool

	hostGen    uint64
	gate       *overlay.AvailabilityGate
	c          *ui.Context
	tokens     ui.Reader[*theme.Tokens]
	reduced    ui.Reader[bool]
	pace       ui.Reader[motion.FramePace]
	hl         *fileRevealHighlight
	cancelTick func()
}

func (r *fileRevealState) bindHost(c *ui.Context, tokens ui.Reader[*theme.Tokens], gate *overlay.AvailabilityGate) {
	r.clearHighlight()
	r.hostGen++
	gen := r.hostGen
	r.c, r.tokens, r.gate = c, tokens, gate
	r.reduced = motion.Reduced()
	r.pace = motion.PaceOf(motion.CadenceInteractive)
	readers.WatchBool(func() bool { return !gate.Get().CanAnimate() }, func(blocked, _ bool) {
		if r.hostGen == gen && blocked {
			r.clearHighlight()
		}
	})
	readers.WatchBool(r.reduced.Get, func(reduced, _ bool) {
		if r.hostGen == gen && reduced && r.hl != nil && !r.hl.reduced {
			r.clearHighlight()
		}
	})
	ui.Watch(tokens.Get, func(_, _ *theme.Tokens) {
		if r.hostGen == gen && r.hl != nil {
			r.updateColor(r.c.Now().Sub(r.hl.start))
		}
	})
	ui.OnCleanup(func() {
		if r.hostGen == gen {
			r.clearHighlight()
			r.c, r.tokens, r.reduced, r.pace, r.gate = nil, nil, nil, nil, nil
		}
	})
}

func (r *fileRevealState) needsSync(doc *Document) bool {
	return r.pending(doc) || r.forcedMarkdown && doc != nil && doc.Reveal == nil
}

func (r *fileRevealState) pending(doc *Document) bool {
	return doc != nil && doc.Reveal != nil && doc.Reveal != r.handled && !doc.Loading && !doc.Binary && !doc.TooLarge && doc.Error == ""
}

func (r *fileRevealState) preview(prefs *Prefs) bool {
	return !r.forceSource && (prefs == nil || prefs.PreviewMode())
}

func (r *fileRevealState) setPreview(prefs *Prefs, notify func(Prefs), preview bool) {
	r.clearHighlight()
	r.forceSource = false
	if prefs != nil && prefs.PreviewMode() != preview {
		prefs.DisablePreview = !preview
		notifyPrefsChange(notify, prefs)
	}
}

func (r *fileRevealState) syncMarkdownMode(md *markdowneditor.State) {
	if (r.forcedMarkdown || r.hl != nil) && ui.Untrack(func() markdowneditor.Mode { return md.Mode() }) != markdowneditor.ModeSource {
		r.forcedMarkdown = false
		if r.hl != nil && r.hl.editor == md.SourceState() {
			r.clearHighlight()
		}
	}
}

func (r *fileRevealState) reset(md *markdowneditor.State) {
	r.clearHighlight()
	r.handled, r.root, r.path = nil, "", ""
	r.forceSource = false
	if r.forcedMarkdown {
		r.forcedMarkdown = false
		readers.Untrack(func() { md.SetMode(markdowneditor.ModeRich) })
	}
}

func (r *fileRevealState) syncDocument(root string, doc *Document, md *markdowneditor.State) {
	if doc == nil || doc.Reveal == nil {
		if doc != nil && r.root == root && r.path == doc.Path && r.forcedMarkdown && ui.Untrack(func() bool { return md.Composing() }) {
			r.clearHighlight()
			r.handled = nil
			return
		}
		if r.handled != nil || r.forceSource || r.forcedMarkdown {
			r.reset(md)
		}
		return
	}
	if r.root != root || r.path != doc.Path {
		r.reset(md)
		r.root, r.path = root, doc.Path
	}
	if doc.Reveal != r.handled || doc.Loading || doc.Binary || doc.TooLarge || doc.Error != "" {
		r.clearHighlight()
	}
}

// Text-backed previews need the mode before mounting the editor. Reject
// invalid locations before changing mode, honoring any retained edits.
func (r *fileRevealState) prepareSource(doc *Document, buf *editor.Buffer, prefs *Prefs) {
	if !r.preview(prefs) || !doc.hasSource() {
		return
	}
	count := 0
	if buf != nil {
		count = buf.LineCount()
	} else {
		count = textLineCount(doc.initialSourceText())
	}
	if validRevealLine(*doc.Reveal, count) {
		r.forceSource = true
	} else {
		r.handled = doc.Reveal
	}
}

// Apply only after the editor has adopted the target document. Ordinary
// refreshes can replace the buffer but must never repeat a jump.
func (r *fileRevealState) apply(doc *Document, kind Kind, code *editor.State, md *markdowneditor.State, prefs *Prefs, mode codeblock.CodeColorMode) bool {
	r.syncHighlightBuffer()
	if !r.pending(doc) {
		return false
	}
	if kind == KindMarkdown && ui.Untrack(func() bool { return md.Composing() }) {
		return false
	}
	r.handled = doc.Reveal
	loc := *doc.Reveal
	if kind == KindMarkdown {
		if ui.Untrack(func() markdowneditor.Mode { return md.Mode() }) != markdowneditor.ModeSource {
			if !validRevealLine(loc, textLineCount(ui.Untrack(func() string { return md.Markdown() }))) {
				return false
			}
			r.forcedMarkdown = true
			readers.Untrack(func() { md.SetMode(markdowneditor.ModeSource) })
		}
		if override := ui.Untrack(func() codeblock.CodeColorMode { return md.ColorMode() }); override != codeblock.CodeColorAuto {
			mode = override
		}
		code = md.SourceState()
		applyEditorStatePrefs(code, prefs.Editor)
	}
	pos, first, last, ok := resolveFileLocation(code.Buffer, loc)
	if !ok {
		return false
	}
	code.GoTo(pos)
	r.startHighlight(code, first, last, mode)
	return true
}

func (r *fileRevealState) syncHighlightBuffer() {
	if h := r.hl; h != nil && (h.editor.Buffer != h.buf || h.buf.Version() != h.version) {
		r.clearHighlight()
	}
}

func (h *fileRevealHighlight) attached() bool {
	rows := h.editor.LineBackgrounds
	if h.index < len(rows) && rows[h.index] == h.applied {
		return true
	}
	// A host decoration may have shifted the appended entry.
	i := slices.Index(rows, h.applied)
	if i < 0 || slices.Contains(rows[i+1:], h.applied) {
		return false
	}
	h.index = i
	return true
}

func (r *fileRevealState) clearHighlight() {
	h := r.hl
	if h == nil {
		return
	}
	r.hl = nil
	if r.cancelTick != nil {
		r.cancelTick()
		r.cancelTick = nil
	}
	if h.attached() {
		rows := h.editor.LineBackgrounds
		h.editor.LineBackgrounds = slices.Concat(rows[:h.index], rows[h.index+1:])
		if h.editor.Buffer != nil {
			h.editor.Refresh()
		}
	}
}

func (r *fileRevealState) startHighlight(st *editor.State, first, last int, mode codeblock.CodeColorMode) {
	r.clearHighlight()
	if r.c == nil || !r.gate.Peek().CanAnimate() {
		return
	}
	h := &fileRevealHighlight{
		editor: st, buf: st.Buffer, version: st.Buffer.Version(),
		start: r.c.Now(), colorMode: mode, reduced: r.reduced.Peek(),
		index: len(st.LineBackgrounds), applied: editor.LineBackground{First: first, Last: last},
	}
	r.hl = h
	// Own the appended slice so only the reveal entry changes during the fade.
	st.LineBackgrounds = append(slices.Clip(st.LineBackgrounds), h.applied)
	r.updateColor(0)
	delay := fileRevealTiming.hold
	if h.reduced {
		delay = fileRevealTiming.reducedHold
	}
	r.scheduleTick(h, delay)
}

func (r *fileRevealState) updateColor(elapsed time.Duration) {
	h := r.hl
	if !h.attached() {
		r.clearHighlight()
		return
	}
	intensity := fileRevealIntensity(elapsed)
	if h.reduced {
		intensity = 0.85
	}
	col := fileRevealColor(r.tokens.Peek(), h.colorMode, intensity)
	if col != h.applied.Color {
		h.applied.Color = col
		h.editor.LineBackgrounds[h.index] = h.applied
		h.editor.Refresh()
	}
}

func (r *fileRevealState) scheduleTick(h *fileRevealHighlight, delay time.Duration) {
	r.cancelTick = r.c.After(motion.ClampFrameDelay(delay), func() {
		if r.hl != h {
			return
		}
		r.cancelTick = nil
		r.syncHighlightBuffer()
		if r.hl == nil {
			return
		}
		elapsed := r.c.Now().Sub(h.start)
		total := fileRevealTiming.hold + fileRevealTiming.fade
		if h.reduced || elapsed >= total || !r.gate.Peek().CanAnimate() || r.reduced.Peek() {
			r.clearHighlight()
			return
		}
		r.updateColor(elapsed)
		if r.hl == h {
			step := motion.FrameDelayOrDefault(motion.FrameTimerDelay(r.pace.Peek().EffectiveFPS(false)))
			r.scheduleTick(h, min(step, total-elapsed))
		}
	})
}

func fileRevealIntensity(elapsed time.Duration) float32 {
	hold := fileRevealTiming.hold
	fade := fileRevealTiming.fade
	if elapsed <= hold {
		return 1
	}
	if elapsed >= hold+fade || fade <= 0 {
		return 0
	}
	progress := float64(elapsed-hold) / float64(fade)
	rem := 1 - progress
	return float32(rem * rem)
}

func fileRevealColor(tok *theme.Tokens, colorMode codeblock.CodeColorMode, intensity float32) s.Color {
	if tok == nil || intensity <= 0 {
		return s.Color{}
	}
	// Child editor themes can still describe the previous appearance while
	// the panel updates. Resolve both ink and surface from this snapshot.
	canvasLum := theme.RelativeLuminance(tok.Surface.Canvas)
	tokDark := canvasLum < 0.25
	darkSurface := tokDark
	switch colorMode {
	case codeblock.CodeColorDark:
		darkSurface = true
	case codeblock.CodeColorLight:
		darkSurface = false
	}

	ink := tok.Text.Primary
	if darkSurface != tokDark {
		ink = tok.Text.OnInverse
	}

	peak := float32(0.09)
	if darkSurface {
		peak = 0.11
		if canvasLum < 0.005 && colorMode == codeblock.CodeColorAuto {
			peak = 0.14
		}
	}
	return ink.Alpha(peak * min(intensity, 1))
}

func (doc *Document) initialSourceText() string {
	if doc == nil {
		return ""
	}
	if doc.Draft != nil {
		return *doc.Draft
	}
	return doc.Content
}

func textLineCount(text string) int {
	lines := 1
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '\n':
			lines++
		case '\r':
			lines++
			if i+1 < len(text) && text[i+1] == '\n' {
				i++
			}
		}
	}
	return lines
}

func validRevealLine(loc Location, lineCount int) bool {
	return loc.Line >= 1 && loc.Line <= lineCount
}

func resolveFileLocation(buf *editor.Buffer, loc Location) (pos editor.Pos, first, last int, ok bool) {
	if buf == nil {
		return editor.Pos{}, 0, 0, false
	}
	lineCount := buf.LineCount()
	if !validRevealLine(loc, lineCount) {
		return editor.Pos{}, 0, 0, false
	}
	first = loc.Line - 1
	last = first
	if loc.EndLine > loc.Line {
		last = min(loc.EndLine, lineCount) - 1
	}
	colBytes := 0
	if loc.Column > 1 {
		colBytes = byteOfRuneColumn(buf.Line(first), loc.Column-1)
	}
	return editor.Pos{Line: first, Col: colBytes}, first, last, true
}

func byteOfRuneColumn(line string, runeIndex int) int {
	if runeIndex <= 0 {
		return 0
	}
	for i := range line {
		if runeIndex == 0 {
			return i
		}
		runeIndex--
	}
	return len(line)
}
