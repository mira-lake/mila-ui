package checklist

import (
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type boolReaderFunc struct {
	get  func() bool
	peek func() bool
}

func (f boolReaderFunc) Get() bool  { return f.get() }
func (f boolReaderFunc) Peek() bool { return f.peek() }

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

func optActionFn(static func(string), fn func() func(string)) (read func() func(string), dynamic bool) {
	if fn != nil {
		m := ui.NewMemoFunc(fn, nil)
		return m.Get, true
	}
	return func() func(string) { return static }, false
}

func optChecklistItems(static []TaskChecklistItem, fn func() []TaskChecklistItem) (read func() []TaskChecklistItem, dynamic bool) {
	if fn != nil {
		m := ui.NewMemoFunc(func() []TaskChecklistItem { return slices.Clone(fn()) }, nil)
		return m.Get, true
	}
	snap := slices.Clone(static)
	return func() []TaskChecklistItem { return snap }, false
}

func optTodoItems(static []TodoItem, fn func() []TodoItem) (read func() []TodoItem, dynamic bool) {
	if fn != nil {
		m := ui.NewMemoFunc(func() []TodoItem { return slices.Clone(fn()) }, nil)
		return m.Get, true
	}
	snap := slices.Clone(static)
	return func() []TodoItem { return snap }, false
}

func combineReduce(static bool, fn func() bool) ui.Reader[bool] {
	sys := motion.Reduced(false)
	if fn != nil {
		m := ui.NewMemo(fn)
		return ui.NewMemo(func() bool { return sys.Get() || m.Get() })
	}
	if static {
		return ui.NewSignal(true)
	}
	return sys
}

func uniqueItemKeys[T any](items []T, idOf func(T) string) ([]string, map[string]T) {
	if len(items) == 0 {
		return nil, nil
	}
	keys := make([]string, len(items))
	byKey := make(map[string]T, len(items))
	counts := make(map[string]int, len(items))
	for i, it := range items {
		id := idOf(it)
		n := counts[id]
		counts[id] = n + 1
		key := id
		if key == "" || n > 0 {
			key = id + "\x00" + strconv.Itoa(n)
		}
		keys[i] = key
		byKey[key] = it
	}
	return keys, byKey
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

func resolvePaintTokens(pt *ui.Theme, tok *theme.Tokens) *theme.Tokens {
	if pt != nil && (tok == nil || !nativeThemeMatchesTokens(pt, tok)) {
		return theme.TokensPtrFor(pt)
	}
	if tok != nil {
		return tok
	}
	return theme.TokensPtrFor(pt)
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
		// Singular-transform disabled probe checks own-or-ancestor disabled
		// synchronously with zero frames and without touching focus.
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
