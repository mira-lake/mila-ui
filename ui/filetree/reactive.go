package filetree

import (
	"iter"
	"strings"
	"sync/atomic"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// currentContextOrNil returns the active window context when called inside a
// window lifecycle callback, or nil when called outside any window.
func currentContextOrNil() (c *ui.Context) {
	defer func() {
		if r := recover(); r != nil {
			if msg, ok := r.(string); ok && strings.Contains(msg, "outside a window") {
				c = nil
				return
			}
			panic(r)
		}
	}()
	return ui.Current()
}

// itemSet is a plain Go set implementing filetreecore.Set[Item] without
// touching reactive sets inside owned scopes or outside windows.
type itemSet struct {
	items map[Item]struct{}
}

// Has reports whether the set contains the item.
func (set *itemSet) Has(k Item) bool {
	if set == nil || len(set.items) == 0 {
		return false
	}
	_, ok := set.items[k]
	return ok
}

// Len returns the number of items in the set.
func (set *itemSet) Len() int {
	if set == nil {
		return 0
	}
	return len(set.items)
}

// All iterates over the items in the set.
func (set *itemSet) All() iter.Seq[Item] {
	return func(yield func(Item) bool) {
		if set == nil || len(set.items) == 0 {
			return
		}
		for k := range set.items {
			if !yield(k) {
				return
			}
		}
	}
}

// Add adds an item to the set.
func (set *itemSet) Add(k Item) {
	if set.items == nil {
		set.items = make(map[Item]struct{})
	}
	set.items[k] = struct{}{}
}

// Remove removes an item from the set.
func (set *itemSet) Remove(k Item) {
	if set != nil && set.items != nil {
		delete(set.items, k)
	}
}

// Clear removes every item from the set.
func (set *itemSet) Clear() {
	if set != nil && set.items != nil {
		clear(set.items)
	}
}

// Slice returns the set members as a slice.
func (set *itemSet) Slice() []Item {
	if set == nil || len(set.items) == 0 {
		return nil
	}
	out := make([]Item, 0, len(set.items))
	for k := range set.items {
		out = append(out, k)
	}
	return out
}

// EqualSet reports whether the reactive set has the same members.
func (set *itemSet) EqualSet(other *ui.Set[Item]) bool {
	if other == nil {
		return set.Len() == 0
	}
	if set.Len() != other.PeekLen() {
		return false
	}
	for k := range set.items {
		if !other.PeekHas(k) {
			return false
		}
	}
	return true
}

// CopyFromReactive replaces the selection with the current items from the reactive set.
func (set *itemSet) CopyFromReactive(src *ui.Set[Item]) {
	set.Clear()
	if src == nil || src.PeekLen() == 0 {
		return
	}
	if set.items == nil {
		set.items = make(map[Item]struct{}, src.PeekLen())
	}
	for _, k := range src.PeekKeys() {
		set.items[k] = struct{}{}
	}
}

func syncReactiveSet(dst *ui.Set[Item], src *itemSet) {
	if dst == nil {
		return
	}
	if src.EqualSet(dst) {
		return
	}
	if src == nil || src.Len() == 0 {
		dst.Clear()
		return
	}
	keys := make([]Item, 0, src.Len())
	for k := range src.items {
		keys = append(keys, k)
	}
	dst.Replace(keys...)
}

func syncSignal[T comparable](sig *ui.Signal[T], val T) {
	if sig != nil && sig.Peek() != val {
		sig.Set(val)
	}
}

// maxFileTreeDepth is the maximum snapshot nesting depth (roots at depth 1)
// traversed, indexed, projected, and retained by FileTree. Nodes at depth 256
// remain visible and addressable; any deeper children are pruned to guarantee
// bounded stack usage across recursive kernel and SDK passes.
const maxFileTreeDepth = 256

// walkFileNodes traverses roots iteratively in preorder up to maxFileTreeDepth
// while breaking pointer cycles and skipping nil entries. Returning false from
// visit stops traversal.
func walkFileNodes(roots []*FileNode, children func(*FileNode) []*FileNode, visit func(*FileNode) bool) {
	if len(roots) == 0 || visit == nil {
		return
	}
	type frame struct {
		node  *FileNode
		depth int
	}
	seen := make(map[*FileNode]struct{}, len(roots))
	stack := make([]frame, 0, len(roots))
	for i := len(roots) - 1; i >= 0; i-- {
		if roots[i] != nil {
			stack = append(stack, frame{node: roots[i], depth: 1})
		}
	}
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		n := cur.node
		if n == nil {
			continue
		}
		if _, dup := seen[n]; dup {
			continue
		}
		seen[n] = struct{}{}
		if !visit(n) {
			return
		}
		if children == nil || cur.depth >= maxFileTreeDepth {
			continue
		}
		kids := children(n)
		nextDepth := cur.depth + 1
		for i := len(kids) - 1; i >= 0; i-- {
			if kids[i] != nil {
				stack = append(stack, frame{node: kids[i], depth: nextDepth})
			}
		}
	}
}

// buildCycleGuard iteratively scans roots up to maxFileTreeDepth to filter nil
// entries, break pointer cycles, and prune subtrees deeper than maxFileTreeDepth
// without mutating caller-owned FileNode slices. In the common acyclic shallow
// case, safeRoots aliases roots and pruned is nil.
func buildCycleGuard(roots []*FileNode) (safeRoots []*FileNode, pruned map[*FileNode][]*FileNode) {
	seen := make(map[*FileNode]struct{}, len(roots))
	hasBadRoot := false
	for _, r := range roots {
		if r == nil {
			hasBadRoot = true
			continue
		}
		if _, dup := seen[r]; dup {
			hasBadRoot = true
			continue
		}
		seen[r] = struct{}{}
	}
	if hasBadRoot {
		safeRoots = make([]*FileNode, 0, len(roots))
		clear(seen)
		for _, r := range roots {
			if r == nil {
				continue
			}
			if _, dup := seen[r]; dup {
				continue
			}
			seen[r] = struct{}{}
			safeRoots = append(safeRoots, r)
		}
	} else {
		safeRoots = roots
	}
	type frame struct {
		node  *FileNode
		depth int
	}
	stack := make([]frame, 0, len(safeRoots))
	for i := len(safeRoots) - 1; i >= 0; i-- {
		stack = append(stack, frame{node: safeRoots[i], depth: 1})
	}
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		n := cur.node
		if len(n.Children) == 0 {
			continue
		}
		if cur.depth >= maxFileTreeDepth {
			if pruned == nil {
				pruned = make(map[*FileNode][]*FileNode)
			}
			pruned[n] = nil
			continue
		}
		bad := false
		for _, ch := range n.Children {
			if ch == nil {
				bad = true
				break
			}
			if _, dup := seen[ch]; dup {
				bad = true
				break
			}
		}
		if !bad {
			for i, ch := range n.Children {
				if _, dup := seen[ch]; dup {
					bad = true
					for j := 0; j < i; j++ {
						delete(seen, n.Children[j])
					}
					break
				}
				seen[ch] = struct{}{}
			}
		}
		nextDepth := cur.depth + 1
		if !bad {
			for i := len(n.Children) - 1; i >= 0; i-- {
				stack = append(stack, frame{node: n.Children[i], depth: nextDepth})
			}
			continue
		}
		filtered := make([]*FileNode, 0, len(n.Children))
		for _, ch := range n.Children {
			if ch == nil {
				continue
			}
			if _, dup := seen[ch]; dup {
				continue
			}
			seen[ch] = struct{}{}
			filtered = append(filtered, ch)
		}
		if pruned == nil {
			pruned = make(map[*FileNode][]*FileNode)
		}
		pruned[n] = filtered
		for i := len(filtered) - 1; i >= 0; i-- {
			stack = append(stack, frame{node: filtered[i], depth: nextDepth})
		}
	}
	return safeRoots, pruned
}

// retainFileNodes iteratively merges disclosure and read state from old into
// next up to maxFileTreeDepth while breaking cycles and skipping nil nodes.
func retainFileNodes(old, next []*FileNode, source FileRef) {
	if len(old) == 0 || len(next) == 0 {
		return
	}
	type pair struct {
		old, next []*FileNode
		depth     int
	}
	visitedNext := make(map[*FileNode]struct{}, len(next))
	stack := []pair{{old: old, next: next, depth: 1}}
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if len(cur.old) == 0 || len(cur.next) == 0 {
			continue
		}
		previous := make(map[Item]*FileNode, len(cur.old))
		for _, n := range cur.old {
			if n == nil {
				continue
			}
			k := fileNodeItem(n, source)
			if _, exists := previous[k]; !exists {
				previous[k] = n
			}
		}
		for i := len(cur.next) - 1; i >= 0; i-- {
			n := cur.next[i]
			if n == nil {
				continue
			}
			if _, seen := visitedNext[n]; seen {
				continue
			}
			visitedNext[n] = struct{}{}
			p := previous[fileNodeItem(n, source)]
			if p == nil || p.Directory != n.Directory {
				continue
			}
			n.Expanded = p.Expanded
			if !n.Loaded || n.Partial {
				n.Request, n.Loading = p.Request, p.Loading
			} else {
				n.Request, n.Loading = 0, false
			}
			recurse := n.Loaded
			if !n.Loaded {
				n.Children, n.Loaded, n.Partial = p.Children, p.Loaded, p.Partial
			}
			if recurse && cur.depth < maxFileTreeDepth && len(p.Children) > 0 && len(n.Children) > 0 {
				stack = append(stack, pair{old: p.Children, next: n.Children, depth: cur.depth + 1})
			}
		}
	}
}

var (
	probeOverlayStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.MinWidth(1),
		s.MinHeight(1),
	)
	syncDisabledProbeStyle = s.Of(
		s.Position(s.Absolute),
		s.Width(1),
		s.Height(1),
		s.Disabled(s.Skew(45, 45)),
	)
)

func constEmptyString() string { return "" }
func constFalse() bool         { return false }
func constTrue() bool          { return true }

func optString(static string, fn func() string) (read func() string, dynamic bool, initial string) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	if static == "" {
		return constEmptyString, false, ""
	}
	return func() string { return static }, false, static
}

func optBool(static bool, fn func() bool) (read func() bool, dynamic bool, initial bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	if static {
		return constTrue, false, true
	}
	return constFalse, false, false
}

func optFloat32(static float32, fn func() float32) (read func() float32, dynamic bool, initial float32) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() float32 { return static }, false, static
}

func optItem(static Item, fn func() Item) (read func() Item, dynamic bool, initial Item) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() Item { return static }, false, static
}

func optUint64(static uint64, fn func() uint64) (read func() uint64, dynamic bool, initial uint64) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() uint64 { return static }, false, static
}

func optDensity(static FileTreeDensity, fn func() FileTreeDensity) (read func() FileTreeDensity, dynamic bool, initial FileTreeDensity) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() FileTreeDensity { return static }, false, static
}

func optSort(static FileTreeSort, fn func() FileTreeSort) (read func() FileTreeSort, dynamic bool, initial FileTreeSort) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() FileTreeSort { return static }, false, static
}

func optFolderClick(static FileTreeFolderClick, fn func() FileTreeFolderClick) (read func() FileTreeFolderClick, dynamic bool, initial FileTreeFolderClick) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() FileTreeFolderClick { return static }, false, static
}

func optTint(static theme.Tint, fn func() theme.Tint) (read func() theme.Tint, dynamic bool, initial theme.Tint) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() theme.Tint { return static }, false, static
}

func optState(static *State, fn func() *State) (read func() *State, dynamic bool) {
	if fn != nil {
		m := ui.NewMemoFunc(fn, func(a, b *State) bool { return a == b })
		return m.Get, true
	}
	return func() *State { return static }, false
}

type trailingEntry struct {
	fn  func(Item)
	ver uint64
}

func optTrailing(static func(Item), fn func() func(Item)) (read func() trailingEntry, dynamic bool) {
	if fn != nil {
		var seq atomic.Uint64
		m := ui.NewMemoFunc(func() trailingEntry {
			cur := fn()
			return trailingEntry{fn: cur, ver: seq.Add(1)}
		}, nil)
		return m.Get, true
	}
	entry := trailingEntry{fn: static, ver: 1}
	return func() trailingEntry { return entry }, false
}

type hoverTrailingEntry struct {
	fn  func(Item) bool
	ver uint64
}

func optHoverTrailing(static func(Item) bool, fn func() func(Item) bool) (read func() hoverTrailingEntry, dynamic bool) {
	if fn != nil {
		var seq atomic.Uint64
		m := ui.NewMemoFunc(func() hoverTrailingEntry {
			cur := fn()
			return hoverTrailingEntry{fn: cur, ver: seq.Add(1)}
		}, nil)
		return m.Get, true
	}
	entry := hoverTrailingEntry{fn: static, ver: 1}
	return func() hoverTrailingEntry { return entry }, false
}

func combineReduce(local bool, fn func() bool) ui.Reader[bool] {
	if fn != nil {
		return motion.Reduced(fn)
	}
	return motion.Reduced(local)
}

type hostProbe struct {
	c         *ui.Context
	syncEl    ui.Element
	disabled  *ui.Signal[bool]
	themeToks *ui.Signal[*theme.Tokens]

	alive          bool
	pendingPost    bool
	hasPendingDis  bool
	pendingDis     bool
	hasPendingTok  bool
	pendingTok     *theme.Tokens
	hasLastNative  bool
	lastNativeCopy ui.Theme
	lastNativeTok  *theme.Tokens
}

// Disabled returns the disabled state observed by the host.
func (p *hostProbe) Disabled() ui.Reader[bool] {
	if p == nil {
		return ui.NewSignal(false)
	}
	return p.disabled
}

// SyncDisabled checks the current disabled state of the host and its ancestors.
func (p *hostProbe) SyncDisabled() bool {
	if p == nil || !p.alive || !p.syncEl.Valid() {
		return false
	}
	_, _, ok := p.syncEl.WindowToLocal(0, 0)
	return !ok
}

// Tokens returns the effective tokens for this subtree.
func (p *hostProbe) Tokens(base *theme.Tokens) *theme.Tokens {
	if p == nil || p.themeToks == nil {
		return base
	}
	if override := p.themeToks.Get(); override != nil {
		return override
	}
	return base
}

func (p *hostProbe) recordSample(
	disabledChanged bool,
	disabledVal bool,
	tokChanged bool,
	tokVal *theme.Tokens,
	post func(func()),
) {
	if !p.alive {
		return
	}
	if disabledChanged {
		p.hasPendingDis = true
		p.pendingDis = disabledVal
	}
	if tokChanged {
		p.hasPendingTok = true
		p.pendingTok = tokVal
	}
	if !p.hasPendingDis && !p.hasPendingTok {
		return
	}
	if p.pendingPost {
		return
	}
	p.pendingPost = true
	post(func() {
		p.pendingPost = false
		if !p.alive {
			p.hasPendingDis = false
			p.hasPendingTok = false
			p.pendingTok = nil
			return
		}
		if p.hasPendingDis {
			d := p.pendingDis
			p.hasPendingDis = false
			if p.disabled != nil && p.disabled.Peek() != d {
				p.disabled.Set(d)
			}
		}
		if p.hasPendingTok {
			tok := p.pendingTok
			p.hasPendingTok = false
			p.pendingTok = nil
			if p.themeToks != nil && p.themeToks.Peek() != tok {
				p.themeToks.Set(tok)
			}
		}
	})
}

func nativeThemeDiffers(pt *ui.Theme, tok *theme.Tokens) bool {
	if pt == nil {
		return false
	}
	if tok == nil || tok.Native == nil {
		return true
	}
	return *pt != *tok.Native
}

func resolvePaintTokens(tok *theme.Tokens, native *ui.Theme) *theme.Tokens {
	if native != nil && nativeThemeDiffers(native, tok) {
		return theme.TokensPtrFor(native)
	}
	return tok
}

func attachHostProbe(host ui.Element, trackTheme bool) *hostProbe {
	c := ui.Current()
	baseTokens := theme.TokensOf()
	p := &hostProbe{
		c:        c,
		disabled: ui.NewSignal(false).OwnedWrite(),
		alive:    true,
	}
	if trackTheme {
		p.themeToks = ui.NewSignal[*theme.Tokens](nil).OwnedWrite()
	}
	if !host.Valid() {
		return p
	}
	ui.OnCleanup(func() {
		p.alive = false
		p.hasPendingDis = false
		p.hasPendingTok = false
		p.pendingTok = nil
	})
	host.Children(func() {
		p.syncEl = ui.Box().
			Style(syncDisabledProbeStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
		probe := ui.Box().
			Style(probeOverlayStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
		probe.Draw(func(painter *ui.Painter, _ ui.Rect) {
			if !p.alive {
				return
			}
			curDis := painter.Disabled()
			var disChanged bool
			if p.hasPendingDis {
				disChanged = curDis != p.pendingDis
			} else {
				disChanged = curDis != p.disabled.Peek()
			}

			var tokChanged bool
			var nextTok *theme.Tokens
			if p.themeToks != nil {
				pt := painter.Theme()
				bt := baseTokens.Peek()
				if nativeThemeDiffers(pt, bt) {
					if !p.hasLastNative || p.lastNativeCopy != *pt {
						p.lastNativeCopy = *pt
						p.hasLastNative = true
						p.lastNativeTok = theme.TokensPtrFor(pt)
					}
					nextTok = p.lastNativeTok
				} else {
					p.hasLastNative = false
					p.lastNativeTok = nil
					nextTok = nil
				}
				if p.hasPendingTok {
					tokChanged = nextTok != p.pendingTok
				} else {
					tokChanged = nextTok != p.themeToks.Peek()
				}
			}
			if disChanged || tokChanged {
				p.recordSample(disChanged, curDis, tokChanged, nextTok, c.Post)
			}
		})
	})
	return p
}

func watchElementRTL(c *ui.Context, el ui.Element) ui.Reader[bool] {
	rtlSig := ui.NewSignal(ui.Untrack(c.Direction) == ui.RightToLeft).OwnedWrite()
	if !el.Valid() {
		return rtlSig
	}
	alive := true
	ui.OnCleanup(func() { alive = false })
	var probe ui.Element
	el.Children(func() {
		probe = ui.Row().
			Style(
				s.Position(s.Absolute),
				s.Top(0), s.InsetStart(0),
				s.Width(2), s.Height(1),
			).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
		var first, second ui.Element
		probe.Children(func() {
			first = ui.Box().Style(s.Width(1), s.Height(1)).PassThrough(true).IgnoreInput(true).AccessHidden(true)
			second = ui.Box().Style(s.Width(1), s.Height(1)).PassThrough(true).IgnoreInput(true).AccessHidden(true)
		})
		pending := false
		pendingVal := false
		hasPending := false
		probe.Draw(func(_ *ui.Painter, _ ui.Rect) {
			if !alive || !first.Valid() || !second.Valid() {
				return
			}
			f := first.LayoutBounds()
			sc := second.LayoutBounds()
			if f.W <= 0 || sc.W <= 0 {
				return
			}
			isRTL := f.X > sc.X
			var changed bool
			if hasPending {
				changed = isRTL != pendingVal
			} else {
				changed = isRTL != rtlSig.Peek()
			}
			if !changed {
				return
			}
			hasPending = true
			pendingVal = isRTL
			if pending {
				return
			}
			pending = true
			c.Post(func() {
				pending = false
				if !alive {
					hasPending = false
					return
				}
				if hasPending {
					v := pendingVal
					hasPending = false
					if rtlSig.Peek() != v {
						rtlSig.Set(v)
					}
				}
			})
		})
	})
	ui.Watch(c.Direction, func(dir, _ ui.Direction) {
		if !alive {
			return
		}
		want := dir == ui.RightToLeft
		if rtlSig.Peek() != want {
			rtlSig.Set(want)
		}
		if probe.Valid() {
			probe.Repaint()
		}
	})
	return rtlSig
}
