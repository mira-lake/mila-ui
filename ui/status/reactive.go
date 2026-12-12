package status

import (
	"reflect"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func floatSource[F ui.FloatValue](v F) (read func() float64, dynamic bool, initial float64) {
	switch x := any(v).(type) {
	case float64:
		return func() float64 { return x }, false, x
	case float32:
		val := float64(x)
		return func() float64 { return val }, false, val
	case int:
		val := float64(x)
		return func() float64 { return val }, false, val
	case func() float64:
		if x == nil {
			return func() float64 { return 0 }, false, 0
		}
		m := ui.NewMemo(x)
		return m.Get, true, m.Peek()
	case *ui.Signal[float64]:
		if x == nil {
			return func() float64 { return 0 }, false, 0
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[float64]:
		if x == nil {
			return func() float64 { return 0 }, false, 0
		}
		return x.Get, true, x.Peek()
	case *ui.Async[float64]:
		if x == nil {
			return func() float64 { return 0 }, false, 0
		}
		return x.Get, true, x.Peek()
	default:
		rv := reflect.ValueOf(v)
		switch rv.Kind() {
		case reflect.Float32, reflect.Float64:
			val := rv.Float()
			return func() float64 { return val }, false, val
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			val := float64(rv.Int())
			return func() float64 { return val }, false, val
		default:
			return func() float64 { return 0 }, false, 0
		}
	}
}

func tryMountPassiveCanvas(target ui.Element, canvasStyle s.Attr) (canvas, syncDis ui.Element, ok bool) {
	if !target.Valid() {
		return ui.Element{}, ui.Element{}, false
	}
	defer func() {
		if r := recover(); r != nil {
			if msg, isStr := r.(string); isStr && strings.Contains(msg, "not a Text") {
				canvas = ui.Element{}
				syncDis = ui.Element{}
				ok = false
				return
			}
			panic(r)
		}
	}()
	target.Children(func() {
		canvas = ui.Box().
			Style(canvasStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
		// Singular disabled transform probe lets callers query effective
		// own-or-ancestor disabled state synchronously with zero frames and
		// zero focus side effects via syncDis.WindowToLocal(0, 0).
		syncDis = ui.Box().
			Style(paintutil.DisabledStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})
	return canvas, syncDis, canvas.Valid()
}

// hostProbe tracks painted disabled state and dynamic native ui.Themed(signal)
// overrides on a host element through one passive child canvas without touching
// host Draw or DrawOver slots.
type hostProbe struct {
	c             *ui.Context
	probeBox      ui.Element
	syncDisProbe  ui.Element
	mounted       bool
	disabled      bool
	lastNotified  bool
	postQueued    bool
	latestDis     bool
	latestHasOv   bool
	latestOv      ui.Theme
	disSig        *ui.Signal[bool]
	baseTokens    ui.Reader[*theme.Tokens]
	overrideTheme *ui.Signal[*ui.Theme]
	onPaint       func(disabled bool)
	alive         bool
}

func attachHostProbe(host ui.Element, withDisabledSignal bool, ownDisabled func() bool, onChange func(bool)) *hostProbe {
	return attachHostProbeInternal(host, withDisabledSignal, ownDisabled, onChange, nil)
}

func attachHostProbeWith(host ui.Element, overrideTheme *ui.Signal[*ui.Theme]) *hostProbe {
	return attachHostProbeInternal(host, false, nil, nil, overrideTheme)
}

func attachHostProbeInternal(host ui.Element, withDisabledSignal bool, ownDisabled func() bool, onChange func(bool), overrideTheme *ui.Signal[*ui.Theme]) *hostProbe {
	c := ui.Current()
	if overrideTheme == nil {
		overrideTheme = ui.NewSignal[*ui.Theme](nil).OwnedWrite()
	}
	p := &hostProbe{
		c:             c,
		baseTokens:    theme.TokensOf(),
		overrideTheme: overrideTheme,
		alive:         true,
	}
	if withDisabledSignal {
		p.disSig = ui.NewSignal(false).OwnedWrite()
	}
	if !host.Valid() {
		return p
	}
	ui.OnCleanup(func() {
		p.alive = false
		p.probeBox.Remove()
		p.syncDisProbe.Remove()
	})
	probeBox, syncDis, ok := tryMountPassiveCanvas(host, paintutil.ProbeStyle)
	if !ok {
		return p
	}
	p.probeBox = probeBox
	p.syncDisProbe = syncDis
	p.mounted = true
	probeBox.Draw(func(painter *ui.Painter, _ ui.Rect) {
		if !p.alive {
			return
		}
		var nt *ui.Theme
		if probeBox.Valid() {
			probeBox.Children(func() {
				nt = ui.Untrack(c.Theme)
			})
		}
		baseTok := p.baseTokens.Peek()
		hasOv := false
		var ovVal ui.Theme
		if nt != nil && !paintutil.MatchesNativeTheme(nt, baseTok) {
			hasOv = true
			ovVal = *nt
		}

		d := painter.Disabled() && (ownDisabled == nil || !ui.Untrack(ownDisabled))
		p.recordSample(d, hasOv, ovVal, onChange, c.Post)
		if p.onPaint != nil {
			p.onPaint(d)
		}
	})
	return p
}

// recordSample stores the latest painted disabled/theme sample and ensures at
// most one queued post is in flight so A->B->B->A sequences coalesce cleanly
// without committing stale intermediate state and cancel cleanly on unmount.
func (p *hostProbe) recordSample(d bool, hasOv bool, ovVal ui.Theme, onChange func(bool), enqueue func(func())) {
	if !p.alive {
		return
	}
	p.disabled = d
	p.latestHasOv = hasOv
	p.latestOv = ovVal
	p.latestDis = d

	curOv := p.overrideTheme.Peek()
	ovDiff := (hasOv != (curOv != nil)) || (hasOv && *curOv != ovVal)
	disDiff := (p.disSig != nil && p.disSig.Peek() != d) || (onChange != nil && p.lastNotified != d)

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
		latestDis := p.latestDis
		if p.disSig != nil && p.disSig.Peek() != latestDis {
			p.disSig.Set(latestDis)
		}
		if latestDis != p.lastNotified {
			p.lastNotified = latestDis
			if onChange != nil {
				onChange(latestDis)
			}
		}
	})
}

// Mounted reports whether the host probe is still mounted.
func (p *hostProbe) Mounted() bool {
	return p != nil && p.mounted
}

// SyncDisabled synchronously reports whether the probed element or any ancestor
// is currently disabled without requiring a frame or moving focus.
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
	return paintutil.ScopedTokens{Base: p.baseTokens, Override: p.overrideTheme}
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

// Peek reads the host disabled state without subscribing.
func (p *hostProbe) Peek() bool {
	if p == nil {
		return false
	}
	return p.disabled
}

// Repaint requests a repaint of the mounted host.
func (p *hostProbe) Repaint() {
	if p != nil && p.probeBox.Valid() {
		p.probeBox.Repaint()
	}
}

func readPartsSource[V ui.ListValue[CompositionPart]](value V) (func() []CompositionPart, bool, []CompositionPart) {
	l := readers.ListOf[CompositionPart](value)
	if l.Live == nil {
		return l.Getter(), false, l.Static
	}
	m := ui.NewMemoFunc(func() []CompositionPart { return slices.Clone(l.Live()) }, nil)
	return m.Get, true, m.Peek()
}
