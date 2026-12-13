package working

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// DockedShoulderInset is the horizontal inset in DIPs used when seating a
// docked WorkingBar cleanly inside a rounded 16-DIP composer top shoulder.
const DockedShoulderInset float32 = 12

type workingFaceKind uint8

const (
	workingFaceQuiet workingFaceKind = iota
	workingFaceActive
	workingFaceWaiting
	workingFaceFailed
	workingFaceDisconnected
)

type workingFacePalette struct {
	surface s.Color
	border  s.Color
	dot     s.Color
	sheen   float32
}

func (a workingFacePalette) mix(b workingFacePalette, t float32) workingFacePalette {
	return workingFacePalette{
		surface: a.surface.Mix(b.surface, t),
		border:  a.border.Mix(b.border, t),
		dot:     a.dot.Mix(b.dot, t),
		sheen:   a.sheen + (b.sheen-a.sheen)*t,
	}
}

func workingFacePaletteFor(tok *theme.Tokens, kind workingFaceKind) workingFacePalette {
	face := workingFacePalette{
		surface: tok.Surface.Subtle, border: tok.Border.Base, dot: tok.Text.Muted,
	}
	switch kind {
	case workingFaceActive:
		face.border = tok.Status.Info.Border
		face.dot = workingActiveInk(tok)
		face.sheen = 1
	case workingFaceWaiting:
		face.border = tok.Border.Base
		face.dot = tok.Text.Secondary
	case workingFaceFailed:
		face.border = tok.Status.Danger.Border
		face.dot = tok.Status.Danger.Mark
	case workingFaceDisconnected:
		face.border = tok.Status.Warning.Border
		face.dot = tok.Status.Warning.Mark
	}
	return face
}

// BarOptions reserves 28 DIPs when Minimal, otherwise 32 when Docked
// or 36 by default. Visible=false keeps this space empty. Host actions belong outside
// this slot and remain usable after stopping. Status must describe real facts;
// disconnected/inactive consumers supply truthful stale wording and values;
// hold readings unchanged while Disconnected, which renders them muted.
// Activity selects decoration only. All motion uses a shared paint clock;
// values remain caller facts. A snapshot with no metrics renders status only.
type BarOptions struct {
	MetricsOptions
	Visible bool
	Status  string
	// Execution is an explicit observed task state. Zero uses Status,
	// AnimateActivity and OrbPhase. Explicit execution determines phase
	// and running state instead of OrbPhase. AnimateActivity still gates motion.
	// Waiting uses OrbResting.
	// Status overrides the execution label unless Disconnected is set.
	Execution ExecutionState
	// Disconnected interrupts presentation without changing the execution or
	// snapshot. Reconnection supplies a new authoritative host observation.
	Disconnected bool
	// AnimateActivity permits decoration. Supplied resting/paused phases use
	// the quiet face; this permission never advances host observations.
	AnimateActivity bool
	Activity        ActivityVariant
	ReduceMotion    bool
	// OrbPhase affects the orb and particle variants and does not infer the host status.
	OrbPhase WorkingOrbPhase
	// Docked renders the bar as a 32-DIP top shoulder tray with rounded top
	// corners and no bottom border so it seats flush above a rounded composer card.
	Docked bool
	// ShoulderInset, when paired with Docked, applies DockedShoulderInset
	// horizontal padding so the docked tray aligns cleanly inside a rounded
	// composer shoulder without an extra caller wrapper box.
	ShoulderInset bool
	// Minimal renders a frameless single-line CLI-style status strip without
	// background fill, border, inline metrics, Details button, or Trailing
	// controls, while keeping a reserved one-line slot so content above never
	// shifts or gets covered.
	Minimal bool
	// HideActivity omits the leading decorative activity mark (dot, orb, moon,
	// or ring) for pure text status presentation in Minimal or standard layouts.
	HideActivity bool
	// Trailing renders optional host utility controls inside the trailing edge
	// of the bar, sharing the same semantic surface and border transition.
	Trailing func()
	// TrailingKey remounts Trailing when its captured owner changes. Keep it
	// stable for controls with their own bindings and local state.
	TrailingKey string
}

type barState struct {
	kind                                      workingFaceKind
	status                                    string
	active, thinking, animate, reduced        bool
	docked, minimal, hideActivity, hasMetrics bool
	variant                                   ActivityVariant
	phase                                     WorkingOrbPhase
}

func presentation(o BarOptions, locale string) barState {
	phase, running := o.presentation()
	b := barState{
		status: o.Status, active: running && o.AnimateActivity,
		thinking: o.Execution == ExecutionThinking, animate: o.AnimateActivity && !o.Disconnected,
		reduced: o.ReduceMotion, docked: o.Docked, minimal: o.Minimal,
		hideActivity: o.HideActivity, hasMetrics: !o.Minimal && len(o.Snapshot.Metrics) > 0,
		variant: o.Activity, phase: phase,
	}
	if b.status == "" {
		b.status = executionLabel(locale, o.Execution)
	}
	switch {
	case o.Disconnected:
		b.kind = workingFaceDisconnected
		b.status = i18n.TextFor(locale, "executionDisconnected", nil)
	case running:
		b.kind = workingFaceActive
	case o.Execution == ExecutionFailed:
		b.kind = workingFaceFailed
	case o.Execution == ExecutionWaiting:
		b.kind = workingFaceWaiting
	}
	return b
}

func (b barState) statusInk(t *theme.Tokens) s.Color {
	switch b.kind {
	case workingFaceDisconnected:
		return t.Status.Warning.Text
	case workingFaceActive:
		return t.Text.Primary
	case workingFaceFailed:
		return t.Status.Danger.Text
	}
	return t.Text.Secondary
}

type roundSlot struct {
	ref  MetricsRef
	show bool
}

// WorkingBar keeps status prioritized on the leading edge, hides overflowing
// metric groups whole without horizontal scrolling, and anchors the fixed
// Details control at the trailing edge. Bind changing observations with a
// signal, memo or function. The reserved slot survives hiding and round changes.
func WorkingBar[V BarValue](v V) ui.Element {
	return mountWorkingBar(source[BarOptions](v))
}

func mountWorkingBar(opts ui.Reader[BarOptions]) ui.Element {
	slot := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Dynamic(func() s.Attr {
		o := opts.Get()
		h, inset := float32(36), float32(0)
		if o.Docked {
			h = 32
			if o.ShoulderInset {
				inset = DockedShoulderInset
			}
		}
		if o.Minimal {
			h = 28
		}
		return s.Of(s.Height(h), s.PaddingX(inset))
	}))
	return slot.Children(func() {
		mount.Keyed(func() roundSlot {
			o := opts.Get()
			return roundSlot{o.Snapshot.Ref, o.Visible && o.Slot == o.Snapshot.Ref}
		}, func(k roundSlot) {
			if k.show {
				renderWorkingBar(opts)
			}
		})
	})
}

func renderWorkingBar(opts ui.Reader[BarOptions]) {
	c := ui.Current()
	state := readers.Memo(func() barState { return presentation(opts.Get(), i18n.ResolveLocaleIn(c)) })
	root := ui.Row().Style(s.Size(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(7), s.Dynamic(func() s.Attr {
		b := state.Get()
		switch {
		case b.minimal && b.docked:
			return s.PaddingX(4)
		case b.minimal:
			return s.PaddingX(6)
		case b.docked:
			return s.Padding(1, 11, 0, 11)
		default:
			return s.Padding(1, 10)
		}
	}))
	var clock workingBarClock
	var face workingFaceTransition
	bindStatePaint(root, state, func() { face.ready = false; clock.moving = false }, face.paint)
	tokens := paintutil.ObserveTheme(root)
	root.Children(func() {
		ui.Show(func() bool { return !state.Get().hideActivity }, func() {
			activity(readers.Memo(func() activityState {
				b := state.Get()
				return activityState{ActivityOptions: ActivityOptions{Variant: b.variant, Active: b.active, OrbPhase: b.phase, ReduceMotion: b.reduced}, thinking: b.thinking, kind: b.kind, minimal: b.minimal}
			}), &face, &clock)
		})
		preferred := workingStatusText(root, state, &clock, tokens)
		trailingWidth := ui.NewSignal(float32(0))
		ui.Show(func() bool { return state.Get().hasMetrics }, func() {
			renderBarMetrics(root, opts, state, preferred, trailingWidth, tokens)
		})
		type trailingSlot struct {
			show bool
			key  string
		}
		mount.Keyed(func() trailingSlot {
			o := opts.Get()
			return trailingSlot{!o.Minimal && o.Trailing != nil, o.TrailingKey}
		}, func(k trailingSlot) {
			if !k.show {
				return
			}
			ui.Show(func() bool { return state.Get().hasMetrics }, func() {
				divider.Divider(divider.Options{Orientation: ui.Vertical, Hairline: true, Length: 14, Decorative: true})
			}, func() { ui.Spacer().Style(s.MinWidth(4)) })
			row := ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(4)).Children(opts.Peek().Trailing)
			size := row.Size()
			ui.Watch(func() float32 { return size.Get().Width }, func(w, _ float32) { trailingWidth.Set(w) })
		})
	})
}

type barFit struct {
	compact             bool
	detailWidth, budget float32
}

func renderBarMetrics(root ui.Element, opts ui.Reader[BarOptions], state ui.Reader[barState], preferred, trailingWidth ui.Reader[float32], tokens ui.Reader[*theme.Tokens]) {
	c := ui.Current()
	size := root.Size()
	data := readers.Func[MetricsOptions](func() MetricsOptions { return opts.Get().MetricsOptions })
	open := ui.NewSignal(false)
	label := ui.NewMemo(func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "metricsDetails", nil) })
	fullWidth := ui.NewMemo(func() float32 {
		font := tokens.Get().Typography
		return metricsDetailButtonWidth(c, label.Get(), font)
	})
	fit := readers.Memo(func() barFit {
		b := state.Get()
		// Compression depends only on fixed slots, so wording changes
		// cannot move the Details button.
		room := size.Get().Width - 20 - 7
		if b.docked {
			room -= 2
		}
		if !b.hideActivity {
			room -= 35
		}
		if opts.Get().Trailing != nil {
			room -= trailingWidth.Get() + 15
		}
		w := fullWidth.Get()
		if room-w < workingMinFullDetailStatusWidth {
			return barFit{compact: true, detailWidth: compactDetailButtonSize}
		}
		return barFit{detailWidth: w, budget: room - w - preferred.Get() - metricsReadingGap}
	})
	theme.WithTokens(tokens, func() {
		renderWorkingReadings(data, state, fit)
		b := metricsDetailButton(open, label, fit, func() bool { return state.Get().reduced })
		metricDetails(b, open, data, "working")
	}).Style(s.Background(s.Transparent), s.Direction(s.Horizontal), s.Basis(func() s.Length { return s.Length(fit.Get().detailWidth) }), s.Grow(1), s.NoShrink(true), s.Justify(s.End), s.Align(s.Center))
}
