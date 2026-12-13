package paintutil

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// HostProbe observes the theme and inherited disabled state without replacing
// a component's Draw handler. Draw records samples. Posts publish the last
// sample to reactive consumers after paint.
type HostProbe struct {
	c          *ui.Context
	box, probe ui.Element
	alive      bool

	base         ui.Reader[*theme.Tokens]
	override     *ui.Signal[*ui.Theme]
	pendingTheme *ui.Theme
	themeQueued  bool

	ownDisabled                func() bool
	onChange                   func(bool)
	signal                     *ui.Signal[bool]
	disabled, notified, queued bool
	edges                      uint64

	// BeforePaint lets a previously offscreen host schedule recovery.
	BeforePaint func()
	// An open popup can outlive a disabled edge. Recheck on every paint
	// while disabled and once more before closing it outside Draw.
	IsOpen func() bool
	Close  func()
}

// ObserveHost tracks the effective disabled state and native theme of host.
func ObserveHost(host ui.Element) *HostProbe {
	p := NewHostProbe(true, nil, nil)
	p.Attach(host)
	return p
}

// ObserveTheme follows native overrides without mounting a disabled-state probe.
func ObserveTheme(host ui.Element) ui.Reader[*theme.Tokens] {
	p := NewHostProbe(false, nil, nil)
	p.attachPaint(host, true)
	return p.Tokens()
}

// ObserveThemeOn installs a theme-sampling Draw handler directly on an already
// owned dedicated internal canvas without mounting an extra child box. It
// snapshots native subtree overrides before window dimming, coalesces pending
// updates outside Draw, and passes current-paint tokens to paint.
func ObserveThemeOn(canvas ui.Element, paint func(*ui.Painter, ui.Rect, *theme.Tokens)) ui.Reader[*theme.Tokens] {
	base := theme.TokensOf()
	if !canvas.Valid() {
		return base
	}
	c := ui.Current()
	override := ui.NewSignal(InitialThemeOverride(base.Peek())).OwnedWrite()
	alive := true
	var (
		pendingTheme *ui.Theme
		themeQueued  bool
	)
	ui.OnCleanup(func() { alive = false })

	nativeOfCanvas := func() *ui.Theme {
		var native *ui.Theme
		if canvas.Valid() {
			canvas.Children(func() { native = subtreeTheme() })
		}
		return native
	}
	capture := func(native *ui.Theme) bool {
		if b := base.Peek(); MatchesNativeTheme(native, b) {
			native = nil
		}
		prev := pendingTheme
		if !themeQueued {
			prev = override.Peek()
		}
		if SameTheme(native, prev) {
			return false
		}
		if native != nil {
			snap := *native
			native = &snap
		}
		pendingTheme = native
		return true
	}
	publish := func() {
		if alive && canvas.Valid() {
			capture(nativeOfCanvas())
		}
		next := pendingTheme
		themeQueued, pendingTheme = false, nil
		if alive && !SameTheme(next, override.Peek()) {
			override.Set(next)
		}
	}
	canvas.Draw(func(p *ui.Painter, r ui.Rect) {
		if !alive {
			return
		}
		native := nativeOfCanvas()
		if native == nil {
			native = p.Theme()
		}
		if capture(native) && !themeQueued {
			themeQueued = true
			c.Post(publish)
		}
		if paint != nil {
			paint(p, r, PaintTokens(base.Peek(), p.Theme()))
		}
	})
	return ScopedTokens{Base: base, Override: override}
}

// NewHostProbe captures the local scope. Enable tracking for readers used in
// bindings. Event-only consumers can sample Peek without allocating a signal.
func NewHostProbe(track bool, ownDisabled func() bool, onChange func(bool)) *HostProbe {
	base := theme.TokensOf()
	p := &HostProbe{
		c: ui.Current(), alive: true,
		base: base, override: ui.NewSignal(InitialThemeOverride(base.Peek())).OwnedWrite(),
		ownDisabled: ownDisabled, onChange: onChange,
	}
	if track {
		p.signal = ui.NewSignal(false).OwnedWrite()
	}
	ui.OnCleanup(func() {
		p.alive = false
		if p.box.Valid() {
			p.box.Remove()
		}
	})
	return p
}

// Attach installs a passive overlay on host.
func (p *HostProbe) Attach(host ui.Element) { p.attach(host, true) }

// AttachLeaf leaves the host's pointer flags untouched during construction.
func (p *HostProbe) AttachLeaf(host ui.Element) { p.attach(host, false) }

func (p *HostProbe) attach(host ui.Element, passThrough bool) {
	if p.attachPaint(host, passThrough) {
		p.probe, _ = canvas(p.box, disabledStyle, passThrough)
	}
}

func (p *HostProbe) attachPaint(host ui.Element, passThrough bool) bool {
	box, ok := canvas(host, ProbeStyle, passThrough)
	if ok {
		p.box = box
		box.Draw(p.draw)
	}
	return ok
}

func (p *HostProbe) draw(painter *ui.Painter, _ ui.Rect) {
	if !p.alive {
		return
	}
	if p.BeforePaint != nil {
		p.BeforePaint()
	}
	// Resolve the subtree theme before the painter applies window dimming.
	native := p.nativeTheme()
	if native == nil {
		native = painter.Theme()
	}
	p.sampleTheme(native, p.c.Post)
	disabled := p.inherited(painter.Disabled())
	if disabled && !p.disabled {
		p.edges++
	}
	changed := disabled != p.disabled
	p.disabled = disabled
	notify := changed && (p.signal != nil || p.onChange != nil)
	if !p.queued && (notify || disabled && p.IsOpen != nil && p.IsOpen()) {
		p.queued = true
		p.c.Post(p.publish)
	}
}

func (p *HostProbe) inherited(disabled bool) bool {
	return disabled && (p.ownDisabled == nil || !ui.Untrack(p.ownDisabled))
}

func (p *HostProbe) publish() {
	p.queued = false
	if !p.alive {
		return
	}
	if p.box.Valid() && p.probe.Valid() {
		p.disabled = p.inherited(p.IsDisabledSync())
	}
	d := p.disabled
	if d && p.IsOpen != nil && p.IsOpen() && p.Close != nil {
		p.Close()
	}
	if p.signal != nil {
		p.signal.Set(d)
	}
	if d != p.notified {
		p.notified = d
		if p.onChange != nil {
			p.onChange(d)
		}
	}
}

func (p *HostProbe) nativeTheme() *ui.Theme {
	var native *ui.Theme
	p.box.Children(func() { native = subtreeTheme() })
	return native
}

func (p *HostProbe) sampleTheme(native *ui.Theme, post func(func())) {
	if p.captureTheme(native) && !p.themeQueued {
		p.themeQueued = true
		post(p.publishTheme)
	}
}

func (p *HostProbe) captureTheme(native *ui.Theme) bool {
	if base := p.base.Peek(); MatchesNativeTheme(native, base) {
		native = nil
	}
	prev := p.pendingTheme
	if !p.themeQueued {
		prev = p.override.Peek()
	}
	if SameTheme(native, prev) {
		return false
	}
	// The painter owns its theme. Keep a snapshot across the post.
	if native != nil {
		snapshot := *native
		native = &snapshot
	}
	p.pendingTheme = native
	return true
}

func (p *HostProbe) publishTheme() {
	// A scope may have switched back since the last draw.
	if p.alive && p.box.Valid() {
		p.captureTheme(p.nativeTheme())
	}
	next := p.pendingTheme
	p.themeQueued, p.pendingTheme = false, nil
	if p.alive && !SameTheme(next, p.override.Peek()) {
		p.override.Set(next)
	}
}

// Tokens follows the host's native override, falling back to the local scope.
func (p *HostProbe) Tokens() ScopedTokens {
	return ScopedTokens{Base: p.base, Override: p.override}
}

// Get subscribes when the probe was created with tracking enabled.
func (p *HostProbe) Get() bool {
	if p != nil && p.signal != nil {
		return p.signal.Get()
	}
	return p.Peek()
}

// Peek returns the last sampled inherited state.
func (p *HostProbe) Peek() bool { return p != nil && p.disabled }

// IsDisabledSync includes the component's own disabled state between paints.
func (p *HostProbe) IsDisabledSync() bool {
	if p == nil || !p.box.Valid() || !p.probe.Valid() {
		return p.Peek()
	}
	return DisabledNow(p.box, p.probe)
}

// PublishDisabled records a synchronously observed disabled state so a
// subsequent paint observes the recovery edge and notifies reactive watchers.
func (p *HostProbe) PublishDisabled(disabled bool) {
	if p == nil || !p.alive {
		return
	}
	if disabled && !p.disabled {
		p.edges++
	}
	p.disabled = disabled
	if p.signal != nil {
		p.signal.Set(disabled)
	}
}

// DisabledEdges invalidates presses even when the host is enabled again.
func (p *HostProbe) DisabledEdges() uint64 {
	if p == nil {
		return 0
	}
	return p.edges
}

// Repaint requests a fresh sample.
func (p *HostProbe) Repaint() {
	if p != nil && p.box.Valid() {
		p.box.Repaint()
	}
}
