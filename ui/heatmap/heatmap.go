package heatmap

import (
	"fmt"
	"math"
	"time"

	mygoi18n "github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ActivityHeatmapOptions controls a calendar chart. The host owns snapshots and
// all selection effects. Label, Unit, and Error are reactive text props.
// Color tints the four nonzero levels; nil or zero uses the theme's success color.
// Thresholds returns three increasing positive upper bounds; nil or an all-zero
// or invalid array selects quarters of the peak. For subnormal peaks, rounded
// bounds can coincide or reach zero. Legend emphasis changes no
// underlying values. Chain Element.Disabled on the returned element to disable
// the chart, and call ActivityHeatmapState.SetCellSize to zoom cells live.
type ActivityHeatmapOptions struct {
	// Label names the calendar heatmap in the accessibility tree.
	Label prop.Text
	// Unit appends a measurement unit to the summary total readout.
	Unit prop.Text
	// Color returns an optional tint color for the four nonzero intensity levels; nil or zero uses the theme's success color.
	Color func() s.Color
	// Thresholds returns three strictly increasing positive upper bounds; nil or invalid values fall back to quartiles of the peak.
	Thresholds func() [3]float64
	// Loading indicates an in-flight refresh while retaining the visible snapshot and disabling day activation.
	Loading prop.Bool
	// Error retains the previous visible snapshot while reporting a failed read.
	Error prop.Text

	// WeekStartsOn selects Sunday (default) or Monday.
	WeekStartsOn time.Weekday
	// ShowLegend renders the interactive five-level intensity filter bar when true.
	ShowLegend bool
	// OnSelect is invoked after clicking or activating a day cell with that day's exact snapshot entry.
	OnSelect func(HeatmapDay)
	// FormatValue formats the exact total before native digit transitions. Nil uses %g.
	FormatValue func(float64) string
}

const heatmapSweep = 600 * time.Millisecond

func normalizeCellSize(v float32) float32 {
	if v <= 0 || math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
		return 9
	}
	return max(9, min(32, v))
}

func normalizeWeekStart(w time.Weekday) time.Weekday {
	if w == time.Monday {
		return time.Monday
	}
	return time.Sunday
}

func heatmapScale(peak float64, requested [3]float64) [3]float64 {
	valid := requested[0] > 0 && requested[0] < requested[1] && requested[1] < requested[2] && !math.IsInf(requested[2], 0)
	if valid {
		return requested
	}
	return [3]float64{peak / 4, peak / 2, peak * 0.75}
}

func heatmapLevel(value float64, thresholds [3]float64) int {
	if value <= 0 {
		return 0
	}
	for i, bound := range thresholds {
		if value <= bound {
			return i + 1
		}
	}
	return 4
}

func heatmapValueScale(tok *theme.Tokens, native *ui.Theme, accent s.Color) paintutil.ValueScale {
	return paintutil.NewValueScale(tok, native, accent, tok.Status.Success.Mark)
}

func heatmapProgress(now, start time.Time, column, columns int, reduced bool) float32 {
	if reduced {
		return 1
	}
	delay := time.Duration(float64(column)/float64(max(1, columns-1))*280) * time.Millisecond
	progress := float32(now.Sub(start)-delay) / float32(320*time.Millisecond)
	return ui.EaseOut(max(0, min(1, progress)))
}

func heatmapDateLabel(c *ui.Context, tok *theme.Tokens, date time.Time, locale, skeleton string) (string, float32) {
	label := mygoi18n.FormatDate(locale, date, mygoi18n.DateOptions{Skeleton: skeleton})
	width := c.ShapeText(label, s.FontSize(tok.Typography.Caption), 0).Width
	return label, float32(math.Ceil(float64(width)))
}

type heatmapController struct {
	escape          mount.EscapePress
	c               *ui.Context
	st              *ActivityHeatmapState
	o               ActivityHeatmapOptions
	weekStartsOn    time.Weekday
	snapSig         *ui.Signal[uint64]
	selected        *ui.Selector[string]
	selection       *ui.Memo[string]
	cellSizeSig     *ui.Signal[float32]
	effDisabled     ui.Reader[bool]
	tokens          ui.Reader[*theme.Tokens]
	reduced         ui.Reader[bool]
	interactivePace ui.Reader[motion.FramePace]
	rootEl          ui.Element
	headerTotalEl   ui.Element
	headerUnitEl    ui.Element
	monthsEl        ui.Element
	viewportEl      ui.Element
	areaEl          ui.Element
	gridAnchor      ui.Element
	rootInView      ui.Reader[bool]
	winHidden       ui.Reader[bool]
	winActive       ui.Reader[bool]
	scroll          *ui.ScrollState
	leaveGrace      *overlay.LeaveGrace
	wavePacer       *mount.FramePacer

	ownDisabledMemo *ui.Memo[bool]

	highlightSig       *ui.Signal[int]
	levelOnSigs        [5]*ui.Signal[bool]
	hoveredDateSig     *ui.Signal[string]
	focusedDateSig     *ui.Signal[string]
	graceDateSig       *ui.Signal[string]
	dismissedSig       *ui.Signal[string]
	keyboardReadoutSig *ui.Signal[bool]
	readoutBlockedSig  *ui.Signal[bool]
	overlayAliveSig    *ui.Signal[bool]
	readoutLastDateSig *ui.Signal[string]
	exitOpacity        *ui.Animated

	snapshot     *calendarSnapshot
	geometry     *ui.Memo[*heatmapGeometry]
	colors       [5]s.Color
	zeroOutline  bool
	thresholds   [3]float64
	waves        [366]dayWave
	cellEls      map[string]ui.Element
	lastReadout  string
	pointerKnown bool
	pointerX     float32
	pointerY     float32
	alive        bool
}

func (ctrl *heatmapController) currentSnapshot() *calendarSnapshot {
	_ = ctrl.snapSig.Get()
	return ctrl.st.current()
}

func (ctrl *heatmapController) readColor() s.Color {
	if ctrl.o.Color == nil {
		return s.Color{}
	}
	return ctrl.o.Color()
}

func (ctrl *heatmapController) readThresholds() [3]float64 {
	if ctrl.o.Thresholds == nil {
		return [3]float64{}
	}
	return ctrl.o.Thresholds()
}

func (ctrl *heatmapController) isOwnDisabled() bool {
	return prop.ReadBool(ctrl.o.Loading) || prop.ReadText(ctrl.o.Error) != ""
}

func (ctrl *heatmapController) peekOwnDisabled() bool {
	return readers.PeekBool(ctrl.o.Loading) || readers.PeekText(ctrl.o.Error) != ""
}

func (ctrl *heatmapController) isDisabled() bool {
	return ctrl.effDisabled.Get() || ctrl.isOwnDisabled()
}

func (ctrl *heatmapController) peekDisabled() bool {
	return ctrl.effDisabled.Peek() || ctrl.peekOwnDisabled()
}

func (ctrl *heatmapController) isReduced() bool {
	return ctrl.reduced.Get() || ctrl.isDisabled()
}

func (ctrl *heatmapController) peekReduced() bool {
	return ctrl.reduced.Peek() || ctrl.peekDisabled()
}

func (ctrl *heatmapController) readoutAvailable() bool {
	return !ctrl.winHidden.Get() && !ctrl.isDisabled() && ctrl.rootInView.Get()
}

func (ctrl *heatmapController) peekReadoutAvailable() bool {
	return !ctrl.winHidden.Peek() && !ctrl.peekDisabled() && ctrl.rootInView.Peek()
}

func (ctrl *heatmapController) repaintCells() {
	for _, el := range ctrl.cellEls {
		if el.Valid() {
			el.Repaint()
		}
	}
}

func (ctrl *heatmapController) resetReadoutImmediate() {
	ctrl.leaveGrace.Reset()
	ctrl.graceDateSig.Set("")
	ctrl.exitOpacity.Jump(0)
	ctrl.exitOpacity.Stop()
	ctrl.overlayAliveSig.Set(false)
}

func (ctrl *heatmapController) resetLegend() {
	ctrl.highlightSig.Set(0)
	for i := range ctrl.levelOnSigs {
		if ctrl.levelOnSigs[i].Peek() {
			ctrl.levelOnSigs[i].Set(false)
		}
	}
}

type dayWave struct {
	from, to        s.Color
	started         time.Time
	column, columns int
	initial         bool
	running         bool
}

func (w *dayWave) progress(now time.Time, reduced bool) float32 {
	if !w.running || now.Sub(w.started) >= heatmapSweep {
		return 1
	}
	return heatmapProgress(now, w.started, w.column, w.columns, reduced)
}

func (ctrl *heatmapController) repaintWave() {
	now := ctrl.c.Now()
	for i, day := range ctrl.snapshot.days {
		w := &ctrl.waves[i]
		if w.running {
			w.running = w.progress(now, false) < 1
			if el := ctrl.cellEls[day.Date]; el.Valid() {
				el.Repaint()
			}
		}
	}
}

func (ctrl *heatmapController) adoptWave(snapshot *calendarSnapshot, offset, columns int, colors [5]s.Color, thresholds [3]float64, now time.Time, reduced bool) {
	var previous []calendarDay
	if ctrl.snapshot != nil {
		previous = ctrl.snapshot.days
	}
	// Move the transition with its civil date when the range shifts.
	shift := 0
	if len(previous) > 0 && len(snapshot.days) > 0 {
		shift = int(snapshot.days[0].date.Sub(previous[0].date) / (24 * time.Hour))
		if shift > 0 && shift < len(previous) {
			copy(ctrl.waves[:], ctrl.waves[shift:len(previous)])
		}
		if shift < 0 && -shift < len(snapshot.days) {
			copy(ctrl.waves[-shift:], ctrl.waves[:len(previous)])
		}
	}
	for i, day := range snapshot.days {
		w := &ctrl.waves[i]
		old := i + shift
		target := colors[heatmapLevel(day.Value, thresholds)]
		from := colors[0]
		if old >= 0 && old < len(previous) {
			labelChanged := day.Label != previous[old].Label
			if labelChanged {
				if el := ctrl.cellEls[day.Date]; el.Valid() {
					el.Label(day.Label)
				}
			}
			// A label-only update starts a transition on a settled cell, but must
			// never postpone an in-flight color change.
			if target == w.to && (!labelChanged || w.progress(now, false) < 1) {
				if reduced {
					w.running = false
				}
				continue
			}
			from = w.from.Mix(w.to, w.progress(now, reduced))
		}
		*w = dayWave{from: from, to: target, started: now, running: !reduced}
		if len(previous) == 0 {
			w.initial = true
			w.column, w.columns = (offset+i)/7, columns
		}
		if el := ctrl.cellEls[day.Date]; el.Valid() {
			el.Repaint()
		}
	}
	ctrl.snapshot = snapshot
	ctrl.colors, ctrl.thresholds = colors, thresholds
}

func (ctrl *heatmapController) revealFocus() {
	if date := ctrl.focusedDateSig.Peek(); date != "" {
		if el := ctrl.cellEls[date]; el.Valid() {
			el.ScrollIntoView(ui.ScrollIntoViewOptions{})
		}
	}
}

func (ctrl *heatmapController) moveWeek(date string, delta int) {
	if !ctrl.alive || ctrl.peekDisabled() {
		return
	}
	snap := ctrl.st.current()
	i, ok := snap.dayIndex(date)
	if !ok {
		return
	}
	targetDate := snap.days[max(0, min(i+delta, len(snap.days)-1))].Date
	ctrl.keyboardReadoutSig.Set(true)
	ctrl.readoutBlockedSig.Set(false)
	ctrl.dismissedSig.Set("")
	ctrl.leaveGrace.Reset()
	ctrl.graceDateSig.Set("")
	if el, exists := ctrl.cellEls[targetDate]; exists && el.Valid() {
		el.Focus(ui.FocusOptions{FocusVisible: true})
	}
}

func (ctrl *heatmapController) setCellHover(date string, in bool) {
	if !ctrl.alive {
		return
	}
	if in {
		ctrl.leaveGrace.Reset()
		ctrl.graceDateSig.Set("")
		ctrl.hoveredDateSig.Set(date)
		return
	}
	if ctrl.hoveredDateSig.Peek() != date {
		return
	}
	ctrl.hoveredDateSig.Set("")
	if ctrl.dismissedSig.Peek() == date {
		ctrl.dismissedSig.Set("")
		return
	}
	if !ctrl.keyboardReadoutSig.Peek() && ctrl.peekReadoutAvailable() && !ctrl.readoutBlockedSig.Peek() {
		ctrl.graceDateSig.Set(date)
		ctrl.leaveGrace.Start(overlay.HoverPreviewCloseDelay, func() {
			if ctrl.alive && ctrl.hoveredDateSig.Peek() == "" {
				ctrl.graceDateSig.Set("")
			}
		})
	}
}

func (ctrl *heatmapController) activeReadoutDate(snap *calendarSnapshot) string {
	avail := ctrl.readoutAvailable()
	blocked := ctrl.readoutBlockedSig.Get()
	kbd := ctrl.keyboardReadoutSig.Get()
	hov := ctrl.hoveredDateSig.Get()
	foc := ctrl.focusedDateSig.Get()
	grace := ctrl.graceDateSig.Get()
	dismissed := ctrl.dismissedSig.Get()

	if !avail || blocked || len(snap.days) == 0 {
		return ""
	}
	candidate := ""
	if kbd && foc != "" {
		candidate = foc
	} else if hov != "" {
		candidate = hov
	} else if grace != "" {
		candidate = grace
	}
	if candidate == "" {
		return ""
	}
	if _, ok := snap.dayIndex(candidate); !ok {
		return ""
	}
	if dismissed == candidate {
		return ""
	}
	return candidate
}

// ActivityHeatmap composes native chart marks, buttons, focus, scrolling and a
// single moving readout. Up/Down use the native roving focus group; Left/Right
// move a week, Home/End reach the range endpoints, Enter/Space select a date.
// Finite paint-only waves settle without rebuilding the view every frame.
// Passing a nil state returns a zero Element.
func ActivityHeatmap(st *ActivityHeatmapState, o ActivityHeatmapOptions) ui.Element {
	if st == nil {
		return ui.Element{}
	}

	c := ui.Current()
	snapSig, selSig, cellSizeSig := st.ensureSignals()
	interactivePace := motion.PaceOf(motion.CadenceInteractive)
	reduced := motion.Reduced()

	root := ui.Column().
		Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceControl)).
		Role(ui.RoleGroup)
	mount.BindLabel(root, o.Label)
	if o.Loading != nil {
		root.Busy(o.Loading)
	}

	rootInView := root.InView(ui.InViewOptions{})
	effDisabled := paintutil.EffectiveDisabled(root)
	tokens := paintutil.ObserveTheme(root)

	selection := ui.NewMemo(func() string {
		_ = selSig.Get()
		return st.Selected
	})
	ctrl := &heatmapController{
		c:                  c,
		st:                 st,
		o:                  o,
		weekStartsOn:       normalizeWeekStart(o.WeekStartsOn),
		snapSig:            snapSig,
		selected:           ui.NewSelector(selection),
		selection:          selection,
		cellSizeSig:        cellSizeSig,
		effDisabled:        effDisabled,
		tokens:             tokens,
		reduced:            reduced,
		interactivePace:    interactivePace,
		rootEl:             root,
		rootInView:         rootInView,
		winHidden:          c.WindowHidden(),
		winActive:          c.WindowActive(),
		scroll:             ui.NewScrollState(),
		leaveGrace:         overlay.NewLeaveGrace(),
		highlightSig:       ui.NewSignal(0).OwnedWrite(),
		hoveredDateSig:     ui.NewSignal("").OwnedWrite(),
		focusedDateSig:     ui.NewSignal("").OwnedWrite(),
		graceDateSig:       ui.NewSignal("").OwnedWrite(),
		dismissedSig:       ui.NewSignal("").OwnedWrite(),
		keyboardReadoutSig: ui.NewSignal(false).OwnedWrite(),
		readoutBlockedSig:  ui.NewSignal(false).OwnedWrite(),
		overlayAliveSig:    ui.NewSignal(false).OwnedWrite(),
		readoutLastDateSig: ui.NewSignal("").OwnedWrite(),
		exitOpacity:        ui.NewAnimated(0, ui.Animation{Duration: overlay.ExitDuration, Ease: ui.EaseIn}),
		cellEls:            make(map[string]ui.Element, 64),
		alive:              true,
	}
	ctrl.wavePacer = mount.NewFrameWake(c, func() {
		if ctrl.alive && !ctrl.peekReduced() && !ctrl.winHidden.Peek() && ctrl.winActive.Peek() && ctrl.rootInView.Peek() {
			ctrl.repaintWave()
		}
	})
	if o.Loading != nil || o.Error != nil {
		ctrl.ownDisabledMemo = ui.NewMemo(func() bool { return ctrl.isOwnDisabled() })
	}
	for i := range ctrl.levelOnSigs {
		ctrl.levelOnSigs[i] = ui.NewSignal(false).OwnedWrite()
	}

	ui.OnCleanup(func() {
		ctrl.alive = false
		ctrl.wavePacer.Cancel()
		ctrl.leaveGrace.Reset()
		ctrl.exitOpacity.Stop()
		clear(ctrl.cellEls)
		ctrl.rootEl = ui.Element{}
		ctrl.headerTotalEl = ui.Element{}
		ctrl.headerUnitEl = ui.Element{}
		ctrl.monthsEl = ui.Element{}
		ctrl.viewportEl = ui.Element{}
		ctrl.areaEl = ui.Element{}
		ctrl.gridAnchor = ui.Element{}
	})
	// Prime the window's held-key watcher so passive Escape observation in the
	// floating readout works on the first Escape press without consuming window
	// shortcuts owned by the host.
	readers.Untrack(func() { c.KeysDown() })

	ctrl.geometry = ui.NewMemoFunc(func() *heatmapGeometry {
		snap := ctrl.currentSnapshot()
		cs := ctrl.cellSizeSig.Get()
		gap := max(float32(3), cs/6)
		pitch := cs + gap
		g := &heatmapGeometry{
			cellSize: cs,
			gap:      gap,
			pitch:    pitch,
			columns:  1,
		}
		if len(snap.days) > 0 {
			g.firstDate = snap.days[0].date
			g.lastDate = snap.days[len(snap.days)-1].date
			g.hasFirstDate = true
			g.offset = (int(g.firstDate.Weekday()) - int(ctrl.weekStartsOn) + 7) % 7
			g.columns = (g.offset + len(snap.days) + 6) / 7
		}
		return g
	}, func(a, b *heatmapGeometry) bool { return *a == *b })

	bindHeatmapLifecycle(ctrl)

	inputHub := overlay.NewInputHub()
	unsubInput := inputHub.Observe(func(ev ui.InputEvent) {
		if !ctrl.alive || !ctrl.peekReadoutAvailable() {
			return
		}
		switch ev.Kind {
		case ui.InputKeyDown, ui.InputKeyUp:
			if ev.Key == ui.KeyEscape {
				return
			}
			ctrl.keyboardReadoutSig.Set(true)
			ctrl.readoutBlockedSig.Set(false)
			ctrl.leaveGrace.Reset()
			ctrl.graceDateSig.Set("")
		case ui.InputPointerDown:
			ctrl.keyboardReadoutSig.Set(false)
			ctrl.readoutBlockedSig.Set(false)
		}
	})
	ui.OnCleanup(unsubInput)

	root.Children(func() {
		body := inputHub.Wrap(func() {
			hasDays := ui.NewMemo(func() bool {
				return len(ctrl.currentSnapshot().days) > 0
			})

			renderHeatmapHeader(ctrl, hasDays)
			ui.Show(func() bool { return !hasDays.Get() }, func() {
				ui.Text(i18n.Live(c, "heatmapEmpty")).Style(
					paintutil.MutedBody(ctrl.tokens),
					s.Padding(theme.SpaceSection, 0),
				)
			})

			ui.Show(hasDays, func() {
				renderHeatmapGrid(ctrl)
			})

			if ctrl.o.ShowLegend {
				ui.Show(hasDays, func() {
					renderHeatmapLegend(ctrl)
				})
			}
		})
		body.Style(s.Direction(s.Vertical), s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceControl))
		body.OnPointerMove(func(x, y float32) {
			if !ctrl.alive {
				return
			}
			wx, wy := body.LocalToWindow(x, y)
			if !ctrl.pointerKnown || math.Abs(float64(wx-ctrl.pointerX)) > 1e-3 || math.Abs(float64(wy-ctrl.pointerY)) > 1e-3 {
				if ctrl.peekReadoutAvailable() {
					ctrl.keyboardReadoutSig.Set(false)
					ctrl.readoutBlockedSig.Set(false)
				}
			}
			ctrl.pointerX, ctrl.pointerY, ctrl.pointerKnown = wx, wy, true
		})

		// Floating readout overlay mounted strictly while active or fading out.
		renderHeatmapReadout(ctrl)
	})

	return root
}

func canonicalFloat64Bits(v float64) uint64 {
	if math.IsNaN(v) {
		return math.Float64bits(math.NaN())
	}
	if v == 0 {
		return 0
	}
	return math.Float64bits(v)
}

func canonicalFloat32Bits(v float32) uint32 {
	if math.IsNaN(float64(v)) {
		return math.Float32bits(float32(math.NaN()))
	}
	if v == 0 {
		return 0
	}
	return math.Float32bits(v)
}

func bindHeatmapLifecycle(ctrl *heatmapController) {
	c := ctrl.c
	const (
		flagReduced uint8 = 1 << iota
		flagDisabled
		flagWinHidden
		flagWinActive
		flagInView
	)
	type heatmapWaveSnap struct {
		snap        *calendarSnapshot
		geom        *heatmapGeometry
		colors      [5]s.Color
		zeroOutline bool
		thresholds  [3]uint64
		flags       uint8
	}
	waveInitialized := false
	readers.WatchAny(func() any {
		snap := ctrl.currentSnapshot()
		tok := ctrl.tokens.Get()
		geom := ctrl.geometry.Get()
		scale := heatmapValueScale(tok, tok.Native, ctrl.readColor())
		colors := scale.Levels()
		rawThresholds := heatmapScale(snap.summary.Peak.Value, ctrl.readThresholds())
		thresholds := [3]uint64{
			canonicalFloat64Bits(rawThresholds[0]),
			canonicalFloat64Bits(rawThresholds[1]),
			canonicalFloat64Bits(rawThresholds[2]),
		}
		var flags uint8
		if ctrl.reduced.Get() || ctrl.isOwnDisabled() {
			flags |= flagReduced
		}
		if ctrl.effDisabled.Get() {
			flags |= flagDisabled
		}
		if ctrl.winHidden.Get() {
			flags |= flagWinHidden
		}
		if ctrl.winActive.Get() {
			flags |= flagWinActive
		}
		if ctrl.rootInView.Get() {
			flags |= flagInView
		}
		return heatmapWaveSnap{
			snap:        snap,
			geom:        geom,
			colors:      colors,
			zeroOutline: scale.ZeroOutline,
			thresholds:  thresholds,
			flags:       flags,
		}
	}, func(nextRaw, prevRaw any) {
		if !ctrl.alive {
			return
		}
		next := nextRaw.(heatmapWaveSnap)
		prev, _ := prevRaw.(heatmapWaveSnap)
		wasInit := waveInitialized
		waveInitialized = true
		ctrl.zeroOutline = next.zeroOutline

		curSnap := next.snap
		curGeom := next.geom
		prevGeom := prev.geom
		curFlags := next.flags
		prevFlags := prev.flags
		curThresholds := [3]float64{
			math.Float64frombits(next.thresholds[0]),
			math.Float64frombits(next.thresholds[1]),
			math.Float64frombits(next.thresholds[2]),
		}

		becameEmpty := len(curSnap.days) == 0 && ctrl.snapshot != curSnap && ctrl.snapshot != &emptySnapshot
		if becameEmpty {
			ctrl.resetReadoutImmediate()
			ctrl.hoveredDateSig.Set("")
			ctrl.focusedDateSig.Set("")
			ctrl.dismissedSig.Set("")
			ctrl.keyboardReadoutSig.Set(false)
			ctrl.readoutBlockedSig.Set(false)
			ctrl.resetLegend()
			ctrl.snapshot = &emptySnapshot
		}

		// Preserve scroll anchor proportionally when CellSize changes while scrolled.
		if wasInit && prevGeom != nil && prevGeom.pitch > 0 && prevGeom.pitch != curGeom.pitch && ctrl.scroll.MaxX() > 0 && ctrl.viewportEl.Valid() {
			viewW := ctrl.viewportEl.Size().Peek().Width
			contentW := float32(curGeom.columns) * curGeom.pitch
			curX := ctrl.scroll.X()
			curMaxX := ctrl.scroll.MaxX()
			if curMaxX-curX <= prevGeom.gap+0.01 {
				ctrl.scroll.ScrollTo(max(0, contentW-viewW), 0)
			} else {
				ctrl.scroll.ScrollTo(curX*curGeom.pitch/prevGeom.pitch, 0)
			}
		}

		layoutChanged := wasInit && prevGeom != nil &&
			(prevGeom.pitch != curGeom.pitch || prevGeom.offset != curGeom.offset || prevGeom.firstDate != curGeom.firstDate || prevGeom.lastDate != curGeom.lastDate)

		nextReduced := curFlags&flagReduced != 0
		nextDisabled := curFlags&flagDisabled != 0
		nextWinHidden := curFlags&flagWinHidden != 0
		nextWinActive := curFlags&flagWinActive != 0
		nextInView := curFlags&flagInView != 0

		snapWave := nextReduced || nextDisabled || nextWinHidden || !nextWinActive || (wasInit && !nextInView)
		if snapWave || len(curSnap.days) == 0 {
			ctrl.wavePacer.Cancel()
		}
		ctrl.adoptWave(curSnap, curGeom.offset, curGeom.columns, next.colors, curThresholds, c.Now(), snapWave)
		// An inherited disabled change has already painted every cell with the
		// new native state by the time the passive probe posts it.
		statusChanged := curFlags != prevFlags && curFlags&flagDisabled == prevFlags&flagDisabled
		if wasInit && (statusChanged || next.zeroOutline != prev.zeroOutline || next.colors != prev.colors) {
			ctrl.repaintCells()
		}

		if layoutChanged {
			ctrl.revealFocus()
		}
	})

	readers.WatchInt(ctrl.highlightSig.Get, func(next, prev int) {
		if ctrl.alive && next != prev {
			ctrl.repaintCells()
		}
	})
	readers.WatchString(ctrl.selection.Get, func(next, prev string) {
		if ctrl.alive {
			if el := ctrl.cellEls[prev]; el.Valid() {
				el.Repaint()
			}
			if el := ctrl.cellEls[next]; el.Valid() {
				el.Repaint()
			}
		}
	})
	bindReadoutLifecycle(ctrl)
}

func bindReadoutLifecycle(ctrl *heatmapController) {
	// Manage readout availability, leave-grace clearing, and exit-fade lifecycle.
	type heatmapReadoutSnap struct {
		avail       bool
		active      string
		dismissed   string
		reduced     bool
		settled     bool
		opacityBits uint32
	}
	readoutWasShowing := false
	readers.WatchAny(func() any {
		snap := ctrl.currentSnapshot()
		return heatmapReadoutSnap{
			avail:       ctrl.readoutAvailable(),
			active:      ctrl.activeReadoutDate(snap),
			dismissed:   ctrl.dismissedSig.Get(),
			reduced:     ctrl.isReduced(),
			settled:     ctrl.exitOpacity.Settled(),
			opacityBits: canonicalFloat32Bits(ctrl.exitOpacity.Peek()),
		}
	}, func(nextRaw, _ any) {
		if !ctrl.alive {
			return
		}
		next := nextRaw.(heatmapReadoutSnap)
		roAvail := next.avail
		roActive := next.active
		roDismissed := next.dismissed
		roReduced := next.reduced
		roSettled := next.settled
		roOpacity := math.Float32frombits(next.opacityBits)
		if !roAvail {
			readoutWasShowing = false
			ctrl.lastReadout = ""
			ctrl.resetReadoutImmediate()
			ctrl.readoutBlockedSig.Set(true)
			ctrl.keyboardReadoutSig.Set(false)
			return
		}
		if roActive != ctrl.lastReadout {
			if roActive != "" && ctrl.dismissedSig.Peek() != "" && ctrl.dismissedSig.Peek() != roActive {
				ctrl.dismissedSig.Set("")
			}
			ctrl.lastReadout = roActive
		}

		if roActive != "" {
			readoutWasShowing = true
			ctrl.readoutLastDateSig.Set(roActive)
			ctrl.overlayAliveSig.Set(true)
			if ctrl.exitOpacity.Peek() != 1 || !ui.Untrack(ctrl.exitOpacity.Settled) {
				ctrl.exitOpacity.Jump(1)
				ctrl.exitOpacity.Stop()
			}
			return
		}

		if readoutWasShowing {
			readoutWasShowing = false
			if !roReduced && roDismissed == "" && !ctrl.readoutBlockedSig.Peek() {
				ctrl.exitOpacity.Animate(0, ui.Animation{
					Duration: overlay.ExitDuration,
					Ease:     ui.EaseIn,
				})
			} else {
				ctrl.resetReadoutImmediate()
			}
			return
		}

		if ctrl.overlayAliveSig.Peek() {
			if roReduced || roDismissed != "" || ctrl.readoutBlockedSig.Peek() {
				ctrl.resetReadoutImmediate()
			} else if roSettled && roOpacity <= 0.001 {
				ctrl.overlayAliveSig.Set(false)
			}
		}
	})
}

func renderHeatmapHeader(ctrl *heatmapController, hasDays *ui.Memo[bool]) {
	c := ctrl.c
	ui.Show(hasDays, func() {
		ui.Row().Style(
			s.Wrap(true),
			s.MinHeight(24),
			s.Gap(theme.SpaceInline),
			s.Align(s.Center),
		).Children(func() {
			format := ctrl.o.FormatValue
			if format == nil {
				format = func(value float64) string { return fmt.Sprintf("%g", value) }
			}
			ctrl.headerTotalEl = motion.NumericText(
				func() string { return format(ctrl.currentSnapshot().summary.Total) },
				func() float64 { return ctrl.currentSnapshot().summary.Total },
				motion.NumericOptions{
					Animation:            &ui.Animation{Duration: 350 * time.Millisecond},
					InheritFontFeatures:  true,
					AnimateFormatChanges: true,
				},
			).Style(
				s.NoWrap(true),
				s.FontWeight(s.Semibold),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(
						s.FontSize(tok.Typography.Section),
						s.TextColor(tok.Text.Primary),
					)
				}),
			)

			ctrl.headerUnitEl = mount.Text(ctrl.o.Unit, paintutil.MutedBody(ctrl.tokens))
		})
	})

	// Reserve one line for status or the floating readout, keeping the calendar still.
	statusText := ui.NewMemo(func() string {
		if errText := prop.ReadText(ctrl.o.Error); errText != "" {
			return errText
		}
		if prop.ReadBool(ctrl.o.Loading) {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "heatmapLoading", nil)
		}
		return ""
	})
	ui.Text(statusText).
		Tooltip(statusText).
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Height(18),
			s.MaxLines(1),
			paintutil.CaptionSize(ctrl.tokens),
			s.TextColor(func() s.Color {
				tok := ctrl.tokens.Get()
				if prop.ReadText(ctrl.o.Error) != "" {
					return tok.Status.Danger.Text
				}
				return tok.Text.Muted
			}),
		)
}
