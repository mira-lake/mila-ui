package toolbar

import (
	"reflect"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/motion"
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

func readBoolReader(r ui.Reader[bool]) bool {
	if isNilReader(r) {
		return false
	}
	return r.Get()
}

func peekBoolReader(r ui.Reader[bool]) bool {
	if isNilReader(r) {
		return false
	}
	return r.Peek()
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

func optSVG(static *ui.SVG, fn func() *ui.SVG) (read func() *ui.SVG, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() *ui.SVG { return static }, false
}

func optBadge(static *badge.Options, fn func() *badge.Options) (read func() *badge.Options, dynamic bool) {
	if fn != nil {
		m := ui.NewMemoFunc(func() *badge.Options {
			b := fn()
			if b == nil {
				return nil
			}
			cp := *b
			return &cp
		}, nil)
		return m.Get, true
	}
	var cp *badge.Options
	if static != nil {
		v := *static
		cp = &v
	}
	return func() *badge.Options { return cp }, false
}

func optOverflowSummary(static OverflowSummary, fn func() OverflowSummary) (read func() OverflowSummary, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() OverflowSummary { return static }, false
}

func optControlSize(static theme.ControlSize, fn func() theme.ControlSize) (read func() theme.ControlSize, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() theme.ControlSize { return static }, false
}

func optAlign(static Align, fn func() Align) (read func() Align, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() Align { return static }, false
}

func optActionFn(static func(string), fn func() func(string)) func() func(string) {
	if fn != nil {
		m := ui.NewMemoFunc(fn, nil)
		return m.Get
	}
	return func() func(string) { return static }
}

func combineReduce(static bool, fn func() bool) ui.Reader[bool] {
	readOpt, optDyn := optBool(static, fn)
	sys := motion.Reduced(false)
	if !optDyn {
		if static {
			return ui.NewSignal(true)
		}
		return sys
	}
	return ui.NewMemo(func() bool {
		return readOpt() || sys.Get()
	})
}

type versionedGroups struct {
	groups  []Group
	version uint64
}

// cloneGroupsTopLevel clones the top-level Group slice, each group's Items
// slice, and shallow Badge/IconBadge/Shortcut option structs so subsequent host
// buffer reuse never corrupts built toolbar items, while keeping item.Children
// referencing the live menu tree for live ancestor and leaf re-validation.
func cloneGroupsTopLevel(groups []Group) []Group {
	if len(groups) == 0 {
		return nil
	}
	out := make([]Group, len(groups))
	for i, g := range groups {
		cg := g
		if len(g.Items) > 0 {
			cg.Items = make([]Item, len(g.Items))
			for j, it := range g.Items {
				ci := it
				if it.IconBadge != nil {
					cp := *it.IconBadge
					ci.IconBadge = &cp
				}
				if it.Badge != nil {
					cp := *it.Badge
					ci.Badge = &cp
				}
				if it.Shortcut != nil {
					cp := *it.Shortcut
					ci.Shortcut = &cp
				}
				cg.Items[j] = ci
			}
		}
		out[i] = cg
	}
	return out
}

func groupsSource[V ui.ListValue[Group]](v V) (read func() versionedGroups, dynamic bool) {
	var ver uint64
	wrap := func(raw []Group) versionedGroups {
		ver++
		return versionedGroups{groups: cloneGroupsTopLevel(raw), version: ver}
	}
	switch x := any(v).(type) {
	case []Group:
		snap := wrap(x)
		return func() versionedGroups { return snap }, false
	case func() []Group:
		if x == nil {
			return func() versionedGroups { return versionedGroups{} }, false
		}
		m := ui.NewMemoFunc(func() versionedGroups { return wrap(x()) }, nil)
		return m.Get, true
	case *ui.Signal[[]Group]:
		if x == nil {
			return func() versionedGroups { return versionedGroups{} }, false
		}
		m := ui.NewMemoFunc(func() versionedGroups { return wrap(x.Get()) }, nil)
		return m.Get, true
	case *ui.Memo[[]Group]:
		if x == nil {
			return func() versionedGroups { return versionedGroups{} }, false
		}
		m := ui.NewMemoFunc(func() versionedGroups { return wrap(x.Get()) }, nil)
		return m.Get, true
	case *ui.Async[[]Group]:
		if x == nil {
			return func() versionedGroups { return versionedGroups{} }, false
		}
		m := ui.NewMemoFunc(func() versionedGroups { return wrap(x.Get()) }, nil)
		return m.Get, true
	default:
		return func() versionedGroups { return versionedGroups{} }, false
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

func watchElementDir(c *ui.Context, el ui.Element) ui.Reader[ui.Direction] {
	initDir := ui.Untrack(func() ui.Direction { return readElementDir(c, el) })
	dirSig := ui.NewSignal(initDir).OwnedWrite()
	alive := true
	ui.OnCleanup(func() { alive = false })
	ui.Watch(func() ui.Direction {
		return readElementDir(c, el)
	}, func(next, _ ui.Direction) {
		if alive && dirSig.Peek() != next {
			dirSig.Set(next)
		}
	})
	return dirSig
}

func measureText(c *ui.Context, mt *textmeasure.Table, text, font string, size float32, weight s.Weight, features string) float32 {
	if text == "" {
		return 0
	}
	key := textmeasure.Key{
		Text:     text,
		Font:     font,
		Size:     size,
		Weight:   weight,
		Features: features,
	}
	if mt != nil {
		return mt.MeasureIn(c, key)
	}
	var single textmeasure.Single
	return single.MeasureIn(c, key)
}

func resolveColor(tok *theme.Tokens, col s.Color) s.Color {
	if col.Themed() && tok != nil && tok.Native != nil {
		return tok.Native.Resolve(col)
	}
	return col
}

func resolvePainterColor(p *ui.Painter, tok *theme.Tokens, col s.Color) s.Color {
	if col.Themed() {
		if p != nil && p.Theme() != nil {
			return p.Theme().Resolve(col)
		}
		return resolveColor(tok, col)
	}
	return col
}

type sideClampState struct {
	dxSig     *ui.Signal[float32]
	alive     bool
	pending   bool
	pendingDX float32
}

func (st *sideClampState) record(dx float32, enqueue func(func())) {
	if !st.alive {
		return
	}
	st.pendingDX = dx
	if dx == st.dxSig.Peek() || st.pending {
		return
	}
	st.pending = true
	enqueue(func() {
		st.pending = false
		if st.alive && st.dxSig.Peek() != st.pendingDX {
			st.dxSig.Set(st.pendingDX)
		}
	})
}

func attachSideClamp(c *ui.Context, panel ui.Element, edgeMargin float32) ui.Reader[float32] {
	st := &sideClampState{
		dxSig: ui.NewSignal[float32](0).OwnedWrite(),
		alive: true,
	}
	if !panel.Valid() {
		return st.dxSig
	}
	ui.OnCleanup(func() { st.alive = false })

	panel.Children(func() {
		ui.Box().
			Style(s.Position(s.Absolute), s.Insets(0), s.MinWidth(1), s.MinHeight(1)).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false).
			Draw(func(_ *ui.Painter, _ ui.Rect) {
				if !st.alive || !panel.Valid() {
					return
				}
				vw := c.Size().Peek().Width
				if vw <= 0 {
					return
				}
				lb := panel.LayoutBounds()
				if lb.W <= 0 {
					return
				}
				margin := edgeMargin
				if margin <= 0 {
					margin = 12
				}
				if 2*margin+lb.W > vw {
					margin = max(float32(0), (vw-lb.W)/2)
				}
				var dx float32
				if lb.X+lb.W > vw-margin {
					dx = (vw - margin) - (lb.X + lb.W)
				}
				if lb.X+dx < margin {
					dx = margin - lb.X
				}
				st.record(dx, c.Post)
			})
	})
	return st.dxSig
}

func sideClampShift(vw, margin, gap, w float32, anchor ui.Rect, side ui.Side) float32 {
	if (side != ui.SideRight && side != ui.SideLeft) || vw <= 0 || w <= 0 || anchor.W <= 0 {
		return 0
	}
	if margin <= 0 {
		margin = 12
	}
	right := vw - margin - (anchor.X + anchor.W + gap)
	left := anchor.X - gap - margin
	if side == ui.SideRight && w > right && left > right {
		side = ui.SideLeft
	} else if side == ui.SideLeft && w > left && right > left {
		side = ui.SideRight
	}
	x := anchor.X + anchor.W + gap
	if side == ui.SideLeft {
		x = anchor.X - gap - w
	}
	effMargin := margin
	if 2*effMargin+w > vw {
		effMargin = max(float32(0), (vw-w)/2)
	}
	var dx float32
	if x+w > vw-effMargin {
		dx = (vw - effMargin) - (x + w)
	}
	if x+dx < effMargin {
		dx = effMargin - x
	}
	return dx
}

func keepFocusWhileDisabled(dis ui.Reader[bool]) {
	if isNilReader(dis) {
		return
	}
	ui.Box().
		Style(s.Position(s.Absolute), s.Insets(0)).
		PassThrough(func() bool { return !dis.Get() }).
		OnClick(func() {}).
		KeepFocus().
		AccessHidden(true).
		DimDisabled(false)
}

func equalStringSlices(a, b []string) bool {
	return slices.Equal(a, b)
}
