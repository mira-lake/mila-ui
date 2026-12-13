package picker

import (
	"maps"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	passiveOutlineStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.ZIndex(10),
	)
)

func mapOpt(static map[string]string, fn func() map[string]string) (read func() map[string]string, dyn bool) {
	if fn != nil {
		m := readers.MemoFunc(func() map[string]string {
			raw := fn()
			if len(raw) == 0 {
				return nil
			}
			return maps.Clone(raw)
		}, maps.Equal)
		return m.Get, true
	}
	if len(static) == 0 {
		return func() map[string]string { return nil }, false
	}
	cp := maps.Clone(static)
	return func() map[string]string { return cp }, false
}

// cloneTreeNodes copies a caller-owned tree iteratively in preorder, tracking
// visited physical node pointers so self-cycles, mutual cycles, empty-ID cycles,
// and shared DAG subtrees terminate in O(unique physical nodes) without
// recursion while preserving empty-ID descendants for closed-state label lookup.
func cloneTreeNodes(nodes []TreeSelectNode) []TreeSelectNode {
	if len(nodes) == 0 {
		return nil
	}
	type frame struct {
		src     []TreeSelectNode
		cursor  int
		dst     []TreeSelectNode
		written int
		target  *[]TreeSelectNode
	}
	var rootOut []TreeSelectNode
	var stackBuf [16]frame
	stack := append(stackBuf[:0], frame{
		src:    nodes,
		dst:    make([]TreeSelectNode, len(nodes)),
		target: &rootOut,
	})
	visited := make(map[*TreeSelectNode]struct{}, len(nodes))

	for len(stack) > 0 {
		top := &stack[len(stack)-1]
		if top.cursor >= len(top.src) {
			if top.written == 0 {
				*top.target = nil
			} else {
				*top.target = top.dst[:top.written]
			}
			stack = stack[:len(stack)-1]
			continue
		}
		raw := &top.src[top.cursor]
		top.cursor++
		if _, seen := visited[raw]; seen {
			continue
		}
		visited[raw] = struct{}{}

		idx := top.written
		top.written++
		top.dst[idx] = *raw
		top.dst[idx].Children = nil

		if len(raw.Children) > 0 {
			stack = append(stack, frame{
				src:    raw.Children,
				dst:    make([]TreeSelectNode, len(raw.Children)),
				target: &top.dst[idx].Children,
			})
		}
	}
	return rootOut
}

// treeNodesEqual compares two finite cloned trees iteratively without recursion.
func treeNodesEqual(a, b []TreeSelectNode) bool {
	if len(a) != len(b) {
		return false
	}
	if len(a) == 0 {
		return true
	}
	type pair struct {
		a      []TreeSelectNode
		b      []TreeSelectNode
		cursor int
	}
	var stackBuf [16]pair
	stack := append(stackBuf[:0], pair{a: a, b: b})
	for len(stack) > 0 {
		top := &stack[len(stack)-1]
		if top.cursor >= len(top.a) {
			stack = stack[:len(stack)-1]
			continue
		}
		i := top.cursor
		top.cursor++
		na, nb := &top.a[i], &top.b[i]
		if na.ID != nb.ID ||
			na.Label != nb.Label ||
			na.Description != nb.Description ||
			na.Icon != nb.Icon ||
			na.Selectable != nb.Selectable ||
			na.Disabled != nb.Disabled ||
			len(na.Children) != len(nb.Children) {
			return false
		}
		if len(na.Children) > 0 {
			stack = append(stack, pair{a: na.Children, b: nb.Children})
		}
	}
	return true
}

type optionSnapshot[T comparable] struct {
	list  []T
	index pickercore.OptionIndex
	gen   uint64
}

type selectSnapshot = optionSnapshot[SelectOption]

func newSelectSnapshotMemo(choices readers.List[SelectOption]) (*ui.Memo[*selectSnapshot], func() []SelectOption) {
	return newOptionSnapshot(choices, func(items []SelectOption) pickercore.OptionCatalog { return selectOptionCatalog(items) })
}

// Keep one immutable list and index across filtering, labels and rows.
// Activation still validates against the host at the time of the event.
func newOptionSnapshot[T comparable](source readers.List[T], catalog func([]T) pickercore.OptionCatalog) (*ui.Memo[*optionSnapshot[T]], func() []T) {
	read := source.Getter()
	var current *optionSnapshot[T]
	var gen uint64
	m := ui.NewMemo(func() *optionSnapshot[T] {
		items := read()
		if current != nil && slices.Equal(current.list, items) {
			return current
		}
		if source.Live != nil {
			items = slices.Clone(items)
		}
		gen++
		current = &optionSnapshot[T]{list: items, index: pickercore.IndexOptions(catalog(items)), gen: gen}
		return current
	})
	return m, read
}

type treeSnapshot struct {
	nodes []TreeSelectNode
	gen   uint64
}

func newTreeSnapshotMemo[V ui.ListValue[TreeSelectNode]](nodes V) (*ui.Memo[*treeSnapshot], func() []TreeSelectNode) {
	readRaw := readers.ListOf[TreeSelectNode](nodes).Getter()
	var gen uint64
	m := ui.NewMemoFunc(func() *treeSnapshot {
		raw := readRaw()
		gen++
		if len(raw) == 0 {
			return &treeSnapshot{gen: gen}
		}
		return &treeSnapshot{nodes: cloneTreeNodes(raw), gen: gen}
	}, func(a, b *treeSnapshot) bool {
		return treeNodesEqual(a.nodes, b.nodes)
	})
	return m, readRaw
}

// The host tracks inherited edges. Its interactive child may also be
// disabled independently between the last paint and this activation.
func guardPickerPress(btn ui.Element, probe *paintutil.ControlProbe, disabled func() bool) *mount.PressGuard {
	return mount.GuardPress(btn, probe.HostProbe, nil, func() bool {
		return probe.IsDisabledSync() || disabled != nil && disabled()
	})
}

func attachMinimalOutline(
	host ui.Element,
	tokens ui.Reader[*theme.Tokens],
	readVariant func() SelectVariant,
	readInvalid func() bool,
	readFocused func() bool,
	readDisabled func() bool,
) {
	canvas, ok := paintutil.PassiveCanvas(host, passiveOutlineStyle)
	if !ok {
		return
	}
	canvas.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if readers.UntrackValue(readVariant) != SelectMinimal {
			return
		}
		dis := p.Disabled() || ui.Untrack(readDisabled)
		inv := ui.Untrack(readInvalid)
		foc := ui.Untrack(readFocused) && !dis
		if !inv && !foc {
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		edge := tok.Focus.Ring
		if inv {
			edge = tok.Focus.InvalidRing
		}
		edge = paintutil.Color(p.Theme(), edge)
		w := max(theme.BorderWidthBase, tok.Focus.Width)
		p.Border(r, edge, w, tok.Radius.Control)
	})

	type outlineKey struct {
		tok     *theme.Tokens
		variant SelectVariant
		invalid bool
		focused bool
		dis     bool
	}
	initialized := false
	readers.WatchSnapshot(func() outlineKey {
		return outlineKey{
			tok:     tokens.Get(),
			variant: readVariant(),
			invalid: readInvalid(),
			focused: readFocused(),
			dis:     readDisabled(),
		}
	}, func(_, _ outlineKey) {
		if initialized && canvas.Valid() {
			canvas.Repaint()
		}
		initialized = true
	})
}

func attachStrongHighlightBorder(
	row ui.Element,
	tokens ui.Reader[*theme.Tokens],
	readHighlighted func() bool,
	readDisabled func() bool,
	readRadius func() float32,
) {
	canvas, ok := paintutil.PassiveCanvas(row, passiveOutlineStyle)
	if !ok {
		return
	}
	canvas.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if p.Disabled() || ui.Untrack(readDisabled) || !ui.Untrack(readHighlighted) {
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		if !tok.Traits.StrongBorders {
			return
		}
		edge := paintutil.Color(p.Theme(), tok.Focus.Ring)
		p.Border(r, edge, theme.BorderWidthBase, ui.Untrack(readRadius))
	})

	type hlKey struct {
		tok    *theme.Tokens
		hl     bool
		dis    bool
		radius float32
	}
	initialized := false
	readers.WatchSnapshot(func() hlKey {
		return hlKey{
			tok:    tokens.Get(),
			hl:     readHighlighted(),
			dis:    readDisabled(),
			radius: readRadius(),
		}
	}, func(_, _ hlKey) {
		if initialized && canvas.Valid() {
			canvas.Repaint()
		}
		initialized = true
	})
}

func attachOLEDChipBorder(chip ui.Element, tokens ui.Reader[*theme.Tokens]) {
	canvas, ok := paintutil.PassiveCanvas(chip, passiveOutlineStyle)
	if !ok {
		return
	}
	canvas.DrawOver(func(p *ui.Painter, r ui.Rect) {
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		if !tok.Traits.StrokeElevation {
			return
		}
		edge := paintutil.Color(p.Theme(), tok.Selection.Border)
		p.Border(r, edge, theme.BorderWidthBase, 4)
	})
	initialized := false
	ui.Watch(tokens.Get, func(_, _ *theme.Tokens) {
		if initialized && canvas.Valid() {
			canvas.Repaint()
		}
		initialized = true
	})
}
