package working

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// DockedShoulderInset is the horizontal inset in DIPs used when seating a
// docked Bar cleanly inside a rounded 16-DIP composer top shoulder.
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

// BarData supplies the live host observations rendered by Bar.
// Status must describe real facts; disconnected or inactive callers supply
// truthful stale wording and values and hold readings unchanged while
// Disconnected, which renders them muted.
type BarData struct {
	// Snapshot is the current caller-owned metrics observation.
	Snapshot MetricsSnapshot
	// Slot identifies the local round slot that must match Snapshot.Ref.
	Slot MetricsRef
	// Visible controls whether the bar renders inside its reserved slot.
	Visible bool
	// Status overrides the localized Execution label unless Disconnected is set.
	Status string
	// Execution is an explicit observed task state. Zero uses Status,
	// AnimateActivity and OrbPhase. Explicit execution determines phase
	// and running state instead of OrbPhase. AnimateActivity still gates motion.
	// Waiting uses static OrbResting to represent awaiting external input, with
	// the companion status text distinguishing it from active loading.
	Execution ExecutionState
	// Disconnected interrupts presentation without changing Execution or
	// Snapshot. Reconnection supplies a new authoritative host observation.
	Disconnected bool
	// AnimateActivity permits decoration. Supplied resting/paused phases use
	// the quiet face; this permission never advances host observations.
	AnimateActivity bool
	// OrbPhase affects the orb and particle variants and does not infer host status.
	OrbPhase WorkingOrbPhase
}

// BarOptions configures mount-time layout, chrome, and metrics selection for
// Bar. It reserves 28 DIPs when Minimal, 32 when Docked, or 36 by
// default. Visible=false in BarData keeps this space empty. Host actions belong
// outside this slot and remain usable after stopping. Activity selects
// decoration only; all motion uses a shared paint clock and values remain
// caller facts. A snapshot with no metrics renders status only.
type BarOptions struct {
	MetricsOptions
	// Activity selects the decorative activity mark variant.
	Activity ActivityVariant
	// Docked renders the bar as a 32-DIP top shoulder tray with rounded top
	// corners and no bottom border so it seats flush above a rounded card.
	Docked bool
	// ShoulderInset applies DockedShoulderInset horizontal padding when paired
	// with Docked so the docked tray aligns cleanly inside a rounded shoulder
	// without an extra caller wrapper box.
	ShoulderInset bool
	// Minimal renders a frameless single-line status strip without background
	// fill, border, inline metrics, Details button, or Trailing controls,
	// while keeping a reserved one-line slot so content above never shifts.
	Minimal bool
	// HideActivity omits the leading decorative activity mark for pure text
	// status presentation in Minimal or standard layouts.
	HideActivity bool
	// Trailing renders optional host utility controls inside the trailing edge
	// of the bar; dynamic controls belong inside Trailing's own subtree.
	Trailing func()
}

type barState struct {
	kind                      workingFaceKind
	status                    string
	active, thinking, animate bool
	hasMetrics                bool
	phase                     WorkingOrbPhase
}

func presentation(d BarData, o BarOptions, locale string) barState {
	phase, running := d.presentation(o.Activity)
	b := barState{
		status:     d.Status,
		active:     running && d.AnimateActivity,
		thinking:   d.Execution == ExecutionThinking,
		animate:    d.AnimateActivity && !d.Disconnected,
		hasMetrics: !o.Minimal && len(d.Snapshot.Metrics) > 0,
		phase:      phase,
	}
	if b.status == "" {
		b.status = executionLabel(locale, d.Execution)
	}
	switch {
	case d.Disconnected:
		b.kind = workingFaceDisconnected
		b.status = i18n.TextFor(locale, "executionDisconnected", nil)
	case running:
		b.kind = workingFaceActive
	case d.Execution == ExecutionFailed:
		b.kind = workingFaceFailed
	case d.Execution == ExecutionWaiting:
		b.kind = workingFaceWaiting
	}
	return b
}

func (b *barState) statusInk(t *theme.Tokens) s.Color {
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

// Bar keeps status prioritized on the leading edge, hides overflowing
// metric groups whole without horizontal scrolling, and anchors the fixed
// Details control at the trailing edge. The reserved slot survives hiding and
// round changes. A nil data function renders an empty reserved slot.
func Bar(data func() BarData, o BarOptions) ui.Element {
	o.IDs = slices.Clone(o.IDs)
	o.DetailIDs = slices.Clone(o.DetailIDs)
	if data == nil {
		data = func() BarData { return BarData{} }
	}
	obs := ui.NewMemo(func() *BarData {
		d := data()
		return &d
	})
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
	slot := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Height(h), s.PaddingX(inset))
	return slot.Children(func() {
		mount.KeyedAny(func() any {
			d := obs.Get()
			return roundSlot{ref: d.Snapshot.Ref, show: d.Visible && d.Slot == d.Snapshot.Ref}
		}, func(raw any) {
			if raw.(roundSlot).show {
				renderWorkingBar(obs, o)
			}
		})
	})
}

func renderWorkingBar(obs *ui.Memo[*BarData], o BarOptions) {
	c := ui.Current()
	state := ui.NewMemoFunc(func() *barState {
		b := presentation(*obs.Get(), o, i18n.ResolveLocaleIn(c))
		return &b
	}, func(a, b *barState) bool {
		return *a == *b
	})
	var pad s.Attr
	switch {
	case o.Minimal && o.Docked:
		pad = s.PaddingX(4)
	case o.Minimal:
		pad = s.PaddingX(6)
	case o.Docked:
		pad = s.Padding(1, 11, 0, 11)
	default:
		pad = s.Padding(1, 10)
	}
	root := ui.Row().Style(s.Size(s.Fill), s.MinWidth(0), s.Align(s.Center), pad)
	size := root.Size()
	var clock workingBarClock
	var face workingFaceTransition
	reduced := bindPaint(root, func() { _ = state.Get() }, func() { face.ready = false; clock.moving = false },
		func(p *ui.Painter, r ui.Rect, tok *theme.Tokens, allowed bool) paintRate {
			return face.paint(p, r, tok, state.Peek(), o.Docked, o.Minimal, allowed)
		})
	var tail *barTrailing
	if !o.Minimal && o.Trailing != nil {
		tail = newBarTrailing(size, reduced)
	}
	room := barRoom(size, o, tail)
	// Drop decoration before fixed controls crowd out the status.
	tight := ui.NewMemo(func() bool {
		if tail == nil || tail.width.Get() == 0 || size.Get().Width <= 0 {
			return false
		}
		available := room.Get()
		if state.Get().hasMetrics {
			available -= compactDetailButtonSize
		}
		return available < 48
	})
	root.Style(s.When(tight, s.PaddingX(4)))
	tokens := paintutil.ObserveTheme(root)
	root.Children(func() {
		if !o.HideActivity {
			activity(o.Activity, func() { _ = state.Get() }, func() activitySample {
				b := state.Peek()
				return activitySample{active: b.active, phase: b.phase, thinking: b.thinking}
			}, &face, &clock).Style(s.MarginEnd(7)).Hidden(tight)
		}
		preferred := workingStatusText(root, state, &clock, tokens)
		ui.Show(func() bool { return state.Get().hasMetrics }, func() {
			renderBarMetrics(obs, o, state, preferred, room, tokens).Style(s.MarginStart(7), s.When(tight, s.MarginStart(3)))
		})
		if tail != nil {
			tail.render(state, tight, o.Trailing)
		}
	})
}

// Measure only the host controls. Publishing their natural width during layout
// keeps the separator in the same frame, even when motion is disabled.
type barTrailing struct {
	row   ui.Element
	width *ui.Signal[float32]
	scale ui.Reader[float32]
}

func newBarTrailing(size ui.Reader[ui.Size], reduced ui.Reader[bool]) *barTrailing {
	tail := &barTrailing{width: ui.NewSignal(float32(0))}
	tail.scale = ui.NewMemo(func() float32 {
		w := tail.width.Get()
		if w == 0 {
			return 0
		}
		// Follow a compact trigger through its last 24 DIP of travel.
		// A narrower control at rest still gets the full separator.
		if w >= 24 || size.Get().Width == 0 || reduced.Get() || tail.row.Size().Get().Width == w {
			return 1
		}
		return w / 24
	})
	return tail
}

func (tail *barTrailing) render(state ui.Reader[*barState], tight *ui.Memo[bool], build func()) {
	ui.Show(func() bool { return state.Get().hasMetrics }, func() {
		divider.Divider(divider.Options{Orientation: ui.Vertical, Hairline: true, Length: 14, Decorative: true}).
			Style(s.Dynamic(func() s.Attr {
				k := tail.scale.Get()
				return s.Of(s.Width(k), s.MarginX(7*k), s.Opacity(k))
			})).Hidden(tight)
	}, func() {
		ui.Spacer().Style(s.Dynamic(func() s.Attr {
			k := tail.scale.Get()
			return s.Of(s.Grow(k), s.MarginX(7*k), s.MinWidth(4*k))
		})).Hidden(tight)
	})
	ui.Box().Style(s.NoShrink(true), s.Width(tail.width), s.When(tight, s.MarginStart(3))).Placer(tail).Children(func() {
		tail.row = ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(build)
	})
}

// ContentSize measures the row independently of the room left by the readings.
func (tail *barTrailing) ContentSize() (float32, float32) {
	return tail.row.MeasureWithin(1e30, 1e30)
}

// Place updates the reserved width even when only a child changed size.
func (tail *barTrailing) Place(w, h float32) {
	natural, _ := tail.ContentSize()
	tail.width.Set(natural)
	tail.row.Place(0, 0, w, h)
}

type barFit struct {
	compact             bool
	detailWidth, budget float32
}

func barRoom(size ui.Reader[ui.Size], o BarOptions, tail *barTrailing) ui.Reader[float32] {
	return ui.NewMemo(func() float32 {
		// Compression depends only on fixed slots, so wording changes
		// cannot move the Details button.
		room := size.Get().Width - 20 - 7
		if o.Docked {
			room -= 2
		}
		if !o.HideActivity {
			room -= 35
		}
		if tail != nil {
			room -= tail.width.Get() + 15*tail.scale.Get()
		}
		return room
	})
}

func renderBarMetrics(obs *ui.Memo[*BarData], o BarOptions, state *ui.Memo[*barState], preferred, available ui.Reader[float32], tokens ui.Reader[*theme.Tokens]) ui.Element {
	c := ui.Current()
	src := metricsSource{
		snapshot:     func() MetricsSnapshot { return obs.Get().Snapshot },
		peekSnapshot: func() MetricsSnapshot { return obs.Peek().Snapshot },
		peekSlot:     func() MetricsRef { return obs.Peek().Slot },
		o:            o.MetricsOptions,
	}
	open := ui.NewSignal(false)
	label := ui.NewMemo(func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "metricsDetails", nil) })
	fullWidth := ui.NewMemo(func() float32 {
		font := tokens.Get().Typography
		return metricsDetailButtonWidth(c, label.Get(), font)
	})
	fit := ui.NewMemoFunc(func() *barFit {
		room := available.Get()
		w := fullWidth.Get()
		if room-w < workingMinFullDetailStatusWidth {
			return &barFit{compact: true, detailWidth: compactDetailButtonSize}
		}
		return &barFit{detailWidth: w, budget: room - w - preferred.Get() - metricsReadingGap}
	}, func(a, b *barFit) bool { return *a == *b })
	return theme.WithTokens(tokens, func() {
		renderWorkingReadings(src, state, fit)
		b := metricsDetailButton(open, label, fit)
		metricDetails(b, open, src, "working")
	}).Style(s.Background(s.Transparent), s.Direction(s.Horizontal), s.Basis(func() s.Length { return s.Length(fit.Get().detailWidth) }), s.Grow(1), s.NoShrink(true), s.Justify(s.End), s.Align(s.Center))
}
