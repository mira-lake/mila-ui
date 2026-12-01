package ui

import (
	"crypto/sha256"
	"errors"
	"runtime"
	"strings"
	"sync/atomic"
	"unicode/utf8"
)

// textPoint identifies a rune of a paragraph by its stable element ID.
type textPoint struct {
	id uint64
	at int
}

// textSelection is one selection across the paragraphs of a container.
// Each paragraph keeps its own layout and editor; syncTextSelection projects
// the shared endpoints onto those editors for painting.
type textSelection struct {
	scope         uint64
	anchor, caret textPoint
	start         [2]textPoint
	unit          int
	dragging      bool
	desiredX      float32
	hasDesired    bool
}

// prepareSelectable waits until inline children have finished their text,
// so rebuilding a paragraph does not reset its selection to its own text.
func (rt *engine) prepareSelectable(e *node) {
	e.prepareSelectable()
	for ch := e.first; ch != nil; ch = ch.next {
		rt.prepareSelectable(ch)
	}
}

func (e *node) prepareSelectable() {
	if e.kind != kindText {
		return
	}
	if e.isInline() {
		e.st.textScope = 0
		return
	}
	scope := uint64(0)
	if e.flags&(flagClickable|flagFocusable|flagUnselectable) == 0 && e.inputFn == nil {
		for p := e.parent; p != nil; p = p.parent {
			if p.kind == kindBox && p.flags&flagSelectable != 0 {
				scope = p.id
				break
			}
			if p.flags&(flagClickable|flagFocusable|flagEditable|flagUnselectable) != 0 || p.inputFn != nil {
				break // a control owns its text
			}
		}
	}
	if old := e.st.textScope; old != 0 && old != scope {
		if e.c.rt.selection.scope == old && e.c.rt.textSelectionIncludes(e.id) {
			e.c.rt.selection = textSelection{}
		}
		if ed := e.st.editor; ed != nil {
			ed.anchor, ed.caret = 0, 0
		}
	}
	e.st.textScope = scope
	if scope != 0 {
		e.flags |= flagSelectable
	}
	if e.flags&flagSelectable == 0 {
		return
	}
	ed := e.st.editor
	if ed == nil {
		ed = newEditor(e.c.rt.now, e.c.rt.text)
		ed.readOnly, ed.multiline = true, true
		e.st.editor = ed
	}
	if ed.source != e.text || len(ed.buf.paras) == 0 {
		// Text only added at the end, as a reply being written, keeps
		// the selection and its offsets.
		grew := len(ed.buf.paras) > 0 && strings.HasPrefix(e.text, ed.source)
		if !grew && scope != 0 && e.c.rt.selection.scope == scope && e.c.rt.textSelectionIncludes(e.id) {
			e.c.rt.selection = textSelection{}
		}
		caret, anchor := ed.caret, ed.anchor
		ed.source = e.text
		ed.setText(e.text)
		ed.caret, ed.anchor = 0, 0
		if grew {
			ed.caret, ed.anchor = caret, anchor
		}
	}
	if e.c.rt.focused == e.id || len(ed.queue) > 0 {
		ed.process(e.c, e)
	}
}

// collectSelectable follows build order, independently of painting order
// (absolute children paint last). Inline children are already in their
// paragraph's text, and must not be copied a second time.
func (rt *engine) collectSelectable(e *node, hidden bool) {
	hidden = hidden || e.flags&(flagInvisible|flagInert) != 0 || e.hidden || e.ignoreInput
	if !hidden && e.kind == kindText && !e.isInline() && e.st.flags&flagDisabled == 0 && e.flags&flagSelectable != 0 {
		rt.texts = append(rt.texts, e.st)
	}
	for ch := e.first; ch != nil; ch = ch.next {
		rt.collectSelectable(ch, hidden)
	}
}

func (rt *engine) textPointIndex(p textPoint) int {
	for i, s := range rt.texts {
		if s.id == p.id && s.textScope == rt.selection.scope {
			return i
		}
	}
	return -1
}

func (rt *engine) compareTextPoints(a, b textPoint) int {
	i, j := rt.textPointIndex(a), rt.textPointIndex(b)
	if i != j {
		return i - j
	}
	return a.at - b.at
}

func (rt *engine) textSelectionBounds() (a, b textPoint, selected bool) {
	a, b = rt.selection.anchor, rt.selection.caret
	if rt.selection.scope == 0 || rt.textPointIndex(a) < 0 || rt.textPointIndex(b) < 0 {
		return textPoint{}, textPoint{}, false
	}
	d := rt.compareTextPoints(a, b)
	if d > 0 {
		a, b = b, a
	}
	return a, b, d != 0
}

func (rt *engine) textSelectionIncludes(id uint64) bool {
	a, b, _ := rt.textSelectionBounds()
	if a.id == 0 {
		return false
	}
	i := rt.textPointIndex(textPoint{id: id})
	return i >= 0 && i >= rt.textPointIndex(a) && i <= rt.textPointIndex(b)
}

func (rt *engine) textSelectionVisible(s *state) bool {
	if !rt.windowFocus() || s.flags&flagDisabled != 0 {
		return false
	}
	if s.textScope == 0 {
		return rt.focused == s.id
	}
	f := rt.states[rt.focused]
	return s.textScope == rt.selection.scope && f != nil && f.textScope == s.textScope && f.flags&flagDisabled == 0
}

func (rt *engine) syncTextSelection() {
	for _, s := range rt.texts {
		if s.textScope != 0 {
			s.editor.anchor, s.editor.caret = 0, 0
		}
	}
	if rt.selection.scope == 0 {
		return
	}
	if rt.textPointIndex(rt.selection.anchor) < 0 || rt.textPointIndex(rt.selection.caret) < 0 {
		// An endpoint was removed, hidden, disabled, or moved to another
		// container. Never let a recycled state inherit the selection.
		rt.selection = textSelection{}
		return
	}
	if rt.selection.dragging && rt.pressed != nil {
		rt.moveTextSelection(rt.pointerX, rt.pointerY)
	}
	a, b, _ := rt.textSelectionBounds()
	first, last := rt.textPointIndex(a), rt.textPointIndex(b)
	for i := first; i <= last; i++ {
		s := rt.texts[i]
		if s.textScope != rt.selection.scope {
			continue
		}
		from, to := 0, s.editor.buf.n
		if i == first {
			from = min(a.at, to)
		}
		if i == last {
			to = min(b.at, to)
		}
		s.editor.anchor, s.editor.caret = from, to
	}
}

// textSelectionAt finds the nearest visible paragraph in scope. Gaps,
// padding, and a pointer dragged outside the container still have an
// endpoint; the editor's hit test clamps it to that paragraph's text.
func (rt *engine) textSelectionAt(scope uint64, x, y float32) textPoint {
	// Respect the topmost hit, including a link inside a rich paragraph.
	for _, id := range rt.hitChain(x, y) {
		if s := rt.states[id]; s != nil && s.textScope == scope && s.editor != nil && s.flags&flagDisabled == 0 {
			return textHit(s, x, y)
		}
	}
	var nearest *state
	distance := inf
	for _, s := range rt.texts {
		if s.textScope != scope || s.vw <= 0 || s.vh <= 0 || !s.editor.laidOut() {
			continue
		}
		for _, line := range s.editor.layout.Lines {
			r := intersect(transformRect(s.world, Rect{s.x + s.editor.originX + line.X, s.y + s.editor.originY + line.Y, line.Width, line.Height}), Rect{s.vx, s.vy, s.vw, s.vh})
			if r.W <= 0 || r.H <= 0 {
				continue
			}
			dx, dy := max(r.X-x, x-r.X-r.W, 0), max(r.Y-y, y-r.Y-r.H, 0)
			if d := dx*dx + dy*dy; nearest == nil || d < distance {
				nearest, distance = s, d
			}
		}
	}
	if nearest == nil {
		return textPoint{}
	}
	return textHit(nearest, x, y)
}

func textHit(s *state, x, y float32) textPoint {
	ed := s.editor
	lx, ly := s.local(x, y)
	at := ed.hit(lx, ly)
	if ly < ed.originY {
		at = 0
	} else if ly >= ed.originY+ed.layout.Height {
		at = ed.buf.n
	}
	return textPoint{s.id, at}
}

// scrollTextSelection follows a drag near a scroll container's edges. The
// captured paragraph identifies the scroll container even outside its clip;
// after layout, syncTextSelection hit-tests the newly visible text.
func (rt *engine) scrollTextSelection() {
	if !rt.selection.dragging || rt.pressed == nil {
		return
	}
	const edge = 32
	for s := rt.pressed; s != nil; s = rt.states[s.parent] {
		if s.flags&flagScrollY == 0 {
			continue
		}
		var dy float32
		_, y := s.local(rt.pointerX, rt.pointerY)
		switch top, bottom := y, s.h-y; {
		case top < edge:
			dy = -min(edge-top, edge) / 2
		case bottom < edge:
			dy = min(edge-bottom, edge) / 2
		}
		if dy != 0 && scrollBy(s, 0, dy) {
			rt.animating = true
		}
		return
	}
}

func textUnit(s *state, at, unit int) (int, int) {
	switch unit {
	case 2:
		return s.editor.buf.wordAt(at)
	case 3:
		return s.editor.buf.paraEdges(at)
	}
	return at, at
}

func (rt *engine) pressTextSelection(s *state, x, y float32, mods Modifiers, clicks int) bool {
	if s.flags&flagDisabled != 0 {
		return false
	}
	scope := s.textScope
	if s.editor == nil && s.flags&flagSelectable != 0 {
		scope = s.id
	}
	if scope == 0 {
		return false
	}
	for _, id := range rt.hitChain(x, y) {
		if id == scope {
			break
		}
		if p := rt.states[id]; p != nil && p.flags&flagUnselectable != 0 {
			return false
		}
	}
	p := rt.textSelectionAt(scope, x, y)
	if p.id == 0 {
		return false
	}
	rt.readerGesture++
	t := &rt.selection
	if t.scope != scope || mods&Shift == 0 || rt.textPointIndex(t.anchor) < 0 {
		*t = textSelection{scope: scope, anchor: p, caret: p}
	}
	t.caret, t.unit, t.dragging, t.hasDesired = p, min(clicks, 3), true, false
	if t.unit > 1 {
		a, b := textUnit(rt.states[p.id], p.at, t.unit)
		t.anchor, t.caret = textPoint{p.id, a}, textPoint{p.id, b}
	}
	t.start = [2]textPoint{t.anchor, t.caret}
	// A press in padding starts in the nearest paragraph, which keeps the
	// focus and pointer capture until the release.
	s.pressed = false
	s = rt.states[p.id]
	rt.focused, rt.focusVisible = s.id, false
	rt.pressed = s
	s.pressed, s.pressButton, s.pressMods = true, 0, mods
	s.editor.dragging = false
	return true
}

func (rt *engine) moveTextSelection(x, y float32) {
	rt.readerGesture++
	t := &rt.selection
	p := rt.textSelectionAt(t.scope, x, y)
	if p.id == 0 {
		return
	}
	if t.unit > 1 {
		a, b := textUnit(rt.states[p.id], p.at, t.unit)
		if rt.compareTextPoints(p, t.start[0]) < 0 {
			t.anchor, t.caret = t.start[1], textPoint{p.id, a}
		} else {
			t.anchor, t.caret = t.start[0], textPoint{p.id, b}
			if rt.compareTextPoints(t.caret, t.start[1]) < 0 {
				t.caret = t.start[1]
			}
		}
	} else {
		t.caret = p
	}
}

func (rt *engine) textSelectionCommand(s *state, name string) bool {
	if s.textScope == 0 {
		return false
	}
	if s.flags&flagDisabled != 0 {
		return true
	}
	switch name {
	case "selectAll":
		rt.readerGesture++
		var first, last *state
		for _, p := range rt.texts {
			if p.textScope == s.textScope {
				if first == nil {
					first = p
				}
				last = p
			}
		}
		if first != nil {
			rt.selection = textSelection{scope: s.textScope, anchor: textPoint{first.id, 0}, caret: textPoint{last.id, last.editor.buf.n}}
		}
	case "copy":
		a, b, selected := rt.textSelectionBounds()
		if !selected || rt.selection.scope != s.textScope {
			break
		}
		if sc := rt.states[s.textScope]; sc != nil && sc.copyData != nil {
			rt.host.writeClipboardData(sc.copyData(rt.selectedTexts(s.textScope)))
			break
		}
		var out strings.Builder
		first, last := rt.textPointIndex(a), rt.textPointIndex(b)
		wrote := false
		for i := first; i <= last; i++ {
			p := rt.texts[i]
			if p.textScope != s.textScope {
				continue
			}
			from, to := 0, p.editor.buf.n
			if i == first {
				from = min(a.at, to)
			}
			if i == last {
				to = min(b.at, to)
			}
			if wrote {
				out.WriteByte('\n')
			}
			out.WriteString(p.editor.buf.slice(from, to))
			wrote = true
		}
		rt.host.writeClipboard(out.String())
	}
	return true // other editing commands cannot change selectable text
}

// selectedTexts returns the parts of paragraphs the selection of
// container scope holds.
func (rt *engine) selectedTexts(scope uint64) []SelectedText {
	a, b, selected := rt.textSelectionBounds()
	if !selected || rt.selection.scope != scope {
		return nil
	}
	var parts []SelectedText
	first, last := rt.textPointIndex(a), rt.textPointIndex(b)
	for i := first; i <= last; i++ {
		p := rt.texts[i]
		if p.textScope != scope || p.editor == nil {
			continue
		}
		from, to := 0, p.editor.buf.n
		if i == first {
			from = min(a.at, to)
		}
		if i == last {
			to = min(b.at, to)
		}
		parts = append(parts, SelectedText{ID: p.id, Text: p.editor.source, Start: from, End: to})
	}
	return parts
}

func (rt *engine) neighboringText(p textPoint, direction int) *state {
	for i := rt.textPointIndex(p) + direction; i >= 0 && i < len(rt.texts); i += direction {
		if s := rt.texts[i]; s.textScope == rt.selection.scope {
			return s
		}
	}
	return nil
}

func (rt *engine) textSelectionKey(s *state, k keyEvent) bool {
	if s.textScope == 0 {
		return false
	}
	if s.flags&flagDisabled != 0 {
		return true
	}
	if k.mods == Cmd && (k.key == KeyA || k.key == KeyC) {
		name := "copy"
		if k.key == KeyA {
			name = "selectAll"
		}
		return rt.textSelectionCommand(s, name)
	}
	rt.readerGesture++
	t := &rt.selection
	if t.scope != s.textScope || rt.textPointIndex(t.caret) < 0 {
		p := textPoint{s.id, s.editor.caret}
		*t = textSelection{scope: s.textScope, anchor: p, caret: p}
	}
	s = rt.states[t.caret.id]
	ed, at := s.editor, t.caret.at
	mods := k.mods &^ Shift
	if (runtime.GOOS == "darwin" && mods == Cmd && (k.key == KeyUp || k.key == KeyDown)) ||
		(mods == Ctrl && (k.key == KeyHome || k.key == KeyEnd)) {
		direction := 1
		if k.key == KeyUp || k.key == KeyHome {
			direction = -1
		}
		for next := rt.neighboringText(textPoint{s.id, 0}, direction); next != nil; next = rt.neighboringText(textPoint{s.id, 0}, direction) {
			s = next
		}
		at = s.editor.buf.n
		if direction < 0 {
			at = 0
		}
		t.caret, t.hasDesired = textPoint{s.id, at}, false
		return true
	}
	if k.key == KeyUp || k.key == KeyDown {
		x, y, h := ed.layout.Caret(at)
		if !t.hasDesired {
			t.desiredX, t.hasDesired = s.x+ed.originX+x, true
		}
		direction := 1
		if k.key == KeyUp {
			direction = -1
		}
		y += h/2 + float32(direction)*h
		if y < 0 || y >= ed.layout.Height {
			if next := rt.neighboringText(t.caret, direction); next != nil {
				s, ed = next, next.editor
				y = 0
				if direction < 0 {
					y = ed.layout.Height - 1
				}
			} else {
				at = ed.buf.n
				if direction < 0 {
					at = 0
				}
				t.caret = textPoint{s.id, at}
				return true
			}
		}
		t.caret = textPoint{s.id, ed.layout.IndexAt(t.desiredX-s.x-ed.originX, y)}
		return true
	}
	t.hasDesired = false
	if (k.key == KeyLeft && at == 0 || k.key == KeyRight && at == ed.buf.n) && !(runtime.GOOS == "darwin" && mods == Cmd) {
		direction := 1
		if k.key == KeyLeft {
			direction = -1
		}
		if next := rt.neighboringText(t.caret, direction); next != nil {
			at = 0
			if direction < 0 {
				at = next.editor.buf.n
			}
			t.caret = textPoint{next.id, at}
			return true
		}
	}
	ed.caret = at
	ed.key(&rt.c, s, editEvent{kind: editKey, mods: k.mods, key: k.key})
	t.caret = textPoint{s.id, ed.caret}
	return true
}

func (rt *engine) textSelectionMenu(s *state, x, y float32) bool {
	rt.readerGesture++
	if s.textScope == 0 {
		return false
	}
	p := textHit(s, x, y)
	a, b, selected := rt.textSelectionBounds()
	if !rt.textSelectionVisible(s) || !selected || rt.compareTextPoints(p, a) < 0 || rt.compareTextPoints(p, b) > 0 {
		rt.selection = textSelection{scope: s.textScope, anchor: p, caret: p}
	}
	rt.focused, rt.focusVisible = s.id, false
	return true
}

// SelectionSnapshot is window-local, pure data for a retained Selectable owner.
// It preserves anchor/caret direction. It cannot survive an unmount or text edit.
type SelectionSnapshot struct {
	window, scope, born, gesture uint64
	anchor, caret                textPoint
	guards                       []selectionGuard
}
type selectionGuard struct {
	id, born uint64
	hash     [32]byte
}
type selectionRestoreKey struct{}
type selectionRestoreState struct {
	ticket uint64
	saved  SelectionSnapshot
	status RestoreStatus
}

// SelectionRestore identifies one request in a retained owner. It contains no engine pointer.
type SelectionRestore struct{ window, scope, born, ticket uint64 }

// RestoreStatus is the committed outcome of a restore request.
type RestoreStatus uint8

const (
	RestoreInvalid RestoreStatus = iota
	RestorePending
	RestoreApplied
	RestoreCanceled
)

var readerSerial atomic.Uint64

func readerOwner(owner Element) *node {
	n := owner.node()
	if n == nil || n.kind != kindBox || n.flags&flagSelectable == 0 || n.st == nil {
		return nil
	}
	return n
}
func readerWindow(rt *engine) uint64 {
	if rt.readerWindow == 0 {
		rt.readerWindow = readerSerial.Add(1)
	}
	return rt.readerWindow
}

// SnapshotSelection reads the committed shared selection without mutating it.
func SnapshotSelection(owner Element) (SelectionSnapshot, bool) {
	n := readerOwner(owner)
	if n == nil {
		return SelectionSnapshot{}, false
	}
	rt := n.c.rt
	a, b, ok := rt.textSelectionBounds()
	if !ok || rt.selection.scope != n.id {
		return SelectionSnapshot{}, false
	}
	s := SelectionSnapshot{window: readerWindow(rt), scope: n.id, born: n.st.born, gesture: rt.readerGesture, anchor: rt.selection.anchor, caret: rt.selection.caret}
	first, last := rt.textPointIndex(a), rt.textPointIndex(b)
	for _, p := range rt.texts[first : last+1] {
		if p.textScope == n.id {
			s.guards = append(s.guards, selectionGuard{p.id, p.born, sha256.Sum256([]byte(p.editor.source))})
		}
	}
	return s, true
}

// RestoreSelection queues one restore for commit. Hidden retained text stays Pending.
// A new user selection after the snapshot cancels it. Applied restores focus to
// the caret paragraph so the native copy command works; no clipboard write occurs.
func RestoreSelection(owner Element, s SelectionSnapshot) (SelectionRestore, error) {
	n := readerOwner(owner)
	if n == nil {
		return SelectionRestore{}, errors.New("ui: restore requires current Selectable owner")
	}
	rt := n.c.rt
	if s.window != readerWindow(rt) || s.scope != n.id || s.born != n.st.born || len(s.guards) == 0 {
		return SelectionRestore{}, errors.New("ui: snapshot owner/window expired")
	}
	st := coreLocal(n, selectionRestoreKey{}, func() selectionRestoreState { return selectionRestoreState{} })
	st.ticket = readerSerial.Add(1)
	st.saved = s
	st.status = RestorePending
	rt.readerRestorePending = true
	return SelectionRestore{s.window, s.scope, s.born, st.ticket}, nil
}
func restoreState(owner Element, t SelectionRestore) *selectionRestoreState {
	n := readerOwner(owner)
	if n == nil || t.window != readerWindow(n.c.rt) || t.scope != n.id || t.born != n.st.born {
		return nil
	}
	s, ok := n.st.locals[selectionRestoreKey{}].(*selectionRestoreState)
	if !ok || s.ticket != t.ticket {
		return nil
	}
	return s
}

// SelectionRestoreStatus reads the outcome; an unrelated or expired ticket is Invalid.
func SelectionRestoreStatus(owner Element, t SelectionRestore) RestoreStatus {
	if s := restoreState(owner, t); s != nil {
		return s.status
	}
	return RestoreInvalid
}

// CancelSelectionRestore releases this request's saved data and prevents later application.
func CancelSelectionRestore(owner Element, t SelectionRestore) {
	if s := restoreState(owner, t); s != nil {
		s.saved = SelectionSnapshot{}
		s.status = RestoreCanceled
	}
}
func (rt *engine) applySelectionRestores(root *node) {
	if !rt.readerRestorePending {
		return
	}
	rt.readerRestorePending = false
	positions := make(map[uint64]int, len(rt.texts))
	for i, p := range rt.texts {
		positions[p.id] = i
	}
	var walk func(*node)
	walk = func(n *node) {
		if n.st != nil {
			if s, ok := n.st.locals[selectionRestoreKey{}].(*selectionRestoreState); ok && s.status == RestorePending {
				rt.applySelectionRestore(n, s, positions)
				if s.status == RestorePending {
					rt.readerRestorePending = true
				}
			}
		}
		for ch := n.first; ch != nil; ch = ch.next {
			walk(ch)
		}
	}
	walk(root)
}
func (rt *engine) applySelectionRestore(n *node, request *selectionRestoreState, positions map[uint64]int) {
	s := request.saved
	finish := func(status RestoreStatus) {
		request.status = status
		rt.animating = true
		request.saved = SelectionSnapshot{}
	}
	if rt.readerGesture != s.gesture {
		finish(RestoreCanceled)
		return
	}
	if n.flags&flagSelectable == 0 || n.st.born != s.born {
		finish(RestoreInvalid)
		return
	}
	pending := false
	for _, g := range s.guards {
		p := rt.states[g.id]
		if p == nil || p.born != g.born || p.seen != rt.frame || p.textScope != s.scope || p.editor == nil || sha256.Sum256([]byte(p.editor.source)) != g.hash || p.flags&flagDisabled != 0 {
			finish(RestoreInvalid)
			return
		}
		_, visible := positions[g.id]
		pending = pending || !visible
	}
	if pending {
		return
	}
	// Compare the full interval: a newly inserted paragraph must not be silently selected.
	first, firstVisible := positions[s.anchor.id]
	last, lastVisible := positions[s.caret.id]
	if !firstVisible || !lastVisible {
		finish(RestoreInvalid)
		return
	}
	if first > last {
		first, last = last, first
	}
	index := 0
	for _, p := range rt.texts[first : last+1] {
		if p.textScope != s.scope {
			continue
		}
		if index >= len(s.guards) || s.guards[index].id != p.id {
			finish(RestoreInvalid)
			return
		}
		index++
	}
	if index != len(s.guards) {
		finish(RestoreInvalid)
		return
	}
	for _, p := range []textPoint{s.anchor, s.caret} {
		ed := rt.states[p.id].editor
		if p.at < 0 || p.at > ed.buf.n {
			finish(RestoreInvalid)
			return
		}
	}
	rt.selection = textSelection{scope: s.scope, anchor: s.anchor, caret: s.caret}
	rt.focused, rt.focusVisible = s.caret.id, false
	finish(RestoreApplied)
}

// ParagraphRange addresses runes of a current paragraph; IDs are not source offsets.
type ParagraphRange struct {
	ID         uint64
	Start, End int
}

// TextDecoration is a per-build background below active selection and foreground.
type TextDecoration struct {
	Start, End int
	Color      Color
}

// WalkTextParagraphs visits current-build, non-inline text paragraphs under root.
// The callback and Elements are valid only during this build; returning false stops.
func WalkTextParagraphs(root Element, visit func(Element, string) bool) {
	n := root.node()
	if n == nil || visit == nil {
		return
	}
	var walk func(*node) bool
	walk = func(p *node) bool {
		if p.kind == kindText && !p.isInline() && !visit(wrapElement(p), p.text) {
			return false
		}
		for child := p.first; child != nil; child = child.next {
			if !walk(child) {
				return false
			}
		}
		return true
	}
	walk(n)
}

// TextParagraph returns a current paragraph's full text. It never returns an inline child.
func TextParagraph(root Element, id uint64) (Element, string, bool) {
	var found Element
	var text string
	WalkTextParagraphs(root, func(element Element, value string) bool {
		if element.ID() == id {
			found, text = element, value
			return false
		}
		return true
	})
	return found, text, found.Valid()
}

type readingText struct {
	decorations []TextDecoration
	reveal      ParagraphRange
}

// DecorateText copies this build's decorations without changing focus or selection.
func DecorateText(paragraph Element, ranges []TextDecoration) error {
	n := paragraph.node()
	if n == nil || n.kind != kindText || n.isInline() {
		return errors.New("ui: not a paragraph")
	}
	if readerInlineTransforms(n) {
		return errors.New("ui: transformed inline ranges unsupported")
	}
	// Reuse the native read-only buffer's count when it describes this exact
	// paragraph. New/revealing text falls back until selection preparation.
	count := 0
	if n.st != nil && n.st.editor != nil && n.st.editor.source == n.text {
		count = n.st.editor.buf.n
	} else {
		count = utf8.RuneCountInString(n.text)
	}
	for _, r := range ranges {
		if r.Start < 0 || r.End < r.Start || r.End > count {
			return errors.New("ui: invalid rune range")
		}
	}
	if n.reading == nil {
		if len(ranges) == 0 {
			return nil
		}
		n.reading = new(readingText)
	}
	n.reading.decorations = append([]TextDecoration(nil), ranges...)
	return nil
}

// ParagraphRangeRects uses the committed native layout and clip in window DIPs.
// Rebuilt text without a matching committed layout returns an error; hidden text returns no rects.
func ParagraphRangeRects(root Element, ranges []ParagraphRange) ([]Rect, error) {
	var out []Rect
	for _, r := range ranges {
		el, txt, ok := TextParagraph(root, r.ID)
		if !ok {
			return nil, errors.New("ui: paragraph outside root")
		}
		n := el.node()
		if readerInlineTransforms(n) {
			return nil, errors.New("ui: transformed inline ranges unsupported")
		}
		s := n.st
		if r.Start < 0 || r.End < r.Start || r.End > utf8.RuneCountInString(txt) {
			return nil, errors.New("ui: invalid rune range")
		}
		hidden := false
		for p := n; p != nil; p = p.parent {
			hidden = hidden || p.hidden || p.ignoreInput || p.flags&(flagInvisible|flagInert|flagDisabled) != 0
		}
		if hidden || s != nil && s.invisible {
			continue
		}
		if s == nil || s.editor == nil || s.editor.source != txt || !s.editor.laidOut() {
			return nil, errors.New("ui: layout not ready")
		}
		for _, q := range s.editor.layout.Selection(r.Start, r.End) {
			v := intersect(transformRect(s.world, Rect{s.x + s.editor.originX + q.X, s.y + s.editor.originY + q.Y, q.W, q.H}), Rect{s.vx, s.vy, s.vw, s.vh})
			if v.W > 0 && v.H > 0 {
				out = append(out, v)
			}
		}
	}
	return out, nil
}

// RevealParagraphRange queues a rune fragment for the existing nested scroll pipeline.
// Unlike paragraph reveal it can show text in the middle of a long paragraph.
func RevealParagraphRange(root Element, r ParagraphRange) error {
	el, txt, ok := TextParagraph(root, r.ID)
	if !ok {
		return errors.New("ui: paragraph outside root")
	}
	if r.Start < 0 || r.End <= r.Start || r.End > utf8.RuneCountInString(txt) {
		return errors.New("ui: invalid rune range")
	}
	n := el.node()
	if readerInlineTransforms(n) {
		return errors.New("ui: transformed inline ranges unsupported")
	}
	if n.reading == nil {
		n.reading = new(readingText)
	}
	n.reading.reveal = r
	n.ScrollIntoView()
	return nil
}

// Inline child transforms move glyphs independently of the paragraph layout.
// Reject that unsupported geometry rather than returning misleading fragments.
func readerInlineTransforms(n *node) bool {
	for ch := n.first; ch != nil; ch = ch.next {
		if ch.transform.set() || ch.translatePct != [2]float32{} || readerInlineTransforms(ch) {
			return true
		}
	}
	return false
}

// FocusTextParagraph returns keyboard focus to native selectable text without
// making it an independent focusable control or breaking its shared selection.
// The paragraph must belong to the current build, as WalkTextParagraphs returns.
func FocusTextParagraph(paragraph Element) error {
	n := paragraph.node()
	if n == nil || n.kind != kindText || n.isInline() {
		return errors.New("ui: not a paragraph")
	}
	rt := n.c.rt
	if rt.focused != n.id {
		rt.focused = n.id
		rt.blinkStart = rt.now()
	}
	return nil
}
