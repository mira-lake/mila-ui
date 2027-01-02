// Package composerface shares host state and styling for conversation controls.
package composerface

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Popup layers live outside the launch surface and do not inherit its
// IgnoreInput. Carry the same reader through the native subtree scope
// so dynamically mounted controls can retire input without dimming.
var inputPause = ui.NewThemeKey[ui.Reader[bool]]()

func WithInputPause(paused ui.Reader[bool], build func()) ui.Element {
	if readers.IsNil(paused) {
		paused = nil
	}
	base := theme.TokensOf()
	scoped := ui.NewMemo(func() *theme.Tokens {
		next := *base.Get()
		next.Native = inputPause.With(next.Native, paused)
		return &next
	})
	return theme.WithTokens(scoped, build).Style(s.Background(s.Transparent))
}

type HostGate struct {
	Paused          ui.Reader[bool]
	Host            ui.Element
	probe           ui.Element
	syncProbe       ui.Element
	Tokens          ui.Reader[*theme.Tokens]
	Dir             ui.Reader[ui.Direction]
	RTL             ui.Reader[bool]
	Reduced         ui.Reader[bool]
	Visible, Hidden ui.Reader[bool]
	Disabled        ui.Reader[bool]
	Unavailable     ui.Reader[bool]
	seen, alive     bool
}

// ObserveHostGate tracks native theme overrides, scoped reduced motion,
// visibility, and passive disabled state on host without touching host's own
// Disabled binding. A newly mounted host can receive focus before the first
// layout; once visible, collapsing it retires transient controls.
func ObserveHostGate(host ui.Element) *HostGate {
	g := ObserveElementGate(host, true)
	if paused, ok := inputPause.Lookup(theme.TokensOf().Peek().Native); ok && !readers.IsNil(paused) {
		g.Paused = paused
	}
	g.Reduced = motion.Reduced()
	return g
}

func ObserveElementGate(host ui.Element, withEnv bool) *HostGate {
	c := ui.Current()
	g := &HostGate{
		Host:    host,
		Hidden:  c.WindowHidden(),
		Visible: host.InView(ui.InViewOptions{}),
		alive:   true,
	}
	if withEnv {
		dir := mount.WatchDirection(c, host)
		g.Dir = dir
		g.RTL = ui.NewMemo(func() bool { return dir.Get() == ui.RightToLeft })
		g.Tokens = paintutil.ObserveTheme(host)
	}
	probe, ok := paintutil.PassiveLeaf(host, paintutil.WatchDisabledStyle)
	g.probe = probe
	g.syncProbe = paintutil.DisabledProbe(host)
	if ok {
		size := probe.Size()
		g.Disabled = ui.NewMemo(func() bool {
			return size.Get().Width > 0
		})
	} else {
		g.Disabled = readers.FlagOf(prop.False)
	}
	ui.OnCleanup(func() {
		g.alive = false
		g.Host = ui.Element{}
		g.probe = ui.Element{}
		g.syncProbe = ui.Element{}
	})
	size := host.Size()
	readers.WatchBool(func() bool {
		vis := g.Visible.Get()
		h := size.Get().Height
		return vis && h > 0
	}, func(ok, _ bool) {
		if ok {
			g.seen = true
		}
	})
	g.Unavailable = ui.NewMemo(func() bool {
		vis := g.Visible.Get()
		h := size.Get().Height
		if vis && h > 0 {
			g.seen = true
		}
		dis := g.Disabled.Get()
		// checkSizes can fire before checkInView in the same afterFrame pass;
		// confirm host is actually clipped out before marking an unseen mount
		// unavailable, so visible mounts do not rebuild toolbar/dock after layout.
		return g.Hidden.Get() || dis || (!vis && (g.seen || (h > 0 && host.Shown().Empty())))
	})
	return g
}

func (g *HostGate) DisabledSync() bool {
	if !g.alive || !g.Host.Valid() {
		return true
	}
	if !g.syncProbe.Valid() {
		return g.Disabled.Peek()
	}
	return paintutil.DisabledSync(g.Host, g.syncProbe)
}

func (g *HostGate) Blocked() bool {
	if !g.alive || !g.Host.Valid() || g.Hidden.Peek() || (!readers.IsNil(g.Paused) && g.Paused.Peek()) || g.DisabledSync() {
		return true
	}
	return !g.Visible.Peek() && (g.seen || g.Host.LayoutBounds().H > 0)
}

func (g *HostGate) InputBlocked() bool {
	ui.Flush()
	return g.Blocked()
}

func NormFloat32(v float32) uint32 {
	if math.IsNaN(float64(v)) {
		return math.Float32bits(float32(math.NaN()))
	}
	if v == 0 {
		return 0
	}
	return math.Float32bits(v)
}

func TagMark(tok *theme.Tokens, tone theme.Tone) s.Color {
	if tone == tok.Status.Neutral || tone.Mark.A == 0 {
		return s.Color{}
	}
	return tone.Mark
}

func MicroStyle(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Of(paintutil.MicroSize(tokens), paintutil.MutedText(tokens))
}

func TokensStyle(tokens ui.Reader[*theme.Tokens], fn func(*theme.Tokens) s.Attr) s.Attr {
	return s.Dynamic(func() s.Attr {
		return fn(tokens.Get())
	})
}

func BindOLEDFocus(tokens ui.Reader[*theme.Tokens], e ui.Element) {
	readers.WatchSnapshot(tokens.Get, func(tok, _ *theme.Tokens) {
		e.FocusRing(themerecipe.ComposerFocus(tok).NativeRing)
	})
}

func PopupFlag(field *bool) *ui.Signal[bool] {
	open := ui.NewSignal(*field)
	if paused, ok := inputPause.Lookup(theme.TokensOf().Peek().Native); ok && !readers.IsNil(paused) {
		ui.Watch(paused.Get, func(off, _ bool) {
			if off {
				open.Set(false)
			}
		})
	}
	ui.Watch(open.Get, func(v, _ bool) { *field = v })
	return open
}

// A keyed rebuild replaces the trigger while the host still owns the open
// popup. Only a live trigger losing availability should dismiss that popup.
func WatchPickerAnchor(trigger ui.Element, open *ui.Signal[bool], dismiss func()) func() bool {
	local := ui.NewSignal(open.Peek()).OwnedWrite()
	ui.Watch(open.Get, func(on, _ bool) { local.Set(on) })
	return overlay.WatchAnchor(trigger, local, func() {
		if trigger.Valid() {
			dismiss()
		}
	})
}
