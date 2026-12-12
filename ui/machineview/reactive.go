package machineview

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/status"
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

func optBarStyle(static status.BarStyle, fn func() status.BarStyle) (read func() status.BarStyle, dynamic bool, initial status.BarStyle) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() status.BarStyle { return static }, false, static
}

func optStatuses(static []status.BarStatus, fn func() []status.BarStatus) (read func() []status.BarStatus, dynamic bool, initial []status.BarStatus) {
	if fn != nil {
		m := ui.NewMemoFunc(func() []status.BarStatus { return slices.Clone(fn()) }, nil)
		return m.Get, true, m.Peek()
	}
	cp := slices.Clone(static)
	return func() []status.BarStatus { return cp }, false, cp
}

func cloneMachines(src []Machine) []Machine {
	if len(src) == 0 {
		return nil
	}
	out := make([]Machine, len(src))
	for i, m := range src {
		m.SummarySegments = slices.Clone(m.SummarySegments)
		if len(m.Services) > 0 {
			svcs := make([]Service, len(m.Services))
			for j, svc := range m.Services {
				svc.Segments = slices.Clone(svc.Segments)
				svcs[j] = svc
			}
			m.Services = svcs
		}
		out[i] = m
	}
	return out
}

func optMachines(static []Machine, fn func() []Machine) (read func() []Machine, dynamic bool, initial []Machine) {
	if fn != nil {
		m := ui.NewMemoFunc(func() []Machine { return cloneMachines(fn()) }, nil)
		return m.Get, true, m.Peek()
	}
	cp := cloneMachines(static)
	return func() []Machine { return cp }, false, cp
}

func optState(static *State, fn func() *State) (read func() *State, dynamic bool, initial *State) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() *State { return static }, false, static
}

func combineReduce(local bool, fn func() bool) ui.Reader[bool] {
	if fn != nil {
		m := ui.NewMemo(fn)
		return motion.Reduced(m)
	}
	return motion.Reduced(local)
}

func nativeThemeMatchesTokens(native *ui.Theme, tok *theme.Tokens) bool {
	if native == nil || tok == nil || tok.Native == nil {
		return false
	}
	a, b := *native, *tok.Native
	a.DisableAutoDimming = b.DisableAutoDimming
	if !a.BorderStrong.IsSet() {
		a.BorderStrong = b.BorderStrong
	}
	return a == b
}

type scopedTokensReader struct {
	base     ui.Reader[*theme.Tokens]
	override *ui.Signal[*ui.Theme]
}

// Get reads the nearest theme tokens and tracks dependencies.
func (r scopedTokensReader) Get() *theme.Tokens {
	if r.override != nil {
		if nt := r.override.Get(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
	}
	return r.base.Get()
}

// Peek reads the nearest theme tokens without subscribing.
func (r scopedTokensReader) Peek() *theme.Tokens {
	if r.override != nil {
		if nt := r.override.Peek(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
	}
	return r.base.Peek()
}

// hostProbe tracks painted ancestor/caller disabled state and dynamic native
// ui.Themed(signal) overrides on a host container without touching host Draw or
// DrawOver slots, and exposes zero-focus synchronous disabled probing.
type hostProbe struct {
	c             *ui.Context
	probeBox      ui.Element
	syncDisProbe  ui.Element
	mounted       bool
	disabled      bool
	postQueued    bool
	latestDis     bool
	latestHasOv   bool
	latestOv      ui.Theme
	disSig        *ui.Signal[bool]
	baseTokens    ui.Reader[*theme.Tokens]
	overrideTheme *ui.Signal[*ui.Theme]
	alive         bool
}

func attachHostProbe(host ui.Element) *hostProbe {
	c := ui.Current()
	p := &hostProbe{
		c:             c,
		baseTokens:    theme.TokensOf(),
		overrideTheme: ui.NewSignal[*ui.Theme](nil).OwnedWrite(),
		disSig:        ui.NewSignal(false).OwnedWrite(),
		alive:         true,
	}
	if !host.Valid() {
		return p
	}
	ui.OnCleanup(func() {
		p.alive = false
		p.probeBox.Remove()
		p.syncDisProbe.Remove()
	})
	host.Children(func() {
		p.probeBox = ui.Box().
			Style(probeOverlayStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
		p.syncDisProbe = ui.Box().
			Style(syncDisabledProbeStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})
	if !p.probeBox.Valid() {
		return p
	}
	p.mounted = true
	p.probeBox.Draw(func(painter *ui.Painter, _ ui.Rect) {
		if !p.alive {
			return
		}
		var nt *ui.Theme
		if p.probeBox.Valid() {
			p.probeBox.Children(func() {
				nt = ui.Untrack(c.Theme)
			})
		}
		baseTok := p.baseTokens.Peek()
		hasOv := false
		var ovVal ui.Theme
		if nt != nil && !nativeThemeMatchesTokens(nt, baseTok) {
			hasOv = true
			ovVal = *nt
		}
		p.recordSample(painter.Disabled(), hasOv, ovVal, c.Post)
	})
	return p
}

// recordSample coalesces in-flight samples (including A -> B -> A reversals)
// into a single post and cancels cleanly on unmount.
func (p *hostProbe) recordSample(d bool, hasOv bool, ovVal ui.Theme, enqueue func(func())) {
	if !p.alive {
		return
	}
	p.disabled = d
	p.latestDis = d
	p.latestHasOv = hasOv
	p.latestOv = ovVal

	curOv := p.overrideTheme.Peek()
	ovDiff := (hasOv != (curOv != nil)) || (hasOv && *curOv != ovVal)
	disDiff := p.disSig != nil && p.disSig.Peek() != d

	if (!ovDiff && !disDiff) || p.postQueued {
		return
	}
	p.postQueued = true
	enqueue(func() {
		p.postQueued = false
		if !p.alive {
			return
		}
		committedOv := p.overrideTheme.Peek()
		if p.latestHasOv {
			if committedOv == nil || *committedOv != p.latestOv {
				cp := p.latestOv
				p.overrideTheme.Set(&cp)
			}
		} else if committedOv != nil {
			p.overrideTheme.Set(nil)
		}
		if p.disSig != nil && p.disSig.Peek() != p.latestDis {
			p.disSig.Set(p.latestDis)
		}
	})
}

// SyncDisabled synchronously reports whether the host element or any ancestor is
// disabled with zero frames and zero focus changes.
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

// Tokens returns the token reader for this subtree.
func (p *hostProbe) Tokens() ui.Reader[*theme.Tokens] {
	if p == nil || p.baseTokens == nil {
		return theme.TokensOf()
	}
	return scopedTokensReader{base: p.baseTokens, override: p.overrideTheme}
}

// Get reads the host disabled state and tracks dependencies.
func (p *hostProbe) Get() bool {
	if p == nil {
		return false
	}
	if p.disSig != nil {
		return p.disSig.Get()
	}
	return p.disabled
}

func readElementDirection(c *ui.Context, el ui.Element) ui.Direction {
	dir := c.Direction()
	if el.Valid() {
		el.Children(func() {
			dir = ui.Untrack(c.Direction)
		})
	}
	return dir
}

func watchElementRTL(c *ui.Context, el ui.Element) ui.Reader[bool] {
	initRTL := ui.Untrack(func() ui.Direction { return readElementDirection(c, el) }) == ui.RightToLeft
	rtlSig := ui.NewSignal(initRTL).OwnedWrite()
	ui.Watch(func() ui.Direction {
		return readElementDirection(c, el)
	}, func(next, _ ui.Direction) {
		rtl := next == ui.RightToLeft
		if rtlSig.Peek() != rtl {
			rtlSig.Set(rtl)
		}
	})
	return rtlSig
}

func snapAnimated(x *ui.Animated, v float32) {
	if x == nil {
		return
	}
	if x.Peek() != v || !ui.Untrack(x.Settled) || x.Velocity() != 0 {
		x.Jump(v)
		x.Stop()
	}
}
