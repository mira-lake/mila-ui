package stepper

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func optString(static string, fn func() string) (read func() string, dyn bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() string { return static }, false
}

func optBool(static bool, fn func() bool) (read func() bool, dyn bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() bool { return static }, false
}

func optStyle(static Style, fn func() Style) (read func() Style, dyn bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() Style { return static }, false
}

func optSelectFn(static func(string), fn func() func(string)) (read func() func(string), dyn bool) {
	if fn != nil {
		m := ui.NewMemoFunc(fn, nil)
		return m.Get, true
	}
	return func() func(string) { return static }, false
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

func listSource[V ui.ListValue[StepItem]](v V) (read func() []StepItem, dyn bool) {
	switch x := any(v).(type) {
	case []StepItem:
		snap := slices.Clone(x)
		return func() []StepItem { return snap }, false
	case func() []StepItem:
		if x == nil {
			return func() []StepItem { return nil }, false
		}
		return func() []StepItem { return slices.Clone(x()) }, true
	case *ui.Signal[[]StepItem]:
		if x == nil {
			return func() []StepItem { return nil }, false
		}
		return func() []StepItem { return slices.Clone(x.Get()) }, true
	case *ui.Memo[[]StepItem]:
		if x == nil {
			return func() []StepItem { return nil }, false
		}
		return func() []StepItem { return slices.Clone(x.Get()) }, true
	case *ui.Async[[]StepItem]:
		if x == nil {
			return func() []StepItem { return nil }, false
		}
		return func() []StepItem { return slices.Clone(x.Get()) }, true
	default:
		return func() []StepItem { return nil }, false
	}
}

// stepKey uniquely identifies one rendered row by its original ID and
// occurrence ordinal without concatenating sentinel strings that could collide
// with caller-provided IDs.
type stepKey struct {
	id  string
	occ int
}

type stepEntry struct {
	item  StepItem
	index int
	total int
}

type stepSnapshot struct {
	items []StepItem
	keys  []stepKey
	byKey map[stepKey]stepEntry
}

func buildStepSnapshot(raw []StepItem) stepSnapshot {
	items := slices.Clone(raw)
	n := len(items)
	if n == 0 {
		return stepSnapshot{}
	}
	keys := make([]stepKey, n)
	byKey := make(map[stepKey]stepEntry, n)
	counts := make(map[string]int, n)
	for i, it := range items {
		occ := counts[it.ID]
		counts[it.ID] = occ + 1
		key := stepKey{id: it.ID, occ: occ}
		keys[i] = key
		byKey[key] = stepEntry{item: it, index: i, total: n}
	}
	return stepSnapshot{items: items, keys: keys, byKey: byKey}
}

func stepSnapshotsEqual(a, b stepSnapshot) bool {
	return slices.Equal(a.items, b.items)
}

type hostProbe struct {
	c             *ui.Context
	tokensBase    ui.Reader[*theme.Tokens]
	overrideSig   *ui.Signal[*ui.Theme]
	disSig        *ui.Signal[bool]
	syncDisProbe  ui.Element
	disabled      bool
	disabledEdges uint64
	alive         bool
	postGen       uint64
	pending       bool
	latestDis     bool
	latestHasOv   bool
	latestOv      ui.Theme
}

func attachHostProbe(el ui.Element, _ func() bool) *hostProbe {
	c := ui.Current()
	base := theme.TokensOf()
	initOv := paintutil.InitialThemeOverride(base.Peek())
	p := &hostProbe{
		c:           c,
		tokensBase:  base,
		overrideSig: ui.NewSignal[*ui.Theme](initOv).OwnedWrite(),
		disSig:      ui.NewSignal(false).OwnedWrite(),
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
				d := pt.Disabled()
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
					if curBase := p.tokensBase.Peek(); !paintutil.MatchesNativeTheme(nt, curBase) {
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
	if d != p.disabled {
		p.disabledEdges++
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

// SyncDisabled checks the current disabled state of the host and its ancestors.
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

// DisabledEdges returns the generation used to invalidate presses across disabled changes.
func (p *hostProbe) DisabledEdges() uint64 {
	if p == nil {
		return 0
	}
	return p.disabledEdges
}

// AncestorDisabled returns the signal for inherited disabled state.
func (p *hostProbe) AncestorDisabled() *ui.Signal[bool] {
	return p.disSig
}

// Tokens returns the token reader for this subtree.
func (p *hostProbe) Tokens() ui.Reader[*theme.Tokens] {
	return ui.NewMemo(func() *theme.Tokens {
		base := p.tokensBase.Get()
		if ov := p.overrideSig.Get(); ov != nil {
			return theme.TokensPtrFor(ov)
		}
		return base
	})
}

// pressReleaseGuard defends step buttons against zero-frame ancestor disable
// between press and release, transient disable/re-enable cycles, secondary or
// middle-button capture transfer onto an unpressed sibling, and focus loss
// without attaching Element.OnPointer (preserving native touch panning inside
// horizontal scroll containers).
type pressReleaseGuard struct {
	c            *ui.Context
	btn          ui.Element
	probe        *hostProbe
	alive        bool
	primaryDown  bool
	pressed      bool
	pressSeq     uint64
	activeTicket uint64
	fromPointer  bool
	observedUp   bool
	hadFocus     bool
	blocked      bool
	pressedEdges uint64
	pressedOwner any
	readOwner    func() any
	isDisabled   func() bool
}

func (g *pressReleaseGuard) blockNextClick() {
	g.blocked = true
	g.c.Post(func() {
		if g.alive {
			g.blocked = false
		}
	})
}

func attachPressReleaseGuardNoPointer(btn ui.Element, probe *hostProbe, isDisabled func() bool, readOwner func() any) *pressReleaseGuard {
	c := ui.Current()
	g := &pressReleaseGuard{
		c:          c,
		btn:        btn,
		probe:      probe,
		alive:      true,
		isDisabled: isDisabled,
		readOwner:  readOwner,
	}
	if !btn.Valid() {
		return g
	}
	ui.OnCleanup(func() { g.alive = false })

	btn.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 {
				g.primaryDown = true
				g.fromPointer = true
				g.observedUp = false
				g.blocked = false
				if g.readOwner != nil {
					g.pressedOwner = g.readOwner()
				}
			} else {
				g.primaryDown = false
				g.pressed = false
				g.activeTicket = 0
				g.fromPointer = false
				g.observedUp = false
				g.hadFocus = false
				g.pressedOwner = nil
			}
		case ui.InputPointerUp:
			if ev.Button != 0 {
				return
			}
			if !ev.Canceled {
				if !g.primaryDown {
					g.blockNextClick()
				} else {
					g.observedUp = true
				}
			}
		}
	})

	btn.OnPress(func(down bool) {
		if down {
			g.pressSeq++
			g.activeTicket = g.pressSeq
			g.pressed = true
			g.hadFocus = ui.Untrack(btn.Focused)
			g.blocked = false
			if g.probe != nil {
				g.pressedEdges = g.probe.DisabledEdges()
			}
			if g.readOwner != nil {
				g.pressedOwner = g.readOwner()
			}
			return
		}
		edgesOK := g.probe == nil || g.pressedEdges == g.probe.DisabledEdges()
		focusOK := !g.hadFocus || ui.Untrack(btn.Focused)
		disNow := (g.probe != nil && g.probe.SyncDisabled()) || (g.isDisabled != nil && g.isDisabled())
		ownerOK := g.readOwner == nil || g.pressedOwner == g.readOwner()
		obsOK := !g.fromPointer || (g.primaryDown && g.observedUp)
		if !g.pressed || g.activeTicket == 0 || !obsOK || !edgesOK || !focusOK || !ownerOK || disNow {
			g.blockNextClick()
		}
		g.primaryDown = false
		g.pressed = false
		g.activeTicket = 0
		g.fromPointer = false
		g.observedUp = false
		g.hadFocus = false
		g.pressedOwner = nil
	})

	btn.OnKey(func(ui.KeyEvent) bool {
		g.blocked = false
		g.fromPointer = false
		g.pressedOwner = nil
		return false
	})

	return g
}

// AllowClick checks whether the current activation can still reach the action.
func (g *pressReleaseGuard) AllowClick() bool {
	if g == nil || !g.alive {
		return false
	}
	ui.Flush()
	if g.blocked {
		g.blocked = false
		return false
	}
	if g.probe != nil && g.probe.SyncDisabled() {
		return false
	}
	if g.isDisabled != nil && g.isDisabled() {
		return false
	}
	return true
}
