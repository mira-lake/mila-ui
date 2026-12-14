package heatmap

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"time"

	mygoi18n "github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ActivityHeatmapOptions controls a calendar chart. The host owns Label, Unit,
// snapshots and all selection effects. Color tints the four nonzero levels;
// zero uses the theme surface. Thresholds are three increasing positive upper
// bounds; an all-zero array selects quarters of the peak. Invalid arrays fall
// back to that automatic scale. Legend emphasis changes no underlying values.
// Optional *Func fields override their static counterparts reactively when non-nil.
type ActivityHeatmapOptions struct {
	Label     string
	LabelFunc func() string

	Unit     string
	UnitFunc func() string

	Color     s.Color
	ColorFunc func() s.Color

	Thresholds     [3]float64
	ThresholdsFunc func() [3]float64

	// CellSize is the square side in DIPs, clamped to 9–32. Nonpositive or nonfinite uses 9.
	CellSize     float32
	CellSizeFunc func() float32

	// WeekStartsOn selects Sunday (default) or Monday.
	WeekStartsOn     time.Weekday
	WeekStartsOnFunc func() time.Weekday

	ShowLegend     bool
	ShowLegendFunc func() bool

	ReduceMotion     bool
	ReduceMotionFunc func() bool

	Disabled     bool
	DisabledFunc func() bool

	Loading     bool
	LoadingFunc func() bool

	// Error retains the previous visible snapshot while reporting a failed read.
	Error     string
	ErrorFunc func() string

	// StateFunc optionally overrides the state parameter reactively.
	StateFunc func() *ActivityHeatmapState

	OnSelect func(HeatmapDay)
	// FormatValue formats the exact total before native digit transitions. Nil uses %g.
	FormatValue func(float64) string
}

const heatmapSweep = 600 * time.Millisecond

type cellKey struct {
	epoch uint64
	date  string
}

// String returns the compact key shown in the automation tree.
func (k cellKey) String() string {
	return keyutil.HashKey("heatmap-cell-", strconv.FormatUint(k.epoch, 10), k.date)
}

type monthLabel struct {
	text  string
	left  float32
	width float32
}

// String returns the compact key shown in the automation tree.
func (m monthLabel) String() string {
	// Adding zero gives both signs of zero the same spelling, as in Go equality.
	return keyutil.HashKey("heatmap-month-", m.text, fmt.Sprintf("%g", m.left+0), fmt.Sprintf("%g", m.width+0))
}

type heatmapGeometry struct {
	cellSize     float32
	gap          float32
	pitch        float32
	offset       int
	columns      int
	firstDate    time.Time
	hasFirstDate bool
	rangeStart   string
	rangeEnd     string
}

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

func heatmapPalette(tok theme.Tokens, native *ui.Theme, accent s.Color) [5]s.Color {
	if native == nil {
		native = tok.Native
	}
	accent = paintutil.Color(native, accent)
	if !accent.IsSet() || accent.A == 0 {
		accent = paintutil.Color(native, tok.Status.Success.Mark)
	}
	base := paintutil.Color(native, tok.Surface.Subtle)
	weights := [4]float32{0.25, 0.50, 0.75, 1}
	switch {
	case tok.Traits.FlatRestingSurfaces:
		weights = [4]float32{0.44, 0.62, 0.80, 1}
	case tok.Mode == theme.AppearanceDark:
		weights = [4]float32{0.38, 0.58, 0.78, 1}
	}
	return [5]s.Color{
		base,
		base.Mix(accent, weights[0]),
		base.Mix(accent, weights[1]),
		base.Mix(accent, weights[2]),
		accent,
	}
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
	c               *ui.Context
	o               ActivityHeatmapOptions
	probe           *paintutil.HostProbe
	disabledSize    ui.Reader[ui.Size]
	tokens          ui.Reader[*theme.Tokens]
	reduced         ui.Reader[bool]
	interactivePace ui.Reader[motion.FramePace]
	rootEl          ui.Element
	bodyEl          ui.Element
	viewportEl      ui.Element
	areaEl          ui.Element
	rootInView      ui.Reader[bool]
	winHidden       ui.Reader[bool]
	winActive       ui.Reader[bool]
	scroll          *ui.ScrollState
	leaveGrace      *overlay.LeaveGrace

	readState func() *ActivityHeatmapState

	labelMemo *ui.Memo[string]

	unitMemo         *ui.Memo[string]
	readColor        func() s.Color
	readThresholds   func() [3]float64
	readCellSize     func() float32
	readWeekStartsOn func() time.Weekday
	readShowLegend   func() bool
	readOptDisabled  func() bool
	readLoading      func() bool
	readError        func() string
	ownDisabledMemo  *ui.Memo[bool]

	ownerEpochSig      *ui.Signal[uint64]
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

	owner        *ActivityHeatmapState
	ownerEpoch   uint64
	snapshot     *calendarSnapshot
	offset       int
	columns      int
	geometry     *ui.Memo[*heatmapGeometry]
	colors       [5]s.Color
	thresholds   [3]float64
	started      time.Time
	from, to     [366]s.Color
	initial      bool
	cellEls      map[string]ui.Element
	lastReadout  string
	pointerKnown bool
	pointerX     float32
	pointerY     float32
	waveCancel   func()
	waveAt       time.Time
	alive        bool
}

func (ctrl *heatmapController) currentState() *ActivityHeatmapState {
	return ctrl.readState()
}

func (ctrl *heatmapController) currentSnapshot() *calendarSnapshot {
	_ = ctrl.ownerEpochSig.Get()
	st := ctrl.currentState()
	if st == nil {
		return &emptySnapshot
	}
	snapSig, _ := st.ensureSignals()
	_ = snapSig.Get()
	return st.current()
}

func (ctrl *heatmapController) peekState() (st *ActivityHeatmapState) {
	readers.Untrack(func() { st = ctrl.readState() })
	return st
}

func (ctrl *heatmapController) isOwnDisabled() bool {
	return ctrl.readOptDisabled() || ctrl.readLoading() || ctrl.readError() != ""
}

func (ctrl *heatmapController) isDisabled() bool {
	return ctrl.disabledSize.Get().Width > 0 || ctrl.isOwnDisabled()
}

func (ctrl *heatmapController) peekDisabled() bool {
	return ctrl.probe.IsDisabledSync() || ui.Untrack(ctrl.isOwnDisabled)
}

func (ctrl *heatmapController) isReduced() bool {
	return ctrl.reduced.Get() || ctrl.isDisabled()
}

func (ctrl *heatmapController) isNumericReduced() bool {
	return ctrl.isReduced() || ctrl.winHidden.Get() || !ctrl.winActive.Get() || !ctrl.rootInView.Get()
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

func (ctrl *heatmapController) cancelWaveTimer() {
	if ctrl.waveCancel != nil {
		ctrl.waveCancel()
		ctrl.waveCancel = nil
		ctrl.waveAt = time.Time{}
	}
}

func (ctrl *heatmapController) scheduleWaveFrame(p *ui.Painter) {
	if !ctrl.alive || ctrl.peekDisabled() || ctrl.peekReduced() || ctrl.winHidden.Peek() || !ctrl.winActive.Peek() || !ctrl.rootInView.Peek() {
		ctrl.cancelWaveTimer()
		return
	}
	fps := ctrl.interactivePace.Peek().EffectiveFPS(p.Accelerated())
	if fps <= 0 {
		ctrl.cancelWaveTimer()
		p.AnimationFrame()
		return
	}
	delay := motion.FrameTimerDelay(float64(fps))
	at := p.Now().Add(delay)
	if ctrl.waveCancel != nil && !at.Before(ctrl.waveAt) {
		return
	}
	ctrl.cancelWaveTimer()
	ctrl.waveAt = at
	ctrl.waveCancel = ctrl.c.After(delay, func() {
		ctrl.waveCancel = nil
		ctrl.waveAt = time.Time{}
		if ctrl.alive && !ctrl.peekDisabled() && !ctrl.peekReduced() && !ctrl.winHidden.Peek() && ctrl.winActive.Peek() && ctrl.rootInView.Peek() {
			ctrl.repaintCells()
		}
	})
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

func (ctrl *heatmapController) adoptWave(snapshot *calendarSnapshot, offset, columns int, colors [5]s.Color, thresholds [3]float64, now time.Time, reduced bool) {
	if ctrl.snapshot == snapshot && ctrl.offset == offset && ctrl.colors == colors && ctrl.thresholds == thresholds {
		if reduced {
			ctrl.started = now.Add(-heatmapSweep)
			ctrl.cancelWaveTimer()
		}
		return
	}
	var from, to [366]s.Color
	shift := 0
	var previous []calendarDay
	if ctrl.snapshot != nil {
		previous = ctrl.snapshot.days
	}
	if len(previous) > 0 && len(snapshot.days) > 0 {
		shift = int(math.Round(snapshot.days[0].date.Sub(previous[0].date).Hours() / 24))
	}
	for i, day := range snapshot.days {
		from[i] = colors[0]
		// Overlap is by civil date. Sample the old wave where that date was painted.
		if old := i + shift; old >= 0 && old < len(previous) {
			progress := heatmapProgress(now, ctrl.started, (ctrl.offset+old)/7, ctrl.columns, reduced)
			from[i] = ctrl.from[old].Mix(ctrl.to[old], progress)
		}
		to[i] = colors[heatmapLevel(day.Value, thresholds)]
	}
	ctrl.from, ctrl.to = from, to
	ctrl.initial = len(previous) == 0
	ctrl.snapshot, ctrl.offset, ctrl.columns = snapshot, offset, columns
	ctrl.colors, ctrl.thresholds = colors, thresholds
	if reduced {
		ctrl.started = now.Add(-heatmapSweep)
		ctrl.cancelWaveTimer()
	} else {
		ctrl.started = now
	}
	ctrl.repaintCells()
}

func (ctrl *heatmapController) moveWeek(epoch uint64, date string, delta int) {
	if !ctrl.alive || ctrl.ownerEpoch != epoch || ctrl.peekDisabled() {
		return
	}
	st := ctrl.peekState()
	if st == nil || st != ctrl.owner {
		return
	}
	snap := st.current()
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
		el.Focus()
	}
}

func (ctrl *heatmapController) setCellHover(epoch uint64, date string, in bool) {
	if !ctrl.alive || ctrl.ownerEpoch != epoch {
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
		myEpoch := epoch
		ctrl.leaveGrace.Start(overlay.HoverPreviewCloseDelay, func() {
			if ctrl.alive && ctrl.ownerEpoch == myEpoch && ctrl.hoveredDateSig.Peek() == "" {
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
// Passing a nil state with nil StateFunc returns a zero Element.
func ActivityHeatmap(st *ActivityHeatmapState, o ActivityHeatmapOptions) ui.Element {
	if st == nil && o.StateFunc == nil {
		return ui.Element{}
	}

	c := ui.Current()
	interactivePace := motion.PaceOf(motion.CadenceInteractive)
	reduced := mount.LiveReduced(o.ReduceMotion, o.ReduceMotionFunc)
	readState := readers.Live(st, o.StateFunc)
	readLabel := readers.Live(o.Label, o.LabelFunc)
	readUnit := readers.Live(o.Unit, o.UnitFunc)
	readColor := readers.Live(o.Color, o.ColorFunc)
	readThresholds := readers.Live(o.Thresholds, o.ThresholdsFunc)
	readCellSize := func() float32 { return normalizeCellSize(readers.Resolve(o.CellSize, o.CellSizeFunc)) }
	readWeekStartsOn := func() time.Weekday { return normalizeWeekStart(readers.Resolve(o.WeekStartsOn, o.WeekStartsOnFunc)) }
	readShowLegend := readers.Live(o.ShowLegend, o.ShowLegendFunc)
	readOptDisabled := readers.Live(o.Disabled, o.DisabledFunc)
	readLoading := readers.Live(o.Loading, o.LoadingFunc)
	readError := readers.Live(o.Error, o.ErrorFunc)

	root := ui.Column().
		Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceControl)).
		Role(ui.RoleGroup)
	var labelMemo *ui.Memo[string]
	if o.LabelFunc != nil {
		labelMemo = ui.NewMemo(readLabel)
		root.Label(labelMemo)
	} else if o.Label != "" {
		root.Label(o.Label)
	}
	var unitMemo *ui.Memo[string]
	if o.UnitFunc != nil {
		unitMemo = ui.NewMemo(readUnit)
	}
	if o.LoadingFunc != nil {
		root.Busy(ui.NewMemo(readLoading))
	} else if o.Loading {
		root.Busy(true)
	}

	rootInView := root.InView(ui.InViewOptions{})
	probe := paintutil.NewHostProbe(false, nil, nil)
	probe.Attach(root)
	// Layout must stop a running wave before the next frame is scheduled.
	indicator, _ := paintutil.PassiveCanvas(root, paintutil.WatchDisabledStyle)
	hasDynDisabled := o.DisabledFunc != nil || o.LoadingFunc != nil || o.ErrorFunc != nil

	ctrl := &heatmapController{
		c:               c,
		o:               o,
		probe:           probe,
		disabledSize:    indicator.Size(),
		tokens:          probe.Tokens(),
		reduced:         reduced,
		interactivePace: interactivePace,
		rootEl:          root,
		rootInView:      rootInView,
		winHidden:       c.WindowHidden(),
		winActive:       c.WindowActive(),
		scroll:          ui.NewScrollState(),
		leaveGrace:      overlay.NewLeaveGrace(),
		readState:       readState,

		labelMemo: labelMemo,

		unitMemo:         unitMemo,
		readColor:        readColor,
		readThresholds:   readThresholds,
		readCellSize:     readCellSize,
		readWeekStartsOn: readWeekStartsOn,
		readShowLegend:   readShowLegend,
		readOptDisabled:  readOptDisabled,
		readLoading:      readLoading,
		readError:        readError,

		ownerEpochSig:      ui.NewSignal(uint64(1)).OwnedWrite(),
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
		ownerEpoch:         1,
		cellEls:            make(map[string]ui.Element, 64),
		alive:              true,
	}
	if hasDynDisabled {
		ctrl.ownDisabledMemo = ui.NewMemo(ctrl.isOwnDisabled)
	}
	for i := range ctrl.levelOnSigs {
		ctrl.levelOnSigs[i] = ui.NewSignal(false).OwnedWrite()
	}

	ui.OnCleanup(func() {
		ctrl.alive = false
		ctrl.cancelWaveTimer()
		ctrl.leaveGrace.Reset()
		ctrl.exitOpacity.Stop()
		clear(ctrl.cellEls)
	})
	// Prime the window's held-key watcher so passive Escape observation in the
	// floating readout works on the first Escape press without consuming window
	// shortcuts owned by the host.
	readers.Untrack(func() { c.KeysDown() })

	ctrl.geometry = ui.NewMemoFunc(func() *heatmapGeometry {
		snap := ctrl.currentSnapshot()
		cs := ctrl.readCellSize()
		gap := max(float32(3), cs/6)
		pitch := cs + gap
		week := ctrl.readWeekStartsOn()
		g := &heatmapGeometry{
			cellSize: cs,
			gap:      gap,
			pitch:    pitch,
			columns:  1,
		}
		if len(snap.days) > 0 {
			g.firstDate = snap.days[0].date
			g.hasFirstDate = true
			g.rangeStart = snap.days[0].Date
			g.rangeEnd = snap.days[len(snap.days)-1].Date
			g.offset = (int(g.firstDate.Weekday()) - int(week) + 7) % 7
			g.columns = (g.offset + len(snap.days) + 6) / 7
		}
		return g
	}, func(a, b *heatmapGeometry) bool { return *a == *b })

	type waveDeps struct {
		owner *ActivityHeatmapState
		snap  *calendarSnapshot
		*heatmapGeometry
		colors     [5]s.Color
		thresholds [3]float64
		reduced    bool
		disabled   bool // inherited from the host
		winHidden  bool
		winActive  bool
		inView     bool
	}
	readers.WatchSnapshot(func() waveDeps {
		snap := ctrl.currentSnapshot()
		tok := ctrl.tokens.Get()
		return waveDeps{
			owner:           ctrl.currentState(),
			snap:            snap,
			heatmapGeometry: ctrl.geometry.Get(),
			colors:          heatmapPalette(*tok, tok.Native, ctrl.readColor()),
			thresholds:      heatmapScale(snap.summary.Peak.Value, ctrl.readThresholds()),
			reduced:         ctrl.reduced.Get() || ctrl.isOwnDisabled(),
			disabled:        ctrl.disabledSize.Get().Width > 0,
			winHidden:       ctrl.winHidden.Get(),
			winActive:       ctrl.winActive.Get(),
			inView:          ctrl.rootInView.Get(),
		}
	}, func(next, prev waveDeps) {
		if !ctrl.alive {
			return
		}
		waveInitialized := prev.heatmapGeometry != nil
		if !waveInitialized {
			ctrl.owner = next.owner
		}
		ownerChanged := next.owner != ctrl.owner
		becameEmpty := len(next.snap.days) == 0 && ctrl.snapshot != next.snap && ctrl.snapshot != &emptySnapshot
		if ownerChanged || becameEmpty {
			ctrl.resetReadoutImmediate()
			ctrl.hoveredDateSig.Set("")
			ctrl.focusedDateSig.Set("")
			ctrl.dismissedSig.Set("")
			ctrl.keyboardReadoutSig.Set(false)
			ctrl.readoutBlockedSig.Set(false)
			ctrl.resetLegend()
			if ownerChanged {
				ctrl.owner = next.owner
				ctrl.ownerEpoch++
				ctrl.ownerEpochSig.Set(ctrl.ownerEpoch)
				ctrl.scroll.ScrollTo(0, 0)
			}
			ctrl.snapshot = &emptySnapshot
			ctrl.offset = 0
			ctrl.columns = 1
		}

		// Preserve scroll anchor proportionally when CellSize changes while scrolled.
		if waveInitialized && !ownerChanged && prev.pitch > 0 && prev.pitch != next.pitch && ctrl.scroll.MaxX() > 0 && ctrl.viewportEl.Valid() {
			viewW := ctrl.viewportEl.Size().Peek().Width
			contentW := float32(next.columns) * next.pitch
			curX := ctrl.scroll.X()
			curMaxX := ctrl.scroll.MaxX()
			if curMaxX-curX <= prev.gap+0.01 {
				ctrl.scroll.ScrollTo(max(0, contentW-viewW), 0)
			} else {
				ctrl.scroll.ScrollTo(curX*next.pitch/prev.pitch, 0)
			}
		}

		layoutChanged := waveInitialized && !ownerChanged &&
			(prev.pitch != next.pitch || prev.offset != next.offset || prev.rangeStart != next.rangeStart || prev.rangeEnd != next.rangeEnd)

		snapNow := c.Now()
		snapWave := next.reduced || next.disabled || next.winHidden || !next.winActive || (waveInitialized && !next.inView)
		if snapWave || len(next.snap.days) == 0 {
			ctrl.cancelWaveTimer()
		}
		ctrl.adoptWave(next.snap, next.offset, next.columns, next.colors, next.thresholds, snapNow, snapWave)
		// An inherited change has already painted every cell with the new
		// native state by the time Size reports it.
		if waveInitialized && next.disabled == prev.disabled && (next.reduced != prev.reduced ||
			next.winHidden != prev.winHidden || next.winActive != prev.winActive || next.inView != prev.inView) {
			ctrl.repaintCells()
		}

		if layoutChanged {
			if foc := ctrl.focusedDateSig.Peek(); foc != "" {
				if el, ok := ctrl.cellEls[foc]; ok && el.Valid() {
					el.ScrollIntoView(ui.ScrollIntoViewOptions{})
				}
			}
		}
	})

	// Repaint cells when legend highlight or selection changes.
	readers.WatchSnapshot(func() [2]uint64 {
		h := uint64(ctrl.highlightSig.Get())
		var selV uint64
		if st := ctrl.currentState(); st != nil {
			_, selSig := st.ensureSignals()
			selV = selSig.Get()
		}
		return [2]uint64{h, selV}
	}, func(_, _ [2]uint64) {
		if ctrl.alive {
			ctrl.repaintCells()
		}
	})

	// Manage readout availability, leave-grace clearing, and exit-fade lifecycle.
	type readoutWatchSnap struct {
		avail     bool
		active    string
		dismissed string
		reduced   bool
		settled   bool
		opacity   float32
		epoch     uint64
	}
	readoutWasShowing := false
	readers.WatchSnapshot(func() readoutWatchSnap {
		snap := ctrl.currentSnapshot()
		avail := ctrl.readoutAvailable()
		active := ctrl.activeReadoutDate(snap)
		dismissed := ctrl.dismissedSig.Get()
		red := ctrl.isReduced()
		settled := ctrl.exitOpacity.Settled()
		op := ctrl.exitOpacity.Peek()
		epoch := ctrl.ownerEpochSig.Get()
		return readoutWatchSnap{
			avail:     avail,
			active:    active,
			dismissed: dismissed,
			reduced:   red,
			settled:   settled,
			opacity:   op,
			epoch:     epoch,
		}
	}, func(next, prev readoutWatchSnap) {
		if !ctrl.alive {
			return
		}
		if next.epoch != prev.epoch {
			readoutWasShowing = false
			ctrl.lastReadout = ""
			ctrl.resetReadoutImmediate()
			return
		}
		if !next.avail {
			readoutWasShowing = false
			ctrl.lastReadout = ""
			ctrl.resetReadoutImmediate()
			ctrl.readoutBlockedSig.Set(true)
			ctrl.keyboardReadoutSig.Set(false)
			return
		}
		if next.active != ctrl.lastReadout {
			if next.active != "" && ctrl.dismissedSig.Peek() != "" && ctrl.dismissedSig.Peek() != next.active {
				ctrl.dismissedSig.Set("")
			}
			ctrl.lastReadout = next.active
		}

		if next.active != "" {
			readoutWasShowing = true
			ctrl.readoutLastDateSig.Set(next.active)
			ctrl.overlayAliveSig.Set(true)
			if ctrl.exitOpacity.Peek() != 1 || !ui.Untrack(ctrl.exitOpacity.Settled) {
				ctrl.exitOpacity.Jump(1)
				ctrl.exitOpacity.Stop()
			}
			return
		}

		if readoutWasShowing {
			readoutWasShowing = false
			if !next.reduced && next.dismissed == "" && !ctrl.readoutBlockedSig.Peek() {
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
			if next.reduced || next.dismissed != "" || ctrl.readoutBlockedSig.Peek() {
				ctrl.resetReadoutImmediate()
			} else if next.settled && next.opacity <= 0.001 {
				ctrl.overlayAliveSig.Set(false)
			}
		}
	})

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
			renderHeatmapHeader(ctrl)

			hasDays := ui.NewMemo(func() bool {
				return len(ctrl.currentSnapshot().days) > 0
			})

			ui.Show(func() bool { return !hasDays.Get() }, func() {
				ui.Text(func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "heatmapEmpty", nil)
				}).Style(s.Dynamic(func() s.Attr {
					tok := ctrl.tokens.Get()
					return s.Of(
						s.FontSize(tok.Typography.Body),
						s.TextColor(tok.Text.Muted),
						s.Padding(theme.SpaceSection, 0),
					)
				}))
			})

			ui.Show(hasDays, func() {
				renderHeatmapGrid(ctrl)
			})

			ui.Show(func() bool { return hasDays.Get() && ctrl.readShowLegend() }, func() {
				renderHeatmapLegend(ctrl)
			})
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
		ctrl.bodyEl = body

		// Floating readout overlay mounted strictly while active or fading out.
		renderHeatmapReadout(ctrl)
	})

	return root
}

func renderHeatmapHeader(ctrl *heatmapController) {
	c := ctrl.c
	hasDays := ui.NewMemo(func() bool {
		return len(ctrl.currentSnapshot().days) > 0
	})

	ui.Show(hasDays, func() {
		ui.Row().Style(
			s.Wrap(true),
			s.MinHeight(24),
			s.Gap(theme.SpaceInline),
			s.Align(s.Center),
		).Children(func() {
			// Key by ownerEpoch so switching chart owners starts a fresh numeric baseline.
			ui.For(func() []string {
				return []string{strconv.FormatUint(ctrl.ownerEpochSig.Get(), 10)}
			}, func(k string) string { return k }, func(string) {
				format := ctrl.o.FormatValue
				if format == nil {
					format = func(value float64) string { return fmt.Sprintf("%g", value) }
				}
				mountTotal := func() {
					motion.NumericText(
						func() string { return format(ctrl.currentSnapshot().summary.Total) },
						func() float64 { return ctrl.currentSnapshot().summary.Total },
						motion.NumericOptions{
							Animation:            &ui.Animation{Duration: 350 * time.Millisecond},
							InheritFontFeatures:  true,
							AnimateFormatChanges: true,
						},
					).Style(s.Dynamic(func() s.Attr {
						tok := ctrl.tokens.Get()
						return s.Of(
							s.NoWrap(true),
							s.FontSize(tok.Typography.Section),
							s.FontWeight(s.Semibold),
							s.TextColor(tok.Text.Primary),
						)
					}))
				}
				if ctrl.o.ReduceMotion || ctrl.o.ReduceMotionFunc != nil {
					theme.WithReducedMotion(ctrl.reduced, mountTotal)
				} else {
					mountTotal()
				}
			})

			var unitText ui.Element
			if ctrl.unitMemo != nil {
				unitText = ui.Text(ctrl.unitMemo)
			} else {
				unitText = ui.Text(ctrl.o.Unit)
			}
			unitText.Style(s.Dynamic(func() s.Attr {
				tok := ctrl.tokens.Get()
				return s.Of(
					s.FontSize(tok.Typography.Body),
					s.TextColor(tok.Text.Muted),
				)
			}))
		})
	})

	// Reserve one line for status or the floating readout, keeping the calendar still.
	statusText := ui.NewMemo(func() string {
		if errText := ctrl.readError(); errText != "" {
			return errText
		}
		if ctrl.readLoading() {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "heatmapLoading", nil)
		}
		return ""
	})
	ui.Text(statusText).
		Tooltip(statusText).
		Style(s.Dynamic(func() s.Attr {
			tok := ctrl.tokens.Get()
			col := tok.Text.Muted
			if ctrl.readError() != "" {
				col = tok.Status.Danger.Text
			}
			return s.Of(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Height(18),
				s.MaxLines(1),
				s.FontSize(tok.Typography.Caption),
				s.TextColor(col),
			)
		}))
}

func renderHeatmapGrid(ctrl *heatmapController) {
	c := ctrl.c

	geomMemo := ctrl.geometry
	type weekdayLayout struct {
		labels [7]string
		width  float32
	}
	weekdaysMemo := ui.NewMemoFunc(func() *weekdayLayout {
		g := geomMemo.Get()
		tok := ctrl.tokens.Get()
		locale := i18n.ResolveLocaleIn(c)
		week := ctrl.readWeekStartsOn()
		skeleton := "EEE"
		if i18n.IsChineseLocale(locale) {
			skeleton = "EEEEE"
		}
		out := &weekdayLayout{width: 22}
		if !g.hasFirstDate {
			return out
		}
		for _, day := range [...]time.Weekday{time.Monday, time.Wednesday, time.Friday} {
			row := (int(day) - int(week) + 7) % 7
			label, width := heatmapDateLabel(c, tok, g.firstDate.AddDate(0, 0, row-g.offset), locale, skeleton)
			out.labels[row] = label
			out.width = max(out.width, width)
		}
		return out
	}, func(a, b *weekdayLayout) bool { return *a == *b })

	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Start),
		s.Gap(theme.SpaceControl),
	).Children(func() {
		// Fixed weekday column beside the horizontal scroll viewport.
		ui.Box().Style(s.Dynamic(func() s.Attr {
			g := geomMemo.Get()
			wl := weekdaysMemo.Get()
			return s.Of(
				s.Width(wl.width),
				s.NoShrink(true),
				s.Height(7*g.pitch),
				s.Margin(18+theme.SpaceInline, 0, 0, 0),
			)
		})).Children(func() {
			for row := 0; row < 7; row++ {
				r := row
				ui.Row().
					Hidden(func() bool { return weekdaysMemo.Get().labels[r] == "" }).
					Style(s.Dynamic(func() s.Attr {
						g := geomMemo.Get()
						return s.Of(
							s.Position(s.Absolute),
							s.InsetStart(0),
							s.Top(float32(r)*g.pitch),
							s.Height(g.cellSize),
							s.Align(s.Center),
						)
					})).
					Children(func() {
						ui.Text(func() string { return weekdaysMemo.Get().labels[r] }).Style(s.Dynamic(func() s.Attr {
							tok := ctrl.tokens.Get()
							return s.Of(
								s.FontSize(tok.Typography.Caption),
								s.TextColor(tok.Text.Muted),
								s.NoWrap(true),
							)
						}))
					})
			}
		})

		viewport := ui.ScrollView().
			Style(s.Overflow(s.ScrollX), s.Grow(1), s.MinWidth(0)).
			TrackScroll(ctrl.scroll)
		ctrl.viewportEl = viewport
		vpSize := viewport.Size()

		contentWidthMemo := ui.NewMemo(func() float32 {
			g := geomMemo.Get()
			tok := ctrl.tokens.Get()
			locale := i18n.ResolveLocaleIn(c)
			width := float32(g.columns) * g.pitch
			if !g.hasFirstDate {
				return width
			}
			_, firstWidth := heatmapDateLabel(c, tok, g.firstDate, locale, "MMM")
			return max(width, firstWidth)
		})

		type monthRows struct {
			keys   []string
			labels map[string]monthLabel
		}
		monthsMemo := ui.NewMemoFunc(func() *monthRows {
			snap := ctrl.currentSnapshot()
			if len(snap.days) == 0 {
				return &monthRows{}
			}
			g := geomMemo.Get()
			tok := ctrl.tokens.Get()
			locale := i18n.ResolveLocaleIn(c)
			contentW := contentWidthMemo.Get()

			var out []monthLabel
			firstLabel, firstWidth := heatmapDateLabel(c, tok, snap.days[0].date, locale, "MMM")
			out = append(out, monthLabel{text: firstLabel, left: 0, width: firstWidth})
			labelEnd := firstWidth
			for i, day := range snap.days[1:] {
				left := float32((g.offset+i+1)/7) * g.pitch
				if day.date.Day() != 1 || left < labelEnd+theme.SpaceInline {
					continue
				}
				label, labelW := heatmapDateLabel(c, tok, day.date, locale, "MMM")
				if left+labelW <= contentW {
					out = append(out, monthLabel{text: label, left: left, width: labelW})
					labelEnd = left + labelW
				}
			}
			rows := &monthRows{keys: make([]string, len(out)), labels: make(map[string]monthLabel, len(out))}
			for i, m := range out {
				key := m.String()
				rows.keys[i], rows.labels[key] = key, m
			}
			return rows
		}, func(a, b *monthRows) bool { return slices.Equal(a.keys, b.keys) })

		viewport.Children(func() {
			ui.Column().Style(s.Dynamic(func() s.Attr {
				tok := ctrl.tokens.Get()
				sbW := float32(8)
				if tok.Native != nil && tok.Native.ScrollbarWidth > 0 {
					sbW = tok.Native.ScrollbarWidth
				} else {
					readers.Untrack(func() {
						if nt := c.Theme(); nt != nil && nt.ScrollbarWidth > 0 {
							sbW = nt.ScrollbarWidth
						}
					})
				}
				return s.Of(
					s.Width(contentWidthMemo.Get()),
					s.NoShrink(true),
					s.Gap(theme.SpaceInline),
					s.Padding(0, 0, sbW+theme.SpaceInline, 0),
				)
			})).Children(func() {
				// Month headers strip. All snapshot month labels stay mounted so scrolling
				// never incurs node creation or 1-frame layout lag; partially-cropped labels
				// across viewport edges are hidden so a truncated month number cannot be misread.
				ui.Box().Style(s.Dynamic(func() s.Attr {
					return s.Of(s.Width(contentWidthMemo.Get()), s.Height(18))
				})).Children(func() {
					ui.For(func() []string { return monthsMemo.Get().keys }, func(k string) string { return k }, func(key string) {
						label := monthsMemo.Peek().labels[key]
						ui.Text(label.text).
							Hidden(func() bool {
								viewW := vpSize.Get().Width
								if viewW <= 0 {
									return false
								}
								scrollX := ctrl.scroll.X()
								leftCropped := label.left < scrollX && label.left+label.width > scrollX
								rightCropped := label.left < scrollX+viewW && label.left+label.width > scrollX+viewW
								return leftCropped || rightCropped
							}).
							Style(
								s.Position(s.Absolute),
								s.Left(label.left),
								s.Top(0),
								s.NoWrap(true),
								paintutil.Caption(ctrl.tokens),
							)
					})
				})

				// Calendar cell plot area.
				type dayRows struct {
					keys  []string
					cells map[string]cellKey
				}
				days := ui.NewMemoFunc(func() *dayRows {
					snap := ctrl.currentSnapshot()
					epoch := ctrl.ownerEpochSig.Get()
					rows := &dayRows{keys: make([]string, len(snap.days)), cells: make(map[string]cellKey, len(snap.days))}
					for i, d := range snap.days {
						cell := cellKey{epoch: epoch, date: d.Date}
						key := cell.String()
						rows.keys[i], rows.cells[key] = key, cell
					}
					return rows
				}, func(a, b *dayRows) bool { return slices.Equal(a.keys, b.keys) })

				plot := chart.Plot(chart.Axes{}, func(area ui.Element) {
					ctrl.areaEl = area
					area.FocusGroup(ui.Vertical)
					if ctrl.labelMemo != nil {
						area.Label(ctrl.labelMemo)
					} else if ctrl.o.Label != "" {
						area.Label(ctrl.o.Label)
					}

					ui.For(func() []string { return days.Get().keys }, func(k string) string { return k }, func(key string) {
						k := days.Peek().cells[key]
						renderHeatmapCell(ctrl, geomMemo, k)
					})
				})
				plot.Style(s.Dynamic(func() s.Attr {
					g := geomMemo.Get()
					return s.Of(
						s.Width(float32(g.columns)*g.pitch),
						s.Height(7*g.pitch),
					)
				}))
			})
		})
	})
}

func renderHeatmapCell(ctrl *heatmapController, geomMemo *ui.Memo[*heatmapGeometry], k cellKey) {
	c := ctrl.c
	date := k.date
	myEpoch := k.epoch

	mark := ui.Box().Style(s.Dynamic(func() s.Attr {
		snap := ctrl.currentSnapshot()
		idx, ok := snap.dayIndex(date)
		if !ok {
			return s.Attr{}
		}
		g := geomMemo.Get()
		col, row := (g.offset+idx)/7, (g.offset+idx)%7
		return s.Of(
			// Weeks share the month labels' physical axis and arrow-key order.
			s.Attach(s.AnchorTopLeft, s.AnchorTopLeft),
			s.Margin(float32(row)*g.pitch, 0, 0, float32(col)*g.pitch),
			s.Width(g.cellSize),
			s.Height(g.cellSize),
		)
	}))

	mark.Children(func() {
		var hovered, pressed bool

		cell := ui.ButtonBase().
			Label(func() string {
				snap := ctrl.currentSnapshot()
				if idx, ok := snap.dayIndex(date); ok {
					return snap.days[idx].Label
				}
				return date
			}).
			Description(func() string {
				_ = ctrl.ownerEpochSig.Get()
				st := ctrl.currentState()
				if st == nil {
					return ""
				}
				_, selSig := st.ensureSignals()
				_ = selSig.Get()
				if st.Selected == date {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "heatmapSelected", nil)
				}
				return ""
			}).
			Style(s.Dynamic(func() s.Attr {
				tok := ctrl.tokens.Get()
				g := geomMemo.Get()
				radius := min(tok.Radius.Control, g.cellSize*2/9)
				return s.Of(
					s.Size(s.Fill),
					s.Padding(0),
					s.Radius(radius),
				)
			}))
		if ctrl.ownDisabledMemo != nil {
			cell.Disabled(ctrl.ownDisabledMemo)
		} else if ctrl.isOwnDisabled() {
			cell.Disabled(true)
		}

		ctrl.cellEls[date] = cell
		ui.OnCleanup(func() {
			if cur, ok := ctrl.cellEls[date]; ok && cur == cell {
				delete(ctrl.cellEls, date)
			}
			if ctrl.hoveredDateSig.Peek() == date && ctrl.ownerEpoch == myEpoch {
				ctrl.hoveredDateSig.Set("")
			}
			if ctrl.focusedDateSig.Peek() == date && ctrl.ownerEpoch == myEpoch {
				ctrl.focusedDateSig.Set("")
			}
		})

		guard := mount.GuardPress(cell, ctrl.probe, nil, ctrl.isOwnDisabled)
		cell.OnClick(func() {
			if !guard.AllowClick() || !ctrl.alive || ctrl.ownerEpoch != myEpoch {
				return
			}
			st := ctrl.peekState()
			if st == nil || st != ctrl.owner {
				return
			}
			latest := st.current()
			idx, ok := latest.dayIndex(date)
			if !ok {
				return
			}
			current := latest.days[idx].HeatmapDay
			st.Selected = current.Date
			st.notifySelected()
			ctrl.dismissedSig.Set("")
			if ctrl.o.OnSelect != nil {
				ctrl.o.OnSelect(current)
			}
		})

		cell.OnShortcut(0, ui.KeyLeft, func() { ctrl.moveWeek(myEpoch, date, -7) })
		cell.OnShortcut(0, ui.KeyRight, func() { ctrl.moveWeek(myEpoch, date, 7) })
		cell.OnKey(func(k ui.KeyEvent) bool {
			if k.Key != ui.KeyEscape || k.Mods != 0 {
				return false
			}
			if !ctrl.alive || ctrl.ownerEpoch != myEpoch || !ctrl.overlayAliveSig.Peek() {
				return false
			}
			ctrl.dismissedSig.Set(date)
			ctrl.resetReadoutImmediate()
			return true
		})

		cell.OnHover(func(in bool) {
			hovered = in
			cell.Repaint()
			ctrl.setCellHover(myEpoch, date, in)
		})
		cell.OnPress(func(down bool) {
			pressed = down
			cell.Repaint()
		})

		readers.WatchSnapshot(func() [2]bool {
			return [2]bool{cell.Focused(), cell.FocusVisible()}
		}, func(next, prev [2]bool) {
			if !ctrl.alive || ctrl.ownerEpoch != myEpoch {
				return
			}
			if next[0] {
				ctrl.focusedDateSig.Set(date)
				if next[1] && ctrl.peekReadoutAvailable() {
					ctrl.keyboardReadoutSig.Set(true)
					ctrl.readoutBlockedSig.Set(false)
				}
			} else if ctrl.focusedDateSig.Peek() == date {
				ctrl.focusedDateSig.Set("")
			}
		})

		cell.Draw(func(p *ui.Painter, r ui.Rect) {
			if !paintutil.VisibleOverlap(r, p.Visible()) {
				return
			}
			st := ctrl.peekState()
			if st == nil {
				return
			}
			snap := st.current()
			idx, ok := snap.dayIndex(date)
			if !ok {
				return
			}
			tok := ctrl.tokens.Peek()
			pt := p.Theme()
			if pt != nil && ctrl.winActive.Peek() && tok != nil && tok.Native != nil && *pt != *tok.Native {
				tok = theme.TokensPtrFor(pt)
			}
			day := snap.days[idx]
			col := (ctrl.offset + idx) / 7
			effDisabled := p.Disabled() || ui.Untrack(ctrl.isOwnDisabled)
			effReduced := ctrl.reduced.Peek() || effDisabled || !ctrl.rootInView.Peek() || ctrl.winHidden.Peek() || !ctrl.winActive.Peek()
			progress := heatmapProgress(p.Now(), ctrl.started, col, ctrl.columns, effReduced)

			var color s.Color
			var limits [3]float64
			readers.Untrack(func() { color, limits = ctrl.readColor(), ctrl.readThresholds() })
			colors := heatmapPalette(*tok, pt, color)
			thresholds := heatmapScale(snap.summary.Peak.Value, limits)
			level := heatmapLevel(day.Value, thresholds)

			var fromCol, toCol s.Color
			if idx < len(ctrl.from) && ctrl.snapshot == snap {
				fromCol = paintutil.Color(pt, ctrl.from[idx])
				toCol = paintutil.Color(pt, ctrl.to[idx])
			} else {
				fromCol = paintutil.Color(pt, colors[level])
				toCol = fromCol
			}
			fill := fromCol.Mix(toCol, progress)

			base0 := paintutil.Color(pt, colors[0])
			highlight := ctrl.highlightSig.Peek()
			dimmed := highlight != 0 && highlight != level+1
			if dimmed {
				fill = base0.Mix(fill, 0.2)
			}
			if effDisabled {
				fill = base0.Mix(fill, 0.4)
			}
			focusColor := paintutil.Color(pt, tok.Focus.Ring)
			if pressed && !effDisabled {
				fill = fill.Mix(focusColor, 0.4)
			} else if hovered && !effDisabled {
				fill = fill.Mix(focusColor, 0.2)
			}
			if ctrl.initial && !effReduced {
				r.Y += (1 - progress) * 3
			}

			cs := geomMemo.Peek().cellSize
			radius := min(tok.Radius.Control, cs*2/9)
			p.Fill(r, fill, radius)

			selected := st.Selected == date
			oledZero := tok.Traits.StrokeElevation && level == 0
			if oledZero && !selected {
				outline := paintutil.Color(pt, tok.Border.Hairline)
				if dimmed {
					outline = base0.Mix(outline, 0.35)
				}
				if effDisabled {
					outline = base0.Mix(outline, 0.4)
				}
				p.Border(r, outline, theme.BorderWidthBase, radius)
			}
			if selected {
				// Selection stays inside the cell; native keyboard focus owns the outer ring.
				p.Border(r, paintutil.Color(pt, tok.Text.Primary), 1, radius)
			}
			if progress < 1 && !effDisabled && !effReduced && paintutil.PaintActive(c, r, p.Visible()) {
				ctrl.scheduleWaveFrame(p)
			}
		})
	})
}

func renderHeatmapReadout(ctrl *heatmapController) {
	c := ctrl.c
	winSize := c.Size()

	ui.Show(ctrl.overlayAliveSig, func() {
		ownerKey := "hm-readout-" + strconv.FormatUint(ctrl.rootEl.ID(), 10) + "-" + strconv.FormatUint(ctrl.ownerEpochSig.Peek(), 10)
		overlay.Owner(ownerKey, func(_ ui.Element) {
			// Passively observe unmodified Escape while a hover or leave-grace
			// readout is alive so Escape dismisses the readout without preempting
			// a focused editor, modal layer, or earlier host window Escape shortcut.
			escInitialized := false
			ui.Watch(func() bool {
				return c.KeyDown(ui.KeyEscape)
			}, func(down, prev bool) {
				if !escInitialized {
					escInitialized = true
					return
				}
				if !down || prev || !ctrl.alive {
					return
				}
				date := ctrl.readoutLastDateSig.Peek()
				if date == "" {
					date = ctrl.hoveredDateSig.Peek()
				}
				if date == "" {
					date = ctrl.graceDateSig.Peek()
				}
				c.Post(func() {
					if !ctrl.alive || ui.Untrack(func() bool { return c.Modifiers() != 0 }) {
						return
					}
					if date != "" {
						ctrl.dismissedSig.Set(date)
					}
					ctrl.resetReadoutImmediate()
				})
			})

			readLabel := func() string {
				snap := ctrl.currentSnapshot()
				date := ctrl.activeReadoutDate(snap)
				if date == "" {
					date = ctrl.readoutLastDateSig.Get()
				}
				if date == "" {
					return ""
				}
				if idx, ok := snap.dayIndex(date); ok {
					return snap.days[idx].Label
				}
				return ""
			}

			readHidden := func() bool {
				snap := ctrl.currentSnapshot()
				return ctrl.activeReadoutDate(snap) == ""
			}

			readout := ui.Text(readLabel).
				Role(ui.RoleTooltip).
				AccessHidden(readHidden).
				PassThrough(true).
				IgnoreInput(true)

			readout.MaterialFunc(func() ui.Material {
				return ctrl.tokens.Get().FloatingMaterial()
			})

			readout.Style(
				ui.LiveOpacity(ctrl.exitOpacity),
				s.Dynamic(func() s.Attr {
					snap := ctrl.currentSnapshot()
					tok := ctrl.tokens.Get()
					_ = winSize.Get()
					scrollX := ctrl.scroll.X()
					red := ctrl.isReduced()
					g := ctrl.geometry.Get()

					date := ctrl.activeReadoutDate(snap)
					if date == "" {
						date = ctrl.readoutLastDateSig.Get()
					}
					label := ""
					idx := -1
					if date != "" {
						if i, ok := snap.dayIndex(date); ok {
							idx = i
							label = snap.days[i].Label
						}
					}

					pitch, offset := g.pitch, g.offset

					var vpRect, areaRect ui.Rect
					if ctrl.viewportEl.Valid() {
						_ = ctrl.viewportEl.Size().Get()
						vpRect = ctrl.viewportEl.Bounds()
					}
					if ctrl.areaEl.Valid() {
						areaRect = ctrl.areaEl.Bounds()
					}
					viewW := vpRect.W
					maxTooltipW := float32(260)
					if viewW > 0 {
						maxTooltipW = min(maxTooltipW, max(60, viewW-2*theme.SpaceControl))
					}

					textW := c.ShapeText(label, s.FontSize(tok.Typography.Caption), 0).Width
					tooltipW := min(maxTooltipW, float32(math.Ceil(float64(textW)))+2*theme.SpaceControl+4)
					textH := c.ShapeText(label, s.FontSize(tok.Typography.Caption), max(1, tooltipW-2*theme.SpaceControl-2)).Height
					tooltipH := float32(math.Ceil(float64(textH))) + 2*theme.SpaceInline + 2

					col, row := 0, 0
					if idx >= 0 {
						col = (offset + idx) / 7
						row = (offset + idx) % 7
					}

					// Compute horizontal position inside the scroll viewport.
					minX := vpRect.X
					maxX := vpRect.X + max(0, viewW-tooltipW)
					centerX := areaRect.X + (float32(col)+0.5)*pitch
					if areaRect.W == 0 {
						centerX = vpRect.X - scrollX + (float32(col)+0.5)*pitch
					}
					tipLeft := max(minX, min(maxX, centerX-tooltipW/2))

					// Float above the months when there is vertical headroom, outside
					// the scroller's clip and all seven rows. Near the top viewport
					// edge, flip below the hovered cell so the readout never overlaps
					// month headers.
					monthsReserve := float32(18) + 2*theme.SpaceInline
					plotWinY := areaRect.Y
					flipBelow := plotWinY > 0 && plotWinY-monthsReserve < tooltipH
					var tipTop float32
					if flipBelow {
						tipTop = plotWinY + float32(row+1)*pitch + theme.SpaceInline
					} else {
						tipTop = plotWinY - monthsReserve - tooltipH
					}

					var animAttr s.Attr
					if !red {
						animAttr = ui.Animate(&ui.Transition{
							Position:  true,
							Animation: ui.Animation{Duration: theme.DurationNormal},
						})
					}

					return s.Of(
						s.Position(s.Absolute),
						s.Left(tipLeft),
						s.Top(tipTop),
						s.MaxWidth(maxTooltipW),
						s.MinWidth(0),
						s.MaxLines(2),
						s.FontSize(tok.Typography.Caption),
						s.TextColor(tok.Text.Primary),
						s.Background(tok.Surface.Overlay),
						s.Padding(theme.SpaceInline, theme.SpaceControl),
						s.Radius(tok.Radius.Control),
						s.BorderWidth(1),
						s.BorderColor(tok.Border.Floating),
						animAttr,
					)
				}),
			)
		})
	})
}

func renderHeatmapLegend(ctrl *heatmapController) {
	c := ctrl.c
	ui.Row().Style(
		s.Wrap(true),
		s.Gap(theme.SpaceMicro),
		s.Align(s.Center),
	).Children(func() {
		ui.Text(func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "heatmapLess", nil)
		}).Style(s.Dynamic(func() s.Attr {
			tok := ctrl.tokens.Get()
			return s.Of(
				s.FontSize(tok.Typography.Caption),
				s.TextColor(tok.Text.Muted),
				s.Margin(0, theme.SpaceMicro, 0, 0),
			)
		}))

		for lvl := 0; lvl < 5; lvl++ {
			level := lvl
			levelLabel := func() string {
				snap := ctrl.currentSnapshot()
				thresholds := heatmapScale(snap.summary.Peak.Value, ctrl.readThresholds())
				label := i18n.TextFor(i18n.ResolveLocaleIn(c), "heatmapLevel", map[string]any{"level": level})
				if level == 0 {
					return label + ": 0"
				}
				if level == 4 {
					return fmt.Sprintf("%s: > %g", label, thresholds[2])
				}
				return fmt.Sprintf("%s: ≤ %g", label, thresholds[level-1])
			}

			onSig := ctrl.levelOnSigs[level]
			btnStyle := button.Style{
				Variant:  button.Quiet,
				Size:     button.Compact,
				IconOnly: true,
			}
			b := button.ToggleButton(onSig, levelLabel, button.Options{
				Style: btnStyle,
				Content: func() {
					ui.Box().Style(s.Dynamic(func() s.Attr {
						tok := ctrl.tokens.Get()
						cs := ctrl.readCellSize()
						radius := min(tok.Radius.Control, cs*2/9)
						legendSize := min(float32(14), cs)
						colors := heatmapPalette(*tok, tok.Native, ctrl.readColor())
						var borderAttr s.Attr
						if tok.Traits.StrokeElevation && level == 0 {
							borderAttr = s.Of(
								s.BorderWidth(theme.BorderWidthBase),
								s.BorderColor(tok.Border.Hairline),
							)
						}
						return s.Of(
							s.Width(legendSize),
							s.Height(legendSize),
							s.Radius(min(tok.Radius.Small, radius)),
							s.Background(colors[level]),
							borderAttr,
						)
					}))
				},
			})
			if ctrl.ownDisabledMemo != nil {
				b.Disabled(ctrl.ownDisabledMemo.Get)
			} else if ctrl.isOwnDisabled() {
				b.Disabled(true)
			}
			b.Style(s.Width(22))
			b.OnChange(func() {
				if onSig.Peek() {
					ctrl.highlightSig.Set(level + 1)
					for j := range ctrl.levelOnSigs {
						if j != level && ctrl.levelOnSigs[j].Peek() {
							ctrl.levelOnSigs[j].Set(false)
						}
					}
				} else if ctrl.highlightSig.Peek() == level+1 {
					ctrl.highlightSig.Set(0)
				}
			})
		}

		ui.Text(func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "heatmapMore", nil)
		}).Style(s.Dynamic(func() s.Attr {
			tok := ctrl.tokens.Get()
			return s.Of(
				s.FontSize(tok.Typography.Caption),
				s.TextColor(tok.Text.Muted),
				s.Margin(0, 0, 0, theme.SpaceMicro),
			)
		}))
	})
}
