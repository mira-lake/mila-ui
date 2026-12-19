package markdown

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
)

// A link or footnote definition can turn an append into a change
// of renderer. Carry the reading slice across that change only.
type flowAnchor struct {
	slice  ui.Rect
	start  int
	marker ui.Element
	probe  ui.Element
}

func (m *readerBodyMount) readingAnchor(entering bool, source string) flowAnchor {
	// A change in table width can rebuild a view while the previous
	// one is retiring. Two windowed views already share measurements.
	wasWindowed := m.view.flow != nil
	if entering == wasWindowed {
		return flowAnchor{}
	}
	root, _ := m.currentView()
	if !root.Valid() {
		return flowAnchor{}
	}
	var a flowAnchor
	if r := root.Shown(); r.Y > 0 && r.Y+r.H < root.LayoutBounds().H-1 {
		a.slice = r
	}
	if f := m.view.flow; f != nil {
		if _, ok := f.extendedTail(source); !ok {
			return flowAnchor{}
		}
		a.locate(f)
	}
	m.captureRetainedSelection()
	return a
}

// Keep the selection owner and all its ranges alive if an append adds
// a document-wide reference. Let the last section take the new text
// until the selection clears, then resolve references across sections.
func (f *flowWindow) whileSelected(source string) *flowDocument {
	if f == nil || len(f.sections) == 0 || !f.el.Selecting() && len(f.el.SelectedTexts()) == 0 {
		return nil
	}
	tail, ok := f.extendedTail(source)
	if !ok {
		return nil
	}
	parts := slices.Clone(f.sections)
	parts[len(parts)-1].text = tail
	return &flowDocument{sections: parts}
}

// extendedTail distinguishes an append from replacing the whole document.
func (f *flowWindow) extendedTail(source string) (string, bool) {
	for i, section := range f.sections {
		if !strings.HasPrefix(source, section.text) {
			return "", false
		}
		if i == len(f.sections)-1 {
			return source, true
		}
		source = source[len(section.text):]
	}
	return "", false
}

// locate makes the slice relative to the first visible section. Its
// initial block has the same byte offset in the complete document.
func (a *flowAnchor) locate(f *flowWindow) {
	for i, section := range f.sections {
		h := f.height(i)
		if a.slice.Y < h {
			break
		}
		a.start += len(section.text)
		a.slice.Y -= h
	}
}

// The new single view has no estimated heights. Locate the section
// in its first layout, then leave scrolling to the outer viewport.
func (a *flowAnchor) blockHook() func(*parser.Document, int) bool {
	if a.start == 0 {
		return nil
	}
	return func(doc *parser.Document, i int) bool {
		if a.start > 0 && !a.marker.Valid() {
			if b := doc.Block(i); b.Parent == 0 && b.Start >= a.start {
				a.marker = flowMarker()
			}
		}
		return false
	}
}

func flowMarker() ui.Element {
	return ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(0)).
		PassThrough(true).IgnoreInput(true).AccessHidden(true)
}

// ContentSize leaves the marker out of the document's measurements.
func (a *flowAnchor) ContentSize() (float32, float32) { return 0, 0 }

// Place runs on the whole view, even when the marker itself is above
// the clip. Wait one layout pass for the outer scroll limits to change.
// Reveal a relative slice to avoid rounding a large list's total offset.
func (a *flowAnchor) Place(_, _ float32) {
	if a.probe.Valid() {
		a.probe.Relayout()
		a.probe = ui.Element{}
		return
	}
	if a.start > 0 && a.marker.Valid() {
		a.marker.Reveal(a.slice)
		*a = flowAnchor{}
	}
}
