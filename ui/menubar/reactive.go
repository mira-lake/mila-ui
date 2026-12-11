package menubar

import (
	"reflect"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	menupkg "github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func isNilReader[T any](r ui.Reader[T]) bool {
	if r == nil {
		return true
	}
	switch x := any(r).(type) {
	case *ui.Signal[T]:
		return x == nil
	case *ui.Memo[T]:
		return x == nil
	case *ui.Async[T]:
		return x == nil
	}
	v := reflect.ValueOf(r)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Slice, reflect.Map, reflect.Func, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
}

func isWritableBoolReader(r ui.Reader[bool]) bool {
	sig, ok := r.(*ui.Signal[bool])
	return ok && sig != nil
}

func optString(static string, fn func() string) (read func() string, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() string { return static }, false
}

func optBool(static bool, fn func() bool) (read func() bool, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() bool { return static }, false
}

func optFloat32(static float32, fn func() float32) (read func() float32, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() float32 { return static }, false
}

func optActionFn(static func(string), fn func() func(string)) func() func(string) {
	if fn != nil {
		m := ui.NewMemoFunc(fn, nil)
		return m.Get
	}
	return func() func(string) { return static }
}

func listSource[T any, V ui.ListValue[T]](v V) (read func() []T, dynamic bool) {
	switch x := any(v).(type) {
	case []T:
		snap := slices.Clone(x)
		return func() []T { return snap }, false
	case func() []T:
		if x == nil {
			return func() []T { return nil }, false
		}
		m := ui.NewMemoFunc(func() []T { return slices.Clone(x()) }, nil)
		return m.Get, true
	case *ui.Signal[[]T]:
		if x == nil {
			return func() []T { return nil }, false
		}
		m := ui.NewMemoFunc(func() []T { return slices.Clone(x.Get()) }, nil)
		return m.Get, true
	case *ui.Memo[[]T]:
		if x == nil {
			return func() []T { return nil }, false
		}
		m := ui.NewMemoFunc(func() []T { return slices.Clone(x.Get()) }, nil)
		return m.Get, true
	case *ui.Async[[]T]:
		if x == nil {
			return func() []T { return nil }, false
		}
		m := ui.NewMemoFunc(func() []T { return slices.Clone(x.Get()) }, nil)
		return m.Get, true
	default:
		return func() []T { return nil }, false
	}
}

// menuSubmenuPlaceholder marks an expandable submenu row so nested children
// are projected lazily via overlay.SubmenuSource only when that level opens.
var menuSubmenuPlaceholder = []menupkg.MenuGroup{{ID: "sub"}}

type groupAncestor struct {
	ptr  *menupkg.MenuGroup
	prev *groupAncestor
}

func pushGroupAncestor(prev *groupAncestor, groups []menupkg.MenuGroup) *groupAncestor {
	if len(groups) == 0 {
		return prev
	}
	return &groupAncestor{ptr: &groups[0], prev: prev}
}

func hasGroupAncestor(anc *groupAncestor, groups []menupkg.MenuGroup) bool {
	if len(groups) == 0 {
		return false
	}
	target := &groups[0]
	for a := anc; a != nil; a = a.prev {
		if a.ptr == target {
			return true
		}
	}
	return false
}

// projectMenuLevel clones only the currently visible menu level and returns a
// lazy SubmenuSource carrying the active ancestor chain. Deep acyclic chains
// and shared DAG subtrees stay O(visible rows) with zero recursion, while
// cyclic back-edges are rendered disabled and non-expandable rather than being
// flattened into dispatchable command leaves.
func projectMenuLevel(
	groups []menupkg.MenuGroup,
	hasAction bool,
	prevAnc *groupAncestor,
) ([]menupkg.MenuGroup, overlay.SubmenuSource[menupkg.MenuGroup]) {
	if len(groups) == 0 {
		return nil, nil
	}
	curAnc := pushGroupAncestor(prevAnc, groups)
	out := make([]menupkg.MenuGroup, len(groups))
	hasExpandable := false
	for i, g := range groups {
		cg := g
		if len(g.Items) > 0 {
			cg.Items = make([]menupkg.Entry, len(g.Items))
			for j, it := range g.Items {
				ci := it
				if len(it.Children) > 0 {
					if hasGroupAncestor(curAnc, it.Children) {
						// Reject cyclic back-edge: keep disabled and non-dispatchable.
						ci.Children = nil
						ci.Disabled = true
					} else {
						ci.Children = menuSubmenuPlaceholder
						hasExpandable = true
					}
				} else if !hasAction && !isWritableBoolReader(it.Checked) {
					ci.Disabled = true
				}
				cg.Items[j] = ci
			}
		}
		out[i] = cg
	}
	if !hasExpandable {
		return out, nil
	}
	return out, func(gIdx, rIdx int) ([]menupkg.MenuGroup, overlay.SubmenuSource[menupkg.MenuGroup]) {
		if gIdx < 0 || gIdx >= len(groups) || rIdx < 0 || rIdx >= len(groups[gIdx].Items) {
			return nil, nil
		}
		child := groups[gIdx].Items[rIdx].Children
		if len(child) == 0 || hasGroupAncestor(curAnc, child) {
			return nil, nil
		}
		return projectMenuLevel(child, hasAction, curAnc)
	}
}

func nativeThemeMatchesTokens(pt *ui.Theme, tok *theme.Tokens) bool {
	if pt == nil || tok == nil || tok.Native == nil {
		return false
	}
	a, b := *pt, *tok.Native
	a.DisableAutoDimming = b.DisableAutoDimming
	if !a.BorderStrong.IsSet() {
		a.BorderStrong = b.BorderStrong
	}
	return a == b
}

type hostProbe struct {
	c            *ui.Context
	tokensBase   ui.Reader[*theme.Tokens]
	overrideSig  *ui.Signal[*ui.Theme]
	disSig       *ui.Signal[bool]
	ownDisabled  func() bool
	syncDisProbe ui.Element
	disabled     bool
	alive        bool
	postGen      uint64
	pending      bool
	latestDis    bool
	latestHasOv  bool
	latestOv     ui.Theme
}

func attachHostProbe(el ui.Element, ownDisabled func() bool) *hostProbe {
	c := ui.Current()
	base := theme.TokensOf()
	var initOv *ui.Theme
	if nt := ui.Untrack(c.Theme); nt != nil {
		if curBase := base.Peek(); !nativeThemeMatchesTokens(nt, curBase) {
			cp := *nt
			initOv = &cp
		}
	}
	p := &hostProbe{
		c:           c,
		tokensBase:  base,
		overrideSig: ui.NewSignal[*ui.Theme](initOv).OwnedWrite(),
		disSig:      ui.NewSignal(false).OwnedWrite(),
		ownDisabled: ownDisabled,
		alive:       true,
	}
	if initOv != nil {
		p.latestHasOv = true
		p.latestOv = *initOv
	}
	var paintProbe ui.Element
	ui.OnCleanup(func() {
		p.alive = false
		p.postGen++
		p.syncDisProbe.Remove()
		paintProbe.Remove()
	})
	if !el.Valid() {
		return p
	}
	el.Children(func() {
		p.syncDisProbe = ui.Box().
			Style(
				s.Position(s.Absolute),
				s.Width(1),
				s.Height(1),
				s.Disabled(s.Skew(45, 45)),
			).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)

		paintProbe = ui.Box().
			Style(s.Position(s.Absolute), s.Insets(0), s.MinWidth(1), s.MinHeight(1)).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false).
			Draw(func(pt *ui.Painter, _ ui.Rect) {
				if !p.alive {
					return
				}
				d := pt.Disabled() && (p.ownDisabled == nil || !ui.Untrack(p.ownDisabled))
				var nt *ui.Theme
				if paintProbe.Valid() {
					paintProbe.Children(func() {
						nt = ui.Untrack(c.Theme)
					})
				}
				if nt == nil {
					nt = pt.Theme()
				}
				hasOv := false
				var ovVal ui.Theme
				if nt != nil {
					if curBase := p.tokensBase.Peek(); !nativeThemeMatchesTokens(nt, curBase) {
						hasOv = true
						ovVal = *nt
					}
				}
				p.recordSample(d, hasOv, ovVal)
			})
	})
	return p
}

func (p *hostProbe) recordSample(d bool, hasOv bool, ovVal ui.Theme) {
	if !p.alive {
		return
	}
	p.disabled = d
	p.latestDis = d
	p.latestHasOv = hasOv
	p.latestOv = ovVal

	curOv := p.overrideSig.Peek()
	ovDiff := (hasOv != (curOv != nil)) || (hasOv && *curOv != ovVal)
	disDiff := d != p.disSig.Peek()
	if (!disDiff && !ovDiff) || p.pending {
		return
	}
	p.pending = true
	gen := p.postGen
	p.c.Post(func() {
		p.pending = false
		if !p.alive || gen != p.postGen {
			return
		}
		if p.disSig.Peek() != p.latestDis {
			p.disSig.Set(p.latestDis)
		}
		committedOv := p.overrideSig.Peek()
		if p.latestHasOv {
			if committedOv == nil || *committedOv != p.latestOv {
				cp := p.latestOv
				p.overrideSig.Set(&cp)
			}
		} else if committedOv != nil {
			p.overrideSig.Set(nil)
		}
	})
}

func (p *hostProbe) SyncDisabled() bool {
	if p == nil {
		return false
	}
	if p.syncDisProbe.Valid() {
		_, _, ok := p.syncDisProbe.WindowToLocal(0, 0)
		return !ok
	}
	return p.disabled
}

func (p *hostProbe) Disabled() ui.Reader[bool] {
	return p.disSig
}

func (p *hostProbe) Tokens() ui.Reader[*theme.Tokens] {
	return ui.NewMemo(func() *theme.Tokens {
		base := p.tokensBase.Get()
		if ov := p.overrideSig.Get(); ov != nil {
			return theme.TokensPtrFor(ov)
		}
		return base
	})
}

func readElementDir(c *ui.Context, el ui.Element) ui.Direction {
	dir := c.Direction()
	if el.Valid() {
		el.Children(func() {
			dir = ui.Untrack(c.Direction)
		})
	}
	return dir
}
