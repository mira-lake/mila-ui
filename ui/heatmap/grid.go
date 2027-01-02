package heatmap

import (
	"fmt"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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
	cellSize            float32
	gap                 float32
	pitch               float32
	offset              int
	columns             int
	firstDate, lastDate time.Time
	hasFirstDate        bool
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
		skeleton := "EEE"
		if i18n.IsChineseLocale(locale) {
			skeleton = "EEEEE"
		}
		out := &weekdayLayout{width: 22}
		if !g.hasFirstDate {
			return out
		}
		for _, day := range [...]time.Weekday{time.Monday, time.Wednesday, time.Friday} {
			row := (int(day) - int(ctrl.weekStartsOn) + 7) % 7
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
						ui.Text(func() string { return weekdaysMemo.Get().labels[r] }).Style(
							paintutil.MutedCaption(ctrl.tokens),
							s.NoWrap(true),
						)
					})
			}
		})

		viewport := ui.ScrollView().
			Style(s.Overflow(s.ScrollX), s.Grow(1), s.MinWidth(0)).
			TrackScroll(ctrl.scroll)
		ctrl.viewportEl = viewport
		vpSize := viewport.Size()
		rtl := mount.WatchRTL(c, viewport)
		readers.WatchFloat32(func() float32 { return vpSize.Get().Width }, func(width, previous float32) {
			if width > 0 && previous > 0 && width != previous && ctrl.alive {
				ctrl.revealFocus()
			}
		})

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
			g := geomMemo.Get()
			if !g.hasFirstDate {
				return &monthRows{}
			}
			tok := ctrl.tokens.Get()
			locale := i18n.ResolveLocaleIn(c)
			contentW := contentWidthMemo.Get()

			var out []monthLabel
			firstLabel, firstWidth := heatmapDateLabel(c, tok, g.firstDate, locale, "MMM")
			out = append(out, monthLabel{text: firstLabel, left: 0, width: firstWidth})
			labelEnd := firstWidth
			for date := g.firstDate.AddDate(0, 1, 1-g.firstDate.Day()); !date.After(g.lastDate); date = date.AddDate(0, 1, 0) {
				i := int(date.Sub(g.firstDate) / (24 * time.Hour))
				left := float32((g.offset+i)/7) * g.pitch
				if left < labelEnd+theme.SpaceInline {
					continue
				}
				label, labelW := heatmapDateLabel(c, tok, date, locale, "MMM")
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
				monthsBox := ui.Box().Style(s.Dynamic(func() s.Attr {
					return s.Of(s.Width(contentWidthMemo.Get()), s.Height(18))
				}))
				ctrl.monthsEl = monthsBox
				monthsBox.Children(func() {
					mount.ForStrings(func() []string { return monthsMemo.Get().keys }, func(key string) {
						label := monthsMemo.Peek().labels[key]
						ui.Text(label.text).
							Hidden(func() bool {
								viewW := vpSize.Get().Width
								if viewW <= 0 {
									return false
								}
								scrollX := ctrl.scroll.X()
								if rtl.Get() {
									scrollX = ctrl.scroll.MaxX() - scrollX
								}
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

				// Calendar cell plot area keyed directly by canonical YYYY-MM-DD civil dates.
				datesMemo := ui.NewMemoFunc(func() []string {
					_ = geomMemo.Get()
					snap := ctrl.st.current()
					keys := make([]string, len(snap.days))
					for i, d := range snap.days {
						keys[i] = d.Date
					}
					return keys
				}, slices.Equal)

				ctrl.gridAnchor = mount.FocusAnchor(ui.Box().Style(s.Position(s.Absolute), s.Size(0)).AccessHidden(true))
				ctrl.escape.Bind(ctrl.gridAnchor)
				mount.IgnoreInheritedRepeat(ctrl.gridAnchor)
				plot := chart.Plot(chart.Axes{}, func(area ui.Element) {
					ctrl.areaEl = area
					ctrl.escape.Bind(area)
					area.FocusGroup(ui.Vertical)
					mount.BindLabel(area, ctrl.o.Label)

					mount.ForStrings(datesMemo.Get, func(date string) {
						renderHeatmapCell(ctrl, geomMemo, date)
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

func renderHeatmapCell(ctrl *heatmapController, geomMemo *ui.Memo[*heatmapGeometry], date string) {
	c := ctrl.c

	mark := ui.Box().Style(s.Dynamic(func() s.Attr {
		g := geomMemo.Get()
		idx, ok := ctrl.st.current().dayIndex(date)
		if !ok {
			return s.Attr{}
		}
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

		snap := ctrl.st.current()
		index, ok := snap.dayIndex(date)
		if !ok {
			return
		}
		cell := ui.ButtonBase().
			Label(snap.days[index].Label).
			Description(func() string {
				if ctrl.selected.Is(date) {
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
		}
		mount.IgnoreInheritedRepeat(cell)

		focused := ui.Untrack(cell.Focused)
		cell.OnFocus(func(on bool) { focused = on })
		ctrl.cellEls[date] = cell
		active, hidden := ctrl.winActive, ctrl.winHidden
		ui.OnCleanup(func() {
			if cur, ok := ctrl.cellEls[date]; ok && cur == cell {
				delete(ctrl.cellEls, date)
			}
			if ctrl.hoveredDateSig.Peek() == date {
				ctrl.hoveredDateSig.Set("")
			}
			if ctrl.focusedDateSig.Peek() == date {
				ctrl.focusedDateSig.Set("")
			}
			if !focused || !ctrl.alive || !ctrl.areaEl.Valid() || ctrl.peekDisabled() {
				return
			}
			if !active.Peek() || hidden.Peek() || c.FocusInOverlay() || ui.Untrack(c.Root().FocusWithin) {
				return
			}
			if len(ctrl.st.current().days) == 0 {
				return
			}
			if ctrl.gridAnchor.Valid() {
				ctrl.gridAnchor.Focus(ui.FocusOptions{PreventScroll: true})
			}
		})

		var (
			primaryPressed bool
			pressRevoked   bool
			releaseEnabled bool
			blockClick     bool
		)
		mount.ObserveInput(cell, func(ev ui.InputEvent) {
			switch ev.Kind {
			case ui.InputPointerUp:
				if ev.Button == 0 && !ev.Canceled {
					releaseEnabled = true
				}
			case ui.InputKeyDown, ui.InputKeyUp, ui.InputPointerDown:
				blockClick = false
			}
		})
		cell.OnPress(func(down bool) {
			pressed = down
			if down {
				if primaryPressed {
					pressRevoked = false
					blockClick = false
				}
			} else {
				if primaryPressed && !releaseEnabled {
					pressRevoked = true
				}
			}
			cell.Repaint()
		})
		cell.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button == 0 {
					primaryPressed = true
					pressRevoked = false
					releaseEnabled = false
					blockClick = false
				}
			case ui.PointerCancel:
				primaryPressed = false
				pressRevoked = false
				releaseEnabled = false
				blockClick = false
			case ui.PointerRelease:
				if ev.Button != 0 {
					return
				}
				wasPrimary := primaryPressed
				primaryPressed = false
				blocked := !wasPrimary || pressRevoked || !releaseEnabled
				pressRevoked = false
				releaseEnabled = false
				r := cell.LayoutBounds()
				inBox := ev.X >= 0 && ev.Y >= 0 && ev.X < r.W && ev.Y < r.H
				if blocked && inBox {
					blockClick = true
					c.Post(func() {
						if ctrl.alive {
							blockClick = false
						}
					})
				} else {
					blockClick = false
				}
			}
		})
		cell.OnClick(func() {
			if blockClick {
				blockClick = false
				return
			}
			if !ctrl.alive || ctrl.peekOwnDisabled() {
				return
			}
			latest := ctrl.st.current()
			idx, ok := latest.dayIndex(date)
			if !ok {
				return
			}
			current := latest.days[idx].HeatmapDay
			ctrl.st.Select(current.Date)
			ctrl.dismissedSig.Set("")
			if ctrl.o.OnSelect != nil {
				ctrl.o.OnSelect(current)
			}
		})

		cell.OnShortcut(0, ui.KeyLeft, func() { ctrl.moveWeek(date, -7) })
		cell.OnShortcut(0, ui.KeyRight, func() { ctrl.moveWeek(date, 7) })
		cell.OnKey(func(k ui.KeyEvent) bool {
			if mount.RepeatActivation(k) {
				return true
			}
			if k.Key != ui.KeyEscape || k.Mods != 0 {
				return false
			}
			if !ctrl.alive || !ctrl.overlayAliveSig.Peek() {
				return false
			}
			ctrl.escape.Take()
			ctrl.dismissedSig.Set(date)
			ctrl.resetReadoutImmediate()
			return true
		})

		cell.OnHover(func(in bool) {
			hovered = in
			cell.Repaint()
			ctrl.setCellHover(date, in)
		})

		readers.WatchInt(func() int {
			bits := 0
			if cell.Focused() {
				bits |= 1
			}
			if cell.FocusVisible() {
				bits |= 2
			}
			return bits
		}, func(next, _ int) {
			if !ctrl.alive {
				return
			}
			if next&1 != 0 {
				ctrl.focusedDateSig.Set(date)
				if next&2 != 0 && ctrl.peekReadoutAvailable() {
					ctrl.dismissedSig.Set("")
					ctrl.keyboardReadoutSig.Set(true)
					ctrl.readoutBlockedSig.Set(false)
				}
			} else if ctrl.focusedDateSig.Peek() == date {
				ctrl.focusedDateSig.Set("")
				if ctrl.dismissedSig.Peek() == date && ctrl.hoveredDateSig.Peek() != date {
					ctrl.dismissedSig.Set("")
				}
			}
		})

		cell.Draw(func(p *ui.Painter, r ui.Rect) {
			if !paintutil.VisibleOverlap(r, p.Visible()) {
				return
			}
			snap := ctrl.st.current()
			idx, ok := snap.dayIndex(date)
			if !ok {
				return
			}
			baseTok := ctrl.tokens.Peek()
			pt := p.Theme()
			tok := baseTok
			nativeOverride := false
			if pt != nil && ctrl.winActive.Peek() && baseTok != nil && baseTok.Native != nil && *pt != *baseTok.Native {
				tok = theme.TokensPtrFor(pt)
				nativeOverride = true
			}
			day := snap.days[idx]
			wave := &ctrl.waves[idx]
			effDisabled := p.Disabled() || (ctrl.ownDisabledMemo != nil && ctrl.ownDisabledMemo.Peek())
			effReduced := ctrl.reduced.Peek() || effDisabled || !ctrl.rootInView.Peek() || ctrl.winHidden.Peek() || !ctrl.winActive.Peek()
			progress := wave.progress(p.Now(), effReduced)

			colors := ctrl.colors
			zeroOutline := ctrl.zeroOutline
			thresholds := ctrl.thresholds
			if nativeOverride || ctrl.snapshot != snap {
				var color s.Color
				var limits [3]float64
				readers.Untrack(func() { color, limits = ctrl.readColor(), ctrl.readThresholds() })
				scale := heatmapValueScale(tok, pt, color)
				colors = scale.Levels()
				zeroOutline = scale.ZeroOutline
				thresholds = heatmapScale(snap.summary.Peak.Value, limits)
			}
			level := heatmapLevel(day.Value, thresholds)

			var fromCol, toCol s.Color
			if !nativeOverride && ctrl.snapshot == snap {
				fromCol = paintutil.Color(pt, wave.from)
				toCol = paintutil.Color(pt, wave.to)
			} else {
				fromCol = paintutil.Color(pt, colors[level])
				toCol = fromCol
			}
			fill := fromCol.Mix(toCol, progress)

			base0 := paintutil.Color(pt, colors[0])
			highlight := ctrl.highlightSig.Peek()
			dimmed := highlight != 0 && highlight != level+1
			if dimmed {
				fill = themerecipe.HeatmapDimmedFill(base0, fill)
			}
			if effDisabled {
				fill = theme.DisabledValueColor(base0, fill)
			}
			if !effDisabled {
				fill = themerecipe.HeatmapInteractiveFill(tok, pt, fill, hovered, pressed)
			}
			if wave.initial && !effReduced {
				r.Y += (1 - progress) * 3
			}

			cs := geomMemo.Peek().cellSize
			radius := min(tok.Radius.Control, cs*2/9)
			p.Fill(r, fill, radius)

			selected := ctrl.st.Selected == date
			if zeroOutline && level == 0 && !selected {
				outline := paintutil.Color(pt, tok.Border.Hairline)
				if dimmed {
					outline = themerecipe.HeatmapDimmedZeroOutline(base0, outline)
				}
				if effDisabled {
					outline = theme.DisabledValueColor(base0, outline)
				}
				p.Border(r, outline, theme.BorderWidthBase, radius)
			}
			if selected {
				// Selection stays inside the cell; native keyboard focus owns the outer ring.
				p.Border(r, paintutil.Color(pt, tok.Text.Primary), 1, radius)
			}
			if effDisabled || effReduced {
				ctrl.wavePacer.Cancel()
			} else if progress < 1 && paintutil.PaintActive(c, r, p.Visible()) {
				ctrl.wavePacer.Request(p, ctrl.interactivePace.Peek())
			}
		})
	})
}
