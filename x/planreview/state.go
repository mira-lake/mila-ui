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
// version for each replacement. Keep Markdown fixed after Writing.
type Plan struct {
	// ID identifies the plan across revisions.
	ID string
	// Version identifies this proposal.
	Version string
	// Title names the plan.
	Title string
	// Markdown contains the complete source for this version.
	Markdown string
	// Phase controls availability and progress.
	Phase Phase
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
	// Start is the inclusive rendered rune offset.
	Start int
	// End is the exclusive rendered rune offset.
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
	current *review
}

type block struct {
	start, end int
	original   string
	text       *ui.Signal[string]
}

type review struct {
	pending             Action
	writing             bool
	nextID              int
	id, version, source string
	blocks              []*block
	notes               *ui.Signal[[]*note]
	overall             *ui.Signal[string]
	scroll              *ui.ScrollState
	active              *ui.Signal[*draft]
	target              *ui.Signal[*note]
	openButton          ui.Element
	expanded            *ui.Signal[bool]
	manual              bool
}

type note struct {
	parts                []ui.SelectedText
	plain, detached      bool
	id                   int
	block                *block
	source               string
	item                 annotation.Note
	state                annotation.State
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
		r = &review{id: p.ID, version: p.Version, source: p.Markdown, notes: ui.NewSignalFunc([]*note(nil), nil), overall: ui.NewSignal(""), scroll: ui.NewScrollState(), active: ui.NewSignal[*draft](nil), target: ui.NewSignal[*note](nil)}
		if old := s.current; old != nil && old.id == p.ID && old.version == p.Version && strings.HasPrefix(p.Markdown, old.source) {
			r.scroll = old.scroll
			r.expanded, r.manual = old.expanded, old.manual
		}
		if p.Phase == Writing {
			r.writing = true
			s.current = r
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
			if n := len(r.blocks); n > 0 && start < r.blocks[n-1].end {
				continue
			}
			src := p.Markdown[start:end]
			r.blocks = append(r.blocks, &block{start, end, src, ui.NewSignal(src)})
		}
		s.current = r
	}
	return r
}

func (b *block) replace(text string) bool {
	if text != b.original {
		d := parser.Parse(text)
		for i := 1; i < d.Len(); i++ {
			if x := d.Block(i); x.Fenced && x.Open {
				return false
			}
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
	n := &note{block: b, source: b.text.Peek(), parts: slices.Clone(parts)}
	n.plain = len(parts) == 1 && n.source == parts[0].Text && plainParagraph(n.source)
	span := annotation.Range{Start: annotation.Position{Paragraph: paragraphs[0].ID, Offset: parts[0].Start}, End: annotation.Position{Paragraph: paragraphs[len(parts)-1].ID, Offset: parts[len(parts)-1].End}}
	n.item.Range = span
	n.item.Quote, _ = doc.Quote(span)
	if n.state.Select(doc, span) != nil {
		return nil
	}
	return n
}

func (r *review) collect(n *note, text string) bool {
	n.state.SetDraft(text)
	item, err := n.state.Collect()
	if err != nil {
		return false
	}
	r.nextID++
	n.id = r.nextID
	n.item = item
	r.notes.Set(append(slices.Clone(r.notes.Peek()), n))
	return true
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
		item := n.current()
		start, end, valid := n.position(n.block.text.Peek())
		out.Comments = append(out.Comments, Comment{Offset: n.block.start, Start: start, End: end, Quote: item.Quote, Text: item.Comment, SourceChanged: !valid})
	}
	return out
}

func (n *note) current() annotation.Note {
	return ui.Untrack(func() annotation.Note { return n.state.Notes()[0] })
}

func plainParagraph(src string) bool {
	doc := parser.Parse(src)
	return doc.Len() == 2 && doc.Block(1).Kind == parser.Paragraph && parser.PlainText(doc.Inlines(1)) == src
}

// Preserve a plain-text range only if an entire side of the selection
// survived intact. Searching for the quote alone could pick another copy.
func (n *note) position(src string) (int, int, bool) {
	a, b := n.item.Range.Start.Offset, n.item.Range.End.Offset
	if n.detached {
		return a, b, false
	}
	if src == n.source {
		return a, b, true
	}
	if !n.plain || !plainParagraph(src) || strings.Count(src, n.item.Quote) != strings.Count(n.source, n.item.Quote) {
		return a, b, false
	}
	old := []rune(n.source)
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
		if strings.TrimSpace(text) != "" && !r.collect(d.selection, text) {
			focus(d.input)
			return false
		}
	} else if text != d.block.text.Peek() && !d.block.replace(text) {
		d.invalid.Set(true)
		focus(d.input)
		return false
	}
	r.active.Set(nil)
	return true
}
