package breadcrumb

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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

func optInt(static int, fn func() int) (read func() int, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() int { return static }, false
}

func optRouter(static *ui.Router, fn func() *ui.Router) (read func() *ui.Router, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() *ui.Router { return static }, false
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
		// Clone only the top-level path slice so caller array reuse cannot
		// mutate cached snapshots while keeping collapsed subtrees O(visible).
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
