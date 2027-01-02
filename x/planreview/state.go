package planreview

import (
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/ui/annotation"
)

// Phase describes the host's progress for one version.
type Phase uint8

const (
	// Writing accepts an increasing Markdown prefix.
	Writing Phase = iota
	// Ready allows review and decisions. Set Error after a failed submission.
	Ready
	// Submitting freezes the draft until the host responds.
	Submitting
	// Decided keeps the completed plan readable.
	Decided
	// Replaced collapses the card to a history entry.
	Replaced
)

// Action identifies a decision, including host-defined execution choices.
type Action string

const (
	// Execute runs the reviewed plan in the current session.
	Execute Action = "execute"
	// Revise requests another version.
	Revise Action = "revise"
	// NewSession requests execution in a new session.
	NewSession Action = "new-session"
	// Reject declines the plan.
	Reject Action = "reject"
)

// Choice adds an execution menu item. Use a unique action and a localized
// label for custom items. NewSession has a default label.
type Choice struct {
	// Action identifies the chosen operation.
	Action Action
	// Label names this execution choice.
	Label string
	// Description explains the execution choice.
	Description string
}

// Plan is immutable. Publish a new pointer for each host update and a new
// version for each replacement. Keep Markdown fixed after Writing, including
// when publishing Ready again after a failed submission.
type Plan struct {
	// ID is required and identifies the plan across revisions.
	ID string
	// Version is required and identifies this proposal.
	Version string
	// Title names the plan.
	Title string
	// Markdown contains the complete source for this version.
	Markdown string
	// Phase controls availability and progress.
	Phase Phase
	// Action identifies the submitting or completed action in Submitting and
	// Decided. The zero value displays Execute.
	Action Action
	// Result describes the completed decision.
	Result string
	// Error describes a submission failure in Ready.
	Error string
	// AllowReject adds a rejection button to Execute and Revise.
	AllowReject bool
	// Choices add host actions to the execution menu.
	Choices []Choice
}

// Edit replaces one top-level block at its original byte offset.
type Edit struct {
	// Offset is the original byte start of the enclosing block.
	Offset int
	// Original is the unchanged source fragment.
	Original string
	// Replacement is the edited fragment.
	Replacement string
}

// Comment holds the exact rendered quote. Offset identifies the original
// block. Start and End count runes within the first and last selected texts.
// SourceChanged retains the quote without claiming a current text location.
type Comment struct {
	// Offset is the original byte start of the enclosing block.
	Offset int
	// Start is the inclusive rune offset within the first selected text.
	Start int
	// End is exclusive within the last text and may precede Start across texts.
	End int
	// Quote is the exact selected text.
	Quote string
	// Text contains the current feedback.
	Text string
	// SourceChanged flags an invalidated selection.
	SourceChanged bool
}

// Decision is detached from the live draft. Markdown includes all edits.
type Decision struct {
	// ID identifies the plan across revisions.
	ID string
	// Version identifies this proposal.
	Version string
	// Markdown contains the complete source for this version.
	Markdown string
	// Changed reports whether any source block differs.
	Changed bool
	// Edits contain changes in document order.
	Edits []Edit
	// Comments contain quoted feedback in creation order.
	Comments []Comment
	// Overall contains feedback on the entire plan.
	Overall string
	// Action identifies the chosen operation.
	Action Action
}

// State retains one version's review and scroll position on the UI thread.
// Share its address between Card and Panel. Use a separate State for history.
// The zero value is ready to use. Do not copy after use.
type State struct {
	current     *review
	sent        map[*Plan]bool
	focusGen    uint64
	panelSeq    uint64
	activePanel uint64
}

type block struct {
	start, end int
	original   string
	text       *ui.Signal[string]
	reader     ui.Element
}

type review struct {
	writing                    bool
	nextID                     int
	id, version, source        string
	blocks                     []*block
	notes                      *ui.Signal[[]*note]
	overall                    *ui.Signal[string]
	scroll                     *ui.ScrollState
	active                     *ui.Signal[*draft]
	openButton, busyButton     ui.Element
	opener                     ui.Element
	openerCardGen, openerPanel uint64
	cardGen                    uint64
	expanded                   *ui.Signal[bool]
	manual                     bool
}

func (r *review) clearOpener() {
	r.opener = ui.Element{}
	r.openerCardGen = 0
	r.openerPanel = 0
}

func (r *review) rememberOpener(st *State, el ui.Element, cardGen uint64) {
	if !el.Valid() {
		return
	}
	r.opener = el
	r.openerCardGen = cardGen
	r.openerPanel = 0
	st.focusGen++
}

func (r *review) openFrom(c *ui.Context, st *State, el ui.Element, cardGen uint64, open func()) {
	hadPanel := st.activePanel != 0
	r.rememberOpener(st, el, cardGen)
	gen := st.focusGen
	open()
	if c != nil {
		// Let any panel mounted in the current reactive batch claim the new
		// opener first; only bind to an existing in-place panel afterward.
		c.Post(func() {
			if st.current != r || st.focusGen != gen || r.opener != el || r.openerPanel != 0 {
				return
			}
			if st.activePanel != 0 {
				r.claimOpener(st.activePanel)
			} else if hadPanel {
				r.forgetOpener(el)
			}
		})
	}
}

func (r *review) claimOpener(panelID uint64) {
	if panelID != 0 && r.opener.Valid() && r.openerPanel == 0 {
		r.openerPanel = panelID
	}
}

func (r *review) releaseOpenerForPanel(panelID uint64) {
	if panelID != 0 && r.openerPanel == panelID {
		r.clearOpener()
	}
}

func (r *review) forgetOpener(el ui.Element) {
	if r.opener == el {
		r.clearOpener()
	}
}

func (r *review) clearCardOpener(cardGen uint64) {
	if r.openerCardGen == cardGen {
		r.clearOpener()
	}
}

func (r *review) returnTarget() ui.Element {
	if r.opener.Valid() {
		return r.opener
	}
	if r.openButton.Valid() {
		return r.openButton
	}
	return ui.Element{}
}

type note struct {
	parts                []ui.SelectedText
	id                   int
	block                *block
	source               string
	item                 Comment
	text                 *ui.Signal[string]
	reader, view, marker ui.Element
	locate               func()
}

type draft struct {
	invalid   *ui.Signal[bool]
	input     ui.Element
	block     *block
	selection *note
	text      *ui.Signal[string]
}

// Streaming updates only change the Markdown. Preserve disclosure and focus
// until the host switches the plan or its phase.
func samePlanView(a, b *Plan) bool {
	return a == b || a != nil && b != nil && a.Phase == Writing && b.Phase == Writing && a.ID == b.ID && a.Version == b.Version && a.Title == b.Title
}

func (s *State) bind(p *Plan) *review {
	r := s.current
	if p.Phase == Writing && r != nil && r.writing && r.id == p.ID && r.version == p.Version {
		return r
	}
	if r == nil || r.id != p.ID || r.version != p.Version || r.source != p.Markdown || r.writing {
		r = &review{id: p.ID, version: p.Version, source: p.Markdown, notes: ui.NewSignalFunc([]*note(nil), nil), overall: ui.NewSignal(""), scroll: ui.NewScrollState(), active: ui.NewSignal[*draft](nil)}
		if old := s.current; old != nil && old.id == p.ID && old.version == p.Version && strings.HasPrefix(p.Markdown, old.source) {
			r.scroll = old.scroll
			r.expanded, r.manual = old.expanded, old.manual
		}
		if p.Phase == Writing {
			r.writing = true
			s.current = r
			s.focusGen++
			return r
		}
		d := parser.Parse(p.Markdown)
		for i := range d.Children(0) {
			b := d.Block(i)
			start, end := b.Start, b.End
			for start > 0 && !strings.ContainsRune("\r\n", rune(p.Markdown[start-1])) {
				start--
			}
			for end > start && strings.ContainsRune("\r\n", rune(p.Markdown[end-1])) {
				end--
			}
			for end < len(p.Markdown) && !strings.ContainsRune("\r\n", rune(p.Markdown[end])) {
				end++
			}
			// The parser ends a Setext heading at its text. Only claim the
			// underline if it lies before the next top-level block.
			if b.Kind == parser.Heading {
				limit := len(p.Markdown)
				if b.Next < d.Len() {
					limit = d.Block(b.Next).Start
				}
				if end < limit {
					gap := strings.TrimPrefix(strings.TrimPrefix(p.Markdown[end:limit], "\r"), "\n")
					line, _, _ := strings.Cut(gap, "\n")
					if mark := strings.TrimSpace(line); mark != "" && strings.Trim(mark, "=-") == "" {
						end = limit - len(gap) + len(strings.TrimSuffix(line, "\r"))
					}
				}
			}
			if n := len(r.blocks); n > 0 && start < r.blocks[n-1].end {
				continue
			}
			src := p.Markdown[start:end]
			r.blocks = append(r.blocks, &block{start: start, end: end, original: src, text: ui.NewSignal(src)})
		}
		s.current = r
		s.focusGen++
	}
	if p.Phase != Ready && r.active.Peek() != nil {
		// The old editor belongs to the outgoing view. Retire its signal
		// without notifying that view while building the read-only one.
		r.active = ui.NewSignal[*draft](nil)
	}
	return r
}

func (b *block) replace(text string) bool {
	if text != b.original {
		// A following paragraph must survive the replacement at the top level.
		const tail = "\n\nBoundary"
		d := parser.Parse(text + tail)
		last := d.Block(d.Len() - 1)
		if last.Parent != 0 || last.Kind != parser.Paragraph || last.Start != len(text)+2 {
			return false
		}
	}
	b.text.Set(text)
	return true
}

func (r *review) selection(b *block, parts []ui.SelectedText) *note {
	if len(parts) == 0 {
		return nil
	}
	paragraphs := make([]annotation.Paragraph, len(parts))
	for i, p := range parts {
		paragraphs[i] = annotation.Paragraph{ID: strconv.Itoa(b.start) + "-" + strconv.Itoa(i), Spans: []ui.Span{{Text: p.Text}}}
	}
	doc, err := annotation.NewDocument(r.id, r.version, paragraphs)
	if err != nil {
		return nil
	}
	span := annotation.Range{Start: annotation.Position{Paragraph: paragraphs[0].ID, Offset: parts[0].Start}, End: annotation.Position{Paragraph: paragraphs[len(parts)-1].ID, Offset: parts[len(parts)-1].End}}
	quote, err := doc.Quote(span)
	if err != nil {
		return nil
	}
	n := r.newNote(b, Comment{Offset: b.start, Start: span.Start.Offset, End: span.End.Offset, Quote: quote})
	n.parts = slices.Clone(parts)
	return n
}

func (r *review) newNote(b *block, c Comment) *note {
	r.nextID++
	return &note{id: r.nextID, block: b, source: b.text.Peek(), item: c, text: ui.NewSignal(c.Text)}
}

func (n *note) empty() bool { return strings.TrimSpace(n.text.Get()) == "" }

func (r *review) comments() []*note {
	notes := r.notes.Get()
	for i, n := range notes {
		if n.empty() {
			out := slices.Clone(notes[:i])
			for _, other := range notes[i+1:] {
				if !other.empty() {
					out = append(out, other)
				}
			}
			return out
		}
	}
	return notes
}

func (r *review) snapshot(a Action) Decision {
	out := Decision{ID: r.id, Version: r.version, Action: a, Overall: r.overall.Peek()}
	var src strings.Builder
	prev := 0
	for _, b := range r.blocks {
		text := b.text.Peek()
		if text != b.original {
			out.Edits = append(out.Edits, Edit{b.start, b.original, text})
			src.WriteString(r.source[prev:b.start])
			src.WriteString(text)
			prev = b.end
		}
	}
	src.WriteString(r.source[prev:])
	out.Markdown = src.String()
	out.Changed = len(out.Edits) > 0
	for _, n := range r.notes.Peek() {
		item := n.item
		item.Text = n.text.Peek()
		start, end, valid := n.position(n.block.text.Peek())
		item.Start, item.End, item.SourceChanged = start, end, !valid
		out.Comments = append(out.Comments, item)
	}
	return out
}

func plainParagraph(src string) bool {
	doc := parser.Parse(src)
	return doc.Len() == 2 && doc.Block(1).Kind == parser.Paragraph && parser.PlainText(doc.Inlines(1)) == src
}

// Preserve a plain-text range only if an entire side of the selection
// survived intact. Searching for the quote alone could pick another copy.
func (n *note) position(src string) (int, int, bool) {
	a, b := n.item.Start, n.item.End
	if n.item.SourceChanged {
		return a, b, false
	}
	if src == n.source {
		return a, b, true
	}
	old := []rune(n.source)
	if a >= b || b > len(old) || string(old[a:b]) != n.item.Quote || !plainParagraph(n.source) || !plainParagraph(src) || strings.Count(src, n.item.Quote) != strings.Count(n.source, n.item.Quote) {
		return a, b, false
	}
	prefix, suffix := strings.HasPrefix(src, string(old[:b])), strings.HasSuffix(src, string(old[a:]))
	shift := utf8.RuneCountInString(src) - len(old)
	if prefix && suffix && shift != 0 {
		return a, b, false
	}
	if prefix {
		return a, b, true
	}
	if suffix {
		return a + shift, b + shift, true
	}
	return a, b, false
}

func (n *note) changed() bool {
	_, _, ok := n.position(n.block.text.Get())
	return !ok
}

// Resolve the draft inside the original action, after the host identity
// check. Committing it on pointer down could move the intended target.
func (r *review) complete() bool {
	d := r.active.Peek()
	if d == nil {
		return true
	}
	text := d.text.Peek()
	if d.selection != nil {
		if strings.TrimSpace(text) != "" {
			d.selection.text.Set(text)
			r.notes.Set(append(slices.Clone(r.notes.Peek()), d.selection))
		}
	} else if text != d.block.text.Peek() && !d.block.replace(text) {
		d.invalid.Set(true)
		focus(d.input)
		return false
	}
	r.active.Set(nil)
	return true
}
