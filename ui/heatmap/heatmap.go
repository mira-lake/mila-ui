package heatmap

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	mygoi18n "github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ActivityHeatmapOptions controls a calendar chart. The host owns Label, Unit,
// snapshots and all selection effects. Color tints the four nonzero levels;
// zero uses the theme surface. Thresholds are three increasing positive upper
// bounds; an all-zero array selects quarters of the peak. Invalid arrays fall
// back to that automatic scale. Legend emphasis changes no underlying values.
type ActivityHeatmapOptions struct {
	Label, Unit string
	Color       ui.Color
	Thresholds  [3]float64
	// CellSize is the square side in DIPs, clamped to 9–32. Nonpositive or nonfinite uses 9.
	CellSize                           float32
	WeekStartsOn                       time.Weekday // Sunday (default) or Monday.
	ShowLegend, ReduceMotion, Disabled bool
	Loading                            bool
	Error                              string // A failed/loading read retains the previous visible snapshot.
	OnSelect                           func(HeatmapDay)
	// FormatValue formats the exact total before native digit transitions. Nil uses %g.
	FormatValue func(float64) string
}

const heatmapSweep = 600 * time.Millisecond

type heatmapMotion struct {
	snapshot           *calendarSnapshot
	offset, columns    int
	pitch, gap         float32
	colors             [5]ui.Color
	thresholds         [3]float64
	started            time.Time
	from, to           [366]ui.Color
	initial            bool
	weekTarget         string
	weekFocus          ui.Handle
	highlight          int // 0 means no emphasis; 1–5 name the five legend levels.
	dismissed          string
	scroll             ui.ScrollState
	lastReadout        string
	keyboardReadout    bool
	readoutBlocked     bool
	pointerKnown       bool
	pointerX, pointerY float32
	owner              *ActivityHeatmapState
	ownerEpoch         uint64
	graceDate          string
	leaveGrace         overlay.LeaveGrace
	readoutShowing     bool
	exitUntil          time.Time
}

func (m *heatmapMotion) moveWeek(s *ActivityHeatmapState, date string, delta int) {
	snapshot := s.current()
	if i, ok := snapshot.dayIndex(date); ok {
		m.weekTarget = snapshot.days[max(0, min(i+delta, len(snapshot.days)-1))].Date
	}
}

func (m *heatmapMotion) resetReadoutMotion() {
	m.graceDate = ""
	m.leaveGrace.Reset()
	m.readoutShowing = false
	m.exitUntil = time.Time{}
}

func heatmapReadoutOwnerKey(ownerID uint64, ownerEpoch uint64, reduced bool) string {
	return "hm-readout-" + strconv.FormatUint(ownerID, 10) + "-" + strconv.FormatUint(ownerEpoch, 10) + "-" + strconv.FormatBool(reduced)
}

func heatmapScale(peak float64, requested [3]float64) [3]float64 {
	valid := requested[0] > 0 && requested[0] < requested[1] && requested[1] < requested[2] && !math.IsInf(requested[2], 0)
	if valid {
		return requested
	}
	return [3]float64{peak / 4, peak / 2, peak * .75}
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
func heatmapPalette(tok theme.Tokens, accent ui.Color) [5]ui.Color {
	if accent.A == 0 {
		accent = tok.Status.Success.Mark
	}
	base := tok.Surface.Subtle
	weights := [4]float32{.25, .50, .75, 1}
	switch tok.Mode {
	case theme.AppearanceBlack:
		weights = [4]float32{.44, .62, .80, 1}
	case theme.AppearanceDark:
		weights = [4]float32{.38, .58, .78, 1}
	}
	return [5]ui.Color{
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

func (m *heatmapMotion) adopt(snapshot *calendarSnapshot, offset, columns int, colors [5]ui.Color, thresholds [3]float64, now time.Time, reduced bool) {
	if m.snapshot == snapshot && m.offset == offset && m.colors == colors && m.thresholds == thresholds {
		return
	}
	var from, to [366]ui.Color
	shift := 0
	previous := m.snapshot.days
	if len(previous) > 0 && len(snapshot.days) > 0 {
		shift = int(snapshot.days[0].date.Sub(previous[0].date) / (24 * time.Hour))
	}
	for i, day := range snapshot.days {
		from[i] = colors[0]
		// Overlap is by civil date. Sample the old wave where that date was painted.
		if old := i + shift; old >= 0 && old < len(previous) {
			progress := heatmapProgress(now, m.started, (m.offset+old)/7, m.columns, reduced)
			from[i] = m.from[old].Mix(m.to[old], progress)
		}
		to[i] = colors[heatmapLevel(day.Value, thresholds)]
	}
	m.from, m.to = from, to
	m.initial = len(previous) == 0
	m.snapshot, m.offset, m.columns = snapshot, offset, columns
	m.started, m.colors, m.thresholds = now, colors, thresholds
}

func heatmapDateLabel(c *ui.Context, tok theme.Tokens, date time.Time, locale, skeleton string) (string, float32) {
	label := mygoi18n.FormatDate(locale, date, mygoi18n.DateOptions{Skeleton: skeleton})
	width, _ := c.MeasureText(0, ui.Span{Text: label, Size: tok.Typography.Caption})
	return label, float32(math.Ceil(float64(width)))
}

type heatmapCellConfig struct {
	s               *ActivityHeatmapState
	o               ActivityHeatmapOptions
	tok             theme.Tokens
	animation       *heatmapMotion
	colors          [5]ui.Color
	thresholds      [3]float64
	columns         int
	invCols         float32
	cellFrac        float32
	radius          float32
	weekTarget      string
	selectedDesc    string
	disabled        bool
	reduced         bool
	layoutChanged   bool
	interactivePace motion.FramePace
	disabledWatch   paintutil.DisabledWatch
	lastDisabled    *bool
}

func renderHeatmapCell(
	c *ui.Context,
	cfg *heatmapCellConfig,
	i int,
	day calendarDay,
	col, row int,
	active, focusedDay *int,
) {
	date := day.Date
	c.Key(date)
	mark := chart.Rect(
		c,
		chart.Span{Lo: float32(col) * cfg.invCols, Hi: (float32(col) + cfg.cellFrac) * cfg.invCols},
		chart.Span{Lo: 1 - (float32(row)+cfg.cellFrac)/7, Hi: 1 - float32(row)/7},
	)
	mark.Children(func() {
		cell := ui.ButtonBase(c).Fill().Padding(0).Radius(cfg.radius).Label(day.Label).Disabled(cfg.disabled)
		// The shortcut's target may have moved to a different index by this build.
		if date == cfg.weekTarget && !cfg.disabled {
			cell.Bind(&cfg.animation.weekFocus)
			cfg.animation.weekFocus.Focus(c)
		}
		cell.OnClick(func() {
			if cfg.s == nil {
				return
			}
			latest := cfg.s.current()
			idx, ok := latest.dayIndex(date)
			if !ok {
				return
			}
			current := latest.days[idx].HeatmapDay
			cfg.s.Selected = current.Date
			cfg.animation.dismissed = ""
			if cfg.o.OnSelect != nil {
				cfg.o.OnSelect(current)
			}
		})
		cell.OnShortcut(0, ui.KeyLeft, func() { cfg.animation.moveWeek(cfg.s, date, -7) })
		cell.OnShortcut(0, ui.KeyRight, func() { cfg.animation.moveWeek(cfg.s, date, 7) })
		cell.OnShortcut(0, ui.KeyEscape, func() {
			cfg.animation.dismissed = date
			cfg.animation.resetReadoutMotion()
		})
		hovered, focused, pressed := cell.Hovered(), cell.Focused(), cell.Pressed()
		if focused {
			*focusedDay = i
			if cfg.layoutChanged {
				cell.ScrollIntoView()
			}
		}
		if hovered {
			*active = i
		}
		selected := cfg.s != nil && cfg.s.Selected == date
		if selected {
			cell.Description(cfg.selectedDesc)
		}
		level := heatmapLevel(day.Value, cfg.thresholds)
		focusColor := cfg.tok.Focus.Ring
		strokeColor := cfg.tok.Text.Primary
		oledZero := cfg.tok.Mode == theme.AppearanceBlack && level == 0
		zeroOutline := cfg.tok.Border.Hairline
		// Handle.Focus preserves pointer-origin focus visibility for week shortcuts.
		shortcutFocus := focused && cfg.animation.keyboardReadout && !cell.FocusVisible()
		cell.Draw(func(p *ui.Painter, r ui.Rect) {
			if !paintutil.VisibleOverlap(r, p.Visible()) {
				return
			}
			paintDisabled, _ := cfg.disabledWatch.Sample(c, cfg.lastDisabled)
			effDisabled := cfg.disabled || paintDisabled
			effReduced := cfg.reduced || paintDisabled
			progress := heatmapProgress(p.Now(), cfg.animation.started, col, cfg.columns, effReduced)
			fill := cfg.animation.from[i].Mix(cfg.animation.to[i], progress)
			dimmed := cfg.animation.highlight != 0 && cfg.animation.highlight != level+1
			if dimmed {
				fill = cfg.colors[0].Mix(fill, .2)
			}
			if effDisabled {
				fill = cfg.colors[0].Mix(fill, .4)
			}
			if pressed && !effDisabled {
				fill = fill.Mix(focusColor, .4)
			} else if hovered && !effDisabled {
				fill = fill.Mix(focusColor, .2)
			}
			if cfg.animation.initial && !effReduced {
				r.Y += (1 - progress) * 3
			}
			p.Fill(r, fill, cfg.radius)
			if oledZero && !selected {
				outline := zeroOutline
				if dimmed {
					outline = cfg.colors[0].Mix(outline, .35)
				}
				if effDisabled {
					outline = cfg.colors[0].Mix(outline, .4)
				}
				p.Stroke(r, outline, cfg.radius, theme.BorderWidthBase)
			}
			if selected {
				// Selection stays inside the cell; native keyboard focus owns the blue outer ring.
				p.Stroke(r, strokeColor, cfg.radius, 1)
			}
			if shortcutFocus && !effDisabled {
				p.FocusRing(r, [4]float32{cfg.radius, cfg.radius, cfg.radius, cfg.radius})
			}
			if progress < 1 && !effDisabled && paintutil.PaintActive(c, r, p.Visible()) {
				motion.RequestFrame(p, cfg.interactivePace)
			}
		})
	})
}

// ActivityHeatmap composes native chart marks, buttons, focus, scrolling and a
// single moving readout. Up/Down use the native roving focus group; Left/Right
// move a week, Home/End reach the range endpoints, Enter/Space select a date.
// Finite paint-only waves settle without rebuilding the view every frame.
func ActivityHeatmap(c *ui.Context, s *ActivityHeatmapState, o ActivityHeatmapOptions) ui.Element {
	if s == nil {
		return ui.Element{}
	}
	interactivePace := motion.PaceOf(c, motion.CadenceInteractive)
	tok := theme.TokensOf(c)
	scrollbarW := c.Theme().ScrollbarWidth
	cellSize := o.CellSize
	if cellSize <= 0 || math.IsNaN(float64(cellSize)) || math.IsInf(float64(cellSize), 0) {
		cellSize = 9
	}
	cellSize = max(9, min(32, cellSize))
	gap := max(3, cellSize/6)
	pitch := cellSize + gap
	radius := min(tok.Radius.Control, cellSize*2/9)
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).Label(o.Label).Role(ui.RoleGroup).Busy(o.Loading)
	disabledWatch := paintutil.BindDisabledWatch(c, root)
	lastDisabled := ui.Local(root, "disabled-watch", func() bool { return false })
	animation := ui.Local(root, "activity-heatmap", func() heatmapMotion { return heatmapMotion{} })
	disabled := root.IsDisabled() || o.Disabled || o.Loading || o.Error != ""
	windowHidden := c.WindowHidden()
	readoutAvailable := !windowHidden && !disabled && root.InView()
	snapshot := s.current()
	days := snapshot.days
	if animation.owner != s || (len(days) == 0 && animation.snapshot != snapshot) {
		nextEpoch := animation.ownerEpoch
		if animation.owner != s {
			nextEpoch++
		}
		animation.weekFocus.CancelFocus(c)
		// Keep the window's handle bindings across changes of chart owner.
		*animation = heatmapMotion{
			owner: s, ownerEpoch: nextEpoch, snapshot: &emptySnapshot,
			weekFocus: animation.weekFocus, scroll: ui.ScrollState{Handle: animation.scroll.Handle},
		}
	}
	weekTarget := animation.weekTarget
	animation.weekTarget = ""
	if !readoutAvailable || len(days) == 0 {
		animation.resetReadoutMotion()
	}
	if !readoutAvailable && animation.pointerKnown {
		animation.readoutBlocked = true
		animation.keyboardReadout = false
	}
	// Native input observation leaves focus-group keys and button activation intact.
	// Compare window positions so keyboard-driven scrolling is not a mouse move.
	x, y, _ := root.PointerPosition()
	x, y = root.LocalToWindow(x, y)
	if readoutAvailable && animation.pointerKnown && overlay.PointerMoved(x, y, animation.pointerX, animation.pointerY, 1e-3) {
		animation.keyboardReadout = false
		animation.readoutBlocked = false
	}
	if root.LayoutBounds().W > 0 {
		animation.pointerX, animation.pointerY, animation.pointerKnown = x, y, true
	}
	root.ObserveInput(func(ev ui.InputEvent) {
		if !readoutAvailable {
			return
		}
		switch ev.Kind {
		case ui.InputKeyDown, ui.InputKeyUp:
			animation.keyboardReadout = true
			animation.readoutBlocked = false
		case ui.InputPointerDown:
			animation.keyboardReadout = false
			animation.readoutBlocked = false
		}
	})
	reduced := motion.Reduced(c, o.ReduceMotion) || disabled
	colors := heatmapPalette(tok, o.Color)
	thresholds := heatmapScale(snapshot.summary.Peak.Value, o.Thresholds)
	week := o.WeekStartsOn
	if week != time.Monday {
		week = time.Sunday
	}
	offset, columns := 0, 1
	var first time.Time
	layoutChanged := animation.pitch != pitch
	if len(days) > 0 {
		first = days[0].date
		offset = (int(first.Weekday()) - int(week) + 7) % 7
		columns = (offset + len(days) + 6) / 7
		layoutChanged = layoutChanged || animation.offset != offset || !animation.snapshot.hasRange(days[0].Date, days[len(days)-1].Date)
	}
	previousPitch, previousGap := animation.pitch, animation.gap
	animation.pitch, animation.gap = pitch, gap
	animation.adopt(snapshot, offset, columns, colors, thresholds, c.Now(), reduced)
	if reduced {
		animation.started = c.Now().Add(-heatmapSweep)
	}
	root.Children(func() {
		renderHeatmapHeader(c, animation.ownerEpoch, o, snapshot, reduced, tok)
		if len(days) == 0 {
			ui.Text(c, i18n.Text(c, "heatmapEmpty", nil)).FontSize(tok.Typography.Body).TextColor(tok.Text.Muted).Padding(theme.SpaceSection, 0)
			return
		}
		// Only months and dates scroll. Weekday references remain beside the grid.
		locale := c.Locale()
		if locale == "" {
			locale = "zh-Hans"
		}
		weekdaySkeleton := "EEE"
		if strings.HasPrefix(locale, "zh") {
			weekdaySkeleton = "EEEEE"
		}
		var weekdayLabels [7]string
		weekdayWidth := float32(22)
		for _, day := range [...]time.Weekday{time.Monday, time.Wednesday, time.Friday} {
			row := (int(day) - int(week) + 7) % 7
			label, width := heatmapDateLabel(c, tok, first.AddDate(0, 0, row-offset), locale, weekdaySkeleton)
			weekdayLabels[row] = label
			weekdayWidth = max(weekdayWidth, width)
		}
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(theme.SpaceControl).Children(func() {
			renderHeatmapWeekdays(c, tok, weekdayLabels, weekdayWidth, pitch, cellSize)
			viewWidth := animation.scroll.Bounds(c).W
			width := float32(columns) * pitch
			firstLabel, firstWidth := heatmapDateLabel(c, tok, first, locale, "MMM")
			contentWidth := max(width, firstWidth)
			if previousPitch > 0 && previousPitch != pitch && animation.scroll.MaxX > 0 {
				// Preserve the visible weeks when an external size control takes focus.
				if animation.scroll.MaxX-animation.scroll.X <= previousGap+.01 {
					animation.scroll.X = max(0, contentWidth-viewWidth)
				} else {
					animation.scroll.X *= pitch / previousPitch
				}
			}
			viewport := ui.ScrollHorizontal(c.Key("hm-scroll-" + strconv.FormatUint(animation.ownerEpoch, 10))).Grow(1).MinWidth(0).TrackScroll(&animation.scroll)
			viewport.Children(func() {
				ui.Column(c).Width(contentWidth).Shrink(0).Gap(theme.SpaceInline).Padding(0, 0, scrollbarW+theme.SpaceInline, 0).Children(func() {
					renderHeatmapMonths(c, tok, days, locale, offset, pitch, viewWidth, animation.scroll.X, contentWidth, firstLabel, firstWidth)
					active, focusedDay := -1, -1
					selectedDesc := ""
					if s.Selected != "" {
						selectedDesc = i18n.Text(c, "heatmapSelected", nil)
					}
					cellCfg := heatmapCellConfig{
						s:               s,
						o:               o,
						tok:             tok,
						animation:       animation,
						colors:          colors,
						thresholds:      thresholds,
						columns:         columns,
						invCols:         1 / float32(columns),
						cellFrac:        cellSize / pitch,
						radius:          radius,
						weekTarget:      weekTarget,
						selectedDesc:    selectedDesc,
						disabled:        disabled,
						reduced:         reduced,
						layoutChanged:   layoutChanged,
						interactivePace: interactivePace,
						disabledWatch:   disabledWatch,
						lastDisabled:    lastDisabled,
					}
					chart.Plot(c, chart.Axes{}, func(area ui.Element) {
						area.FocusGroup(ui.Vertical).Label(o.Label)
						for i, day := range days {
							col, row := (offset+i)/7, (offset+i)%7
							renderHeatmapCell(c, &cellCfg, i, day, col, row, &active, &focusedDay)
						}
						animation.renderReadout(c, area, root.ID(), snapshot, active, focusedDay, offset, pitch, viewWidth, readoutAvailable, reduced, tok)
					}).Width(width).Height(7 * pitch)
				})
			})
		})
		if o.ShowLegend {
			renderHeatmapLegend(c, s, animation, colors, thresholds, cellSize, radius, o.Disabled, tok)
		}
	})
	return root
}

func renderHeatmapHeader(c *ui.Context, ownerEpoch uint64, o ActivityHeatmapOptions, snapshot *calendarSnapshot, reduced bool, tok theme.Tokens) {
	if len(snapshot.days) > 0 {
		ui.Row(c).Wrap().MinHeight(24).Gap(theme.SpaceInline).AlignItems(ui.Center).Children(func() {
			format := o.FormatValue
			if format == nil {
				format = func(value float64) string { return fmt.Sprintf("%g", value) }
			}
			motion.NumericText(c.Key("hm-total-"+strconv.FormatUint(ownerEpoch, 10)), format(snapshot.summary.Total), snapshot.summary.Total, motion.NumericOptions{
				Animation:            &ui.Animation{Duration: 350 * time.Millisecond},
				InheritFontFeatures:  true,
				AnimateFormatChanges: true,
				ReduceMotion:         reduced,
			}).NoWrap().FontSize(tok.Typography.Section).FontWeight(600).TextColor(tok.Text.Primary)
			ui.Text(c, o.Unit).FontSize(tok.Typography.Body).TextColor(tok.Text.Muted)
		})
	}
	// Reserve one line for status or the floating readout, keeping the calendar still.
	status, statusColor := "", tok.Text.Muted
	if o.Error != "" {
		status, statusColor = o.Error, tok.Status.Danger.Text
	} else if o.Loading {
		status = i18n.Text(c, "heatmapLoading", nil)
	}
	ui.Text(c, status).FillWidth().MinWidth(0).Height(18).MaxLines(1).FontSize(tok.Typography.Caption).TextColor(statusColor).Tooltip(status)
}

func renderHeatmapWeekdays(c *ui.Context, tok theme.Tokens, weekdayLabels [7]string, weekdayWidth, pitch, cellSize float32) {
	ui.Box(c).Width(weekdayWidth).Shrink(0).Height(7*pitch).Margin(18+theme.SpaceInline, 0, 0, 0).Children(func() {
		for row, label := range weekdayLabels {
			if label == "" {
				continue
			}
			ui.Row(c).Absolute().Left(0).Top(float32(row) * pitch).Height(cellSize).AlignItems(ui.Center).Children(func() {
				ui.Text(c, label).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).NoWrap()
			})
		}
	})
}

func renderHeatmapMonths(c *ui.Context, tok theme.Tokens, days []calendarDay, locale string, offset int, pitch, viewWidth, scrollX, contentWidth float32, firstLabel string, firstWidth float32) {
	months := ui.Box(c).Width(contentWidth).Height(18)
	months.Children(func() {
		showLabel := func(label string, left, labelWidth float32) {
			// Cropping a month number can make it look like a different month.
			if viewWidth > 0 && (left < scrollX || left+labelWidth > scrollX+viewWidth) {
				return
			}
			ui.Text(c, label).Absolute().Left(left).Top(0).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).NoWrap()
		}
		showLabel(firstLabel, 0, firstWidth)
		labelEnd := firstWidth
		for i, day := range days[1:] {
			left := float32((offset+i+1)/7) * pitch
			if day.date.Day() != 1 || left < labelEnd+theme.SpaceInline {
				continue
			}
			label, labelWidth := heatmapDateLabel(c, tok, day.date, locale, "MMM")
			if left+labelWidth <= contentWidth {
				showLabel(label, left, labelWidth)
				labelEnd = left + labelWidth
			}
		}
	})
}

func (motion *heatmapMotion) renderReadout(c *ui.Context, area ui.Element, ownerID uint64, snapshot *calendarSnapshot, active, focusedDay, offset int, pitch, viewWidth float32, readoutAvailable, reduced bool, tok theme.Tokens) {
	days := snapshot.days
	now := c.Now()
	if active >= 0 {
		motion.graceDate = days[active].Date
		motion.leaveGrace.Reset()
	}
	if focusedDay >= 0 && motion.keyboardReadout {
		active = focusedDay
		motion.graceDate = ""
		motion.leaveGrace.Reset()
	} else if active < 0 && readoutAvailable && !motion.readoutBlocked && motion.graceDate != "" && motion.dismissed != motion.graceDate {
		if graceIdx, ok := snapshot.dayIndex(motion.graceDate); ok && motion.leaveGrace.Hold(c, now, overlay.HoverPreviewCloseDelay) {
			active = graceIdx
		} else {
			motion.graceDate = ""
			motion.leaveGrace.Reset()
		}
	} else if active < 0 {
		motion.graceDate = ""
		motion.leaveGrace.Reset()
	}
	activeDate := ""
	if active >= 0 {
		activeDate = days[active].Date
	}
	if motion.lastReadout != activeDate {
		motion.dismissed = ""
		motion.lastReadout = activeDate
	}
	showReadout := readoutAvailable && !motion.readoutBlocked && active >= 0 && motion.dismissed != days[active].Date
	if showReadout {
		motion.readoutShowing = true
		motion.exitUntil = time.Time{}
	} else if motion.readoutShowing {
		motion.readoutShowing = false
		if !reduced && readoutAvailable && !motion.readoutBlocked && motion.dismissed == "" {
			motion.exitUntil = now.Add(overlay.ExitDuration)
		} else {
			motion.exitUntil = time.Time{}
		}
	}
	if showReadout {
		day := days[active]
		col := (offset + active) / 7
		row := (offset + active) % 7
		// Float above the months when there is vertical headroom, outside the
		// scroller's clip and all seven rows. Near the top viewport edge, flip
		// below the hovered cell so the readout never overlaps month headers.
		maxTooltipWidth := float32(260)
		if viewWidth > 0 {
			maxTooltipWidth = min(maxTooltipWidth, max(60, viewWidth-2*theme.SpaceControl))
		}
		textW, _ := c.MeasureText(0, ui.Span{Text: day.Label, Size: tok.Typography.Caption})
		tooltipWidth := min(maxTooltipWidth, float32(math.Ceil(float64(textW)))+2*theme.SpaceControl+4)
		_, textH := c.MeasureText(max(1, tooltipWidth-2*theme.SpaceControl-2), ui.Span{Text: day.Label, Size: tok.Typography.Caption})
		tooltipHeight := float32(math.Ceil(float64(textH))) + 2*theme.SpaceInline + 2
		left := max(motion.scroll.X, min(motion.scroll.X+max(0, viewWidth-tooltipWidth), (float32(col)+.5)*pitch-tooltipWidth/2))
		_, plotWinY := area.LocalToWindow(0, 0)
		monthsReserve := float32(18) + 2*theme.SpaceInline
		flipBelow := plotWinY > 0 && plotWinY-monthsReserve < tooltipHeight
		anchorTop := float32(0)
		if flipBelow {
			anchorTop = float32(row+1) * pitch
		}
		anchor := ui.Box(c).Absolute().Size(0, 0).Left(left + tooltipWidth/2).Top(anchorTop)
		ownerKey := heatmapReadoutOwnerKey(ownerID, motion.ownerEpoch, reduced)
		layer := overlay.Owner(c, ownerKey)
		layer.Children(func() {
			readout := ui.Text(c.Key("readout"), day.Label).Role(ui.RoleTooltip).MaxWidth(maxTooltipWidth).MinWidth(0).MaxLines(2).FontSize(tok.Typography.Caption).TextColor(tok.Text.Primary).Background(tok.Surface.Overlay).Padding(theme.SpaceInline, theme.SpaceControl).Radius(tok.Radius.Control).Border(1, tok.Border.Floating).PassThrough()
			if flipBelow {
				readout.AttachTo(anchor, ui.AnchorBottom, ui.AnchorTop).Margin(theme.SpaceInline, 0, 0, 0)
			} else {
				readout.AttachTo(anchor, ui.AnchorTop, ui.AnchorBottom).Margin(0, 0, monthsReserve, 0)
			}
			if !reduced {
				readout.ContentTransition(ui.ContentTransition{Numeric: true, Animation: &ui.Animation{Duration: theme.DurationNormal}})
				readout.Transition(ui.ElementTransition{
					Position:     true,
					Duration:     theme.DurationNormal,
					ExitDuration: overlay.ExitDuration,
					ExitEase:     ui.EaseIn,
					Exit:         &ui.Motion{Opacity: 0},
				})
			} else {
				readout.Transition(ui.ElementTransition{Duration: -1, ExitDuration: -1})
			}
			if readout.OverlayShortcut(0, ui.KeyEscape) {
				motion.dismissed = day.Date
				motion.resetReadoutMotion()
				c.After(0)
			}
		})
	} else if !reduced && readoutAvailable && !motion.readoutBlocked && now.Before(motion.exitUntil) {
		overlay.Owner(c, heatmapReadoutOwnerKey(ownerID, motion.ownerEpoch, reduced))
		c.After(motion.exitUntil.Sub(now))
	} else {
		motion.exitUntil = time.Time{}
	}
}

func renderHeatmapLegend(c *ui.Context, s *ActivityHeatmapState, motion *heatmapMotion, colors [5]ui.Color, thresholds [3]float64, cellSize, radius float32, disabled bool, tok theme.Tokens) {
	ui.Row(c.Key("hm-legend-" + strconv.FormatUint(motion.ownerEpoch, 10))).Wrap().Gap(theme.SpaceMicro).AlignItems(ui.Center).Children(func() {
		ui.Text(c, i18n.Text(c, "heatmapLess", nil)).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Margin(0, theme.SpaceMicro, 0, 0)
		for level, color := range colors {
			c.Key(level)
			label := i18n.Text(c, "heatmapLevel", map[string]any{"level": level})
			if level == 0 {
				label += ": 0"
			} else if level == 4 {
				label += fmt.Sprintf(": > %g", thresholds[2])
			} else {
				label += fmt.Sprintf(": ≤ %g", thresholds[level-1])
			}
			on := motion.highlight == level+1
			legendSize := min(float32(14), cellSize)
			b := ui.ToggleBase(c, &on).Size(22, 24).AlignItems(ui.Center).Justify(ui.Center).Padding(0).Label(label).Tooltip(label).Disabled(disabled)
			if !disabled {
				if b.Pressed() {
					b.Background(tok.Surface.Pressed).Radius(tok.Radius.Small)
				} else if b.Hovered() {
					b.Background(tok.Surface.Hover).Radius(tok.Radius.Small)
				}
			}
			b.OnClick(func() {
				if on {
					motion.highlight = level + 1
				} else {
					motion.highlight = 0
				}
			})
			b.Children(func() {
				swatch := ui.Box(c).Size(legendSize, legendSize).Radius(min(tok.Radius.Small, radius)).Background(color)
				if tok.Mode == theme.AppearanceBlack && level == 0 {
					swatch.Border(theme.BorderWidthBase, tok.Border.Hairline)
				}
			})
			if motion.highlight == level+1 {
				b.Background(tok.Selection.Surface).Radius(tok.Radius.Small)
			}
		}
		ui.Text(c, i18n.Text(c, "heatmapMore", nil)).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Margin(0, 0, 0, theme.SpaceMicro)
	})
}
