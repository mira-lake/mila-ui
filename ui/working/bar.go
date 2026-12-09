package working

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// DockedShoulderInset is the horizontal inset in DIPs used when seating a
// docked WorkingBar cleanly inside a rounded 16-DIP composer top shoulder.
const DockedShoulderInset float32 = 12

type workingBarFitState struct {
	barW           float32
	trailingW      float32
	compact        bool
	wantFullDetail bool
	detailKey      string
	detailFont     ui.Font
	detailW        float32
}

func (f *workingBarFitState) measure(c *ui.Context, detailLabel string) {
	font := detailButtonFont(c, theme.TokensOf(c).Typography)
	if f.detailKey != detailLabel || f.detailFont != font || f.detailW == 0 {
		f.detailKey, f.detailFont = detailLabel, font
		f.detailW = metricsDetailButtonWidth(c, detailLabel, font)
	}
}

func (f *workingBarFitState) needsCompactDetail(padX, borderW, leadingFixed float32, hasTrailing bool) bool {
	if f.barW <= 0 {
		return false
	}
	inner := f.barW - 2*padX - borderW
	trailing := float32(0)
	if hasTrailing && f.trailingW > 0 {
		// Trailing group + 1-DIP hairline divider + two 7-DIP row gaps.
		trailing = f.trailingW + 15
	}
	// Decide compact Details solely from container and fixed-slot geometry so
	// status wording transitions never shift the trailing Details control.
	statusRoom := inner - leadingFixed - 7 - f.detailW - trailing
	return statusRoom < workingMinFullDetailStatusWidth
}

type workingFaceKind uint8

const (
	workingFaceQuiet workingFaceKind = iota
	workingFaceActive
	workingFaceWaiting
	workingFaceFailed
	workingFaceDisconnected
)

type workingFacePalette struct {
	surface  ui.Color
	border   ui.Color
	codexInk ui.Color
	sheen    float32
}

func (a workingFacePalette) mix(b workingFacePalette, t float32) workingFacePalette {
	return workingFacePalette{
		surface:  a.surface.Mix(b.surface, t),
		border:   a.border.Mix(b.border, t),
		codexInk: a.codexInk.Mix(b.codexInk, t),
		sheen:    a.sheen + (b.sheen-a.sheen)*t,
	}
}

func workingFacePaletteFor(tok theme.Tokens, kind workingFaceKind) workingFacePalette {
	face := workingFacePalette{
		surface: tok.Surface.Subtle, border: tok.Border.Base, codexInk: tok.Text.Muted,
	}
	switch kind {
	case workingFaceActive:
		face.border = tok.Status.Info.Border
		face.codexInk = workingActiveInk(tok)
		face.sheen = 1
	case workingFaceWaiting:
		face.border = tok.Border.Base
		face.codexInk = tok.Text.Secondary
	case workingFaceFailed:
		face.border = tok.Status.Danger.Border
		face.codexInk = tok.Status.Danger.Mark
	case workingFaceDisconnected:
		face.border = tok.Status.Warning.Border
		face.codexInk = tok.Status.Warning.Mark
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
	// Execution is an explicit observed task state. Zero retains the legacy
	// Status/AnimateActivity/OrbPhase contract. Explicit execution determines phase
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
}

// WorkingBar keeps status prioritized on the leading edge, hides overflowing
// metric groups whole without horizontal scrolling, and anchors the fixed
// Details control at the trailing edge.
func WorkingBar(c *ui.Context, o BarOptions) ui.Element {
	barH := float32(36)
	switch {
	case o.Minimal:
		barH = 28
	case o.Docked:
		barH = 32
	}
	slot := ui.Box(c).Height(barH).Shrink(0).FillWidth().MinWidth(0)
	if o.Docked && o.ShoulderInset {
		slot.Padding(0, DockedShoulderInset, 0, DockedShoulderInset)
	}
	if !o.Visible || o.Slot != o.Snapshot.Ref {
		return slot
	}
	return slot.Children(func() {
		// Retain the caller's slot key and scope the mounted content to its round.
		c.Key("ref-" + o.Snapshot.Ref.key())
		renderWorkingBar(c, o)
	})
}

func renderWorkingBar(c *ui.Context, o BarOptions) {
	root := ui.Row(c).Fill().MinWidth(0).AlignItems(ui.Center).Gap(7)
	open := ui.Local(root, "metrics-open", func() bool { return false })
	face := ui.Local(root, "working-face-state", func() workingFaceTransition { return workingFaceTransition{} })
	clock := ui.Local(root, "working-wave-clock", func() workingBarClock { return workingBarClock{} })
	fit := ui.Local(root, "working-bar-fit", func() workingBarFitState { return workingBarFitState{} })
	root.Children(func() {
		phase, running := o.presentation()
		wasHidden := face.hidden
		face.hidden = c.WindowHidden() || (face.ready && !root.InView())
		settling := face.hidden || wasHidden
		animate := workingWindowMotion(c, o.ReduceMotion) && !root.IsDisabled()
		thinking := o.Execution == ExecutionThinking
		wavePeriod := workingWavePeriod
		if thinking {
			wavePeriod = thinkingWavePeriod
		}
		status := o.Status
		if status == "" {
			status = executionLabel(c, o.Execution)
		}
		if o.Disconnected {
			status = i18n.Text(c, "executionDisconnected", nil)
		}
		tok := theme.TokensOf(c)
		secondary := tok.Text.Secondary
		if o.Disconnected {
			// Readings held over a lost connection are stale: mute them so they
			// never read as live progress.
			secondary = tok.Text.Muted
		}
		kind := workingFaceQuiet
		switch {
		case o.Disconnected:
			kind = workingFaceDisconnected
		case running:
			kind = workingFaceActive
		case o.Execution == ExecutionFailed:
			kind = workingFaceFailed
		case o.Execution == ExecutionWaiting:
			kind = workingFaceWaiting
		}
		target := workingFacePaletteFor(tok, kind)
		displayed := face.sample(c.Now(), tok.Mode, target, animate && !settling && !o.Minimal && !c.Instant())
		if o.Minimal {
			padX := float32(6)
			if o.Docked {
				padX = 4
			}
			root.Padding(0, padX)
		} else {
			if o.Docked {
				root.Padding(0, 10).Radius(tok.Radius.Card, tok.Radius.Card, 0, 0).Background(displayed.surface).
					BorderWidth(1, 1, 0, 1).BorderColor(displayed.border)
			} else {
				root.Padding(0, 9).Radius(tok.Radius.Card).Background(displayed.surface).Border(1, displayed.border)
			}
			face.paint(c, root, tok, displayed.sheen)
		}
		statusColor := tok.Text.Secondary
		switch {
		case o.Disconnected:
			statusColor = tok.Status.Warning.Text
		case running:
			statusColor = tok.Text.Primary
		case o.Execution == ExecutionFailed:
			statusColor = tok.Status.Danger.Text
		case o.Execution == ExecutionWaiting:
			statusColor = tok.Text.Secondary
		}
		active := running && o.AnimateActivity
		if !o.HideActivity {
			c.Key("activity")
			workingActivityInBar(c, ActivityOptions{Variant: o.Activity, Active: active, ReduceMotion: o.ReduceMotion || (settling && !active), OrbPhase: phase}, displayed.codexInk, clock, wavePeriod, tok)
		}
		c.Key("status")
		statusMotion := animate && o.AnimateActivity && !o.Disconnected
		animateStatus := statusMotion && (active || !settling)
		transitionStatus := statusMotion && !settling
		hasMetrics := !o.Minimal && len(o.Snapshot.Metrics) > 0
		workingStatusText(c, status, statusColor, active, thinking, animateStatus, transitionStatus, hasMetrics, clock).
			Shrink(1).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(status).FontSize(tok.Typography.Body).FontWeight(500).Role(ui.RoleStatus)
		if o.Minimal {
			*open = false
			return
		}
		if len(o.Snapshot.Metrics) == 0 {
			*open = false
			fit.compact, fit.wantFullDetail = false, false
			if o.Trailing != nil {
				ui.Spacer(c).MinWidth(4)
				c.Key("working-trailing")
				ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(4).Children(func() {
					o.Trailing()
				})
			}
			return
		}
		padX := float32(9)
		if o.Docked {
			padX = 10
		}
		const borderW float32 = 2
		leadingFixed := float32(0)
		if !o.HideActivity {
			leadingFixed = 28 + 7
		}
		hasTrailing := o.Trailing != nil
		fit.measure(c, i18n.Text(c, "metricsDetails", nil))
		compactDetail := fit.needsCompactDetail(padX, borderW, leadingFixed, hasTrailing)
		fit.compact = compactDetail
		fit.wantFullDetail = !compactDetail
		detailW := fit.detailW
		if compactDetail {
			detailW = compactDetailButtonSize
		}
		svc := c.Services()
		root.DrawOver(func(_ *ui.Painter, r ui.Rect) {
			if math.Abs(float64(r.W-fit.barW)) <= 0.5 {
				return
			}
			fit.barW = r.W
			nextCompact := fit.needsCompactDetail(padX, borderW, leadingFixed, hasTrailing)
			fit.wantFullDetail = !nextCompact
			if nextCompact != fit.compact {
				svc.Invalidate()
			}
		})

		ids := o.IDs
		if ids == nil {
			ids = []string{MetricIDElapsed, MetricIDTotal, MetricIDSpeed}
		}
		c.Key("ref-" + o.Snapshot.Ref.key())
		metricsRow := ui.Row(c).Basis(detailW).Grow(1).MinWidth(detailW).Shrink(0).Gap(0).Justify(ui.End).AlignItems(ui.Center)
		metricsRow.Children(func() {
			if renderWorkingReadings(c, metricsRow, o.Snapshot.Metrics, ids, secondary, compactDetail, fit) {
				metricsRow.Gap(metricsReadingGap).Basis(detailW + metricsReadingGap).MinWidth(detailW + metricsReadingGap)
				divider := tok.Border.Hairline
				rtl := c.Direction() == ui.RightToLeft
				dividerOffset := detailW + metricsReadingGap/2
				metricsRow.Draw(func(p *ui.Painter, r ui.Rect) {
					if r.W <= detailW+metricsReadingGap+4 {
						return
					}
					x := r.X + r.W - dividerOffset
					if rtl {
						x = r.X + dividerOffset - 1
					}
					p.Fill(ui.Rect{X: x, Y: r.Y + (r.H-14)/2, W: 1, H: 14}, divider, 0)
				})
			}
			b := metricsDetailButton(c, open, compactDetail, detailW, o.ReduceMotion)
			metricDetails(c, b, open, o.MetricsOptions, "working")
		})
		if o.Trailing != nil {
			divider.Divider(c, divider.Options{Orientation: ui.Vertical, Hairline: true, Length: 14, Decorative: true})
			c.Key("working-trailing")
			trailingEl := ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(4).Children(func() {
				o.Trailing()
			})
			trailingEl.DrawOver(func(_ *ui.Painter, r ui.Rect) {
				if math.Abs(float64(r.W-fit.trailingW)) <= 0.5 {
					return
				}
				fit.trailingW = r.W
				nextCompact := fit.needsCompactDetail(padX, borderW, leadingFixed, true)
				fit.wantFullDetail = !nextCompact
				if nextCompact != fit.compact {
					svc.Invalidate()
				}
			})
		} else {
			fit.trailingW = 0
		}
	})
}
